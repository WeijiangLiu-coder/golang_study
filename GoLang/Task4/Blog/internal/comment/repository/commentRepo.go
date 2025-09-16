package repository

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/comment/model"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"gorm.io/gorm"
)

type CommentRepo struct {
	DB *gorm.DB
}

func NewCommentRepo(db *gorm.DB) *CommentRepo {
	return &CommentRepo{
		DB: db,
	}
}

func (repo *CommentRepo) PostComment(req model.PostCommentReq) error {
	if err := repo.DB.Create(&model.Comment{
		PostID:  req.PostID,
		UserID:  req.UserID,
		Content: req.Content,
	}).Error; err != nil {
		return errorx.ErrDBSave
	}
	return nil
}
func (repo *CommentRepo) FindByPostId(id uint, resp *model.FindByPostIdResp) error {
	result := repo.DB.
		Table("comments").
		Where("UserID = ?", id).
		Select("Content, UserID").
		Find(resp.Comments)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
