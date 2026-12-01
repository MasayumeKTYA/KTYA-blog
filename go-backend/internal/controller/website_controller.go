package controller

import (
	"main/internal/model/request"
	"main/internal/service"
	"main/pkg/response"

	"github.com/gin-gonic/gin"
)

func SelectWebsiteInfo(ctx *gin.Context) {
	data, err := service.GetWebsiteInfo()
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func UploadWbBackground(ctx *gin.Context) {
	file, err := ctx.FormFile("background")
	if err != nil {
		response.BadRequest(ctx, "文件上传失败")
		return
	}

	path, err := service.UploadWbBackground(file)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, path)
}

// 更新网站信息
func UpdateWebsiteInfo(ctx *gin.Context) {
	var req request.WebsiteInfo
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}
	err := service.UpdateWebsiteInfo(req)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func UploadAvatar(ctx *gin.Context) {
	file, err := ctx.FormFile("avatar")
	if err != nil {
		response.BadRequest(ctx, "文件上传失败")
		return
	}

	path, err := service.UploadAvatar(file)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, path)
}
