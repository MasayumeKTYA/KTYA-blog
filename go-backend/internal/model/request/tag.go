package request

type TagRequest struct {
	Id      int64  `json:"id" form:"id"`
	TagName string `json:"tagName" form:"tagName" binding:"required,min=1,max=20"`
}

type TagListRequest struct {
	PageRequest
	TagName *string `json:"tagName" form:"tagName" binding:"omitempty,max=20"`
	TimeRequest
}
