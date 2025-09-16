package repository

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/post/model"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/logger"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/page"
	"gorm.io/gorm"
)

type PostRepo struct {
	DB *gorm.DB
}

func NewPostRepo(db *gorm.DB) *PostRepo {
	return &PostRepo{
		DB: db,
	}
}
func (repo *PostRepo) CreateOrSave(post model.Post) error {
	if post.ID == 0 {
		//创建
		if err := repo.DB.Create(&post).Error; err != nil {
			logger.Error("Failed to Create post", "error", err)
			return errorx.ErrDBSave
		}
	} else {
		//更新
		if err := repo.DB.Save(&post).Error; err != nil {
			logger.Error("Failed to Save post", "error", err)
			return errorx.ErrDBSave
		}
	}
	return nil
}

func (repo *PostRepo) FindByPostId(id uint) (*model.Post, error) {
	post := &model.Post{}
	err := repo.DB.Where("id = ?", id).First(&model.Post{}).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, errorx.ErrPostNotFound
		}
		return nil, errorx.ErrDBQuery
	}
	return post, nil
}

func (repo *PostRepo) Delete(id, userId uint) error {
	result := repo.DB.Delete(&model.Post{}, "id = ? and userID = ?", id, userId)
	err := result.Error
	if err != nil {
		logger.Error("Failed to Delete post", "error", err)
		return errorx.ErrDBDel
	}
	if result.RowsAffected == 0 {
		return errorx.ErrDelPostCorrectUser
	}
	return nil
}

// ListAll 获取所有文章（预加载作者信息）
func (repo *PostRepo) ListAll(resp *model.ListAllResp) error {
	// 先获取总数
	if err := repo.DB.Model(&model.Post{}).Count(&resp.Total).Error; err != nil {
		return err
	}
	var postResponses []model.PostResponse
	// 再获取分页数据
	// 预加载User关联，查询文章时同时获取作者信息
	result := repo.DB.
		Table("posts").
		Scopes(page.Paginate(resp.PageIndex, resp.PageSize)).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			// 只查询用户表中需要展示的字段
			return db.Table("users").Select("ID, Username")
		}).Find(&postResponses)

	if result.Error != nil {
		return result.Error
	}

	resp.Posts = postResponses
	return result.Error
}

func (repo *PostRepo) QueryPost(id string, title string, userId uint) ([]model.PostResponse, error) {
	var posts []model.PostResponse
	query := repo.DB.Table("posts")
	if id != "" {
		query = query.Where("ID = ?", id)
	}
	if title != "" {
		query = query.Where("Title = ?", title)
	}
	if userId != 0 {
		query = query.Where("UserID = ?", userId)
	}
	if err := query.Preload("User", func(db *gorm.DB) *gorm.DB {
		// 只查询用户表中需要展示的字段
		return db.Table("users").Select("ID, Username")
	}).Find(&posts).Error; err != nil {
		return nil, errorx.ErrDBQuery
	}
	return posts, nil
}
