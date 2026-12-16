package homework

import (
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 文章的评论状态
const (
	CommentStatusNone = "无评论"
	CommentStatusHas  = "有评论"
)

// User 用户
// Has Many: 一个用户可以发布多篇文章
type User struct {
	ID        int64 `gorm:"primaryKey"`
	Name      string
	Age       int
	Posts     []Post
	PostCount int64
	CreatedAt time.Time
	UpdatedAt time.Time
}

// Post 文章
// Belongs To: 一篇文章属于一个作者
// Has Many: 一篇文章可以有多个评论
type Post struct {
	ID            int64 `gorm:"primaryKey"`
	UserID        int64 // foreign
	Title         string
	Content       string
	User          User
	CommentStatus string
	Comments      []Comment
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// 添加一个钩子函数，在文章创建时自动更新用户的文章数量统计字段。
// 用 SQL 表达式自增而不是先查后写，避免并发下的读改写竞争。
func (p *Post) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&User{}).
		Where("id = ?", p.UserID).
		UpdateColumn("post_count", gorm.Expr("post_count + ?", 1)).
		Error
}

// Comment 评论
// Belongs To: 一条评论属于一篇文章
// Belongs To: 评论者也是一个用户
type Comment struct {
	ID        int64 `gorm:"primaryKey"`
	PostID    int64 // foreign
	UserID    int64 // foreign
	Content   string
	Love      bool
	Support   bool
	Post      Post
	User      User
	CreatedAt time.Time
	UpdatedAt time.Time
}

// AfterCreate 评论创建后，把所属文章的评论状态标记为"有评论"。
func (c *Comment) AfterCreate(tx *gorm.DB) error {
	return tx.Model(&Post{}).
		Where("id = ?", c.PostID).
		UpdateColumn("comment_status", CommentStatusHas).Error
}

// commentPostIDsKey 用于在 BeforeDelete 和 AfterDelete 之间传递受影响的文章 id
const commentPostIDsKey = "comment_post_ids"

// BeforeDelete 记录本次删除涉及的文章 id。
// 单条删除时 Dest 里带着 post_id，直接用；
// 批量删除（Where + 零值 Dest）时 GORM 不会把行数据回填给钩子，
// 只能按语句自身的 WHERE 条件把 post_id 查出来。
func (c *Comment) BeforeDelete(tx *gorm.DB) error {
	if c.PostID != 0 {
		tx.Statement.Set(commentPostIDsKey, []int64{c.PostID})
		return nil
	}

	whereClause, ok := tx.Statement.Clauses["WHERE"]
	if !ok {
		return nil
	}
	var exprs []clause.Expression
	switch w := whereClause.Expression.(type) {
	case clause.Where:
		exprs = w.Exprs
	default:
		return nil
	}
	if len(exprs) == 0 {
		return nil
	}

	var postIDs []int64
	// 查询失败不应该阻断删除本身，这里只放弃本次的状态维护
	err := tx.Session(&gorm.Session{NewDB: true}).
		Model(&Comment{}).
		Where(clause.Where{Exprs: exprs}).
		Distinct().
		Pluck("post_id", &postIDs).Error
	if err != nil {
		return nil
	}
	tx.Statement.Set(commentPostIDsKey, postIDs)
	return nil
}

// 为 Comment 模型添加一个钩子函数，在评论删除时检查文章的评论数量，如果评论数量为 0，则更新文章的评论状态为 "无评论"。
// 归零时把文章的评论状态改回 "无评论"。
func (c *Comment) AfterDelete(tx *gorm.DB) error {
	v, ok := tx.Statement.Get(commentPostIDsKey)
	if !ok {
		return nil
	}
	postIDs, ok := v.([]int64)
	if !ok {
		return nil
	}

	for _, postID := range postIDs {
		var remain int64
		if err := tx.Model(&Comment{}).Where("post_id = ?", postID).Count(&remain).Error; err != nil {
			return err
		}
		if remain > 0 {
			continue
		}
		if err := tx.Model(&Post{}).
			Where("id = ?", postID).
			UpdateColumn("comment_status", CommentStatusNone).Error; err != nil {
			return err
		}
	}
	return nil
}
