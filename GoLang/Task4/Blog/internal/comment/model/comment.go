package model

import (
	postModel "Web3_HomeWork/GoLang/Task4/Blog/internal/post/model"
	userModel "Web3_HomeWork/GoLang/Task4/Blog/internal/user/model"
	"gorm.io/gorm"
)

type Comment struct {
	gorm.Model
	Content string `gorm:"not null"`
	UserID  uint   `gorm:"not null"`
	User    userModel.User
	PostID  uint `gorm:"not null"`
	Post    postModel.Post
}

func (*Comment) TableName() string {
	return "comments"
}
