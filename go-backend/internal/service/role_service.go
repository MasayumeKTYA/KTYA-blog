package service

import (
	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/pkg/errors"

	"github.com/jinzhu/copier"
	"gorm.io/gorm"
)

// paginate 通用分页作用域，可被所有列表查询复用
func paginate(r *request.PageRequest) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(r.Offset()).Limit(r.PageSize)
	}
}

// filter 按请求条件构建查询（推荐用 Scope 组合条件，避免拼接 SQL 字符串）
func filterRole(req request.RoleListRequest) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if req.RoleName != "" {
			db = db.Where("role_name LIKE ?", "%"+req.RoleName+"%")
		}
		if req.RoleString != "" {
			db = db.Where("role_key LIKE ?", "%"+req.RoleString+"%")
		}
		if req.Status != 0 {
			db = db.Where("status = ?", req.Status)
		}
		if req.CreateStartTime != "" {
			db = db.Where("create_time >= ?", req.CreateStartTime)
		}
		if req.CreateEndTime != "" {
			db = db.Where("create_time <= ?", req.CreateEndTime)
		}
		return db
	}
}

func GetRoleList(req request.RoleListRequest) ([]model.RoleModel, int64, error) {
	db := database.GetDB().Model(&model.RoleModel{}).Scopes(filterRole(req))

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var roles []model.RoleModel
	if err := db.Order("id DESC").Scopes(paginate(&req.PageRequest)).Find(&roles).Error; err != nil {
		return nil, 0, err
	}
	return roles, total, nil
}

func GetRoleById(id int64) (*model.RoleModel, error) {
	var role model.RoleModel
	if err := database.GetDB().Where("id = ?", id).First(&role).Error; err != nil {
		return nil, errors.ErrNotFound
	}
	return &role, nil
}

func AddRole(req request.RoleRequest) error {
	// role_key 唯一性校验
	var count int64
	if err := database.GetDB().Model(&model.RoleModel{}).
		Where("role_key = ?", req.RoleKey).
		Count(&count).Error; err != nil {
		return errors.ErrDatabaseError
	}
	if count > 0 {
		return errors.WithMessage(errors.ErrBadRequest, "角色权限字符已存在")
	}

	var role model.RoleModel
	if err := copier.Copy(&role, &req); err != nil {
		return errors.ErrDatabaseError
	}
	if err := database.GetDB().Create(&role).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func UpdateRole(req request.RoleRequest) error {
	var role model.RoleModel
	if err := database.GetDB().Where("id = ?", req.ID).First(&role).Error; err != nil {
		return errors.ErrNotFound
	}
	// 内置角色的 role_key 不允许修改，避免绕过后台鉴权白名单
	if isBuiltinRoleKey(role.RoleKey) && req.RoleKey != role.RoleKey {
		return errors.WithMessage(errors.ErrBadRequest, "内置角色不允许修改角色标识")
	}

	// role_key 唯一性校验（排除自身）
	var count int64
	if err := database.GetDB().Model(&model.RoleModel{}).
		Where("role_key = ? AND id != ?", req.RoleKey, req.ID).
		Count(&count).Error; err != nil {
		return errors.ErrDatabaseError
	}
	if count > 0 {
		return errors.WithMessage(errors.ErrBadRequest, "角色权限字符已存在")
	}

	updates := map[string]interface{}{
		"role_name": req.RoleName,
		"role_key":  req.RoleKey,
		"status":    req.Status,
		"order_num": req.OrderNum,
		"remark":    req.Remark,
	}
	if err := database.GetDB().Model(&model.RoleModel{}).
		Where("id = ?", req.ID).
		Updates(updates).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

func DeleteRole(id int64) error {
	var role model.RoleModel
	if err := database.GetDB().Where("id = ?", id).First(&role).Error; err != nil {
		return errors.ErrNotFound
	}
	if isBuiltinRoleKey(role.RoleKey) {
		return errors.WithMessage(errors.ErrBadRequest, "内置角色不允许删除")
	}

	// 仍有用户绑定时不允许删除，避免用户失去角色
	var bound int64
	if err := database.GetDB().Model(&model.UserRoleModel{}).
		Where("role_id = ?", id).Count(&bound).Error; err != nil {
		return errors.ErrDatabaseError
	}
	if bound > 0 {
		return errors.WithMessage(errors.ErrBadRequest, "该角色下仍有用户，请先移除用户绑定")
	}

	err := database.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", id).Delete(&model.RoleModel{}).Error; err != nil {
			return err
		}
		if err := tx.Where("role_id = ?", id).Delete(&model.UserRoleModel{}).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM sys_role_menu WHERE role_id = ?", id).Error; err != nil {
			return err
		}
		if err := tx.Exec("DELETE FROM sys_role_permission WHERE role_id = ?", id).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

// isBuiltinRoleKey 判断是否为系统内置角色
func isBuiltinRoleKey(roleKey string) bool {
	return roleKey == "ADMIN" || roleKey == "user"
}
