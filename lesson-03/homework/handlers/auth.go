package handlers

import (
	"errors"
	"homework/middleware"
	"homework/model"
	"homework/utils/apperr"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type registerReq struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6,max=64"`
	Email    string `json:"email" binding:"required,email"`
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// 注册
func (h *Handler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, bindError(err))
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	var count int64
	if err := h.db.Model(&model.User{}).
		Where("username = ? or email = ?", req.Username, req.Email).
		Count(&count).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	if count > 0 {
		fail(c, apperr.Conflict("username or email already exists"))
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	user := model.User{Username: req.Username, Password: string(hashed), Email: req.Email}
	if err := h.db.Create(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			fail(c, apperr.Conflict("username or email already exists"))
			return
		}

		fail(c, apperr.Internal(err))
		return
	}

	slog.Info("user register", "user_id", user.ID, "username", user.Username)
	//响应前端
	c.JSON(http.StatusCreated, gin.H{"message": "user register successfully", "user": user})
}

// 登陆
func (h *Handler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, bindError(err))
		return
	}

	var user model.User

	err := h.db.Where("username = ?", strings.TrimSpace(req.Username)).First(&user).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, apperr.Unauthorized("invalid username or password"))
		return
	}

	if err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		fail(c, apperr.Unauthorized("invalid username or password"))
		return
	}

	token, exp, err := h.jwt.Generate(user.ID, user.Username)

	if err != nil {
		fail(c, apperr.Internal(err))
		return
	}
	slog.Info("user logged in", "user_id", user.ID)
	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"token_type": "Bearer",
		"expires_at": exp,
		"user":       user,
	})

}

// Me GET /api/v1/users/me

func (h *Handler) Me(c *gin.Context) {
	var user model.User
	err := h.db.First(&user, middleware.CurrentUserID(c)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		fail(c, apperr.NotFound("user not found"))
		return
	}
	if err != nil {
		fail(c, apperr.Internal(err))
		return
	}
	c.JSON(http.StatusOK, user)
}
