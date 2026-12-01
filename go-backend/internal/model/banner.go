package model

type BannerModel struct {
	Id         int64      `json:"id" gorm:"primaryKey"`
	Path       string     `json:"path" gorm:"column:path"`
	Size       int64      `json:"size" gorm:"column:size"`
	Type       string     `json:"type" gorm:"column:type"`
	UserId     int64      `json:"userId" gorm:"column:user_id"`
	SortOrder  int32      `json:"sortOrder" gorm:"column:sort_order"`
	CreateTime *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
}

func (BannerModel) TableName() string {
	return "t_banners"
}
