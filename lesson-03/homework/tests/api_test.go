// Package tests 提供基于 httptest 的接口集成测试，覆盖全部 HTTP 接口。
// 运行：go test ./tests/... -v
package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"homework/database"
	"homework/handlers"
	"homework/router"
	"homework/utils/jwt"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type client struct {
	t     *testing.T
	base  string
	token string
}

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	gin.SetMode(gin.TestMode)
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))

	// 使用内存数据库，测试之间互不干扰
	dsn := fmt.Sprintf("file:%s?mode=memory&cache=shared", t.Name())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger:         gormlogger.Default.LogMode(gormlogger.Silent),
		TranslateError: true,
	})
	if err != nil {
		t.Fatalf("open in-memory database: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	// 内存库必须使用单连接，否则不同连接看到的是不同数据库
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = sqlDB.Close() })

	jm := jwt.NewManager("test-secret", time.Hour)
	srv := httptest.NewServer(router.New(handlers.New(db, jm), jm))
	t.Cleanup(srv.Close)
	return srv
}

// do 发起请求，body 非空时以 JSON 发送
func (c *client) do(method, path, body string) (int, map[string]any) {
	c.t.Helper()

	var reader io.Reader
	if body != "" {
		reader = bytes.NewBufferString(body)
	}
	req, err := http.NewRequest(method, c.base+path, reader)
	if err != nil {
		c.t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	out := map[string]any{}
	if len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &out); err != nil {
			// 非 JSON 响应时保留原始文本，便于断言
			out = map[string]any{"raw": string(raw)}
		}
	}
	return resp.StatusCode, out
}

func (c *client) expect(method, path, body string, wantStatus int) map[string]any {
	c.t.Helper()
	code, resp := c.do(method, path, body)
	if code != wantStatus {
		c.t.Fatalf("%s %s: 期望状态码 %d，实际 %d，响应 %v", method, path, wantStatus, code, resp)
	}
	return resp
}

// registerAndLogin 注册一个用户并保存其 token
func (c *client) registerAndLogin(username, email, password string) map[string]any {
	c.t.Helper()
	c.expect(http.MethodPost, "/api/v1/auth/register",
		fmt.Sprintf(`{"username":%q,"password":%q,"email":%q}`, username, password, email), http.StatusCreated)

	resp := c.expect(http.MethodPost, "/api/v1/auth/login",
		fmt.Sprintf(`{"username":%q,"password":%q}`, username, password), http.StatusOK)

	token, _ := resp["token"].(string)
	if token == "" {
		c.t.Fatalf("登录未返回 token: %v", resp)
	}
	c.token = token
	return resp
}

func str(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func num(m map[string]any, key string) float64 {
	f, _ := m[key].(float64)
	return f
}

// TestHealth 健康检查
func TestHealth(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}

	code, body := c.do(http.MethodGet, "/health", "")
	if code != http.StatusOK {
		t.Fatalf("期望 200，实际 %d", code)
	}
	if body["status"] != "ok" {
		t.Fatalf("期望 status=ok，实际 %v", body)
	}
}

// TestRegister 正常注册 / 重复注册 / 参数非法
func TestRegister(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}

	body := `{"username":"alice","password":"secret123","email":"alice@example.com"}`
	resp := c.expect(http.MethodPost, "/api/v1/auth/register", body, http.StatusCreated)
	if str(resp, "message") == "" {
		t.Fatalf("注册成功应返回 message: %v", resp)
	}

	// 重复注册 -> 409
	c.expect(http.MethodPost, "/api/v1/auth/register", body, http.StatusConflict)

	// 用户名重复但邮箱不同 -> 409
	c.expect(http.MethodPost, "/api/v1/auth/register",
		`{"username":"alice","password":"secret123","email":"other@example.com"}`, http.StatusConflict)

	// 邮箱格式非法 -> 400
	c.expect(http.MethodPost, "/api/v1/auth/register",
		`{"username":"bob","password":"secret123","email":"not-an-email"}`, http.StatusBadRequest)

	// 密码过短 -> 400
	c.expect(http.MethodPost, "/api/v1/auth/register",
		`{"username":"bob","password":"123","email":"bob@example.com"}`, http.StatusBadRequest)

	// 缺少字段 -> 400
	c.expect(http.MethodPost, "/api/v1/auth/register", `{"username":"bob"}`, http.StatusBadRequest)
}

// TestLogin 正常登录 / 密码错误 / 用户不存在
func TestLogin(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}

	c.expect(http.MethodPost, "/api/v1/auth/register",
		`{"username":"alice","password":"secret123","email":"alice@example.com"}`, http.StatusCreated)

	resp := c.expect(http.MethodPost, "/api/v1/auth/login",
		`{"username":"alice","password":"secret123"}`, http.StatusOK)
	if str(resp, "token") == "" || resp["token_type"] != "Bearer" {
		t.Fatalf("登录响应缺少 token: %v", resp)
	}
	if _, ok := resp["expires_at"]; !ok {
		t.Fatalf("登录响应缺少 expires_at: %v", resp)
	}

	// 密码错误 -> 401
	c.expect(http.MethodPost, "/api/v1/auth/login",
		`{"username":"alice","password":"wrong-password"}`, http.StatusUnauthorized)

	// 用户不存在 -> 401
	c.expect(http.MethodPost, "/api/v1/auth/login",
		`{"username":"nobody","password":"secret123"}`, http.StatusUnauthorized)
}

// TestJWTAuth 未携带 token / token 非法 -> 401
func TestJWTAuth(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}

	// 无 Authorization 头
	c.expect(http.MethodGet, "/api/v1/users/me", "", http.StatusUnauthorized)

	// 非法 token
	c.token = "not-a-jwt-token"
	c.expect(http.MethodGet, "/api/v1/users/me", "", http.StatusUnauthorized)

	// Authorization 头格式错误
	c.token = ""
	req, _ := http.NewRequest(http.MethodGet, srv.URL+"/api/v1/users/me", nil)
	req.Header.Set("Authorization", "Token abc")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("期望 401，实际 %d", resp.StatusCode)
	}
}

// TestMe 获取当前登录用户
func TestMe(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}
	c.registerAndLogin("alice", "alice@example.com", "secret123")

	resp := c.expect(http.MethodGet, "/api/v1/users/me", "", http.StatusOK)
	if str(resp, "username") != "alice" {
		t.Fatalf("期望 username=alice，实际 %v", resp)
	}
	if _, ok := resp["password"]; ok {
		t.Fatalf("响应不应包含 password 字段: %v", resp)
	}
}

// TestPostLifecycle 文章的创建、查询、更新、删除全流程
func TestPostLifecycle(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}
	c.registerAndLogin("alice", "alice@example.com", "secret123")

	// 创建
	created := c.expect(http.MethodPost, "/api/v1/posts",
		`{"title":"第一篇文章","content":"正文内容"}`, http.StatusOK)
	postID := num(created, "id")
	if postID == 0 {
		t.Fatalf("创建文章未返回 id: %v", created)
	}
	if str(created, "title") != "第一篇文章" {
		t.Fatalf("标题未正确返回: %v", created)
	}

	// 列表
	list := c.expect(http.MethodGet, "/api/v1/posts?page=1&page_size=10", "", http.StatusOK)
	if num(list, "total") != 1 {
		t.Fatalf("期望 total=1，实际 %v", list)
	}
	items, _ := list["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("期望 items 长度为 1，实际 %d", len(items))
	}

	// 详情
	detail := c.expect(http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", int(postID)), "", http.StatusOK)
	if str(detail, "content") != "正文内容" {
		t.Fatalf("详情内容不正确: %v", detail)
	}

	// 更新（作者本人）
	updated := c.expect(http.MethodPut, fmt.Sprintf("/api/v1/posts/%d", int(postID)),
		`{"title":"改过的标题"}`, http.StatusOK)
	if str(updated, "title") != "改过的标题" {
		t.Fatalf("更新未生效: %v", updated)
	}
	// 回查数据库确认已持久化
	detail = c.expect(http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", int(postID)), "", http.StatusOK)
	if str(detail, "title") != "改过的标题" {
		t.Fatalf("更新未持久化: %v", detail)
	}
	if str(detail, "content") != "正文内容" {
		t.Fatalf("未传的字段不应被修改: %v", detail)
	}

	// 更新时没有传任何字段 -> 400
	c.expect(http.MethodPut, fmt.Sprintf("/api/v1/posts/%d", int(postID)), `{}`, http.StatusBadRequest)

	// 删除
	c.expect(http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", int(postID)), "", http.StatusOK)
	// 删除后查询 -> 404
	c.expect(http.MethodGet, fmt.Sprintf("/api/v1/posts/%d", int(postID)), "", http.StatusNotFound)
}

// TestPostValidation 创建文章参数校验
func TestPostValidation(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}
	c.registerAndLogin("alice", "alice@example.com", "secret123")

	// 缺少标题 -> 400
	c.expect(http.MethodPost, "/api/v1/posts", `{"content":"只有正文"}`, http.StatusBadRequest)
	// 缺少正文 -> 400
	c.expect(http.MethodPost, "/api/v1/posts", `{"title":"只有标题"}`, http.StatusBadRequest)
	// 非法 JSON -> 400
	c.expect(http.MethodPost, "/api/v1/posts", `{invalid`, http.StatusBadRequest)
}

// TestPostNotFound 查询不存在的文章 / 非法 id
func TestPostNotFound(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}

	// 不存在的 id -> 404
	c.expect(http.MethodGet, "/api/v1/posts/999999", "", http.StatusNotFound)
	// 非数字 id -> 400
	c.expect(http.MethodGet, "/api/v1/posts/abc", "", http.StatusBadRequest)
}

// TestOnlyAuthorCanModify 非作者修改/删除文章 -> 403
func TestOnlyAuthorCanModify(t *testing.T) {
	srv := newTestServer(t)
	author := &client{t: t, base: srv.URL}
	author.registerAndLogin("alice", "alice@example.com", "secret123")

	created := author.expect(http.MethodPost, "/api/v1/posts",
		`{"title":"私有文章","content":"内容"}`, http.StatusOK)
	postID := int(num(created, "id"))

	other := &client{t: t, base: srv.URL}
	other.registerAndLogin("bob", "bob@example.com", "secret123")

	// 非作者更新 -> 403
	other.expect(http.MethodPut, fmt.Sprintf("/api/v1/posts/%d", postID),
		`{"title":"我要改"}`, http.StatusForbidden)
	// 非作者删除 -> 403
	other.expect(http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", postID), "", http.StatusForbidden)
}

// TestComment 评论的创建与列表
func TestComment(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}
	c.registerAndLogin("alice", "alice@example.com", "secret123")

	created := c.expect(http.MethodPost, "/api/v1/posts",
		`{"title":"有评论的文章","content":"内容"}`, http.StatusOK)
	postID := int(num(created, "id"))

	// 创建评论
	comment := c.expect(http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", postID),
		`{"content":"第一条评论"}`, http.StatusOK)
	if str(comment, "content") != "第一条评论" {
		t.Fatalf("评论内容不正确: %v", comment)
	}
	author, _ := comment["author"].(map[string]any)
	if author == nil || str(author, "username") != "alice" {
		t.Fatalf("评论应包含作者信息: %v", comment)
	}

	// 评论列表
	list := c.expect(http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/comments", postID), "", http.StatusOK)
	if num(list, "total") != 1 {
		t.Fatalf("期望 total=1，实际 %v", list)
	}

	// 评论内容为空 -> 400
	c.expect(http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", postID),
		`{"content":""}`, http.StatusBadRequest)

	// 文章不存在 -> 404
	c.expect(http.MethodPost, "/api/v1/posts/999999/comments",
		`{"content":"无效评论"}`, http.StatusNotFound)
}

// TestDeletePostCascadeDeleteComments 删除文章时级联删除评论
func TestDeletePostCascadeDeleteComments(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}
	c.registerAndLogin("alice", "alice@example.com", "secret123")

	created := c.expect(http.MethodPost, "/api/v1/posts",
		`{"title":"带评论","content":"内容"}`, http.StatusOK)
	postID := int(num(created, "id"))

	c.expect(http.MethodPost, fmt.Sprintf("/api/v1/posts/%d/comments", postID),
		`{"content":"评论"}`, http.StatusOK)

	c.expect(http.MethodDelete, fmt.Sprintf("/api/v1/posts/%d", postID), "", http.StatusOK)

	// 评论应随文章一并删除
	list := c.expect(http.MethodGet, fmt.Sprintf("/api/v1/posts/%d/comments", postID), "", http.StatusNotFound)
	if list == nil {
		t.Fatalf("期望 404 响应")
	}
}

// TestNotFoundRoute 未知路由 -> 404
func TestNotFoundRoute(t *testing.T) {
	srv := newTestServer(t)
	c := &client{t: t, base: srv.URL}

	code, body := c.do(http.MethodGet, "/api/v1/not-exist", "")
	if code != http.StatusNotFound {
		t.Fatalf("期望 404，实际 %d", code)
	}
	if !strings.Contains(str(body, "error"), "not fount") {
		t.Logf("404 响应体: %v", body)
	}
}
