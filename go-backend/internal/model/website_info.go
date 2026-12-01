package model

type WebsiteInfoModel struct {
	Id                         int64      `json:"id" gorm:"primaryKey"`
	WebmasterAvatar            string     `json:"webmasterAvatar" gorm:"column:webmaster_avatar"`
	WebmasterName              string     `json:"webmasterName" gorm:"column:webmaster_name"`
	WebmasterCopy              string     `json:"webmasterCopy" gorm:"column:webmaster_copy"`
	WebmasterProfileBackground string     `json:"webmasterProfileBackground" gorm:"column:webmaster_profile_background"`
	GiteeLink                  string     `json:"giteeLink" gorm:"column:gitee_link"`
	GithubLink                 string     `json:"githubLink" gorm:"column:github_link"`
	WebsiteName                string     `json:"websiteName" gorm:"column:website_name"`
	HeaderNotification         string     `json:"headerNotification" gorm:"column:header_notification"`
	SidebarAnnouncement        string     `json:"sidebarAnnouncement" gorm:"column:sidebar_announcement"`
	RecordInfo                 string     `json:"recordInfo" gorm:"column:record_info"`
	StartTime                  *LocalTime `json:"startTime" gorm:"column:start_time"`
	CreateTime                 *LocalTime `json:"createTime" gorm:"column:create_time;autoCreateTime"`
	UpdateTime                 *LocalTime `json:"lastUpdateTime" gorm:"column:update_time;autoUpdateTime"`
}

func (WebsiteInfoModel) TableName() string {
	return "sys_website_info"
}
