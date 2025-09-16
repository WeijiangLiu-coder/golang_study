package commentRouter

import (
	"Web3_HomeWork/GoLang/Task4/Blog/internal/comment/handler"
	commentRepo "Web3_HomeWork/GoLang/Task4/Blog/internal/comment/repository"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/comment/service"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/middleware"
	postRepo "Web3_HomeWork/GoLang/Task4/Blog/internal/post/repository"
	userRepo "Web3_HomeWork/GoLang/Task4/Blog/internal/user/repository"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/database"
	"github.com/gin-gonic/gin"
)

func AddCommentRouter(router *gin.RouterGroup) {
	cRepo := commentRepo.NewCommentRepo(database.DB)
	pRepo := postRepo.NewPostRepo(database.DB)
	uRepo := userRepo.NewUserRepo(database.DB)
	commentService := service.NewCommentService(uRepo, pRepo, cRepo)
	commentHandler := handler.NewCommentHandler(commentService)

	router.POST("/FindByPostIdComment", commentHandler.FindByPostIdComment)

	// 需要认证的路由分组
	authRoutes := router.Group("")
	authRoutes.Use(middleware.JWTAuthMiddleware())
	{
		authRoutes.POST("/PostComment", commentHandler.PostComment)
	}
}