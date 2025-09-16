package handler

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/comment/model"
	CommentService "Web3_HomeWork/GoLang/Task4/Blog/internal/comment/service"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"github.com/gin-gonic/gin"
	"net/http"
)

type CommentHandler struct {
	commentSvc *CommentService.CommentService
}
func NewCommentHandler(commentSvc *CommentService.CommentService) *CommentHandler{
	return &CommentHandler{commentSvc}
}
func (comment *CommentHandler) PostComment(c *gin.Context){
	var req model.PostCommentReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errorx.ErrInvalidParam)
		return
	}
	//调用逻辑
	result, err := comment.commentSvc.PostComment(req)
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
func (comment *CommentHandler) FindByPostIdComment(c *gin.Context){
	var req model.FindByPostIdReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errorx.ErrInvalidParam)
		return
	}
	//调用逻辑
	result, err := comment.commentSvc.FindByPostId(req)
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

