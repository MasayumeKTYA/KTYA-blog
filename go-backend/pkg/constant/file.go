package constant

var FileMap = map[string]string{
	"image/jpeg":    ".jpg",
	"image/png":     ".png",
	"image/gif":     ".gif",
	"image/webp":    ".webp",
	"image/bmp":     ".bmp",
	"image/svg+xml": ".svg",
	"model/step":    ".step",
}

type UploadPathConfig struct {
	Path  string
	Cn    string
	Limit float32
}

var UploadPath = map[string]UploadPathConfig{
	"0": {
		Path:  "websiteInfo/background/",
		Cn:    "站长背景",
		Limit: 0.3,
	},
	"1": {
		Path:  "article/articleCover/",
		Cn:    "文章封面",
		Limit: 0.3,
	},
	"2": {
		Path:  "article/articleImage/",
		Cn:    "文章图片",
		Limit: 3.0,
	},
	"3": {
		Path:  "banners/",
		Cn:    "前台首页Banners图片",
		Limit: 3.0,
	},
}

const (
	MaxAvatarMB   = 1.0  // 用户头像最大 1MB
	MaxStepFileMB = 50.0 // STEP 模型最大 50MB
)

const (
	ArticleStatusPublic  = 1
	ArticleStatusPrivate = 2
	ArticleStatusDraft   = 3
)

const (
	ArticleTypeOriginal  = 1
	ArticleTypeRepost    = 2
	ArticleTypeTranslate = 3
)
