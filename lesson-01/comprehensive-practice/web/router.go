package web

import (
	"context"
	"net/http"
	"strings"
	"sync"
)

type Handler func(w http.ResponseWriter, r *http.Request) error

type route struct {
	method   string
	segments []segment
	handler  Handler
}

type segment struct {
	literal string
	param   string
	isParam bool
}

type Router struct {
	mu sync.RWMutex

	routes      []route
	middlewares []Middleware

	once    sync.Once
	handler http.Handler
}

func NewRouter() *Router {
	return &Router{}
}

// ServeHTTP 实现 http.Handler：先跑中间件链，再做路由分发。
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.once.Do(r.build)
	r.handler.ServeHTTP(w, req)
}

func (rt *Router) Handler(method, pattern string, h Handler) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.routes = append(rt.routes, route{
		method:   strings.ToUpper(method),
		segments: parsePattern(pattern),
		handler:  h,
	})
}

// Use 注册中间件，按注册顺序包裹（先注册的在最外层）。
func (rt *Router) Use(middlewares ...Middleware) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	rt.middlewares = append(rt.middlewares, middlewares...)
}

func (r *Router) GET(pattern string, h Handler)    { r.Handler(http.MethodGet, pattern, h) }
func (r *Router) POST(pattern string, h Handler)   { r.Handler(http.MethodPost, pattern, h) }
func (r *Router) PUT(pattern string, h Handler)    { r.Handler(http.MethodPut, pattern, h) }
func (r *Router) PATCH(pattern string, h Handler)  { r.Handler(http.MethodPatch, pattern, h) }
func (r *Router) DELETE(pattern string, h Handler) { r.Handler(http.MethodDelete, pattern, h) }

// build 组装中间件链。
func (rt *Router) build() {
	rt.mu.RLock()
	middlewares := append([]Middleware(nil), rt.middlewares...)
	rt.mu.RUnlock()

	rt.handler = Chain(http.HandlerFunc(rt.dispatch), middlewares...)
}

func (r *Router) dispatch(w http.ResponseWriter, req *http.Request) {
	segments := splitPath(req.URL.Path)

	r.mu.RLock()
	routers := r.routes
	r.mu.RUnlock()

	var allowed []string

	for _, rou := range routers {
		param, ok := matchSegments(rou.segments, segments)
		if !ok {
			continue
		}

		if rou.method != req.Method {
			allowed = append(allowed, rou.method)
			continue
		}

		if len(param) > 0 {
			req = req.WithContext(context.WithValue(req.Context(), paramsKey{}, param))
		}
		if err := rou.handler(w, req); err != nil {
			WriteError(w, http.StatusInternalServerError, "internal_error", err.Error())
		}
		return
	}

}

// paramsKey 是路径参数在 context 里的键。
type paramsKey struct{}

// parsePattern 把 "/api/tasks/{id}" 解析成段列表。
func parsePattern(pattern string) []segment {
	parts := splitPath(pattern)
	segments := make([]segment, 0, len(parts))
	for _, p := range parts {
		if len(p) > 2 && strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			segments = append(segments, segment{param: p[1 : len(p)-1], isParam: true})
			continue
		}
		segments = append(segments, segment{literal: p})
	}
	return segments
}

// splitPath 把路径按 "/" 切开并去掉空段。
func splitPath(path string) []string {
	raw := strings.Split(strings.Trim(path, "/"), "/")
	out := make([]string, 0, len(raw))
	for _, s := range raw {
		if s != "" {
			out = append(out, s)
		}
	}
	return out
}

// matchSegments 判断请求路径能否匹配路由段，并收集路径参数。
func matchSegments(routeSegs []segment, pathSegs []string) (map[string]string, bool) {
	if len(routeSegs) != len(pathSegs) {
		return nil, false
	}
	var params map[string]string
	for i, seg := range routeSegs {
		if seg.isParam {
			if params == nil {
				params = make(map[string]string, 1)
			}
			params[seg.param] = pathSegs[i]
			continue
		}
		if seg.literal != pathSegs[i] {
			return nil, false
		}
	}
	return params, true
}

// Param 取出路径参数，例如 /api/tasks/{id} 中的 id。
func Param(r *http.Request, name string) string {
	params, _ := r.Context().Value(paramsKey{}).(map[string]string)
	return params[name]
}
