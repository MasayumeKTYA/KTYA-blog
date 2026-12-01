package model

type ArticleModel struct {
	Id             int64      `json:"id" gorm:"primaryKey"`
	UserId         int64      `json:"userId" gorm:"column:user_id"`
	CategoryId     int64      `json:"categoryId" gorm:"column:category_id"`
	ArticleCover   string     `json:"articleCover" gorm:"column:article_cover"`
	ArticleTitle   string     `json:"articleTitle" gorm:"column:article_title"`
	ArticleContent string     `json:"articleContent" gorm:"column:article_content"`
	ArticleType    int32      `json:"articleType" gorm:"column:article_type"`
	IsTop          int32      `json:"isTop" gorm:"column:is_top"`
	Status         int32      `json:"status" gorm:"column:status"`
	VisitCount     int64      `json:"visitCount" gorm:"column:visit_count"`
	CreateTime     *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime     *LocalTime `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
}

func (ArticleModel) TableName() string {
	return "t_article"
}
