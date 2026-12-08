package web

import (
	"log"
	"net/http"
	"runtime/debug"
	"strings"
	"time"
)

// Middleware 是中间件：接收一个 Handler，返回一个新的 Handler。
// 这是 Go 里实现横切逻辑（日志、鉴权、限流…）最常见的写法。
type Middleware func(http.Handler) http.Handler

func Chain(h http.Handler, middleware ...Middleware) http.Handler {
	for i := len(middleware) - 1; i >= 0; i-- {
		if middleware[i] == nil {
			continue
		}
		h = middleware[i](h)
	}
	return h
}

// RequestLogger 记录每个请求的方法、路径、状态码与耗时。
func RequestLogger(logger *log.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
			next.ServeHTTP(rec, r)
			logger.Printf("%s %s %s %d %s", clientIP(r), r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
		})
	}
}

// Recover 捕获处理函数里的 panic，避免整个进程被带崩。
// 恢复后返回 500，并把堆栈打到日志里。
func Recover(logger *log.Logger) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					if logger != nil {
						logger.Printf("panic: %v\n%s", rec, debug.Stack())
					}
					WriteError(w, http.StatusInternalServerError, "internal_error", "服务器内部错误")
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

// CORS 加上跨域响应头，允许前端本地开发时直接调用。
func CORS(allowedOrigin string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", allowedOrigin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			if r.Method == http.MethodOptions {
				// 预检请求直接返回，不进入业务逻辑。
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// BasicAuth 做一个最简单的认证中间件：用户名密码对不正确就返回 401。
func BasicAuth(user, password string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, p, ok := r.BasicAuth()
			if !ok || u != user || p != password {
				w.Header().Set("WWW-Authenticate", `Basic realm="restricted"`)
				WriteError(w, http.StatusUnauthorized, "unauthorized", "需要认证")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// statusRecorder 记录响应状态码，配合 RequestLogger 使用。
type statusRecorder struct {
	http.ResponseWriter
	status int
}

// WriteHeader 记录状态码后再写回。
func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

// Header 透传底层 ResponseWriter 的头。
func (s *statusRecorder) Header() http.Header { return s.ResponseWriter.Header() }

// clientIP 尽力取出真实客户端 IP（优先 X-Forwarded-For）。
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	return r.RemoteAddr
}
