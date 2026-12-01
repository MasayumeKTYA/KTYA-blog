package response

import "main/internal/model"

type MenuResponse struct {
	ID         int64            `json:"id"`         //id
	Title      string           `json:"title"`      //标题
	Icon       string           `json:"icon"`       //图标
	Path       string           `json:"path"`       // 路径
	Component  string           `json:"component"`  //组件
	Redirect   *string          `json:"redirect"`   //重定向
	Affix      bool             `json:"affix"`      //固定
	ParentId   *int64           `json:"parentId"`   //父级id
	Name       *string          `json:"name"`       //名称
	HideInMenu bool             `json:"hideInMenu"` //是否隐藏当前菜单(0否 1是)
	Url        *string          `json:"url"`        // url
	KeepAlive  bool             `json:"keepAlive"`  //是否保活(0否 1是)
	Target     string           `json:"target"`     //全连接跳转模式('_blank' | '_self' | '_parent')
	IsDisable  bool             `json:"isDisable"`
	OrderNum   int16            `json:"orderNum"`
	CreateTime *model.LocalTime `json:"createTime"`
	UpdateTime *model.LocalTime `json:"updateTime"`
}
