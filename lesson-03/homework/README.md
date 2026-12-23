# 博客系统 API（lesson-03 homework）

基于 **Go + Gin + GORM + JWT + Viper** 实现的小型博客后端，提供用户注册登录、文章 CRUD、评论功能。

---

## 1. 运行环境

| 项目 | 版本要求 | 说明 |
|---|---|---|
| Go | >= 1.21（开发使用 1.26.5） | 需要开启 CGO 以使用 sqlite 驱动（`mattn/go-sqlite3`） |
| 操作系统 | macOS / Linux / Windows | 已在 macOS (darwin/arm64) 验证 |
| 数据库 | 默认 SQLite（零依赖） | 也支持 MySQL 8.0+、PostgreSQL 12+ |
| 工具（可选） | Postman / curl | 用于接口测试 |

> SQLite 驱动依赖 CGO，如本机未安装 Xcode Command Line Tools，执行 `xcode-select --install`。

## 2. 技术栈

- **Web 框架**：Gin v1.10
- **ORM**：GORM v1.31（SQLite / MySQL / PostgreSQL）
- **认证**：golang-jwt/jwt/v5（HS256）
- **密码哈希**：golang.org/x/crypto/bcrypt
- **配置**：spf13/viper + joho/godotenv
- **日志**：标准库 log/slog（JSON 结构化输出）

## 3. 目录结构

```
lesson-03/homework/
├── main.go                  # 程序入口：加载配置 → 初始化日志/数据库 → 启动 HTTP 服务 → 优雅退出
├── config.yaml              # 配置文件（服务、数据库、JWT）
├── .env.example             # 环境变量示例（复制为 .env 后使用）
├── config/
│   └── config.go            # viper 读取配置，JWT_SECRET 覆盖 yaml 中的 secret
├── database/
│   └── db.go                # 按 dbtype 选择驱动、连接池配置、AutoMigrate 建表
├── model/
│   └── models.go            # User / Post / Comment 三个模型，统一 Base（软删除）
├── handlers/
│   ├── handler.go           # Handler 结构、公共辅助（错误处理、ID 解析、分页）
│   ├── auth.go              # 注册 / 登录 / 当前用户
│   ├── post.go              # 文章增删改查
│   └── comment.go           # 评论创建与列表
├── middleware/
│   ├── auth.go              # JWT 鉴权中间件
│   ├── error.go             # 统一错误处理 + panic 恢复
│   └── logger.go            # 请求日志中间件
├── router/
│   └── router.go            # 路由注册
├── utils/
│   ├── apperr/apperr.go     # 业务错误类型与 HTTP 状态码映射
│   ├── jwt/jwt.go           # Token 生成与解析
│   └── logger/logger.go     # slog 初始化
├── tests/
│   └── api_test.go          # httptest 接口集成测试（12 个用例）
├── scripts/
│   └── api_test.sh          # curl 端到端测试脚本（33 个用例）
├── postman/
│   └── Blog_API.postman_collection.json  # Postman 接口集合（11 个请求，含断言）
└── docs/
    ├── go-test-report.txt   # go test 执行结果
    └── curl-test-report.txt # curl 脚本执行结果
```

## 4. 依赖安装

```bash
cd lesson-03/homework

# 1. 下载依赖（国内网络建议先配置代理）
go env -w GOPROXY=https://goproxy.cn,direct
go mod download

# 2. 校验依赖完整性
go mod tidy
```

依赖清单见 `go.mod` / `go.sum`（已提交，无需额外操作）。

## 5. 配置说明

`config.yaml`：

```yaml
server:
  port: "8080"
  host: "0.0.0.0"
  mode: "debug"        # debug / release / test

database:
  dbtype: "sqlite"     # sqlite / mysql / postgres
  dbname: "blog"       # sqlite 时生成 blog.db；mysql/postgres 时为库名
  # host: "localhost"
  # port: 3306
  # username: "root"
  # password: "password"

jwt:
  secret: "your-secret-key-change-in-production"
  expire: "24h"
```

`.env`（本地密钥，不提交，已在 `.gitignore` 中）：

```bash
cp .env.example .env
# 修改 JWT_SECRET
```

优先级：`.env` 中的 `JWT_SECRET` **覆盖** `config.yaml` 中的 `jwt.secret`；两者都为空时启动直接报错退出。

切换到 MySQL / PostgreSQL 时，修改 `database` 段并确保数据库已创建（mysql 示例）：

```bash
mysql -uroot -p -e "CREATE DATABASE blog DEFAULT CHARSET utf8mb4;"
```

## 6. 启动方式

```bash
cd lesson-03/homework

# 开发模式
go run .

# 或先编译再运行
go build -o homework .
./homework

# 指定配置文件路径
go run . -config config.yaml
```

启动成功后：

```
{"level":"INFO","msg":"database connected","type":"sqlite","name":"blog"}
{"level":"INFO","msg":"server starting","addr":"0.0.0.0:8080","mode":"debug"}
```

健康检查：

```bash
curl http://127.0.0.1:8080/health
# {"status":"ok"}
```

进程响应 `SIGINT` / `SIGTERM` 时会优雅关闭（5 秒超时）。

## 7. 接口文档

所有业务接口以 `/api/v1` 为前缀，请求体与响应体均为 JSON。
**需要鉴权的接口**必须在请求头携带 `Authorization: Bearer <token>`。
错误响应统一为 `{"error": "错误描述"}`。

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| GET | `/health` | 否 | 健康检查 |
| POST | `/api/v1/auth/register` | 否 | 注册，返回 201 |
| POST | `/api/v1/auth/login` | 否 | 登录，返回 token |
| GET | `/api/v1/users/me` | 是 | 当前登录用户信息 |
| GET | `/api/v1/posts?page=1&page_size=10` | 否 | 文章列表（分页） |
| GET | `/api/v1/posts/:id` | 否 | 文章详情（含作者与评论） |
| POST | `/api/v1/posts` | 是 | 创建文章 |
| PUT | `/api/v1/posts/:id` | 是 | 更新文章（仅作者，支持部分更新） |
| DELETE | `/api/v1/posts/:id` | 是 | 删除文章（仅作者，级联删除评论） |
| POST | `/api/v1/posts/:id/comments` | 是 | 创建评论 |
| GET | `/api/v1/posts/:id/comments` | 否 | 评论列表（按时间升序） |

### 请求/响应示例

**注册**

```bash
curl -X POST http://127.0.0.1:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret123","email":"alice@example.com"}'
```

```json
{
  "message": "user register successfully",
  "user": {
    "id": 1,
    "created_at": "2026-12-23T21:04:26.447358+08:00",
    "updated_at": "2026-12-23T21:04:26.447358+08:00",
    "username": "alice",
    "email": "alice@example.com"
  }
}
```

**登录**

```bash
curl -X POST http://127.0.0.1:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"alice","password":"secret123"}'
```

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "token_type": "Bearer",
  "expires_at": "2026-12-24T21:05:12.123456+08:00",
  "user": { "id": 1, "username": "alice", "email": "alice@example.com" }
}
```

**创建文章（需 token）**

```bash
curl -X POST http://127.0.0.1:8080/api/v1/posts \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <token>' \
  -d '{"title":"第一篇文章","content":"这是正文内容"}'
```

**创建评论（需 token）**

```bash
curl -X POST http://127.0.0.1:8080/api/v1/posts/1/comments \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <token>' \
  -d '{"content":"第一条评论"}'
```

### 状态码约定

| 状态码 | 含义 | 场景 |
|---|---|---|
| 200 | 成功 | 登录、文章/评论查询与更新、删除 |
| 201 | 已创建 | 注册成功 |
| 400 | 请求错误 | 参数校验失败、非法 JSON、非法路径参数 |
| 401 | 未认证 | 未登录、token 缺失/过期/非法、用户名或密码错误 |
| 403 | 无权限 | 非作者修改或删除文章 |
| 404 | 未找到 | 文章/评论不存在、路由不存在 |
| 409 | 冲突 | 用户名或邮箱已存在 |
| 500 | 服务端错误 | 数据库异常等（内部错误不外泄细节） |

## 8. 接口测试

项目提供三种测试方式，均已实际执行通过。

### 8.1 Go 集成测试（推荐，httptest + 内存 SQLite）

```bash
cd lesson-03/homework
go test ./tests/... -v
```

执行结果：**12 个测试全部通过**（完整输出见 `docs/go-test-report.txt`）。

```
--- PASS: TestHealth (0.01s)
--- PASS: TestRegister (0.08s)
--- PASS: TestLogin (0.19s)
--- PASS: TestJWTAuth (0.00s)
--- PASS: TestMe (0.13s)
--- PASS: TestPostLifecycle (0.13s)
--- PASS: TestPostValidation (0.13s)
--- PASS: TestPostNotFound (0.00s)
--- PASS: TestOnlyAuthorCanModify (0.26s)
--- PASS: TestComment (0.13s)
--- PASS: TestDeletePostCascadeDeleteComments (0.13s)
--- PASS: TestNotFoundRoute (0.00s)
ok  	homework/tests
```

### 8.2 curl 端到端测试脚本

先启动服务，再执行脚本（脚本会自动创建带随机后缀的测试用户，不会污染已有数据）：

```bash
go run .                    # 终端 1
./scripts/api_test.sh       # 终端 2
# 或指定地址：BASE_URL=http://127.0.0.1:8080 ./scripts/api_test.sh
```

执行结果：**33 个用例全部通过**（完整输出见 `docs/curl-test-report.txt`）：

```
[PASS] 健康检查                               200 (期望 200)
[PASS] 注册用户A                              201 (期望 201)
[PASS] 重复注册(同名同邮箱)                   409 (期望 409)
[PASS] 重复注册(同名不同邮箱)                 409 (期望 409)
[PASS] 注册参数非法(邮箱格式)                 400 (期望 400)
[PASS] 注册参数非法(密码过短)                 400 (期望 400)
[PASS] 注册参数非法(缺字段)                   400 (期望 400)
[PASS] 登录成功并获取token                    200 (期望 200)
[PASS] 登录失败(密码错误)                     401 (期望 401)
[PASS] 登录失败(用户不存在)                   401 (期望 401)
[PASS] 无token访问受保护接口                  401 (期望 401)
[PASS] 非法token访问受保护接口                401 (期望 401)
[PASS] 获取当前用户信息                       200 (期望 200)
[PASS] 创建文章                               200 (期望 200)
[PASS] 创建文章参数非法(缺标题)               400 (期望 400)
[PASS] 创建文章参数非法(缺正文)               400 (期望 400)
[PASS] 获取文章列表                           200 (期望 200)
[PASS] 获取文章详情                           200 (期望 200)
[PASS] 获取不存在的文章                       404 (期望 404)
[PASS] 获取非法id的文章                       400 (期望 400)
[PASS] 更新文章标题                           200 (期望 200)
[PASS] 更新文章(未传任何字段)                 400 (期望 400)
[PASS] 注册用户B                              201 (期望 201)
[PASS] 非作者更新文章                         403 (期望 403)
[PASS] 非作者删除文章                         403 (期望 403)
[PASS] 创建评论                               200 (期望 200)
[PASS] 获取评论列表                           200 (期望 200)
[PASS] 创建评论(内容为空)                     400 (期望 400)
[PASS] 对不存在的文章评论                     404 (期望 404)
[PASS] 删除文章                               200 (期望 200)
[PASS] 删除后查询文章                         404 (期望 404)
[PASS] 删除后查询评论(级联)                   404 (期望 404)
[PASS] 访问未知路由                           404 (期望 404)
------------------------------------------------------------
总计: 33 通过, 0 失败
```

### 8.3 Postman 测试

集合文件：`postman/Blog_API.postman_collection.json`

1. Postman → Import → 选择该 json 文件；
2. 集合变量 `base_url` 默认 `http://127.0.0.1:8080`，按需修改；
3. 按顺序运行 `01 注册用户` → `02 登录`（自动把 token 写入集合变量）→ 其余请求；
4. 每个请求内置 `pm.test` 断言，可在 Postman Runner 中批量执行并查看断言结果。

集合覆盖 11 个请求：健康检查、注册、登录、当前用户、创建文章、文章列表、文章详情、更新文章、创建评论、评论列表、删除文章。

## 9. 测试用例清单

| 编号 | 用例 | 请求 | 期望 | 实际 | 结果 |
|---|---|---|---|---|---|
| 1 | 健康检查 | GET /health | 200 | 200 | PASS |
| 2 | 注册成功 | POST /api/v1/auth/register | 201 | 201 | PASS |
| 3 | 重复注册（用户名+邮箱） | POST /api/v1/auth/register | 409 | 409 | PASS |
| 4 | 重复注册（用户名相同、邮箱不同） | POST /api/v1/auth/register | 409 | 409 | PASS |
| 5 | 注册邮箱格式非法 | POST /api/v1/auth/register | 400 | 400 | PASS |
| 6 | 注册密码过短 | POST /api/v1/auth/register | 400 | 400 | PASS |
| 7 | 注册缺少字段 | POST /api/v1/auth/register | 400 | 400 | PASS |
| 8 | 登录成功并签发 token | POST /api/v1/auth/login | 200 | 200 | PASS |
| 9 | 登录密码错误 | POST /api/v1/auth/login | 401 | 401 | PASS |
| 10 | 登录用户不存在 | POST /api/v1/auth/login | 401 | 401 | PASS |
| 11 | 未携带 token 访问受保护接口 | GET /api/v1/users/me | 401 | 401 | PASS |
| 12 | 非法 token 访问受保护接口 | GET /api/v1/users/me | 401 | 401 | PASS |
| 13 | 获取当前用户信息 | GET /api/v1/users/me | 200 | 200 | PASS |
| 14 | 创建文章 | POST /api/v1/posts | 200 | 200 | PASS |
| 15 | 创建文章缺标题 | POST /api/v1/posts | 400 | 400 | PASS |
| 16 | 创建文章缺正文 | POST /api/v1/posts | 400 | 400 | PASS |
| 17 | 文章列表分页 | GET /api/v1/posts?page=1&page_size=10 | 200 | 200 | PASS |
| 18 | 文章详情 | GET /api/v1/posts/:id | 200 | 200 | PASS |
| 19 | 查询不存在的文章 | GET /api/v1/posts/99999999 | 404 | 404 | PASS |
| 20 | 非法 id 的文章详情 | GET /api/v1/posts/abc | 400 | 400 | PASS |
| 21 | 更新文章标题（作者） | PUT /api/v1/posts/:id | 200 | 200 | PASS |
| 22 | 更新文章未传任何字段 | PUT /api/v1/posts/:id | 400 | 400 | PASS |
| 23 | 非作者更新文章 | PUT /api/v1/posts/:id | 403 | 403 | PASS |
| 24 | 非作者删除文章 | DELETE /api/v1/posts/:id | 403 | 403 | PASS |
| 25 | 创建评论 | POST /api/v1/posts/:id/comments | 200 | 200 | PASS |
| 26 | 评论列表 | GET /api/v1/posts/:id/comments | 200 | 200 | PASS |
| 27 | 评论内容为空 | POST /api/v1/posts/:id/comments | 400 | 400 | PASS |
| 28 | 对不存在的文章评论 | POST /api/v1/posts/99999999/comments | 404 | 404 | PASS |
| 29 | 删除文章 | DELETE /api/v1/posts/:id | 200 | 200 | PASS |
| 30 | 删除后查询文章 | GET /api/v1/posts/:id | 404 | 404 | PASS |
| 31 | 删除后评论级联删除 | GET /api/v1/posts/:id/comments | 404 | 404 | PASS |
| 32 | 访问未知路由 | GET /api/v1/not-exist | 404 | 404 | PASS |
| 33 | 文章详情返回含评论与作者 | GET /api/v1/posts/:id | 200 | 200 | PASS |

## 10. 设计要点

- **分层结构**：`router → middleware → handlers → model/database`，handler 不直接拼 SQL，全部通过 GORM。
- **统一错误处理**：handler 只调用 `fail(c, err)` 挂载错误并中断，中间件 `ErrorHandler()` 统一转换为 JSON 响应；5xx 只返回 `internal server error`，内部错误写日志不外泄。
- **JWT 鉴权**：`middleware.JWTAuth` 校验签名与有效期，解析出的 `userID` 通过 Context 传给 handler；token 使用 HS256 且限定了签名算法，避免算法混淆攻击。
- **密码安全**：bcrypt 加盐哈希，接口响应中密码字段被 `json:"-"` 屏蔽。
- **软删除**：所有模型继承 `Base`，GORM 软删除 + 索引，删除文章时在事务中级联删除评论。
- **优雅退出**：捕获 `SIGINT`/`SIGTERM`，5 秒内完成 HTTP 与数据库关闭。
- **结构化日志**：`log/slog` JSON 输出，包含方法、路径、状态码、耗时、IP；`release` 模式自动切为 JSON 且降级为 Info 级别。

## 11. 常见问题

**Q：启动报 `CGO_ENABLED=0` 或 sqlite 驱动编译失败？**
A：SQLite 驱动需要 CGO。执行 `xcode-select --install` 安装命令行工具后重试；或改用 MySQL/PostgreSQL（纯 Go 驱动，无需 CGO）。

**Q：提示 `jwt secret is empty`？**
A：`config.yaml` 的 `jwt.secret` 与 `.env` 的 `JWT_SECRET` 至少要有一个非空，建议用 `.env`。

**Q：端口 8080 被占用？**
A：修改 `config.yaml` 中 `server.port`。

**Q：`go test` 报找不到 `homework/...` 包？**
A：模块名为 `homework`，请在 `lesson-03/homework` 目录下执行测试；若使用了 `go.work`，确认其中 `use .` 指向本目录。

**Q：换了 MySQL 后建表失败？**
A：先手动创建数据库：`CREATE DATABASE blog DEFAULT CHARSET utf8mb4;`，表结构由程序启动时 AutoMigrate 自动创建。
