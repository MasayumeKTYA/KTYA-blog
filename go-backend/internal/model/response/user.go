package response

import "main/internal/model"

type UserResponse struct {
	Nickname     string           `json:"nickname"`
	Username     string           `json:"username"`
	RegisterType int16            `json:"registerType"`
	Avatar       string           `json:"avatar"`
	Intro        string           `json:"intro"`
	Email        string           `json:"email"`
	Gender       int16            `json:"gender"`
	Roles        []string         `json:"roles"`
	Permissions  []string         `json:"permissions"`
	LoginTime    *model.LocalTime `json:"loginTime"`
	CreateTime   *model.LocalTime `json:"createTime"`
}

type UserBackResponse struct {
	Id              int64            `json:"id"`
	Nickname        string           `json:"nickname"`
	Username        string           `json:"username"`
	Roles           []string         `json:"roles"`
	Gender          int16            `json:"gender"`
	Avatar          string           `json:"avatar"`
	Intro           string           `json:"intro"`
	Email           string           `json:"email"`
	RegisterType    int16            `json:"registerType"`
	RegisterIp      string           `json:"registerIp"`
	RegisterAddress string           `json:"registerAddress"`
	LoginIp         string           `json:"loginIp"`
	LoginAddress    string           `json:"loginAddress"`
	LoginType       int16            `json:"loginType"`
	LoginTime       *model.LocalTime `json:"loginTime"`
	CreateTime      *model.LocalTime `json:"createTime"`
	UpdateTime      *model.LocalTime `json:"updateTime"`
}

type AccountListItem struct {
	model.UserModel
	RoleList []model.RoleModel `json:"roleList"`
}

type UserLoginResponse struct {
	Token    string       `json:"token"`
	UserInfo UserResponse `json:"userInfo"`
}
