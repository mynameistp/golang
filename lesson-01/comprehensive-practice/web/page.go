package web

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"
	"time"
)

//go:embed templates/*.html
var templateFS embed.FS

// pageTemplate 是首页模板，编译时从 templates/ 目录嵌入二进制里，
// 这样编译出来的单文件也能直接跑，不需要额外拷贝静态资源。
var pageTemplate = template.Must(template.ParseFS(templateFS, "templates/*.html"))

// pageData 是首页模板的数据。
type pageData struct {
	Title string
	Tasks []Task
	Now   string
}

// IndexHandler 返回首页：渲染任务列表和一个添加任务的表单。
func IndexHandler(store *TaskStore) Handler {
	return func(w http.ResponseWriter, r *http.Request) error {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		data := pageData{
			Title: "Go Web 练习 · 待办清单",
			Tasks: store.List(),
			Now:   time.Now().Format("2006-01-02 15:04:05"),
		}
		if err := pageTemplate.Execute(w, data); err != nil {
			return err
		}
		return nil
	}
}

// StaticFS 返回一个只读文件系统的处理器，用来提供静态资源。
func StaticFS(fsys fs.FS, prefix string) http.Handler {
	return http.StripPrefix(prefix, http.FileServer(http.FS(fsys)))
}
