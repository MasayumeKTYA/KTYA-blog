package response

import (
	"main/pkg/errors"

	"github.com/gin-gonic/gin"
)

type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

type PageData struct {
	List  interface{} `json:"list"`
	Total int64       `json:"total"`
	Page  int         `json:"page"`
	Size  int         `json:"size"`
}

func Success(ctx *gin.Context, data interface{}) {
	ctx.JSON(200, Response{
		Code:    200,
		Message: "success",
		Data:    data,
	})
}
func CustomResponse(ctx *gin.Context, message string, data interface{}) {
	ctx.JSON(200, Response{
		Code:    201,
		Message: message,
		Data:    data,
	})
}
func SuccessWithMessage(ctx *gin.Context, message string, data interface{}) {
	ctx.JSON(200, Response{
		Code:    200,
		Message: message,
		Data:    data,
	})
}

func SuccessPage(ctx *gin.Context, list interface{}, total int64, page, size int) {
	ctx.JSON(200, Response{
		Code:    200,
		Message: "success",
		Data: PageData{
			List:  list,
			Total: total,
			Page:  page,
			Size:  size,
		},
	})
}

func Error(ctx *gin.Context, err error) {
	if appErr, ok := err.(*errors.AppError); ok {
		ctx.JSON(appErr.HTTPStatus, Response{
			Code:    appErr.Code,
			Message: appErr.Message,
		})
		return
	}

	ctx.JSON(500, Response{
		Code:    500,
		Message: "服务器内部错误",
	})
}

func ErrorWithCode(ctx *gin.Context, code int, message string) {
	httpStatus := 400
	if code >= 500 {
		httpStatus = 500
	} else if code >= 400 {
		httpStatus = code
	}

	ctx.JSON(httpStatus, Response{
		Code:    code,
		Message: message,
	})
}

func BadRequest(ctx *gin.Context, message string) {
	ctx.JSON(400, Response{
		Code:    400,
		Message: message,
	})
}

func Unauthorized(ctx *gin.Context, message string) {
	ctx.JSON(401, Response{
		Code:    401,
		Message: message,
	})
}

func Forbidden(ctx *gin.Context, message string) {
	ctx.JSON(403, Response{
		Code:    403,
		Message: message,
	})
}

func NotFound(ctx *gin.Context, message string) {
	ctx.JSON(404, Response{
		Code:    404,
		Message: message,
	})
}

func InternalServerError(ctx *gin.Context, message string) {
	ctx.JSON(500, Response{
		Code:    500,
		Message: message,
	})
}
