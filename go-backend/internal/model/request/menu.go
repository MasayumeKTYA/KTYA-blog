package request

type MenuRequest struct {
	ID         int64  `json:"id" form:"id"`
	Title      string `json:"title" form:"title" binding:"required"`
	Icon       string `json:"icon" form:"icon"`
	Path       string `json:"path" form:"path" binding:"required"`
	Component  string `json:"component" form:"component"`
	Redirect   string `json:"redirect" form:"redirect"`
	Affix      int16  `json:"affix" form:"affix"`
	ParentId   int64  `json:"parentId" form:"parentId"`
	Name       string `json:"name" form:"name"`
	HideInMenu int16  `json:"hideInMenu" form:"hideInMenu"`
	Url        string `json:"url" form:"url"`
	KeepAlive  int16  `json:"keepAlive" form:"keepAlive"`
	Target     string `json:"target" form:"target"`
	IsDisable  int16  `json:"isDisable" form:"isDisable"`
	OrderNum   int16  `json:"orderNum" form:"orderNum"`
}

type MenuListRequest struct {
	PageRequest
	TypeId int64 `json:"typeId" form:"typeId"`
}
