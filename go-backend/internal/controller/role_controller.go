package controller

import (
	"strconv"

	"main/internal/model/request"
	"main/internal/service"
	"main/pkg/response"

	"github.com/gin-gonic/gin"
)

func GetRoleList(ctx *gin.Context) {
	var req request.RoleListRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}
	req.Normalize()

	list, total, err := service.GetRoleList(req)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.SuccessPage(ctx, list, total, req.Page, req.PageSize)
}

func AddRole(ctx *gin.Context) {
	var req request.RoleRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.AddRole(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func GetRoleById(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的ID")
		return
	}

	data, err := service.GetRoleById(id)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func UpdateRole(ctx *gin.Context) {
	var req request.RoleRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}
	if req.ID <= 0 {
		response.BadRequest(ctx, "无效的ID")
		return
	}

	if err := service.UpdateRole(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func DeleteRole(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的ID")
		return
	}

	if err := service.DeleteRole(id); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}
