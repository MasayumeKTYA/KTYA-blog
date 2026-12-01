package request

type PageRequest struct {
	Page     int `json:"page" form:"page"`
	PageSize int `json:"pageSize" form:"pageSize"`
}

func (r *PageRequest) Normalize() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 10
	}
	if r.PageSize > 100 {
		r.PageSize = 100
	}
}

func (r *PageRequest) Offset() int {
	return (r.Page - 1) * r.PageSize
}

type TimeRequest struct {
	StartTime string `json:"startTime" form:"startTime"`
	EndTime   string `json:"endTime" form:"endTime"`
}

type IDRequest struct {
	ID int64 `json:"id" form:"id" uri:"id" binding:"required"`
}

type IDsRequest struct {
	IDs []int64 `json:"ids" form:"ids" binding:"required"`
}
