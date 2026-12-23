package handlers

import (
	"errors"
	"homework/middleware"
	"homework/model"
	"homework/utils/apperr"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type createPost struct {
	Title   string `json:"title" binding:"required,max=200"`
	Content string `json:"content" binding:"required"`
}

// 指针字段用于区分“未传”和“传空值”，支持部分更新。
type updatePostReq struct {
	Title   *string `json:"title" binding:"omitempty,min=1,max=200"`
	Content *string `json:"content" binding:"omitempty,min=1"`
}

// CreatePost POST /api/v1/posts
func (h *Handler) CreatePost(c *gin.Context) {
	var req createPost

	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, bindError(err))
		return
	}

	post := model.Post{Title: req.Title, Content: req.Content, UserID: middleware.CurrentUserID(c)}

	if err := h.db.Create(&post).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	if err := h.db.Preload("User").First(&post, post.ID).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	slog.Info("post createed", "post_id", post.ID, "user_id", post.UserID)
	c.JSON(http.StatusOK, post)
}

// ListPosts GET /api/v1/posts?page=1&page_size=10
func (h *Handler) ListPosts(c *gin.Context) {
	page, size := pagination(c)

	var (
		posts []model.Post
		total int64
	)

	if err := h.db.Model(&model.Post{}).Count(&total).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	if err := h.db.Preload("User").
		Order("created_at desc").
		Offset((page - 1) * size).
		Limit(size).Find(&posts).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": posts, "total": total, "page": page, "pageSize": size})
}

// GetPost GET /api/v1/posts/:id
func (h *Handler) GetPost(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}

	var post model.Post
	if err := h.db.Preload("User").Preload("Comments", func(db *gorm.DB) *gorm.DB {
		return db.Order("created_at ASC")
	}).Preload("Comments.User").First(&post, id).Error; err != nil {
		fail(c, notFoundOr(err, "post not found"))
		return
	}

	c.JSON(http.StatusOK, post)

}

// UpdatePost PUT /api/v1/posts/:id —— 仅作者可操作
func (h *Handler) UpdatePost(c *gin.Context) {
	post, ok := h.queryPostAndVaildOwner(c)
	if !ok {
		return
	}

	var req updatePostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, bindError(err))
		return
	}

	updates := map[string]any{}
	if req.Title != nil {
		updates["title"] = *req.Title
	}

	if req.Content != nil {
		updates["content"] = *req.Content
	}

	if len(updates) == 0 {
		fail(c, apperr.BadRequest("nothing to updates: provide title and/or content"))
		return
	}

	if err := h.db.Model(&post).Updates(updates).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	// 重新查询，保证响应里是更新后的内容与作者信息
	if err := h.db.Preload("User").First(&post, post.ID).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	slog.Info("post updated", "post_id", post.ID, "user_id", post.UserID)
	c.JSON(http.StatusOK, post)
}

func (h *Handler) DeletePost(c *gin.Context) {
	post, ok := h.queryPostAndVaildOwner(c)
	if !ok {
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("post_id = ?", post.ID).Delete(&model.Comment{}).Error; err != nil {
			return err
		}
		return tx.Delete(&post).Error
	})
	if err != nil {
		fail(c, apperr.Internal(err))
		return
	}
	slog.Info("post deleted", "post_id", post.ID, "user_id", post.ID)
	c.JSON(http.StatusOK, gin.H{"message": "post deleted"})
}

// 查询文章并校验当前用户是否为作者：不存在返回 404，非作者返回 403。
func (h *Handler) queryPostAndVaildOwner(c *gin.Context) (*model.Post, bool) {
	id, ok := parseID(c, "id")
	if !ok {
		return nil, false
	}

	var post model.Post
	if err := h.db.First(&post, id).Error; err != nil {
		fail(c, notFoundOr(err, "post not found"))
		return nil, false
	}

	// vaild currentUserId == post.userId
	if post.UserID != middleware.CurrentUserID(c) {
		fail(c, apperr.Forbidden("only the author can modify this post"))
		return nil, false
	}

	return &post, true
}

func notFoundOr(err error, msg string) *apperr.Error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return apperr.NotFound(msg)
	}
	return apperr.Internal(err)
}
