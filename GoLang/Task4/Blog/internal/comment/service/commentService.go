package service

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/comment/model"
	comment "Web3_HomeWork/GoLang/Task4/Blog/internal/comment/repository"
	post "Web3_HomeWork/GoLang/Task4/Blog/internal/post/repository"
	user "Web3_HomeWork/GoLang/Task4/Blog/internal/user/repository"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/emptyValue"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
)

type CommentService struct {
	postRepo    *post.PostRepo
	commentRepo *comment.CommentRepo
	userRepo    *user.UserRepo
}

func NewCommentService(userRepo *user.UserRepo, postRepo *post.PostRepo, commentRepo *comment.CommentRepo) *CommentService {
	return &CommentService{
		postRepo:    postRepo,
		commentRepo: commentRepo,
		userRepo:    userRepo,
	}
}

func (server *CommentService) PostComment(req model.PostCommentReq) (model.PostCommentResp, error) {
	resp := model.PostCommentResp{
		Message: "失败",
	}
	if emptyValue.IsEmptyValue(req.PostID) || emptyValue.IsEmptyValue(req.UserID) || emptyValue.IsEmptyValue(req.Content) {
		return resp, errorx.ErrInvalidParam
	}
	//检查文章是否存在
	postResult, err := server.postRepo.FindByPostId(req.PostID)
	if err != nil {
		return resp, err
	}
	if postResult == nil {
		return resp, errorx.ErrPostNotFound
	}
	//检查用户是否存在
	userResult, err := server.userRepo.GetById(req.UserID)
	if err != nil {
		return resp, err
	}
	if userResult == nil {
		return resp, errorx.ErrUserNotFound
	}
	err = server.commentRepo.PostComment(req)
	if err != nil {
		return resp, err
	}
	resp.Message = "成功"
	return resp, nil
}
func (server *CommentService) FindByPostId(req model.FindByPostIdReq) (model.FindByPostIdResp, error) {
	resp := model.FindByPostIdResp{}
	if emptyValue.IsEmptyValue(req.PostID) {
		return resp, errorx.ErrInvalidParam
	}
	postResult, err := server.postRepo.FindByPostId(req.PostID)
	if err != nil {
		return resp, err
	}
	if postResult == nil {
		return resp, errorx.ErrPostNotFound
	}
	err = server.commentRepo.FindByPostId(req.PostID, &resp)
	if err != nil {
		return model.FindByPostIdResp{}, err
	}
	return resp, nil
}
