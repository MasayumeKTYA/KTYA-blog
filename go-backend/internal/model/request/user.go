package request

type UserLoginRequest struct {
	UserName string `json:"username" form:"username" binding:"required"`
	Password string `json:"password" form:"password" binding:"required"`
}

type UserUpdateRequest struct {
	ID       int64  `json:"id" form:"id" binding:"required"`
	NickName string `json:"nickname" form:"nickname"`
	Email    string `json:"email" form:"email" binding:"email"`
	Intro    string `json:"intro" form:"intro"`
	Avatar   string `json:"avatar" form:"avatar"`
	Gender   int16  `json:"gender" form:"gender"`
}

// 后台新增用户请求：在 UserUpdateRequest 基础上增加用户名、密码、角色
type UserBackCreateRequest struct {
	UserName string  `json:"username" form:"username" binding:"required,min=4,max=20"`
	Password string  `json:"password" form:"password" binding:"required,min=8,max=64"`
	NickName string  `json:"nickname" form:"nickname"`
	Email    string  `json:"email" form:"email" binding:"email"`
	Intro    string  `json:"intro" form:"intro"`
	Avatar   string  `json:"avatar" form:"avatar"`
	Gender   int16   `json:"gender" form:"gender"`
	RoleIds  []int64 `json:"roleIds" form:"roleIds"`
}

// 后台修改用户请求：在 UserUpdateRequest 基础上增加角色
type UserBackUpdateRequest struct {
	ID       int64   `json:"id" form:"id" binding:"required"`
	NickName string  `json:"nickname" form:"nickname"`
	Email    string  `json:"email" form:"email" binding:"email"`
	Intro    string  `json:"intro" form:"intro"`
	Avatar   string  `json:"avatar" form:"avatar"`
	Gender   int16   `json:"gender" form:"gender"`
	RoleIds  []int64 `json:"roleIds" form:"roleIds"`
}

type UserChangePasswordRequest struct {
	OldPassword string `json:"oldPassword" form:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" form:"newPassword" binding:"required,min=8,max=64"`
}
type DeleteUserRequest struct {
	Ids []int64 `json:"ids" form:"ids" binding:"required"`
}

type EmailCodeRequest struct {
	Email string `json:"email" form:"email" binding:"required,email"`
}

type EmailCodeVerifyRequest struct {
	UserName string `json:"username" form:"username" binding:"required,min=4,max=20"`
	Password string `json:"password" form:"password" binding:"required,min=8,max=64"`
	Email    string `json:"email" form:"email" binding:"required,email"`
	Code     string `json:"code" form:"code" binding:"required,len=6"`
}
