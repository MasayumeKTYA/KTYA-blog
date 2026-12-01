package router

import (
	"main/internal/controller"
	"main/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Setup(engine *gin.Engine) {
	engine.Use(middleware.Recovery())
	engine.Use(middleware.RequestID())

	engine.GET("/healthz", controller.Healthz)
	engine.GET("/readyz", controller.Readyz)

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

// authGroup 仅校验登录，供前台用户接口使用
func authGroup(rg *gin.RouterGroup, path string) *gin.RouterGroup {
	g := rg.Group(path)
	g.Use(middleware.AuthRequired())
	return g
}

// adminGroup 校验登录 + 后台角色白名单
func adminGroup(rg *gin.RouterGroup, path string) *gin.RouterGroup {
	g := rg.Group(path)
	g.Use(middleware.AuthRequired(), middleware.AdminRequired())
	return g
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

	articleAdmin := adminGroup(rg, "/article")
	{
		articleAdmin.POST("/publish", controller.Publish)
		articleAdmin.POST("/upload/articleCover", controller.UploadArticleCover)
		articleAdmin.POST("/upload/articleImage", controller.UploadArticleImage)
		articleAdmin.GET("/delete/articleCover", controller.DeleteArticleCover)
		articleAdmin.POST("/back/list", controller.ListArticle)
		articleAdmin.GET("/back/update/status", controller.UpdateArticleStatus)
		articleAdmin.POST("/back/update/isTopAndStatus", controller.UpdateArticleIsTopAndStatus)
		articleAdmin.GET("/back/echo/:id", controller.GetArticleEcho)
		articleAdmin.DELETE("/back/delete", controller.DeleteArticle)
		articleAdmin.POST("/upload/stepFile", controller.STEPFileUpload)
	}
}

func setupCategoryRoutes(rg *gin.RouterGroup) {
	category := rg.Group("/category")
	{
		category.GET("/list", controller.GetCategoryListAll)
	}

	categoryAdmin := adminGroup(rg, "/category")
	{
		categoryAdmin.PUT("", controller.AddCategory)
		categoryAdmin.POST("/back/list", controller.CategoryList)
		categoryAdmin.GET("/back/get/:id", controller.GetCategoryById)
		categoryAdmin.PUT("/back/add", controller.AddCategory)
		categoryAdmin.POST("/back/update", controller.UpdateCategory)
		categoryAdmin.DELETE("/back/delete", controller.DeleteCategory)
	}
}

func setupTagRoutes(rg *gin.RouterGroup) {
	tag := rg.Group("/tag")
	{
		tag.GET("/list", controller.GetTagListAll)
	}

	tagAdmin := adminGroup(rg, "/tag")
	{
		tagAdmin.PUT("", controller.AddTag)
		tagAdmin.POST("/back/list", controller.GetTagsList)
		tagAdmin.GET("/back/get/:id", controller.GetTagById)
		tagAdmin.PUT("/back/add", controller.AddTag)
		tagAdmin.POST("/back/update", controller.UpdateTag)
		tagAdmin.DELETE("/back/delete", controller.DeleteTag)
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

	// 前台登录用户可访问
	userAuth := authGroup(rg, "/user")
	{
		userAuth.GET("/auth/info", controller.GetInfo)
		userAuth.POST("/info/update", controller.SetUserPwd)
		userAuth.POST("/update", controller.UpdateUserFront)
		userAuth.POST("/auth/upload/avatar", controller.UploadUserAvatar)
		userAuth.GET("/role/user/list", controller.GetRoleUserList)
	}

	// 后台管理接口
	userAdmin := adminGroup(rg, "/user")
	{
		userAdmin.GET("/list", controller.GetAccountList)
		userAdmin.GET("/details/:id", controller.GetUserDetail)
		userAdmin.DELETE("/delete", controller.DeleteUser)
		userAdmin.POST("/back/update", controller.UpdateUserBack)
		userAdmin.POST("/back/add", controller.CreateUserBack)
		userAdmin.GET("/back/userRoles/:id", controller.GetUserRolesList)
	}
}

func setupRoleRoutes(rg *gin.RouterGroup) {
	roleAdmin := adminGroup(rg, "/role")
	{
		roleAdmin.POST("/list", controller.GetRoleList)
		roleAdmin.POST("", controller.AddRole)
		roleAdmin.GET("/:id", controller.GetRoleById)
		roleAdmin.PUT("", controller.UpdateRole)
		roleAdmin.DELETE("/:id", controller.DeleteRole)
	}
}

func setupBannerRoutes(rg *gin.RouterGroup) {
	banner := rg.Group("/banners")
	{
		banner.GET("/list", controller.GetBannerList)
	}

	bannerAdmin := adminGroup(rg, "/banners")
	{
		bannerAdmin.GET("/back/list", controller.GetBannerList)
		bannerAdmin.DELETE("/:id", controller.DeleteBanners)
		bannerAdmin.POST("/upload/banner", controller.UploadBannerImage)
		bannerAdmin.PUT("/update/sort/order", controller.UpdateSortOrder)
	}
}

func setupMenuRoutes(rg *gin.RouterGroup) {
	menu := rg.Group("/menu")
	{
		menu.GET("/list/:typeId", controller.GetMenuList)
	}

	menuAdmin := adminGroup(rg, "/menu")
	{
		menuAdmin.POST("", controller.AddMenu)
		menuAdmin.GET("/:id", controller.GetByIdMenu)
		menuAdmin.PUT("", controller.UpdateMenu)
		menuAdmin.DELETE("/:id", controller.DeleteMenu)
	}
}

func setupWebsiteRoutes(rg *gin.RouterGroup) {
	website := rg.Group("/websiteInfo")
	{
		website.GET("", controller.SelectWebsiteInfo)
		website.GET("/front", controller.SelectWebsiteInfo)
	}

	websiteAdmin := adminGroup(rg, "/websiteInfo")
	{
		websiteAdmin.POST("/upload/background", controller.UploadWbBackground)
		websiteAdmin.POST("/webInfo", controller.UpdateWebsiteInfo)
		websiteAdmin.POST("/upload/avatar", controller.UploadAvatar)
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
