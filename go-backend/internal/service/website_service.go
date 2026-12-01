package service

import (
	"mime/multipart"

	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/pkg/constant"
	"main/pkg/errors"
	"main/pkg/storage"
	"main/pkg/utils"
)

func GetWebsiteInfo() (*model.WebsiteInfoModel, error) {
	var website model.WebsiteInfoModel
	if err := database.GetDB().First(&website).Error; err != nil {
		return nil, errors.WithMessage(errors.ErrNotFound, "站点信息不存在")
	}
	return &website, nil
}

// uploadWebsiteFileAndUpdateColumn 上传文件到 MinIO 并更新站点信息对应字段
func uploadWebsiteFileAndUpdateColumn(file *multipart.FileHeader, column string) (string, error) {
	_, fileExtension, appErr := utils.ValidateImage(file, float64(constant.UploadPath["0"].Limit))
	if appErr != nil {
		return "", appErr
	}
	objectName := constant.UploadPath["0"].Path + utils.GenerateUUID() + fileExtension

	path, err := storage.MinioClient.UploadFromStream(file, objectName)
	if err != nil {
		return "", errors.WithMessage(errors.ErrInternalServer, "文件上传失败")
	}

	var websiteMaster model.WebsiteInfoModel
	if err := database.GetDB().First(&websiteMaster).Error; err != nil {
		return "", errors.WithMessage(errors.ErrNotFound, "站点信息不存在")
	}
	if err := database.GetDB().Model(&websiteMaster).Update(column, path).Error; err != nil {
		return "", errors.Wrap(err, errors.ErrDatabaseError)
	}
	return path, nil
}

func UploadWbBackground(file *multipart.FileHeader) (string, error) {
	return uploadWebsiteFileAndUpdateColumn(file, "webmaster_profile_background")
}

func UploadAvatar(file *multipart.FileHeader) (string, error) {
	return uploadWebsiteFileAndUpdateColumn(file, "webmaster_avatar")
}

// 更新网站信息
func UpdateWebsiteInfo(req request.WebsiteInfo) error {
	if err := database.GetDB().Model(&model.WebsiteInfoModel{}).
		Where("id = ?", req.Id).
		Updates(req).
		Error; err != nil {
		return errors.Wrap(err, errors.ErrDatabaseError)
	}
	return nil
}
