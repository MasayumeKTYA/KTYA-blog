package service

import (
	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/pkg/errors"
)

type TagDO struct {
	model.TagModel
	ArticleCount int64 `json:"articleCount" gorm:"column:article_count"`
}

func GetTagPage(req request.TagListRequest) ([]TagDO, int64, error) {
	var tagList []TagDO
	var count int64

	db := database.GetDB().Table("t_tag as t").
		Select("t.*, COUNT(a.id) as article_count").
		Joins("LEFT JOIN t_article_tag a ON t.id = a.tag_id")

	if req.TagName != nil {
		db = db.Where("t.tag_name LIKE ?", "%"+*req.TagName+"%")
	}

	if req.StartTime != "" && req.EndTime != "" {
		db = db.Where("t.create_time BETWEEN ? AND ?", req.StartTime, req.EndTime)
	}

	db = db.Group("t.id, t.tag_name")

	db.Count(&count)

	offset := (req.Page - 1) * req.PageSize
	if err := db.Offset(offset).Limit(req.PageSize).Find(&tagList).Error; err != nil {
		return nil, 0, errors.ErrDatabaseError
	}
	return tagList, count, nil
}

func GetTagListAll() ([]model.TagModel, error) {
	var tags []model.TagModel
	if err := database.GetDB().Find(&tags).Error; err != nil {
		return nil, errors.ErrDatabaseError
	}
	return tags, nil
}

func AddTag(req request.TagRequest) error {
	tag := model.TagModel{
		TagName: req.TagName,
	}
	if err := database.GetDB().Create(&tag).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func GetTagById(id int64) (*model.TagModel, error) {
	var tag model.TagModel
	if err := database.GetDB().Where("id = ?", id).First(&tag).Error; err != nil {
		return nil, errors.ErrNotFound
	}
	return &tag, nil
}

func UpdateTag(req request.TagRequest) error {
	tag := model.TagModel{
		Id:      req.Id,
		TagName: req.TagName,
	}
	if err := database.GetDB().Updates(&tag).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func DeleteTag(ids []int64) error {
	// 标签下还有文章时不允许删除
	var articleCount int64
	if err := database.GetDB().Model(&model.ArticleTagModel{}).
		Where("tag_id IN ?", ids).
		Count(&articleCount).Error; err != nil {
		return errors.ErrDatabaseError
	}
	if articleCount > 0 {
		return errors.WithMessage(errors.ErrForbidden, "标签下存在文章，无法删除")
	}

	if err := database.GetDB().Delete(&model.TagModel{}, ids).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}
