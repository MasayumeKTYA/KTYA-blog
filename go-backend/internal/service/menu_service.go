package service

import (
	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/internal/model/response"
	"main/pkg/errors"

	"github.com/jinzhu/copier"
	"gorm.io/gorm"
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

// DeleteMenu 递归删除菜单及其子菜单，并清理角色-菜单关联
func DeleteMenu(id int64) error {
	err := database.Transaction(func(tx *gorm.DB) error {
		ids := []int64{id}
		frontier := []int64{id}

		// 逐层收集子孙菜单 id
		for len(frontier) > 0 {
			var children []int64
			if err := tx.Model(&model.MenuModel{}).
				Where("parent_id IN ?", frontier).
				Pluck("id", &children).Error; err != nil {
				return err
			}
			if len(children) == 0 {
				break
			}
			ids = append(ids, children...)
			frontier = children
		}

		if err := tx.Where("id IN ?", ids).Delete(&model.MenuModel{}).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM sys_role_menu WHERE menu_id IN ?", ids).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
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
