package middleware

import (
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/logger"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"runtime/debug"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// 记录 panic 错误和堆栈信息
				logger.Error("Panic recovered",
					"error", err,
					"stack", string(debug.Stack()),
					"path", c.Request.URL.Path)

				// 返回500错误
				c.JSON(http.StatusInternalServerError, gin.H{
					"code":    500,
					"message": "服务器内部错误",
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}

// ErrorHandler 自定义错误处理中间件
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		// 处理自定义错误
		if len(c.Errors) > 0 {
			err := c.Errors.Last()
			var customErr *errorx.Error
			if errors.As(err.Err, &customErr) {
				// 记录错误日志
				logger.Warn("Business error",
					"code", customErr.Code,
					"message", customErr.Message,
					"path", c.Request.URL.Path,
					"method", c.Request.Method)

				// 返回自定义错误信息
				c.JSON(customErr.Status, gin.H{
					"code":    customErr.Code,
					"message": customErr.Message,
				})
				return
			}

			// 处理其他错误
			logger.Error("Unknown error",
				"error", err.Error(),
				"path", c.Request.URL.Path)

			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "服务器内部错误",
			})
		}
	}
}
