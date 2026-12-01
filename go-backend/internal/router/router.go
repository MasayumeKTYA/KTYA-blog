package router

import (
	"main/internal/controller"
	"main/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(engine *gin.Engine) {
	engine.Use(middleware.Recovery())
	engine.Use(middleware.RequestID())

	api := engine.Group("/api")
	{
		setupArticleRoutes(api)
		setupCategoryRoutes(api)
		setupTagRoutes(api)
		setupUserRoutes(api)
		setupBannerRoutes(api)
		setupMenuRoutes(api)
		setupWebsiteRoutes(api)
		setupSystemRoutes(api)
		setupIpRoutes(api)
		setupRoleRoutes(api)
	}
}

func setupArticleRoutes(rg *gin.RouterGroup) {
	article := rg.Group("/article")
	{
		article.GET("/search/init/title", controller.InitSearchByTitle)
		article.GET("/search/by/content", controller.SearchArticleByContent)
		article.GET("/hot", controller.ListHotArticle)
		article.GET("/list", controller.ListAllArticle)
		article.GET("/recommend", controller.ListRecommendArticle)
		article.GET("/random", controller.ListRandomArticle)
		article.GET("/detail/:id", controller.ArticleDetail)
		article.GET("/view/:id", controller.ViewArticle)
		article.GET("/related/:categoryId/:articleId", controller.RelatedArticleList)
		article.GET("/timeline", controller.ListTimeLine)
		article.GET("/where/list/:typeId", controller.ListCategoryArticle)
	}

	articleAuth := rg.Group("/article")
	articleAuth.Use(middleware.AuthRequired())
	{
		articleAuth.POST("/publish", controller.Publish)
		articleAuth.POST("/upload/articleCover", controller.UploadArticleCover)
		articleAuth.POST("/upload/articleImage", controller.UploadArticleImage)
		articleAuth.GET("/delete/articleCover", controller.DeleteArticleCover)
		articleAuth.POST("/back/list", controller.ListArticle)
		articleAuth.GET("/back/update/status", controller.UpdateArticleStatus)
		articleAuth.POST("/back/update/isTopAndStatus", controller.UpdateArticleIsTopAndStatus)
		articleAuth.GET("/back/echo/:id", controller.GetArticleEcho)
		articleAuth.DELETE("/back/delete", controller.DeleteArticle)
		articleAuth.POST("/upload/stepFile", controller.STEPFileUpload)
	}
}

func setupCategoryRoutes(rg *gin.RouterGroup) {
	category := rg.Group("/category")
	{
		category.GET("/list", controller.GetCategoryListAll)
		category.PUT("", controller.AddCategory)
	}

	categoryAuth := rg.Group("/category")
	categoryAuth.Use(middleware.AuthRequired())
	{
		categoryAuth.POST("/back/list", controller.CategoryList)
		categoryAuth.GET("/back/get/:id", controller.GetCategoryById)
		categoryAuth.PUT("/back/add", controller.AddCategory)
		categoryAuth.POST("/back/update", controller.UpdateCategory)
		categoryAuth.DELETE("/back/delete", controller.DeleteCategory)
	}
}

func setupTagRoutes(rg *gin.RouterGroup) {
	tag := rg.Group("/tag")
	{
		tag.GET("/list", controller.GetTagListAll)
		tag.PUT("", controller.AddTag)
	}

	tagAuth := rg.Group("/tag")
	tagAuth.Use(middleware.AuthRequired())
	{
		tagAuth.POST("/back/list", controller.GetTagsList)
		tagAuth.GET("/back/get/:id", controller.GetTagById)
		tagAuth.PUT("/back/add", controller.AddTag)
		tagAuth.POST("/back/update", controller.UpdateTag)
		tagAuth.DELETE("/back/delete", controller.DeleteTag)
	}
}

func setupUserRoutes(rg *gin.RouterGroup) {
	user := rg.Group("/user")
	{
		user.POST("/login", controller.Login)
		user.POST("/back/login", controller.LoginBack)
		user.POST("/email/code", controller.SendEmailCode)
		user.POST("/register", controller.Register)
	}

	userAuth := rg.Group("/user")
	userAuth.Use(middleware.AuthRequired())
	{
		userAuth.GET("/auth/info", controller.GetInfo)
		userAuth.GET("/list", controller.GetAccountList)
		userAuth.GET("/details/:id", controller.GetUserDetail)
		userAuth.POST("/info/update", controller.SetUserPwd)
		userAuth.DELETE("/delete", controller.DeleteUser)
		userAuth.POST("/update", controller.UpdateUserFront)
		userAuth.POST("/auth/upload/avatar", controller.UploadUserAvatar)
		userAuth.GET("/role/user/list", controller.GetRoleUserList)
		userAuth.POST("/back/update", controller.UpdateUserBack)
		userAuth.POST("/back/add", controller.CreateUserBack)
		userAuth.GET("/back/userRoles/:id", controller.GetUserRolesList)
	}
}
func setupRoleRoutes(rg *gin.RouterGroup) {

	roleAuth := rg.Group("/role")
	roleAuth.Use(middleware.AuthRequired())
	{
		roleAuth.POST("/list", controller.GetRoleList)
		roleAuth.POST("", controller.AddRole)
		roleAuth.GET("/:id", controller.GetRoleById)
		roleAuth.PUT("", controller.UpdateRole)
		roleAuth.DELETE("/:id", controller.DeleteRole)
	}
}
func setupBannerRoutes(rg *gin.RouterGroup) {
	banner := rg.Group("/banners")
	{
		banner.GET("/list", controller.GetBannerList)
	}

	bannerAuth := rg.Group("/banners")
	bannerAuth.Use(middleware.AuthRequired())
	{
		bannerAuth.GET("/back/list", controller.GetBannerList)
		bannerAuth.DELETE("/:id", controller.DeleteBanners)
		bannerAuth.POST("/upload/banner", controller.UploadBannerImage)
		bannerAuth.PUT("/update/sort/order", controller.UpdateSortOrder)
	}
}

func setupMenuRoutes(rg *gin.RouterGroup) {
	menu := rg.Group("/menu")
	{
		menu.GET("/list/:typeId", controller.GetMenuList)
	}

	menuAuth := rg.Group("/menu")
	menuAuth.Use(middleware.AuthRequired())
	{
		menuAuth.POST("", controller.AddMenu)
		menuAuth.GET("/:id", controller.GetByIdMenu)
		menuAuth.PUT("", controller.UpdateMenu)
		menuAuth.DELETE("/:id", controller.DeleteMenu)
	}
}

func setupWebsiteRoutes(rg *gin.RouterGroup) {
	website := rg.Group("/websiteInfo")
	{
		website.GET("", controller.SelectWebsiteInfo)
		website.GET("/front", controller.SelectWebsiteInfo)
	}

	websiteAuth := rg.Group("/websiteInfo")
	websiteAuth.Use(middleware.AuthRequired())
	{
		websiteAuth.POST("/upload/background", controller.UploadWbBackground)
		websiteAuth.POST("/webInfo", controller.UpdateWebsiteInfo)
		websiteAuth.POST("/upload/avatar", controller.UploadAvatar)
	}
}

func setupSystemRoutes(rg *gin.RouterGroup) {
	sys := rg.Group("/sys")
	{
		sys.GET("", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{
				"code":    200,
				"message": "success",
				"data": gin.H{
					"version": "2.0",
					"name":    "ktya-blog",
				},
			})
		})
	}
}

func setupIpRoutes(rg *gin.RouterGroup) {
	ip := rg.Group("/ip")
	{
		ip.GET("/add", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{
				"code":    200,
				"message": "success",
			})
		})
		ip.POST("/list", func(ctx *gin.Context) {
			ctx.JSON(200, gin.H{
				"code":    200,
				"message": "success",
				"data":    []any{},
			})
		})
	}
}
