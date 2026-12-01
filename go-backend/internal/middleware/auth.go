package middleware

import (
	"main/internal/database"
	"main/pkg/config"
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

// AdminRequired 校验当前用户是否拥有后台角色（admin.role_keys 白名单）
func AdminRequired() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		userID := GetUserID(ctx)
		if userID == 0 {
			response.Unauthorized(ctx, "未授权访问")
			ctx.Abort()
			return
		}

		var count int64
		err := database.GetDB().Table("sys_user_role AS ur").
			Joins("JOIN sys_role AS r ON r.id = ur.role_id").
			Where("ur.user_id = ? AND r.role_key IN ?", userID, config.Get().Admin.RoleKeys).
			Count(&count).Error
		if err != nil || count == 0 {
			response.Forbidden(ctx, "无后台访问权限")
			ctx.Abort()
			return
		}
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
