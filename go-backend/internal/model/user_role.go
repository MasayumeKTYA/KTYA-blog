package model

type UserRoleModel struct {
	ID     int64 `json:"id" gorm:"primaryKey"`
	UserID int64 `json:"userId" gorm:"column:user_id"`
	RoleID int64 `json:"roleId" gorm:"column:role_id"`
}

func (UserRoleModel) TableName() string {
	return "sys_user_role"
}
