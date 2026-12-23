package router

import (
	"homework/handlers"
	"homework/middleware"
	"homework/utils/apperr"
	"homework/utils/jwt"

	"net/http"

	"github.com/gin-gonic/gin"
)

func New(h *handlers.Handler, jm *jwt.Manager) *gin.Engine {
	r := gin.New()
	r.Use(middleware.RequestLogger(), middleware.Recovery(), middleware.ErrorHandler())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 路由到没有到路径
	r.NoRoute(func(c *gin.Context) { _ = c.Error(apperr.NotFound("router not fount")) })

	api := r.Group("/api/v1")
	{
		// 授权接口
		auth := api.Group("/auth")
		auth.POST("/login", h.Login)
		auth.POST("register", h.Register)

		//公开读接口
		api.GET("/posts", h.ListPosts)
		api.GET("/posts/:id", h.GetPost)
		api.GET("posts/:id/comments", h.ListComments)

		// 授权认证接口
		authed := api.Group("", middleware.JWTAuth(jm))
		authed.GET("/users/me", h.Me)
		authed.POST("/posts", h.CreatePost)
		authed.PUT("/posts/:id", h.UpdatePost)
		authed.DELETE("/posts/:id", h.DeletePost)
		authed.POST("/posts/:id/comments", h.CreateComment)
	}
	return r
}
