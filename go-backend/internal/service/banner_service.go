package service

import (
	"log"
	"mime/multipart"

	"main/internal/database"
	"main/internal/model"
	"main/pkg/constant"
	"main/pkg/errors"
	"main/pkg/storage"
	"main/pkg/utils"
)

func UploadBannerImage(file *multipart.FileHeader) (string, error) {
	var count int64
	database.GetDB().Model(&model.BannerModel{}).Count(&count)
	if count > 5 {
		return "", errors.WithMessage(errors.ErrBadRequest, "最多只能传5张")
	}

	fileContentType, fileExtension, appErr := utils.ValidateImage(file, float64(constant.UploadPath["3"].Limit))
	if appErr != nil {
		return "", appErr
	}
	objectName := "banners/" + utils.GenerateUUID() + fileExtension

	path, err := storage.MinioClient.UploadFromStream(file, objectName)
	if err != nil {
		log.Println("MinIO 流式上传失败: ", err)
		return "", errors.WithMessage(errors.ErrInternalServer, "文件上传失败")
	}

	banner := model.BannerModel{
		Path:      path,
		Type:      fileContentType,
		SortOrder: int32(count) + 1,
		Size:      file.Size,
		UserId:    1,
	}

	if err := database.GetDB().Create(&banner).Error; err != nil {
		log.Println("数据库保存失败: ", err)
		return "", errors.ErrDatabaseError
	}
	return path, nil
}

func GetBannerList() ([]model.BannerModel, error) {
	var banners []model.BannerModel
	if err := database.GetDB().Order("sort_order ASC").Find(&banners).Error; err != nil {
		return nil, errors.ErrDatabaseError
	}
	return banners, nil
}

func DeleteBanner(id int64) error {
	if err := database.GetDB().Delete(&model.BannerModel{}, id).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}
