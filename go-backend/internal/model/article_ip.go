package model

type ArticleIpModel struct {
	Id         int64      `json:"id" gorm:"primaryKey"`
	IpAddress  string     `json:"ipAddress" gorm:"column:ip_address"`
	ArticleId  int64      `json:"articleId" gorm:"column:article_id"`
	CreateTime *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
}

func (ArticleIpModel) TableName() string {
	return "t_article_ip"
}
