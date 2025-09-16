package middleware

import (
	"Web3_HomeWork/GoLang/Task4/Blog/config"
	"Web3_HomeWork/GoLang/Task4/Blog/internal/user/model"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/errorx"
	"Web3_HomeWork/GoLang/Task4/Blog/pkg/logger"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"strings"
	"time"
)

type CustomClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从Authorization头获取token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Error(errorx.ErrTokenInvalid)
			c.Abort()
			return
		}

		//检查Token 的格式
		result := strings.HasPrefix(authHeader, "Bearer ")
		if !result {
			c.Error(errorx.ErrTokenInvalid)
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		token, err := parseCustomToken(tokenStr, config.AppConfig.JwtSettings.SecretKey)
		if err != nil {
			logger.Error("解析token失败", "error", err)
			c.Error(errorx.ErrTokenInvalid)
			c.Abort()
			return
		}

		// 将用户信息存入上下文，供后续处理使用

		c.Set("userID", token.UserID)
		c.Set("username", token.Username)
		c.Next()
	}
}

// 解析带自定义 Claims 的 Token
func parseCustomToken(tokenString, secretKey string) (*CustomClaims, error) {
	// 1. 调用 ParseWithClaims 解析 Token
	token, err := jwt.ParseWithClaims(
		tokenString,
		&CustomClaims{}, // 传入自定义 Claims 指针
		func(token *jwt.Token) (interface{}, error) {
			// 验证签名算法
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("不支持的签名算法: %v", token.Header["alg"])
			}
			return []byte(secretKey), nil
		},
	)

	// 2. 处理解析错误
	if err != nil {
		return nil, errorx.ErrTokenInvalid
	}

	// 3. 验证 Token 有效性并提取自定义 Claims
	if claims, ok := token.Claims.(*CustomClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, errorx.ErrTokenInvalid
}

// GenerateToken 生成 JWT Token（使用标准 Claims）
func GenerateToken(user model.User) (string, error) {
	exp := config.AppConfig.JwtSettings.ExpireHours
	customClaims := CustomClaims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			// 过期时间：2 小时后过期
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * time.Duration(exp))),
			// 签发时间
			IssuedAt: jwt.NewNumericDate(time.Now()),
			// 主题（可存储用户 ID 等标识）
			Subject: user.Username,
			// 签发者（可选，如系统名称）
			Issuer: "System",
		},
	}
	// 3. 创建 Token 对象（指定签名算法和 Claims）
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256, // 对称加密算法 HS256
		customClaims,           // 传入标准 Claims
	)
	logger.Info("config.AppConfig.JwtSettings.SecretKey -> ", config.AppConfig.JwtSettings.SecretKey)
	// 4. 签名 Token（用密钥生成最终的 Token 字符串）
	tokenString, err := token.SignedString([]byte(config.AppConfig.JwtSettings.SecretKey))
	if err != nil {
		return "", fmt.Errorf("生成 Token 失败：%w", err)
	}

	return "Bearer " + tokenString, nil
}
