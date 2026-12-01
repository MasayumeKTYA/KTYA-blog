package controller

import (
	"strconv"

	"main/internal/model/request"
	"main/internal/service"
	"main/pkg/response"

	"github.com/gin-gonic/gin"
)

func GetTagListAll(ctx *gin.Context) {
	data, err := service.GetTagListAll()
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func GetTagsList(ctx *gin.Context) {
	var req request.TagListRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	req.Normalize()
	list, total, err := service.GetTagPage(req)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.SuccessPage(ctx, list, total, req.Page, req.PageSize)
}

func GetTagById(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的标签ID")
		return
	}

	data, err := service.GetTagById(id)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func AddTag(ctx *gin.Context) {
	var req request.TagRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.AddTag(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func UpdateTag(ctx *gin.Context) {
	var req request.TagRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.UpdateTag(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func DeleteTag(ctx *gin.Context) {
	var ids []int64
	if err := ctx.ShouldBind(&ids); err != nil {
		response.BadRequest(ctx, "参数错误")
		return
	}

	if err := service.DeleteTag(ids); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}
