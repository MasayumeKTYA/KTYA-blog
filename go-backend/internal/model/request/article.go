package request

type ArticleRequest struct {
	Id             int64   `json:"id" form:"id"`
	UserId         int64   `json:"userId" form:"userId" binding:"-"`
	CategoryId     int64   `json:"categoryId" form:"categoryId" binding:"required"`
	TagId          []int64 `json:"tagId" form:"tagId" binding:"required"`
	ArticleCover   string  `json:"articleCover" form:"articleCover" binding:"required"`
	ArticleTitle   string  `json:"articleTitle" form:"articleTitle" binding:"required"`
	ArticleContent string  `json:"articleContent" form:"articleContent" binding:"required"`
	ArticleType    int16   `json:"articleType" form:"articleType" binding:"gte=0"`
	IsTop          int16   `json:"isTop" form:"isTop" binding:"gte=0"`
	Status         int16   `json:"status" form:"status" binding:"gte=0"`
}

type ArticleListRequest struct {
	PageRequest
	ArticleTitle *string `json:"articleTitle" form:"articleTitle"`
	CategoryId   *int64  `json:"categoryId" form:"categoryId"`
	IsTop        *int16  `json:"isTop" form:"isTop"`
	Status       *int16  `json:"status" form:"status"`
}

type ArticleStatusRequest struct {
	Id     int64 `json:"id" form:"id" binding:"required"`
	Status int64 `json:"status" form:"status" binding:"required"`
}

type ArticleTopRequest struct {
	Id     int64 `json:"id" form:"id" binding:"required"`
	IsTop  int64 `json:"isTop" form:"isTop" binding:"gte=0"`
	Status int64 `json:"status" form:"status" binding:"gte=0"`
}

type CategoryArticleRequest struct {
	Type int `json:"type" form:"type" binding:"required"`
}
