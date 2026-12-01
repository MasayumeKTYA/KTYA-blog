package errors

import (
	"fmt"
	"net/http"
)

type AppError struct {
	Code       int    `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
	Err        error  `json:"-"`
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func NewAppError(code int, message string, httpStatus int, err error) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
		Err:        err,
	}
}

var (
	ErrBadRequest = &AppError{
		Code:       400,
		Message:    "请求参数错误",
		HTTPStatus: http.StatusBadRequest,
	}

	ErrUnauthorized = &AppError{
		Code:       401,
		Message:    "未授权访问",
		HTTPStatus: http.StatusUnauthorized,
	}

	ErrForbidden = &AppError{
		Code:       403,
		Message:    "禁止访问",
		HTTPStatus: http.StatusForbidden,
	}

	ErrNotFound = &AppError{
		Code:       404,
		Message:    "资源不存在",
		HTTPStatus: http.StatusNotFound,
	}

	ErrInternalServer = &AppError{
		Code:       500,
		Message:    "服务器内部错误",
		HTTPStatus: http.StatusInternalServerError,
	}

	ErrDatabaseError = &AppError{
		Code:       5001,
		Message:    "数据库操作失败",
		HTTPStatus: http.StatusInternalServerError,
	}

	ErrTokenInvalid = &AppError{
		Code:       4001,
		Message:    "Token无效",
		HTTPStatus: http.StatusUnauthorized,
	}

	ErrTokenExpired = &AppError{
		Code:       4002,
		Message:    "Token已过期",
		HTTPStatus: http.StatusUnauthorized,
	}

	ErrUserNotFound = &AppError{
		Code:       4003,
		Message:    "用户不存在",
		HTTPStatus: http.StatusNotFound,
	}

	ErrInvalidCredentials = &AppError{
		Code:       4004,
		Message:    "用户名或密码错误",
		HTTPStatus: http.StatusUnauthorized,
	}
)

func Wrap(err error, appErr *AppError) *AppError {
	return &AppError{
		Code:       appErr.Code,
		Message:    appErr.Message,
		HTTPStatus: appErr.HTTPStatus,
		Err:        err,
	}
}

func WithMessage(appErr *AppError, message string) *AppError {
	return &AppError{
		Code:       appErr.Code,
		Message:    message,
		HTTPStatus: appErr.HTTPStatus,
		Err:        appErr.Err,
	}
}
