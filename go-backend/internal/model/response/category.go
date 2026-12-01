package response

import "main/internal/model"

type CategoryResponse struct {
	ID           int64            `json:"id"`
	CategoryName string           `json:"categoryName"`
	ArticleCount int64            `json:"articleCount"`
	CreateTime   *model.LocalTime `json:"createTime"`
	UpdateTime   *model.LocalTime `json:"updateTime"`
}

type CategoryListResponse struct {
	ID           int64            `json:"id"`
	CategoryName string           `json:"categoryName"`
	ArticleCount int64            `json:"articleCount"`
	CreateTime   *model.LocalTime `json:"createTime"`
	UpdateTime   *model.LocalTime `json:"updateTime"`
}
