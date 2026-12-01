package controller

import (
	"strconv"

	"main/internal/model/request"
	"main/internal/service"
	"main/pkg/response"

	"github.com/gin-gonic/gin"
)

func GetCategoryListAll(ctx *gin.Context) {
	data, err := service.GetCategoryListAll()
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func CategoryList(ctx *gin.Context) {
	var req request.CategoryListRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	req.Normalize()
	list, total, err := service.GetCategoryPage(req)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.SuccessPage(ctx, list, total, req.Page, req.PageSize)
}

func GetCategoryById(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的分类ID")
		return
	}

	data, err := service.GetCategoryById(id)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func AddCategory(ctx *gin.Context) {
	var req request.CategoryRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.AddCategory(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func UpdateCategory(ctx *gin.Context) {
	var req request.CategoryRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.UpdateCategory(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func DeleteCategory(ctx *gin.Context) {
	var ids []int64
	if err := ctx.ShouldBind(&ids); err != nil {
		response.BadRequest(ctx, "参数错误")
		return
	}

	if err := service.DeleteCategory(ids); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}
