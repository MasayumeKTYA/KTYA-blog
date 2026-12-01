package request

type WebsiteInfo struct {
	Id                         int64  `json:"id"`
	WebmasterAvatar            string `json:"webmasterAvatar"`
	WebmasterName              string `json:"webmasterName"`
	WebmasterCopy              string `json:"webmasterCopy"`
	WebmasterProfileBackground string `json:"webmasterProfileBackground"`
	GiteeLink                  string `json:"giteeLink"`
	GithubLink                 string `json:"githubLink"`
	WebsiteName                string `json:"websiteName"`
	HeaderNotification         string `json:"headerNotification"`
	SidebarAnnouncement        string `json:"sidebarAnnouncement"`
	RecordInfo                 string `json:"recordInfo"`
}
