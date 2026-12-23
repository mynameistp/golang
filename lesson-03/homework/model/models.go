package model

import (
	"time"

	"gorm.io/gorm"
)

// Base：所有表默认字段规范
type Base struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type User struct {
	Base
	Username string `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Password string `gorm:"size:255;not null" json:"-"`
	Email    string `gorm:"size:128;uniqueIndex;not null" json:"email"`
}

type Post struct {
	Base
	Title    string    `gorm:"size:200;not null" json:"title"`
	Content  string    `gorm:"type:text;not null" json:"content"`
	UserID   uint      `gorm:"index;not null" json:"user_id"`
	User     User      `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"author"`
	Comments []Comment `json:"comments,omitempty"`
}

type Comment struct {
	Base
	Content string `gorm:"type:text;not null" json:"content"`
	UserID  uint   `gorm:"index;not null" json:"user_id"`
	User    User   `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"author"`
	PostID  uint   `gorm:"index;not null" json:"post_id"`
	Post    *Post  `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
}
