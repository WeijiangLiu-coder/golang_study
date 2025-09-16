package userRouter

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/handler"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/repository"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/service"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/database"
	"github.com/gin-gonic/gin"
)

func AddUserRouter(router *gin.RouterGroup) {
	userRepo := repository.NewUserRepo(database.DB)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	router.POST("/login", userHandler.Login)
	router.POST("/register", userHandler.Register)
}
