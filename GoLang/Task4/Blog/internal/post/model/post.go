package model

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/model"
	"gorm.io/gorm"
)

type Post struct {
	gorm.Model
	Title   string     `gorm:"not null" json:"title" binding:"required"`
	Content string     `gorm:"not null" json:"content" binding:"required"`
	UserID  uint       `gorm:"not null" json:"user_id" binding:"required"`
	User    model.User `gorm:"foreignKey:UserID"`
}

// 在model中定义响应专用结构体
type PostResponse struct {
	gorm.Model
	Title   string       `json:"title"`
	Content string       `json:"content"`
	UserID  uint         `json:"user_id"`
	User    UserResponse `json:"User"` // 只包含需要展示的用户信息
}

type UserResponse struct {
	ID       uint   `json:"ID"`
	Username string `json:"username"`
	// 只保留需要展示的字段，忽略password等敏感信息
}

func (*Post) TableName() string {
	return "posts"
}
