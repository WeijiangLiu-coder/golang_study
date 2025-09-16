package repository

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/model"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/emptyValue"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"gorm.io/gorm"
)

type UserRepo struct {
	DB *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{
		DB: db,
	}
}

func (repo *UserRepo) Create(user *model.User) error {
	err := repo.DB.Create(user).Error
	if err != nil {
		return errorx.ErrDBSave
	}
	return nil
}
func (repo *UserRepo) Update(id uint, password string, email string) error {
	userMap := map[string]interface{}{
		"password": password,
		"email":    email,
	}
	userMap = emptyValue.RemoveEmptyFields(userMap)
	err := repo.DB.Model(&model.User{}).Where("id = ?", id).Updates(userMap).Error
	if err != nil {
		return errorx.ErrDBSave
	}
	return nil
}

func (repo *UserRepo) GetById(id uint) (*model.User, error) {
	user := &model.User{}
	err := repo.DB.First(user, id).Error
	if err != nil {
		return nil, errorx.ErrUserNotFound
	}
	return user, nil
}

func (repo *UserRepo) GetByUserName(userName string) (*model.User, error) {
	user := &model.User{}
	if err := repo.DB.Where("username = ?", userName).First(&user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, errorx.ErrDBQuery
	}
	return user, nil
}
