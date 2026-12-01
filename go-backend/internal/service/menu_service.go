package service

import (
	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/internal/model/response"
	"main/pkg/errors"

	"github.com/jinzhu/copier"
)

func GetMenuList() ([]response.MenuResponse, error) {
	var menuList []model.MenuModel
	if err := database.GetDB().Order("order_num ASC").Find(&menuList).Error; err != nil {
		return nil, errors.ErrDatabaseError
	}

	var respList []response.MenuResponse
	for i := range len(menuList) {
		var resp response.MenuResponse
		copier.Copy(&resp, &menuList[i])
		resp.HideInMenu = menuList[i].HideInMenu == 1
		resp.KeepAlive = menuList[i].KeepAlive == 1
		resp.IsDisable = menuList[i].IsDisable == 0
		respList = append(respList, resp)
	}
	return respList, nil
}

func AddMenu(req request.MenuRequest) error {
	var menuModel model.MenuModel
	copier.Copy(&menuModel, &req)

	if err := database.GetDB().Create(&menuModel).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func UpdateMenu(req request.MenuRequest) error {
	var menuModel model.MenuModel
	copier.Copy(&menuModel, &req)

	if err := database.GetDB().Updates(&menuModel).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func DeleteMenu(id int64) error {
	if err := database.GetDB().Delete(&model.MenuModel{}, id).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func GetMenuById(id int64) (*model.MenuModel, error) {
	var menuModel model.MenuModel
	if err := database.GetDB().First(&menuModel, id).Error; err != nil {
		return nil, errors.ErrNotFound
	}
	return &menuModel, nil
}
