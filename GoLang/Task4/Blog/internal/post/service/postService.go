package service

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/post/model"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/post/repository"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/emptyValue"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"context"
	"fmt"
)

type PostService struct {
	repo *repository.PostRepo
}

func NewPostService(repo *repository.PostRepo) *PostService {
	return &PostService{
		repo: repo,
	}
}

func (service *PostService) CreateOrSave(ctx context.Context, req model.SaveOrCreateReq) (model.SaveOrCreateResp, error) {
	if req.Title == "" {
		return model.SaveOrCreateResp{
			Message: "标题不能为空",
		}, nil
	}
	if req.Content == "" {
		return model.SaveOrCreateResp{
			Message: "文章不能为空",
		}, nil
	}

	//只有作者才能更新自己的文章，这里从token里面获取userID
	if emptyValue.IsEmptyValue(req.UserID) {
		//创建文章
		err := service.repo.CreateOrSave(model.Post{
			Title:   req.Title,
			Content: req.Content,
			UserID:  0,
		})
		if err != nil {
			return model.SaveOrCreateResp{}, err
		}
	} else {
		//更新文章
		if req.UserID != ctx.Value("userID") {
			return model.SaveOrCreateResp{
				Message: "只能更新自己的文章",
			}, nil
		} else {
			err := service.repo.CreateOrSave(model.Post{
				Title:   req.Title,
				Content: req.Content,
				UserID:  req.UserID,
			})
			if err != nil {
				return model.SaveOrCreateResp{}, err
			}
		}
	}
	return model.SaveOrCreateResp{}, nil
}
func (service *PostService) ListAll(req model.ListAllReq) (resp *model.ListAllResp, err error) {
	if emptyValue.IsEmptyValue(req.PageIndex) || emptyValue.IsEmptyValue(req.PageSize) {
		return &model.ListAllResp{}, errorx.ErrInvalidParam
	}
	resp = new(model.ListAllResp)
	resp.PageIndex = req.PageIndex
	resp.PageSize = req.PageSize
	err = service.repo.ListAll(resp)
	if err != nil {
		return &model.ListAllResp{}, err
	}
	return
}
func (service *PostService) GetAllUserPost(ctx context.Context, req model.GetAllUserPostReq) (resp *model.GetAllUserPostResp, err error) {
	userId := ctx.Value("userID")
	userIDUint, ok := userId.(uint)
	if !ok {
		// 处理类型转换失败的情况
		return resp, fmt.Errorf("userID type error")
	}
	resp = new(model.GetAllUserPostResp)
	resp.Posts, err = service.repo.QueryPost("", "", userIDUint)
	if err != nil {
		return nil, err
	}
	resp.PageIndex = req.PageIndex
	resp.PageSize = req.PageSize
	return
}
func (service *PostService) DeletePost(ctx context.Context, req model.DeletePostReq) (resp *model.DeletePostResp, err error) {
	resp = new(model.DeletePostResp)
	userId := ctx.Value("userID")
	userIDUint, ok := userId.(uint)
	if !ok {
		// 处理类型转换失败的情况
		return resp, fmt.Errorf("userID type error")
	}
	_, err = service.repo.FindByPostId(req.PostID)
	if err != nil {
		return &model.DeletePostResp{}, err
	}
	err = service.repo.Delete(req.PostID, userIDUint)
	if err != nil {
		return &model.DeletePostResp{}, err
	}
	return
}
