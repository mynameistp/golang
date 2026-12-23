package middleware

import (
	"errors"
	"homework/utils/apperr"

	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		err := c.Errors.Last().Err

		var ae *apperr.Error
		if !errors.As(err, &ae) {
			ae = apperr.Internal(err)
		}

		attrs := []any{"method", c.Request.Method, "path", c.Request.URL.Path, "status", ae.Status, "err", ae.Error()}

		if ae.Status >= http.StatusInternalServerError {
			slog.Error("request failed", attrs...)
		} else {
			slog.Warn("request rejected", attrs...)
		}

		c.JSON(ae.Status, gin.H{"error": ae.Message})
	}
}

// 系统出现panic时候，防止进程崩溃，进行捕获记录日志
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, rec any) {
		slog.Error("panic recovered", "path", c.Request.URL.Path, "panic", rec)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})

	})
}
