package request

type CategoryRequest struct {
	Id           int64  `json:"id" form:"id"`
	CategoryName string `json:"categoryName" form:"categoryName" binding:"required,min=1,max=20"`
}

type CategoryListRequest struct {
	PageRequest
	CategoryName *string `json:"categoryName" form:"categoryName" binding:"omitempty,max=20"`
	TimeRequest
}
