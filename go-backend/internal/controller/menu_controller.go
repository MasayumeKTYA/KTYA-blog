package controller

import (
	"strconv"

	"main/internal/model/request"
	"main/internal/service"
	"main/pkg/response"

	"github.com/gin-gonic/gin"
)

func GetMenuList(ctx *gin.Context) {
	data, err := service.GetMenuList()
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func AddMenu(ctx *gin.Context) {
	var req request.MenuRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.AddMenu(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func GetByIdMenu(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的ID")
		return
	}

	data, err := service.GetMenuById(id)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func UpdateMenu(ctx *gin.Context) {
	var req request.MenuRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.UpdateMenu(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func DeleteMenu(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的ID")
		return
	}

	if err := service.DeleteMenu(id); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}
