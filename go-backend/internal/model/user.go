package model

type UserModel struct {
	ID              int64      `json:"id" gorm:"primaryKey"`
	NickName        string     `json:"nickname" gorm:"column:nickname"`
	UserName        string     `json:"username" gorm:"column:username"`
	Gender          int16      `json:"gender" gorm:"column:gender"`
	Password        string     `json:"password" gorm:"column:password"`
	Avatar          string     `json:"avatar" gorm:"column:avatar"`
	Intro           string     `json:"intro" gorm:"column:intro"`
	Email           string     `json:"email" gorm:"column:email"`
	RegisterIp      string     `json:"registerIp" gorm:"column:register_ip"`
	RegisterAddress string     `json:"registerAddress" gorm:"column:register_address"`
	LoginIp         string     `json:"loginIp" gorm:"column:login_ip"`
	LoginAddress    string     `json:"loginAddress" gorm:"column:login_address"`
	LoginType       int16      `json:"loginType" gorm:"column:login_type"`
	LoginTime       *LocalTime `json:"loginTime" gorm:"column:login_time"`
	RegisterType    int16      `json:"registerType" gorm:"column:register_type"`
	IsDisable       int16      `json:"isDisable" gorm:"column:is_disable"`
	CreateTime      *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime      *LocalTime `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
}

func (UserModel) TableName() string {
	return "sys_user"
}
