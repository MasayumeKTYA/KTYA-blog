package service

import (
	"context"
	stderrors "errors"
	"fmt"
	"time"

	"main/internal/database"
	"main/internal/model"
	"main/internal/model/request"
	"main/pkg/config"
	"main/pkg/errors"
	"main/pkg/mailer"
	"main/pkg/security"
	"main/pkg/storage"
	"main/pkg/utils"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

var ctx = context.Background()

const (
	emailCodeKeyPrefix   = "email:code:"       // 验证码 key 前缀
	emailCodeLimitPrefix = "email:code:limit:" // 发送频率限制 key 前缀
	emailCodeExpire      = 5 * time.Minute     // 验证码有效期
	emailCodeSendLimit   = 60 * time.Second    // 发送间隔限制
)

// SendEmailCode 生成验证码并发送到指定邮箱
func SendEmailCode(email string) error {
	rdb := storage.GetRedisClient()
	limitKey := emailCodeLimitPrefix + email
	codeKey := emailCodeKeyPrefix + email

	// 频率限制：60 秒内不允许重复发送
	exist, err := rdb.SetNX(ctx, limitKey, 1, emailCodeSendLimit).Result()
	if err != nil {
		return errors.ErrInternalServer
	}
	if !exist {
		return errors.WithMessage(errors.ErrBadRequest, "发送太频繁，请稍后再试")
	}

	// 生成 6 位验证码并存入 Redis，5 分钟过期
	code, err := utils.GenerateCode()
	if err != nil {
		return errors.ErrInternalServer
	}
	if err = rdb.Set(ctx, codeKey, code, emailCodeExpire).Err(); err != nil {
		return errors.ErrInternalServer
	}

	// 发送邮件，失败则清除限制允许重试
	body := buildCodeEmailBody(code)
	if err = mailer.SendMail(email, "登录验证码", body); err != nil {
		rdb.Del(ctx, limitKey, codeKey)
		return errors.WithMessage(errors.ErrInternalServer, "邮件发送失败: "+err.Error())
	}
	return nil
}

// VerifyEmailCode 校验验证码，使用 GETDEL 原子地读取并删除（一次性使用），随后创建用户
func VerifyEmailCode(req request.EmailCodeVerifyRequest) error {
	rdb := storage.GetRedisClient()
	codeKey := emailCodeKeyPrefix + req.Email

	saved, err := rdb.GetDel(ctx, codeKey).Result()
	if stderrors.Is(err, redis.Nil) {
		return errors.WithMessage(errors.ErrBadRequest, "验证码已过期，请重新获取")
	}
	if err != nil {
		return errors.ErrInternalServer
	}
	if saved != req.Code {
		return errors.WithMessage(errors.ErrBadRequest, "验证码错误")
	}

	return registerUser(req)
}

// registerUser 创建用户并按配置的 role_key 绑定默认角色，两次写入在同一事务内完成
func registerUser(req request.EmailCodeVerifyRequest) error {
	hashPassword, err := security.HashPassword(req.Password)
	if err != nil {
		return errors.ErrInternalServer
	}

	loginTime := model.LocalTime(time.Now())
	user := model.UserModel{
		UserName:  req.UserName,
		NickName:  req.UserName,
		Email:     req.Email,
		Password:  hashPassword,
		LoginTime: &loginTime,
	}

	return database.Transaction(func(tx *gorm.DB) error {
		var role model.RoleModel
		if err := tx.Where("role_key = ?", config.Get().Register.DefaultRoleKey).First(&role).Error; err != nil {
			return errors.WithMessage(errors.ErrInternalServer, "默认角色不存在，请检查 register.default_role_key 配置")
		}

		if err := tx.Create(&user).Error; err != nil {
			return errors.WithMessage(errors.ErrInternalServer, "用户注册失败: "+err.Error())
		}

		if err := tx.Create(&model.UserRoleModel{
			UserID: user.ID,
			RoleID: role.ID,
		}).Error; err != nil {
			return errors.WithMessage(errors.ErrInternalServer, "用户角色绑定失败: "+err.Error())
		}
		return nil
	})
}

func buildCodeEmailBody(code string) string {
	return fmt.Sprintf(`
<div style="max-width: 480px; margin: 0 auto; padding: 24px; font-family: sans-serif;">
  <h2>验证码</h2>
  <p>您的验证码为：</p>
  <p style="font-size: 28px; font-weight: bold; letter-spacing: 6px; color: #1890ff;">%s</p>
  <p>验证码 5 分钟内有效，请勿泄露给他人。</p>
</div>`, code)
}
