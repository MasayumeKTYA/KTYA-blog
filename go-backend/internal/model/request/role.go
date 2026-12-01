package request

type RoleRequest struct {
	ID       int64  `json:"id" form:"id"`
	RoleName string `json:"roleName" form:"roleName" binding:"required"`
	RoleKey  string `json:"roleKey" form:"roleKey" binding:"required"`
	Status   int16  `json:"status" form:"status"`
	OrderNum int64  `json:"orderNum" form:"orderNum"`
	Remark   string `json:"remark" form:"remark"`
}

type RoleListRequest struct {
	PageRequest
	RoleName        string `json:"roleName"`
	RoleString      string `json:"roleString"`
	Status          int    `json:"status"`
	CreateStartTime string `json:"createStartTime"`
	CreateEndTime   string `json:"createEndTime"`
}
