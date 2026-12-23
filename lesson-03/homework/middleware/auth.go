package middleware

import (
	"homework/utils/apperr"
	"homework/utils/jwt"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	CtxUserID   = "userID"
	CtxUsername = "Username"
)

func JWTAuth(jm *jwt.Manager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		tokenStr, ok := strings.CutPrefix(header, "Bearer")
		if !ok {
			_ = c.Error(apperr.Unauthorized("missing or malformed Authorization header"))
			c.Abort()
			return
		}
		tokenStr = strings.TrimSpace(tokenStr)
		if tokenStr == "" {
			_ = c.Error(apperr.Unauthorized("missing or malformed Authorization header"))
			c.Abort()
			return
		}

		claims, err := jm.Parse(tokenStr)

		if err != nil {
			_ = c.Error(apperr.New(401, "invalid or expired token", err))
			c.Abort()
			return
		}

		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxUsername, claims.Username)
		c.Next()

	}
}

// 获取当前用户Id
func CurrentUserID(c *gin.Context) uint {
	return c.GetUint(CtxUserID)
}
