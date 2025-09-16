package postRouter

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/middleware"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/post/handler"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/post/repository"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/post/service"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/database"
	"github.com/gin-gonic/gin"
)

func AddPostRouter(router *gin.RouterGroup) {
	postRepo := repository.NewPostRepo(database.DB)
	postService := service.NewPostService(postRepo)
	postHandler := handler.NewPostHandler(postService)

	router.POST("/ListAll", postHandler.ListAll)

	// 需要认证的路由分组
	authRoutes := router.Group("")
	authRoutes.Use(middleware.JWTAuthMiddleware())
	{
		authRoutes.POST("/GetAllUserPost", postHandler.GetAllUserPost)
		authRoutes.POST("/CreateOrSave", postHandler.CreateOrSave)
		authRoutes.POST("/DeletePost", postHandler.DeletePost)
	}
}
