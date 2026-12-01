package service

import (
	stderrors "errors"
	"log"
	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/internal/model/response"
	"main/pkg/config"
	"main/pkg/constant"
	"main/pkg/errors"
	"main/pkg/security"
	"main/pkg/storage"
	"main/pkg/utils"
	"mime/multipart"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/jinzhu/copier"
	"gorm.io/gorm"
)

// 登录
func Login(params request.UserLoginRequest, isBack bool) (*response.UserLoginResponse, error) {
	var user model.UserModel
	if err := database.GetDB().Where("username = ?", params.UserName).First(&user).Error; err != nil {
		return nil, errors.WithMessage(errors.ErrInvalidCredentials, "用户名或密码错误")
	}
	if !security.CheckPassword(params.Password, user.Password) {
		return nil, errors.WithMessage(errors.ErrInvalidCredentials, "用户名或密码错误")
	}

	// is_disable: 0 正常，1 禁用
	if user.IsDisable == 1 {
		return nil, errors.WithMessage(errors.ErrForbidden, "账号已被禁用")
	}

	// 后台登录校验：仅允许后台角色白名单内的用户登录
	if isBack {
		var count int64
		if err := database.GetDB().Model(&model.UserRoleModel{}).
			Joins("JOIN sys_role ON sys_role.id = sys_user_role.role_id").
			Where("sys_user_role.user_id = ? AND sys_role.role_key IN ?",
				user.ID, config.Get().Admin.RoleKeys).
			Count(&count).Error; err != nil {
			return nil, errors.ErrDatabaseError
		}
		if count == 0 {
			return nil, errors.WithMessage(errors.ErrForbidden, "无后台登录权限")
		}
	}

	token, err := security.GenerateToken(user.ID, user.UserName)
	if err != nil {
		return nil, errors.ErrInternalServer
	}

	return &response.UserLoginResponse{
		Token: token,
		UserInfo: response.UserResponse{
			Nickname: user.NickName,
			Username: user.UserName,
			Avatar:   user.Avatar,
			Email:    user.Email,
			Intro:    user.Intro,
		},
	}, nil
}

// 获取用户信息
func GetUserInfo(userId int64) (*response.UserBackResponse, error) {
	var user model.UserModel
	if err := database.GetDB().Where("id = ?", userId).First(&user).Error; err != nil {
		return nil, errors.ErrUserNotFound
	}

	var resp response.UserBackResponse
	if err := copier.Copy(&resp, &user); err != nil {
		return nil, errors.ErrInternalServer
	}
	return &resp, nil
}

// 获取用户列表（分页）
func GetAccountList(page request.PageRequest) ([]response.AccountListItem, int64, error) {
	// 未传分页参数时保持旧行为，返回一页最多 100 条
	if page.Page <= 0 && page.PageSize <= 0 {
		page.Page, page.PageSize = 1, 100
	} else {
		page.Normalize()
	}

	var total int64
	if err := database.GetDB().Model(&model.UserModel{}).Count(&total).Error; err != nil {
		return nil, 0, errors.ErrDatabaseError
	}

	var users []model.UserModel
	if err := database.GetDB().Order("id DESC").
		Offset(page.Offset()).Limit(page.PageSize).Find(&users).Error; err != nil {
		return nil, 0, errors.ErrDatabaseError
	}

	// 查询用户角色关联
	userRoleMap := make(map[int64][]int64)
	roleIds := make([]int64, 0)
	if len(users) > 0 {
		userIds := make([]int64, 0, len(users))
		for _, u := range users {
			userIds = append(userIds, u.ID)
		}
		var userRoles []model.UserRoleModel
		if err := database.GetDB().Where("user_id IN ?", userIds).
			Find(&userRoles).Error; err != nil {
			return nil, 0, errors.ErrDatabaseError
		}
		for _, ur := range userRoles {
			userRoleMap[ur.UserID] = append(userRoleMap[ur.UserID], ur.RoleID)
			roleIds = append(roleIds, ur.RoleID)
		}
	}

	// 查询角色信息
	roleMap := make(map[int64]model.RoleModel)
	if len(roleIds) > 0 {
		var roles []model.RoleModel
		if err := database.GetDB().Where("id IN ?", roleIds).
			Find(&roles).Error; err != nil {
			return nil, 0, errors.ErrDatabaseError
		}
		for _, r := range roles {
			roleMap[r.ID] = r
		}
	}

	list := make([]response.AccountListItem, 0, len(users))
	for _, u := range users {
		item := response.AccountListItem{UserModel: u, RoleList: []model.RoleModel{}}
		for _, roleId := range userRoleMap[u.ID] {
			if role, ok := roleMap[roleId]; ok {
				item.RoleList = append(item.RoleList, role)
			}
		}
		list = append(list, item)
	}
	return list, total, nil
}

// 获取关联角色
func GetUserRolesListService(userId int64) ([]int64, error) {
	var roles []model.UserRoleModel
	if err := database.GetDB().Select("role_id").Where("user_id = ? ", userId).
		Find(&roles).Error; err != nil {
		return nil, errors.ErrDatabaseError
	}
	var roleIdList []int64 = make([]int64, 0, len(roles))
	for _, r := range roles {
		roleIdList = append(roleIdList, r.RoleID)
	}
	return roleIdList, nil
}

// 修改密码
func UpdateUserPassword(userId int64, req request.UserChangePasswordRequest) error {
	var user model.UserModel
	if err := database.GetDB().Where("id = ?", userId).First(&user).Error; err != nil {
		return errors.ErrUserNotFound
	}

	if !security.CheckPassword(req.OldPassword, user.Password) {
		return errors.WithMessage(errors.ErrBadRequest, "原密码错误")
	}

	hashPassword, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return errors.ErrInternalServer
	}

	if err := database.GetDB().Model(&user).Update("password", hashPassword).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

// 删除用户：数据库删除放入事务，头像清理为 best-effort
func DeleteUser(userIds []int64, operatorID int64) error {
	if len(userIds) == 0 {
		return errors.WithMessage(errors.ErrBadRequest, "请选择要删除的用户")
	}
	for _, id := range userIds {
		if id == operatorID {
			return errors.WithMessage(errors.ErrBadRequest, "不能删除当前登录用户")
		}
	}

	// 管理员保护：删除后至少保留一个 ADMIN 用户
	adminUserIds, err := findAdminUserIds(userIds)
	if err != nil {
		return errors.ErrDatabaseError
	}
	if len(adminUserIds) > 0 {
		allAdminIds, err := findAdminUserIds(nil)
		if err != nil {
			return errors.ErrDatabaseError
		}
		if len(allAdminIds)-len(adminUserIds) < 1 {
			return errors.WithMessage(errors.ErrBadRequest, "不能删除最后一个管理员")
		}
	}

	var users []model.UserModel
	if err := database.GetDB().Where("id IN ?", userIds).Find(&users).Error; err != nil {
		return errors.ErrDatabaseError
	}
	if len(users) == 0 {
		return errors.WithMessage(errors.ErrBadRequest, "用户不存在")
	}

	err = database.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id IN ?", userIds).Delete(&model.UserModel{}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id IN ?", userIds).Delete(&model.UserRoleModel{}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return errors.ErrDatabaseError
	}

	for _, user := range users {
		if err := deleteAvatarObject(user.Avatar); err != nil {
			log.Printf("删除用户头像失败: user=%d, url=%s, err=%v", user.ID, user.Avatar, err)
		}
	}
	return nil
}

// findAdminUserIds 查询拥有 ADMIN 角色的用户 id；userIds 为 nil 时查询全部
func findAdminUserIds(userIds []int64) ([]int64, error) {
	db := database.GetDB().Table("sys_user_role AS ur").
		Joins("JOIN sys_role AS r ON r.id = ur.role_id").
		Where("r.role_key = ?", "ADMIN")
	if userIds != nil {
		db = db.Where("ur.user_id IN ?", userIds)
	}
	var ids []int64
	if err := db.Distinct().Pluck("ur.user_id", &ids).Error; err != nil {
		return nil, err
	}
	return ids, nil
}

// deleteAvatarObject 从头像 URL 中解析对象名并删除
func deleteAvatarObject(avatar string) error {
	if avatar == "" {
		return nil
	}
	u, err := url.Parse(avatar)
	if err != nil {
		return err
	}
	trimmed := strings.TrimPrefix(u.Path, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) < 2 {
		return nil
	}
	return storage.MinioClient.DeleteFile(path.Join(parts[1:]...))
}

// 前台修改用户信息
func UpdateUserInfo(req request.UserUpdateRequest) error {
	var user model.UserModel
	if err := database.GetDB().Where("id = ?", req.ID).First(&user).Error; err != nil {
		return errors.ErrUserNotFound
	}

	if req.NickName != "" {
		user.NickName = req.NickName
	}
	if req.Gender != 0 {
		user.Gender = req.Gender
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Intro != "" {
		user.Intro = req.Intro
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	if err := database.GetDB().Model(&user).Updates(&user).Error; err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

// 后台新增用户：创建用户并绑定角色
func CreateUserBack(req request.UserBackCreateRequest) error {
	// 校验用户名是否已存在
	var count int64
	if err := database.GetDB().Model(&model.UserModel{}).
		Where("username = ?", req.UserName).
		Count(&count).Error; err != nil {
		return errors.ErrDatabaseError
	}
	if count > 0 {
		return errors.WithMessage(errors.ErrBadRequest, "用户名已存在")
	}

	hashPassword, err := security.HashPassword(req.Password)
	if err != nil {
		return errors.ErrInternalServer
	}

	user := model.UserModel{
		UserName:  req.UserName,
		Password:  hashPassword,
		NickName:  req.NickName,
		Email:     req.Email,
		Intro:     req.Intro,
		Avatar:    req.Avatar,
		Gender:    req.Gender,
		LoginTime: func() *model.LocalTime { t := model.LocalTime(time.Now()); return &t }(),
	}

	err = database.Transaction(func(tx *gorm.DB) error {
		if err = tx.Create(&user).Error; err != nil {
			return err
		}
		if len(req.RoleIds) > 0 {
			userRoles := make([]model.UserRoleModel, 0, len(req.RoleIds))
			for _, roleId := range req.RoleIds {
				userRoles = append(userRoles, model.UserRoleModel{
					UserID: user.ID,
					RoleID: roleId,
				})
			}
			if err = tx.Create(&userRoles).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return translateUserDBError(err)
}

// 后台修改用户：更新基本信息并重新绑定角色
func UpdateUserBack(req request.UserBackUpdateRequest) error {
	var user model.UserModel
	if err := database.GetDB().Where("id = ?", req.ID).First(&user).Error; err != nil {
		return errors.ErrUserNotFound
	}

	// 校验角色是否存在
	if len(req.RoleIds) > 0 {
		var count int64
		if err := database.GetDB().Model(&model.RoleModel{}).
			Where("id IN ?", req.RoleIds).
			Count(&count).Error; err != nil {
			return errors.ErrDatabaseError
		}
		if count != int64(len(req.RoleIds)) {
			return errors.WithMessage(errors.ErrBadRequest, "存在无效的角色")
		}
	}

	if req.NickName != "" {
		user.NickName = req.NickName
	}
	if req.Gender != 0 {
		user.Gender = req.Gender
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Intro != "" {
		user.Intro = req.Intro
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}

	err := database.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&user).Updates(&user).Error; err != nil {
			return err
		}

		// 重建角色关联
		if req.RoleIds != nil {
			if err := tx.Where("user_id = ?", req.ID).
				Delete(&model.UserRoleModel{}).Error; err != nil {
				return err
			}
			if len(req.RoleIds) > 0 {
				userRoles := make([]model.UserRoleModel, 0, len(req.RoleIds))
				for _, roleId := range req.RoleIds {
					userRoles = append(userRoles, model.UserRoleModel{
						UserID: req.ID,
						RoleID: roleId,
					})
				}
				if err := tx.Create(&userRoles).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	return translateUserDBError(err)
}

// translateUserDBError 将用户写入错误转换为友好提示，避免回显 SQL 细节
func translateUserDBError(err error) error {
	if err == nil {
		return nil
	}
	if appErr, ok := err.(*errors.AppError); ok {
		return appErr
	}
	if stderrors.Is(err, gorm.ErrDuplicatedKey) {
		return errors.WithMessage(errors.ErrBadRequest, "用户名或邮箱已存在")
	}
	log.Printf("用户数据写入失败: %v", err)
	return errors.ErrDatabaseError
}

// 上传用户头像
func UploadUserAvatar(file *multipart.FileHeader) (string, error) {
	return UploadUserAvatarMinio(file)
}

// 用户头像上传
func UploadUserAvatarMinio(file *multipart.FileHeader) (string, error) {
	_, fileExtension, appErr := utils.ValidateImage(file, constant.MaxAvatarMB)
	if appErr != nil {
		return "", appErr
	}
	objectName := "user_avatar/" + utils.GenerateUUID() + fileExtension

	path, err := storage.MinioClient.UploadFromStream(file, objectName)
	if err != nil {
		return "", errors.WithMessage(errors.ErrInternalServer, "文件上传失败")
	}
	return path, nil
}
