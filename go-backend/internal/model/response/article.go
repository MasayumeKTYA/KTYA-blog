package response

import "main/internal/model"

type ArticleListResponse struct {
	Id             int64            `json:"id"`
	CategoryName   string           `json:"categoryName"`
	ArticleCover   string           `json:"articleCover"`
	Tags           []string         `json:"tags"`
	ArticleTitle   string           `json:"articleTitle"`
	ArticleContent string           `json:"articleContent"`
	ArticleType    int32            `json:"articleType"`
	IsTop          int32            `json:"isTop"`
	Status         int32            `json:"status"`
	VisitCount     int64            `json:"visitCount"`
	CreateTime     *model.LocalTime `json:"createTime"`
	UpdateTime     *model.LocalTime `json:"updateTime"`
}
type ArticleListSearch struct {
	Id           int64  `json:"id"`
	ArticleTitle string `json:"articleTitle"`
}
type ArticleRecommendResponse struct {
	Id             int64            `json:"id"`
	ArticleCover   string           `json:"articleCover"`
	ArticleTitle   string           `json:"articleTitle"`
	ArticleContent string           `json:"articleContent"`
	CreateTime     *model.LocalTime `json:"createTime"`
}

type ArticleRandomResponse struct {
	Id           int64            `json:"id"`
	ArticleCover string           `json:"articleCover"`
	ArticleTitle string           `json:"articleTitle"`
	VisitCount   int64            `json:"visitCount"`
	CreateTime   *model.LocalTime `json:"createTime"`
}

type ArticleDetailResponse struct {
	Id               int64            `json:"id"`
	UserId           int64            `json:"userId"`
	CategoryId       int64            `json:"categoryId"`
	CategoryName     string           `json:"categoryName"`
	Tags             []TagsResponse   `json:"tags"`
	ArticleCover     string           `json:"articleCover"`
	ArticleTitle     string           `json:"articleTitle"`
	ArticleContent   string           `json:"articleContent"`
	ArticleType      int32            `json:"articleType"`
	IsTop            int32            `json:"isTop"`
	VisitCount       int64            `json:"visitCount"`
	PreArticleId     int64            `json:"preArticleId"`
	PreArticleTitle  string           `json:"preArticleTitle"`
	NextArticleTitle string           `json:"nextArticleTitle"`
	NextArticleId    int64            `json:"nextArticleId"`
	CreateTime       *model.LocalTime `json:"createTime"`
	UpdateTime       *model.LocalTime `json:"updateTime"`
}

type ArticleBackListResponse struct {
	Id             int64            `json:"id"`
	CategoryId     int64            `json:"categoryId"`
	CategoryName   string           `json:"categoryName"`
	UserId         int64            `json:"userId"`
	UserName       string           `json:"userName"`
	ArticleType    int32            `json:"articleType"`
	TagsName       []string         `json:"tagsName"`
	ArticleCover   string           `json:"articleCover"`
	ArticleTitle   string           `json:"articleTitle"`
	ArticleContent string           `json:"articleContent"`
	IsTop          int32            `json:"isTop"`
	Status         int32            `json:"status"`
	VisitCount     int64            `json:"visitCount"`
	CreateTime     *model.LocalTime `json:"createTime"`
}

type ArticleEchoDetailResponse struct {
	Id             int64   `json:"id"`
	CategoryId     int64   `json:"categoryId"`
	ArticleType    int32   `json:"articleType"`
	TagsId         []int64 `json:"tagId"`
	ArticleCover   string  `json:"articleCover"`
	ArticleTitle   string  `json:"articleTitle"`
	ArticleContent string  `json:"articleContent"`
	IsTop          int32   `json:"isTop"`
	Status         int32   `json:"status"`
}

type CategoryArticleResponse struct {
	Id           int64            `json:"id"`
	CategoryId   int64            `json:"categoryId"`
	ArticleCover string           `json:"articleCover"`
	Tags         []TagsResponse   `json:"tags"`
	ArticleTitle string           `json:"articleTitle"`
	VisitCount   int64            `json:"visitCount"`
	CreateTime   *model.LocalTime `json:"createTime"`
}

type RelatedArticleResponse struct {
	Id           int64            `json:"id" `           // 主键
	ArticleCover string           `json:"articleCover" ` // 文章缩略图
	ArticleTitle string           `json:"articleTitle" ` // 文章标题
	CreateTime   *model.LocalTime `json:"createTime" `   // 文章创建时间
}

// type TimeLineResponse struct {
// 	Id           int64            `json:"id"`
// 	ArticleTitle string           `json:"articleTitle"`
// 	CreateTime   *model.LocalTime `json:"createTime"`
// }

type TimeLineResponse struct {
	Id             int64            `json:"id"`             // 主键
	ArticleCover   string           `json:"articleCover"`   // 文章封面
	ArticleTitle   string           `json:"articleTitle"`   // 文章标题
	ArticleContent string           `json:"articleContent"` // 文章内容
	CreateTime     *model.LocalTime `json:"createTime"`     // 创建时间
}
