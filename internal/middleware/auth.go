package middleware

import (
	"desktop-demo/pkg/jwt"
	"desktop-demo/pkg/response"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 获取 token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, http.StatusUnauthorized, "未提供认证token")
			c.Abort()
			return
		}
		// 格式：Bearer <token>
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Error(c, http.StatusUnauthorized, "认证格式错误，请使用 Bearer token")
			c.Abort()
			return
		}
		tokenString := parts[1]
		claims, err := jwt.ParseToken(tokenString)
		if err != nil {
			response.Error(c, http.StatusUnauthorized, "无效的token: "+err.Error())
			c.Abort()
			return
		}
		// 将用户ID存入上下文，后续可以使用
		c.Set("userID", claims.UserID)
		c.Next()
	}
}
