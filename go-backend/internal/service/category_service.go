package service

import (
	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/internal/model/response"
	"main/pkg/errors"

	"github.com/jinzhu/copier"
)

type CategoryDO struct {
	model.CategoryModel
	ArticleCount int64 `json:"articleCount" gorm:"column:article_count"`
}

func GetCategoryPage(req request.CategoryListRequest) ([]response.CategoryResponse, int64, error) {
	var categoryList []CategoryDO
	var count int64

	db := database.GetDB().Table("t_category as c").
		Select("c.*, COUNT(a.id) as article_count").
		Joins("LEFT JOIN t_article a ON c.id = a.category_id")

	if req.StartTime != "" && req.EndTime != "" {
		db = db.Where("c.create_time BETWEEN ? AND ?", req.StartTime, req.EndTime)
	}

	if req.CategoryName != nil {
		db = db.Where("c.category_name LIKE ?", "%"+*req.CategoryName+"%")
	}

	db = db.Group("c.id, c.category_name")

	db.Count(&count)

	offset := (req.Page - 1) * req.PageSize
	if err := db.Offset(offset).Limit(req.PageSize).Find(&categoryList).Error; err != nil {
		return nil, 0, errors.ErrDatabaseError
	}

	var respList []response.CategoryResponse
	copier.Copy(&respList, &categoryList)
	return respList, count, nil
}

func GetCategoryListAll() ([]model.CategoryModel, error) {
	var categoryList []model.CategoryModel
	if err := database.GetDB().Find(&categoryList).Error; err != nil {
		return nil, errors.ErrDatabaseError
	}
	return categoryList, nil
}

func AddCategory(req request.CategoryRequest) error {
	category := model.CategoryModel{
		CategoryName: req.CategoryName,
	}
	if err := database.GetDB().Create(&category).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func GetCategoryById(id int64) (*model.CategoryModel, error) {
	var category model.CategoryModel
	if err := database.GetDB().Where("id = ?", id).First(&category).Error; err != nil {
		return nil, errors.ErrNotFound
	}
	return &category, nil
}

func UpdateCategory(req request.CategoryRequest) error {
	category := model.CategoryModel{
		Id:           req.Id,
		CategoryName: req.CategoryName,
	}
	if err := database.GetDB().Updates(&category).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func DeleteCategory(ids []int64) error {
	// 分类下还有文章时不允许删除
	var articleCount int64
	if err := database.GetDB().Model(&model.ArticleModel{}).
		Where("category_id IN ?", ids).
		Count(&articleCount).Error; err != nil {
		return errors.ErrDatabaseError
	}
	if articleCount > 0 {
		return errors.WithMessage(errors.ErrForbidden, "分类下存在文章，无法删除")
	}

	if err := database.GetDB().Delete(&model.CategoryModel{}, ids).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}
