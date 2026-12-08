package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/mynameistp/golang/lesson-01/comprehensive-practice/web"
)

func main() {
	addr := flag.String("addr", ":8080", "监听地址")
	flag.Parse()

	logger := log.New(os.Stdout, "[web] ", log.LstdFlags)

	store := web.NewTaskStore()
	// 预置两条数据，打开页面就能看到效果。
	store.Create("读一遍 Go 官方 Tour")
	store.Create("写一个自己的小服务器")

	router := newRouter(store)
	router.Use(
		web.RequestLogger(logger),
		web.Recover(logger),
		web.CORS("*"),
	)

	// Ctrl+C 时取消 context，触发优雅退出。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &web.Server{
		Addr:    *addr,
		Handler: router,
		Logger:  logger,
	}
	if err := srv.Run(ctx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatalf("服务器异常退出: %v", err)
	}
}

// newRouter 组装全部路由。单独抽出来是为了能在测试里直接复用。
func newRouter(store *web.TaskStore) *web.Router {
	rt := web.NewRouter()

	// ---- 页面（HTML 表单） ----
	rt.GET("/", web.IndexHandler(store))
	rt.POST("/tasks", func(w http.ResponseWriter, r *http.Request) error {
		if err := r.ParseForm(); err != nil {
			web.WriteError(w, http.StatusBadRequest, "invalid_form", "表单解析失败")
			return nil
		}
		title := r.PostFormValue("title")
		if title == "" {
			web.WriteError(w, http.StatusBadRequest, "invalid_form", "标题不能为空")
			return nil
		}
		store.Create(title)
		// POST 之后重定向到 GET，避免刷新页面时重复提交。
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return nil
	})
	rt.POST("/tasks/{id}/toggle", func(w http.ResponseWriter, r *http.Request) error {
		id, err := strconv.Atoi(web.Param(r, "id"))
		if err != nil {
			web.WriteError(w, http.StatusBadRequest, "invalid_id", "任务 ID 不合法")
			return nil
		}
		task, err := store.Get(id)
		if err != nil {
			web.WriteError(w, http.StatusNotFound, "not_found", err.Error())
			return nil
		}
		if _, err := store.SetDone(id, !task.Done); err != nil {
			web.WriteError(w, http.StatusNotFound, "not_found", err.Error())
			return nil
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return nil
	})
	rt.POST("/tasks/{id}/delete", func(w http.ResponseWriter, r *http.Request) error {
		id, err := strconv.Atoi(web.Param(r, "id"))
		if err != nil {
			web.WriteError(w, http.StatusBadRequest, "invalid_id", "任务 ID 不合法")
			return nil
		}
		if err := store.Delete(id); err != nil {
			web.WriteError(w, http.StatusNotFound, "not_found", err.Error())
			return nil
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return nil
	})

	// ---- JSON API ----
	rt.GET("/api/tasks", func(w http.ResponseWriter, r *http.Request) error {
		web.WriteJSON(w, http.StatusOK, store.List())
		return nil
	})
	rt.POST("/api/tasks", func(w http.ResponseWriter, r *http.Request) error {
		var body struct {
			Title string `json:"title"`
		}
		if !web.DecodeJSON(w, r, &body) {
			return nil
		}
		if body.Title == "" {
			web.WriteError(w, http.StatusBadRequest, "invalid_body", "title 不能为空")
			return nil
		}
		task := store.Create(body.Title)
		web.WriteJSON(w, http.StatusCreated, task)
		return nil
	})
	rt.GET("/api/tasks/{id}", func(w http.ResponseWriter, r *http.Request) error {
		id, err := strconv.Atoi(web.Param(r, "id"))
		if err != nil {
			web.WriteError(w, http.StatusBadRequest, "invalid_id", "任务 ID 不合法")
			return nil
		}
		task, err := store.Get(id)
		if err != nil {
			web.WriteError(w, http.StatusNotFound, "not_found", err.Error())
			return nil
		}
		web.WriteJSON(w, http.StatusOK, task)
		return nil
	})
	rt.PATCH("/api/tasks/{id}", func(w http.ResponseWriter, r *http.Request) error {
		id, err := strconv.Atoi(web.Param(r, "id"))
		if err != nil {
			web.WriteError(w, http.StatusBadRequest, "invalid_id", "任务 ID 不合法")
			return nil
		}
		var body struct {
			Done bool `json:"done"`
		}
		if !web.DecodeJSON(w, r, &body) {
			return nil
		}
		task, err := store.SetDone(id, body.Done)
		if err != nil {
			web.WriteError(w, http.StatusNotFound, "not_found", err.Error())
			return nil
		}
		web.WriteJSON(w, http.StatusOK, task)
		return nil
	})
	rt.DELETE("/api/tasks/{id}", func(w http.ResponseWriter, r *http.Request) error {
		id, err := strconv.Atoi(web.Param(r, "id"))
		if err != nil {
			web.WriteError(w, http.StatusBadRequest, "invalid_id", "任务 ID 不合法")
			return nil
		}
		if err := store.Delete(id); err != nil {
			web.WriteError(w, http.StatusNotFound, "not_found", err.Error())
			return nil
		}
		w.WriteHeader(http.StatusNoContent)
		return nil
	})

	// ---- 健康检查 ----
	rt.GET("/healthz", func(w http.ResponseWriter, r *http.Request) error {
		web.WriteJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"tasks":  store.Count(),
			"time":   time.Now().Format(time.RFC3339),
		})
		return nil
	})

	return rt
}
