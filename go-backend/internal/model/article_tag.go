package model

type ArticleTagModel struct {
	Id         int64      `json:"id" gorm:"primaryKey"`
	ArticleId  int64      `json:"articleId" gorm:"column:article_id"`
	TagId      int64      `json:"tagId" gorm:"column:tag_id"`
	CreateTime *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
}

func (ArticleTagModel) TableName() string {
	return "t_article_tag"
}
