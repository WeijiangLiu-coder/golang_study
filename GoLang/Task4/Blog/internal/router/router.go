package router

import (
	commentRouter "Web3_HomeWork/GoLang/Task4/Blog/internal/comment/router"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/middleware"
	postRouter "Web3_HomeWork/GoLang/Task4/Blog/internal/post/router"
	userRouter "Web3_HomeWork/GoLang/Task4/Blog/internal/user/router"
	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	router := gin.Default()
	router.Use(middleware.Recovery())     // 捕获panic
	router.Use(middleware.ErrorHandler()) // 统一错误处理

	user := router.Group("/user")
	userRouter.AddUserRouter(user)
	post := router.Group("/post")
	postRouter.AddPostRouter(post)
	comment := router.Group("/comment")
	commentRouter.AddCommentRouter(comment)

	return router
}
