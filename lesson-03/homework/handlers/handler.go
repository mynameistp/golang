package handlers

import (
	"homework/utils/apperr"
	"homework/utils/jwt"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Handler struct {
	db  *gorm.DB
	jwt *jwt.Manager
}

func New(db *gorm.DB, jm *jwt.Manager) *Handler {
	return &Handler{db: db, jwt: jm}
}

// fail 记录错误并终止后续处理
func fail(c *gin.Context, err error) {
	_ = c.Error(err)
	c.Abort()
}

// 解析路径参数的id
func parseID(c *gin.Context, name string) (uint, bool) {
	id, err := strconv.ParseUint(c.Param(name), 10, 64)
	if err != nil {
		fail(c, apperr.BadRequest("invalid: "+name))
		return 0, false
	}

	return uint(id), true
}

// pagination 解析
func pagination(c *gin.Context) (page, size int) {
	page, _ = strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ = strconv.Atoi(c.DefaultQuery("page_size", "10"))

	if page < 1 {
		page = 1
	}

	if size < 1 || size > 100 {
		size = 10
	}

	return page, size
}

// 请求参数解析失败
func bindError(err error) *apperr.Error {
	return apperr.New(400, "invalid request body: "+err.Error(), err)
}
