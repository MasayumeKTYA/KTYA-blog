package response

type TagsResponse struct {
	Id      int64  `json:"id"`
	TagName string `json:"tagName"`
}

type TagListResponse struct {
	Id         int64  `json:"id"`
	TagName    string `json:"tagName"`
	CreateTime string `json:"createTime"`
}
