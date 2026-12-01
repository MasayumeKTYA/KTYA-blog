package model

type CategoryModel struct {
	Id           int64      `json:"id" gorm:"primaryKey"`
	CategoryName string     `json:"categoryName" gorm:"column:category_name"`
	CreateTime   *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime   *LocalTime `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
}

func (CategoryModel) TableName() string {
	return "t_category"
}
