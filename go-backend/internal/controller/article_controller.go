package controller

import (
	"strconv"

	"main/internal/middleware"
	"main/internal/model/request"
	"main/internal/service"
	"main/pkg/response"

	"github.com/gin-gonic/gin"
)

func ListAllArticle(ctx *gin.Context) {
	var params request.PageRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	params.Normalize()
	published := int16(1)
	list, total, err := service.ListAllArticle(ctx.Request.Context(), params, &published)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.SuccessPage(ctx, list, total, params.Page, params.PageSize)
}

func ArticleDetail(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的文章ID")
		return
	}

	data, err := service.GetArticleDetail(id)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func ViewArticle(ctx *gin.Context) {
	ip := ctx.ClientIP()
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的文章ID")
		return
	}

	if err := service.ViewArticle(ctx.Request.Context(), ip, id); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func RelatedArticleList(ctx *gin.Context) {
	categoryIdStr := ctx.Param("categoryId")
	categoryId, err := strconv.ParseInt(categoryIdStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的分类ID")
		return
	}

	articleIdStr := ctx.Param("articleId")
	articleId, err := strconv.ParseInt(articleIdStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的文章ID")
		return
	}

	data, err := service.GetRelatedArticleList(categoryId, articleId)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func ListRecommendArticle(ctx *gin.Context) {
	data, err := service.ListRecommendArticle()
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func ListRandomArticle(ctx *gin.Context) {
	data, err := service.ListRandomArticle()
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func ListHotArticle(ctx *gin.Context) {
	response.Success(ctx, []int{})
}

func SearchArticleByContent(ctx *gin.Context) {
	content := ctx.Query("content")
	if content == "" {
		response.BadRequest(ctx, "缺少参数")
		return
	}
	res, err := service.SearchArticleByContent(content)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, res)
}

func InitSearchByTitle(ctx *gin.Context) {
	response.Success(ctx, []int{})
}

func ListTimeLine(ctx *gin.Context) {
	data, err := service.ListTimeLine()
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func ListCategoryArticle(ctx *gin.Context) {
	typeIdStr := ctx.Param("typeId")
	typeId, err := strconv.ParseInt(typeIdStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的类型ID")
		return
	}

	var params request.CategoryArticleRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	response.Success(ctx, map[string]interface{}{
		"typeId": typeId,
		"type":   params.Type,
	})
}

func UploadArticleCover(ctx *gin.Context) {
	file, err := ctx.FormFile("articleCover")
	if err != nil {
		response.BadRequest(ctx, "文件上传失败")
		return
	}

	path, err := service.UploadArticleCover(file)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, path)
}

func UploadArticleImage(ctx *gin.Context) {
	file, err := ctx.FormFile("articleImage")
	if err != nil {
		response.BadRequest(ctx, "文件上传失败")
		return
	}

	path, err := service.UploadArticleImage(file)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, path)
}

func DeleteArticleCover(ctx *gin.Context) {
	articleCoverUrl := ctx.Query("articleCoverUrl")
	if articleCoverUrl == "" {
		response.BadRequest(ctx, "缺少参数")
		return
	}

	if err := service.DeleteArticleCover(articleCoverUrl); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func Publish(ctx *gin.Context) {
	var req request.ArticleRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	req.UserId = middleware.GetUserID(ctx)

	if err := service.Publish(ctx.Request.Context(), req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func ListArticle(ctx *gin.Context) {
	var params request.PageRequest
	if err := ctx.ShouldBindQuery(&params); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	params.Normalize()
	// 后台列表：status 传 nil 查询全量，不缓存
	list, total, err := service.ListAllArticle(ctx.Request.Context(), params, nil)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.SuccessPage(ctx, list, total, params.Page, params.PageSize)
}

func UpdateArticleStatus(ctx *gin.Context) {
	var req request.ArticleStatusRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}

	response.Success(ctx, nil)
}

// 设置置顶与状态
func UpdateArticleIsTopAndStatus(ctx *gin.Context) {
	var req request.ArticleTopRequest
	if err := ctx.ShouldBind(&req); err != nil {
		response.BadRequest(ctx, "参数错误: "+err.Error())
		return
	}
	if err := service.UpdateArticleIsTopAndStatus(ctx.Request.Context(), req); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

func GetArticleEcho(ctx *gin.Context) {
	idStr := ctx.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.BadRequest(ctx, "无效的文章ID")
		return
	}

	data, err := service.GetArticleDetail(id)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, data)
}

func DeleteArticle(ctx *gin.Context) {
	var ids []int64
	if err := ctx.ShouldBind(&ids); err != nil {
		response.BadRequest(ctx, "参数错误")
		return
	}

	if err := service.DeleteArticle(ctx.Request.Context(), ids); err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, nil)
}

// 3d文件上传
func STEPFileUpload(ctx *gin.Context) {
	file, err := ctx.FormFile("file")
	if err != nil {
		response.BadRequest(ctx, "文件上传失败")
		return
	}

	path, err := service.UploadSTEPFile(file)
	if err != nil {
		response.Error(ctx, err)
		return
	}
	response.Success(ctx, path)
}
