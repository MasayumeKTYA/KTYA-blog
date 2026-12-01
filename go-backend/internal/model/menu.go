package model

type MenuModel struct {
	ID                 int64      `json:"id" gorm:"primaryKey"`
	Title              string     `json:"title" gorm:"column:title"`
	Icon               string     `json:"icon" gorm:"column:icon"`
	Path               string     `json:"path" gorm:"column:path"`
	Component          string     `json:"component" gorm:"column:component"`
	Redirect           *string    `json:"redirect" gorm:"column:redirect"`
	Affix              int16      `json:"affix" gorm:"column:affix"`
	ParentId           *int64     `json:"parentId" gorm:"column:parent_id"`
	Name               *string    `json:"name" gorm:"column:name"`
	HideInMenu         int16      `json:"hideInMenu" gorm:"column:hide_in_menu"`
	Url                *string    `json:"url" gorm:"column:url"`
	HideInBreadcrumb   int16      `json:"hideInBreadcrumb" gorm:"column:hide_in_breadcrumb"`
	HideChildrenInMenu int16      `json:"hideChildrenInMenu" gorm:"column:hide_children_in_menu"`
	KeepAlive          int16      `json:"keepAlive" gorm:"column:keep_alive"`
	Target             string     `json:"target" gorm:"column:target"`
	IsDisable          int16      `json:"isDisable" gorm:"column:is_disable"`
	OrderNum           int16      `json:"orderNum" gorm:"column:order_num"`
	CreateTime         *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime         *LocalTime `json:"updateTime" gorm:"column:update_time;autoUpdateTime"`
}

func (MenuModel) TableName() string {
	return "sys_menu"
}
