package model

type TagModel struct {
	Id         int64      `json:"id" gorm:"primaryKey"`
	TagName    string     `json:"tagName" gorm:"column:tag_name"`
	CreateTime *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime *LocalTime `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
}

func (TagModel) TableName() string {
	return "t_tag"
}
