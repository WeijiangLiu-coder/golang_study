package handler

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/post/model"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/post/service"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/logger"
	"github.com/gin-gonic/gin"
	"net/http"
)

type PostHandler struct {
	svc service.PostService
}

func NewPostHandler(svc *service.PostService) *PostHandler {
	return &PostHandler{svc: *svc}
}

func (post *PostHandler) CreateOrSave(c *gin.Context) {
	var req model.SaveOrCreateReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errorx.ErrInvalidParam)
		return
	}
	//调用逻辑
	result, err := post.svc.CreateOrSave(c, req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "成功",
		"data":    result,
	})
}
func (post *PostHandler) ListAll(c *gin.Context) {
	var req model.ListAllReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errorx.ErrInvalidParam)
		return
	}
	//调用逻辑
	logger.Info("ListAll before->")
	result, err := post.svc.ListAll(req)
	logger.Info("ListAll after->")
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "成功",
		"data":    result,
	})
}
func (post *PostHandler) GetAllUserPost(c *gin.Context) {
	var req model.GetAllUserPostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errorx.ErrInvalidParam)
		return
	}
	//调用逻辑
	result, err := post.svc.GetAllUserPost(c, req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "成功",
		"data":    result,
	})
}
func (post *PostHandler) DeletePost(c *gin.Context) {
	var req model.DeletePostReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errorx.ErrInvalidParam)
		return
	}
	//调用逻辑
	result, err := post.svc.DeletePost(c, req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "成功",
		"data":    result,
	})
}
