package model

type RoleModel struct {
	ID         int64      `json:"id" gorm:"primaryKey"`
	RoleName   string     `json:"roleName" gorm:"column:role_name"`
	RoleKey    string     `json:"roleKey" gorm:"column:role_key"`
	Status     int16      `json:"status" gorm:"column:status"`
	OrderNum   int64      `json:"orderNum" gorm:"column:order_num"`
	Remark     *string    `json:"remark" gorm:"column:remark"`
	CreateTime *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime *LocalTime `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
}

func (RoleModel) TableName() string {
	return "sys_role"
}
