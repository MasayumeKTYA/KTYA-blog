package controller

import (
	"strconv"

	"main/internal/service"
	"main/pkg/response"

	"github.com/gin-gonic/gin"
)

func GetBannerList(ctx *gin.Context) {
	data, err := service.GetBannerList()
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func DeleteBanners(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的ID")
		return
	}

	if err := service.DeleteBanner(id); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func UploadBannerImage(ctx *gin.Context) {
	file, err := ctx.FormFile("bannerImage")
	if err != nil {
		response.BadRequest(ctx, "文件上传失败")
		return
	}

	path, err := service.UploadBannerImage(file)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, path)
}

func UpdateSortOrder(ctx *gin.Context) {
	response.Success(ctx, nil)
}
