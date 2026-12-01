package controller

import (
	"strconv"

	"main/internal/middleware"
	"main/internal/model/request"
	"main/internal/service"
	"main/pkg/response"

	"github.com/gin-gonic/gin"
)

func Login(ctx *gin.Context) {
	var req request.UserLoginRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	data, err := service.Login(req, false)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

// 后台登陆
func LoginBack(ctx *gin.Context) {
	var req request.UserLoginRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	data, err := service.Login(req, true)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}
func GetInfo(ctx *gin.Context) {
	userId := middleware.GetUserID(ctx)
	if userId == 0 {
		response.Unauthorized(ctx, "未授权")
		return
	}

	data, err := service.GetUserInfo(userId)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func GetAccountList(ctx *gin.Context) {
	var req request.PageRequest
	_ = ctx.ShouldBindQuery(&req)
	paginated := req.Page > 0 || req.PageSize > 0

	data, total, err := service.GetAccountList(req)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	if paginated {
		req.Normalize()
		response.SuccessPage(ctx, data, total, req.Page, req.PageSize)
		return
	}
	response.Success(ctx, data)
}

func GetUserDetail(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的用户ID")
		return
	}

	data, err := service.GetUserInfo(id)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func SetUserPwd(ctx *gin.Context) {
	userId := middleware.GetUserID(ctx)
	if userId == 0 {
		response.Unauthorized(ctx, "未授权")
		return
	}

	var req request.UserChangePasswordRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.UpdateUserPassword(userId, req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

// 用户删除
func DeleteUser(ctx *gin.Context) {
	var req request.DeleteUserRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.DeleteUser(req.Ids, middleware.GetUserID(ctx)); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

// 前台用户修改
func UpdateUserFront(ctx *gin.Context) {
	var req request.UserUpdateRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.UpdateUserInfo(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

// 后台用户修改（含角色）
func UpdateUserBack(ctx *gin.Context) {
	var req request.UserBackUpdateRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.UpdateUserBack(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

// 后台新增用户
func CreateUserBack(ctx *gin.Context) {
	var req request.UserBackCreateRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.CreateUserBack(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

// 后台查询用户关联角色
func GetUserRolesList(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "参数错误: id 不能为空")
		return
	}
	if id == 0 {
		response.Unauthorized(ctx, "未授权")
		return
	}

	data, err := service.GetUserRolesListService(id)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

// 用户头像上传
func UploadUserAvatar(ctx *gin.Context) {
	file, err := ctx.FormFile("avatarFile")
	if err != nil {
		response.BadRequest(ctx, "文件上传失败")
		return
	}

	path, err := service.UploadUserAvatar(file)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, path)
}

// 获取验证码
func GetCaptcha(ctx *gin.Context) {
	response.Success(ctx, nil)
}

// 发送邮箱验证码
func SendEmailCode(ctx *gin.Context) {
	var req request.EmailCodeRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.SendEmailCode(req.Email, ctx.ClientIP()); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

// 校验邮箱验证码
func Register(ctx *gin.Context) {
	var req request.EmailCodeVerifyRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	if err := service.VerifyEmailCode(req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

// 获取授权角色
func GetRoleUserList(ctx *gin.Context) {
	response.Success(ctx, nil)
}
