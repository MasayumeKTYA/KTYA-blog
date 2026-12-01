package model

type IpModel struct {
	Id         int64      `json:"id" gorm:"primaryKey"`
	Address    string     `json:"address" gorm:"column:address"`
	Province   string     `json:"province" gorm:"column:province"`
	CreateTime *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
}

func (IpModel) TableName() string {
	return "t_ip"
}
