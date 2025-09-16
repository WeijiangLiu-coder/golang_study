package handler

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/model"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/service"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"github.com/gin-gonic/gin"
	"net/http"
)

// 在路由中注册调用的方法
func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

type UserHandler struct {
	svc *service.UserService
}

func (h *UserHandler) Register(c *gin.Context) {
	//校验入参
	var req model.RegisterReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errorx.ErrInvalidParam)
		return
	}
	//调用注册逻辑
	err := h.svc.Register(req)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "注册成功",
		"data": gin.H{
			"username": req.Username,
		},
	})
}

func (h *UserHandler) Login(c *gin.Context) {
	//校验入参
	var req model.LoginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(errorx.ErrInvalidParam)
		return
	}
	//调用注册逻辑
	resp, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    resp,
	})
}
