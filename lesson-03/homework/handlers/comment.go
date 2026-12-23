package handlers

import (
	"homework/middleware"
	"homework/model"
	"homework/utils/apperr"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type createCommentReq struct {
	Content string `json:"content" binding:"required,max=2000"`
}

// CreateComment POST /api/v1/posts/:id/comments
func (h *Handler) CreateComment(c *gin.Context) {
	id, ok := h.ensurePost(c)
	if !ok {
		return
	}
	var req createCommentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		fail(c, bindError(err))
		return
	}

	comment := model.Comment{Content: req.Content, PostID: id, UserID: middleware.CurrentUserID(c)}

	if err := h.db.Create(&comment).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	if err := h.db.Preload("User").First(&comment, comment.ID).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}

	slog.Info("comment created ", "comment_id", comment.ID, "post_id", comment.PostID, "user_id", comment.UserID)
	c.JSON(http.StatusOK, comment)
}

// ListComments GET /api/v1/posts/:id/comments
func (h *Handler) ListComments(c *gin.Context) {
	id, ok := h.ensurePost(c)
	if !ok {
		return
	}
	var commentList []model.Comment

	if err := h.db.
		Preload("User").
		Where("post_id = ?", id).Order("created_at ASC").
		Find(&commentList).Error; err != nil {
		fail(c, apperr.Internal(err))
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": commentList, "total": len(commentList)})
}

func (h *Handler) ensurePost(c *gin.Context) (uint, bool) {
	id, ok := parseID(c, "id")
	if !ok {
		return 0, false
	}

	var post model.Post
	if err := h.db.Select("id").First(&post, id).Error; err != nil {
		fail(c, notFoundOr(err, "post not found"))
		return 0, false
	}
	return id, true
}
