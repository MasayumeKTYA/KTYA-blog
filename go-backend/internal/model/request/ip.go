package request

type IpRequest struct {
	PageRequest
	TimeRequest
}

type IpAddRequest struct {
	IpAddress string `json:"ipAddress" form:"ipAddress" binding:"required"`
}
