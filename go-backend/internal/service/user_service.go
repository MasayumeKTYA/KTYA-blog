package service

import (
	"fmt"
	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/internal/model/response"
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
	// 后台登录校验：绑定普通 user 角色的用户禁止登录后台
	if isBack {
		var count int64
		if err := database.GetDB().Model(&model.UserRoleModel{}).
			Joins("JOIN sys_role ON sys_role.id = sys_user_role.role_id").
			Where("sys_user_role.user_id = ? AND sys_role.role_key = ?",
				user.ID, "user").
			Count(&count).Error; err != nil {
			return nil, errors.ErrDatabaseError
		}
		if count > 0 {
			return nil, errors.WithMessage(errors.ErrForbidden, "无后台登录权限")
		}
	}
	if !security.CheckPassword(params.Password, user.Password) {
		return nil, errors.WithMessage(errors.ErrInvalidCredentials, "用户名或密码错误")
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

// 获取用户列表
func GetAccountList() ([]response.AccountListItem, error) {
	var users []model.UserModel
	if err := database.GetDB().Find(&users).Error; err != nil {
		return nil, errors.ErrDatabaseError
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
			return nil, errors.ErrDatabaseError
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
			return nil, errors.ErrDatabaseError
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
	return list, nil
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

// 删除用户
func DeleteUser(userIds []int64) error {
	// 校验用户是否存在
	var user model.UserModel
	if err := database.GetDB().Model(&model.UserModel{}).
		Where("id IN ?", userIds).
		First(&user).
		Error; err != nil {
		return errors.ErrDatabaseError
	}
	if user.ID == 0 {
		return errors.WithMessage(errors.ErrBadRequest, "用户不存在")
	}

	if err := database.GetDB().Where("id IN ?", userIds).Delete(&model.UserModel{}).Error; err != nil {
		return errors.ErrDatabaseError
	}
	// 删除用户角色关联
	if err := database.GetDB().Where("user_id IN ?", userIds).
		Delete(&model.UserRoleModel{}).Error; err != nil {
		return errors.ErrDatabaseError
	}
	u, err := url.Parse(user.Avatar)
	if err != nil {
		fmt.Println("URL 解析失败:", err)
		return errors.ErrInternalServer
	}
	trimmed := strings.TrimPrefix(u.Path, "/")
	parts := strings.Split(trimmed, "/")
	newPath := path.Join(parts[1:]...)
	err = storage.MinioClient.DeleteFile(newPath)
	if err != nil {
		return errors.Wrap(err, errors.ErrInternalServer)
	}
	return nil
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
	if err != nil {
		return errors.ErrDatabaseError
	}
	return nil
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
	if err != nil {
		return errors.ErrDatabaseError
	}
	return nil
}

// 上传用户头像
func UploadUserAvatar(file *multipart.FileHeader) (string, error) {
	return UploadUserAvatarMinio(file)
}

// 用户头像上传
func UploadUserAvatarMinio(file *multipart.FileHeader) (string, error) {
	fileExtension := constant.FileMap[file.Header.Get("Content-Type")]
	objectName := "user_avatar/" + utils.GenerateUUID() + fileExtension

	path, err := storage.MinioClient.UploadFromStream(file, objectName)
	if err != nil {
		return "", errors.WithMessage(errors.ErrInternalServer, "文件上传失败")
	}
	return path, nil
}
