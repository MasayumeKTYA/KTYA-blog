package service

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"mime/multipart"
	"strconv"
	"strings"
	"time"

	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/internal/model/response"
	"main/pkg/constant"
	"main/pkg/errors"
	"main/pkg/storage"
	"main/pkg/utils"

	"github.com/jinzhu/copier"
	"gorm.io/gorm"
)

type ArticleWithCategory struct {
	model.ArticleModel
	CategoryName string `json:"categoryName" gorm:"column:category_name"`
}

// 列表缓存版本号 key：写操作递增版本使旧缓存整体失效
const articleListVersionKey = "article_list_ver"

func bumpArticleListVersion(ctx context.Context) {
	if err := storage.GetRedisClient().Incr(ctx, articleListVersionKey).Err(); err != nil {
		log.Println("递增文章列表缓存版本失败: ", err)
	}
}

func articleListCacheKey(version, page, pageSize int) string {
	return "article_list_v" + strconv.Itoa(version) +
		"_p" + strconv.Itoa(page) +
		"_s" + strconv.Itoa(pageSize)
}

// 查询列表文章；status 非 nil 时按状态过滤（前台传 1），nil 查全量（后台）
func ListAllArticle(ctx context.Context, params request.PageRequest, status *int16) ([]response.ArticleListResponse, int64, error) {
	var articleList []model.ArticleModel
	var count int64
	redisClient := storage.GetRedisClient()
	db := database.GetDB().Model(&model.ArticleModel{})
	if status != nil {
		db = db.Where("status = ?", *status)
	}
	if err := db.Count(&count).Error; err != nil {
		return nil, 0, errors.Wrap(err, errors.ErrDatabaseError)
	}

	// 仅前台（带 status 过滤）走缓存，后台要求实时数据
	var cacheKey string
	if status != nil {
		ver, err := redisClient.Get(ctx, articleListVersionKey).Int()
		if err != nil {
			ver = 0
		}
		cacheKey = articleListCacheKey(ver, params.Page, params.PageSize)

		respListRedis, err := redisClient.Get(ctx, cacheKey).Result()
		if err == nil {
			var cachedList []response.ArticleListResponse
			if json.Unmarshal([]byte(respListRedis), &cachedList) == nil {
				return cachedList, count, nil
			}
		}
	}

	offset := (params.Page - 1) * params.PageSize
	if err := db.Order("is_top DESC, create_time DESC").Offset(offset).Limit(params.PageSize).Find(&articleList).Error; err != nil {
		return nil, 0, errors.Wrap(err, errors.ErrDatabaseError)
	}

	curCategoryIdList := utils.ArrayMap(articleList, func(item model.ArticleModel) int64 { return item.CategoryId })
	curIdList := utils.ArrayMap(articleList, func(item model.ArticleModel) int64 { return item.Id })

	var categoryList []model.CategoryModel
	categoryMap := make(map[int64]string)
	if len(curCategoryIdList) > 0 {
		database.GetDB().Where("id IN ?", curCategoryIdList).Find(&categoryList)
		for _, val := range categoryList {
			categoryMap[val.Id] = val.CategoryName
		}
	}

	var tagList []model.TagModel
	var articleTagList []model.ArticleTagModel
	tagMap := make(map[int64][]string)
	if len(curIdList) > 0 {
		database.GetDB().Where("article_id IN ?", curIdList).Find(&articleTagList)
		tagIds := utils.ArrayMap(articleTagList, func(item model.ArticleTagModel) int64 { return item.TagId })
		if len(tagIds) > 0 {
			database.GetDB().Where("id IN ?", tagIds).Find(&tagList)
		}
	}

	tagListMap := make(map[int64]string)
	for _, t := range tagList {
		tagListMap[t.Id] = t.TagName
	}
	for _, val := range articleTagList {
		tagMap[val.ArticleId] = append(tagMap[val.ArticleId], tagListMap[val.TagId])
	}

	var respList []response.ArticleListResponse
	for _, val := range articleList {
		var resp response.ArticleListResponse
		copier.Copy(&resp, &val)
		resp.CategoryName = categoryMap[val.CategoryId]
		resp.Tags = tagMap[val.Id]
		respList = append(respList, resp)
	}

	if status != nil {
		ttl := 2*time.Hour + time.Duration(rand.Intn(600))*time.Second
		if jsonData, err := json.Marshal(respList); err == nil {
			if statusCMD := redisClient.Set(ctx, cacheKey, jsonData, ttl); statusCMD.Err() != nil {
				log.Println(statusCMD.Err())
			}
		}
	}
	return respList, count, nil
}

func GetArticleDetail(id int64) (*response.ArticleDetailResponse, error) {
	var article ArticleWithCategory
	if err := database.GetDB().Table("t_article a").
		Select("a.*,c.category_name").
		Joins("LEFT JOIN t_category c ON a.category_id = c.id").
		Where("a.id = ?", id).
		First(&article).Error; err != nil {
		return nil, errors.WithMessage(errors.ErrNotFound, "文章不存在")
	}

	var articleTagList []model.ArticleTagModel
	database.GetDB().Select("tag_id").Where("article_id = ?", article.Id).Find(&articleTagList)

	tagIDs := utils.ArrayMap(articleTagList, func(item model.ArticleTagModel) int64 {
		return item.TagId
	})

	var articleDetailTags []model.TagModel
	if len(tagIDs) > 0 {
		database.GetDB().Where("id IN ?", tagIDs).Find(&articleDetailTags)
	}

	var tagsResponse []response.TagsResponse
	utils.ConModelToRespArray(articleDetailTags, &tagsResponse)

	var preArticle, nextArticle model.ArticleModel
	database.GetDB().Where("id > ? AND status = ?", id, 1).First(&nextArticle)
	database.GetDB().Where("id < ? AND status = ?", id, 1).Last(&preArticle)

	var articleDetailResponse response.ArticleDetailResponse
	if err := copier.Copy(&articleDetailResponse, &article); err != nil {
		return nil, errors.ErrInternalServer
	}
	articleDetailResponse.Tags = tagsResponse
	articleDetailResponse.PreArticleId = preArticle.Id
	articleDetailResponse.PreArticleTitle = preArticle.ArticleTitle
	articleDetailResponse.NextArticleTitle = nextArticle.ArticleTitle
	articleDetailResponse.NextArticleId = nextArticle.Id

	return &articleDetailResponse, nil
}

// 访问文章：同一 IP 对同一文章 12 小时内只计一次，过期后再次访问继续 +1
func ViewArticle(ctx context.Context, ip string, id int64) error {
	redisClient := storage.GetRedisClient()
	viewKey := "article_view:" + strconv.FormatInt(id, 10) + ":" + ip

	// SET NX EX 原子操作：key 不存在才写入成功
	allowed, err := redisClient.SetNX(ctx, viewKey, 1, 12*time.Hour).Result()
	if err != nil {
		log.Println("文章访问去重检查失败: ", err)
		allowed = true // Redis 异常时降级为直接计数
	}
	if !allowed {
		return nil // 12 小时内已访问过
	}

	articleIp := model.ArticleIpModel{
		IpAddress: ip,
		ArticleId: id,
	}
	if err := database.GetDB().Create(&articleIp).Error; err != nil {
		return errors.Wrap(err, errors.ErrDatabaseError)
	}

	if err := database.GetDB().Model(&model.ArticleModel{}).
		Where("id = ?", id).
		UpdateColumn("visit_count", gorm.Expr("visit_count + 1")).Error; err != nil {
		return errors.Wrap(err, errors.ErrDatabaseError)
	}
	return nil
}

// 获取相关
func GetRelatedArticleList(categoryId, articleId int64) ([]response.RelatedArticleResponse, error) {
	var articleList []model.ArticleModel
	if err := database.GetDB().Where("category_id = ? AND id != ? AND status = ?", categoryId, articleId, 1).
		Limit(5).
		Find(&articleList).Error; err != nil {
		return nil, errors.Wrap(err, errors.ErrDatabaseError)
	}

	var articleRelateList []response.RelatedArticleResponse
	copier.Copy(&articleRelateList, &articleList)
	return articleRelateList, nil
}

// 获取推进
func ListRecommendArticle() ([]response.ArticleRecommendResponse, error) {
	var articles []model.ArticleModel
	if err := database.GetDB().Where("status = ? AND is_top = ?", 1, 1).Limit(3).Find(&articles).Error; err != nil {
		return nil, errors.Wrap(err, errors.ErrDatabaseError)
	}

	var recommendList []response.ArticleRecommendResponse
	copier.Copy(&recommendList, &articles)
	return recommendList, nil
}

// 随机获取
func ListRandomArticle() ([]response.ArticleRandomResponse, error) {
	var articles []model.ArticleModel
	if err := database.GetDB().Where("status = ?", 1).Order("RAND()").Limit(5).Find(&articles).Error; err != nil {
		return nil, errors.Wrap(err, errors.ErrDatabaseError)
	}

	var randomList []response.ArticleRandomResponse
	copier.Copy(&randomList, &articles)
	return randomList, nil
}

// 搜索文章
func SearchArticleByContent(content string) ([]response.ArticleListSearch, error) {
	var articleList []model.ArticleModel
	if err := database.GetDB().Select("id,article_title").
		Where("article_title LIKE ?", "%"+content+"%").
		Find(&articleList).Error; err != nil {
		return nil, errors.Wrap(err, errors.ErrDatabaseError)
	}
	var arcileRes []response.ArticleListSearch
	copier.Copy(&arcileRes, &articleList)
	return arcileRes, nil
}

// 更新置顶状态
func UpdateArticleIsTopAndStatus(ctx context.Context, req request.ArticleTopRequest) error {
	if err := database.GetDB().Model(&model.ArticleModel{}).
		Where("id = ?", req.Id).
		Updates(map[string]any{
			"is_top": req.IsTop,
			"status": req.Status,
		}).
		Error; err != nil {
		return errors.Wrap(err, errors.ErrDatabaseError)
	}
	bumpArticleListVersion(ctx)
	return nil
}

// uploadArticleFile 校验图片后上传文章相关文件到 MinIO
func uploadArticleFile(file *multipart.FileHeader, prefix string, maxMB float64) (string, error) {
	_, fileExtension, appErr := utils.ValidateImage(file, maxMB)
	if appErr != nil {
		return "", appErr
	}
	objectName := prefix + utils.GenerateUUID() + fileExtension

	path, err := storage.MinioClient.UploadFromStream(file, objectName)
	if err != nil {
		log.Println("MinIO 流式上传失败: ", err)
		return "", errors.WithMessage(errors.ErrInternalServer, "文件上传失败")
	}
	return path, nil
}

func UploadArticleCover(file *multipart.FileHeader) (string, error) {
	return uploadArticleFile(file, "article/articleCover/", float64(constant.UploadPath["1"].Limit))
}

func UploadArticleImage(file *multipart.FileHeader) (string, error) {
	return uploadArticleFile(file, "article/articleImage/", float64(constant.UploadPath["2"].Limit))
}

func DeleteArticleCover(articleCoverUrl string) error {
	if parts := strings.Split(articleCoverUrl, "file/"); len(parts) > 1 {
		if err := storage.MinioClient.DeleteFile(parts[1]); err != nil {
			return errors.Wrap(err, errors.ErrInternalServer)
		}
	}
	return nil
}

func Publish(ctx context.Context, req request.ArticleRequest) error {
	var article model.ArticleModel
	copier.Copy(&article, &req)

	err := database.Transaction(func(tx *gorm.DB) error {
		if req.Id == 0 {
			if err := tx.Create(&article).Error; err != nil {
				return err
			}
		} else {
			if err := tx.Updates(&article).Error; err != nil {
				return err
			}
			if err := tx.Where("article_id = ?", req.Id).Delete(&model.ArticleTagModel{}).Error; err != nil {
				return err
			}
		}

		var articleTagList []model.ArticleTagModel
		for _, tagId := range req.TagId {
			articleTagList = append(articleTagList, model.ArticleTagModel{
				TagId:     tagId,
				ArticleId: article.Id,
			})
		}

		if len(articleTagList) > 0 {
			if err := tx.Create(&articleTagList).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return errors.Wrap(err, errors.ErrDatabaseError)
	}

	bumpArticleListVersion(ctx)
	return nil
}

// 删除文章
func DeleteArticle(ctx context.Context, ids []int64) error {
	var articles []model.ArticleModel
	if err := database.GetDB().Where("id IN ?", ids).Find(&articles).Error; err != nil {
		return errors.Wrap(err, errors.ErrDatabaseError)
	}

	var objectsToDelete []string
	for _, article := range articles {
		if parts := strings.Split(article.ArticleCover, "file/"); len(parts) > 1 {
			objectsToDelete = append(objectsToDelete, parts[1])
		}
	}

	var articleTagList []model.ArticleTagModel
	database.GetDB().Where("article_id IN ?", ids).Find(&articleTagList)
	articleTagIds := utils.ArrayMap(articleTagList, func(item model.ArticleTagModel) int64 { return item.Id })

	err := database.Transaction(func(tx *gorm.DB) error {
		if len(articleTagIds) > 0 {
			if err := tx.Where("id IN ?", articleTagIds).Delete(&model.ArticleTagModel{}).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("id IN ?", ids).Delete(&model.ArticleModel{}).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return errors.Wrap(err, errors.ErrDatabaseError)
	}

	// 数据库删除成功后再清理对象存储，失败仅记录日志，不影响接口结果
	for _, object := range objectsToDelete {
		if err := storage.MinioClient.DeleteFile(object); err != nil {
			log.Printf("文件删除失败: %s, Error: %v", object, err)
		}
	}

	bumpArticleListVersion(ctx)
	return nil
}

func ListTimeLine() ([]response.TimeLineResponse, error) {
	var articles []model.ArticleModel
	if err := database.GetDB().Where("status = ?", 1).Order("create_time DESC").Find(&articles).Error; err != nil {
		return nil, errors.Wrap(err, errors.ErrDatabaseError)
	}

	var timeLineList []response.TimeLineResponse
	copier.Copy(&timeLineList, &articles)
	return timeLineList, nil
}

//文件上传

func UploadSTEPFile(file *multipart.FileHeader) (string, error) {
	fileExtension, appErr := utils.ValidateStep(file, constant.MaxStepFileMB)
	if appErr != nil {
		return "", appErr
	}
	objectName := "article/stepFile/" + utils.GenerateUUID() + fileExtension

	path, err := storage.MinioClient.UploadFromStream(file, objectName)
	if err != nil {
		log.Println("MinIO 流式上传失败: ", err)
		return "", errors.WithMessage(errors.ErrInternalServer, "文件上传失败")
	}
	return path, nil
}
