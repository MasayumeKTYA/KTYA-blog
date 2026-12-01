package middleware

import (
	"main/pkg/response"
	"main/pkg/security"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthRequired() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		authHeader := ctx.GetHeader("Authorization")
		if authHeader == "" {
			response.CustomResponse(ctx, "缺少认证凭证", nil)
			ctx.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			response.Unauthorized(ctx, "认证格式错误，应为Bearer token")
			ctx.Abort()
			return
		}

		tokenString := parts[1]
		claims, err := security.ParseToken(tokenString)
		if err != nil {
			response.Unauthorized(ctx, err.Error())
			ctx.Abort()
			return
		}

		ctx.Set("user_id", claims.UserID)
		ctx.Set("username", claims.Username)
		ctx.Next()
	}
}

func GetUserID(ctx *gin.Context) int64 {
	userID, exists := ctx.Get("user_id")
	if !exists {
		return 0
	}
	return userID.(int64)
}

func GetUsername(ctx *gin.Context) string {
	username, exists := ctx.Get("username")
	if !exists {
		return ""
	}
	return username.(string)
}
