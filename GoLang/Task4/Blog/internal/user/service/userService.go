package service

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/middleware"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/model"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/repository"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/encrypt"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/logger"
)

type UserService struct {
	repo *repository.UserRepo
}

func NewUserService(repo *repository.UserRepo) *UserService {
	return &UserService{
		repo: repo,
	}
}

func (service *UserService) Login(username string, password string) (model.LoginResp, error) {
	//检查用户名是否存在
	user, err := service.repo.GetByUserName(username)
	if err != nil {
		return model.LoginResp{}, err
	}
	if user == nil {
		return model.LoginResp{}, errorx.ErrUserNotFound
	}
	//验证密码是否一致
	result := encrypt.CheckPasswordHash(password, user.Password)
	if !result {
		return model.LoginResp{}, errorx.ErrChkPwFailed
	}

	//生成jwt
	token, err := middleware.GenerateToken(*user)
	if err != nil {
		return model.LoginResp{}, err
	}
	return model.LoginResp{
		Token: token,
	}, nil

}

func (service *UserService) Register(req model.RegisterReq) error {
	//检查用户是否存在
	user, err := service.repo.GetByUserName(req.Username)
	if err != nil {
		return err
	}
	logger.Info("user-> ", user)
	if user != nil {
		return errorx.ErrUserAlreadyExists
	}

	//加密密码
	hash, err := encrypt.GeneratePasswordHash([]byte(req.Password))
	if err != nil {
		return errorx.ErrHashPwFailed
	}

	//保存用户
	err = service.repo.Create(&model.User{
		Username: req.Username,
		Password: string(hash),
		Email:    req.Email,
	})
	if err != nil {
		return err
	}
	return nil
}
