package service

import (
	"context"
	stderrors "errors"
	"fmt"
	"log"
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
	emailCodeKeyPrefix      = "email:code:"           // 验证码 key 前缀
	emailCodeLimitPrefix    = "email:code:limit:"     // 发送间隔限制 key 前缀
	emailCodeIPHourPrefix   = "email:code:ip:hour:"   // IP 小时限流
	emailCodeIPDayPrefix    = "email:code:ip:day:"    // IP 日限流
	emailCodeEmailDayPrefix = "email:code:email:day:" // 邮箱日限流
	emailCodeExpire         = 5 * time.Minute         // 验证码有效期
	emailCodeSendLimit      = 60 * time.Second        // 发送间隔限制

	emailCodeIPHourLimit   = 10 // 单 IP 每小时最多发送次数
	emailCodeIPDayLimit    = 50 // 单 IP 每天最多发送次数
	emailCodeEmailDayLimit = 5  // 单邮箱每天最多发送次数
)

// incrWithTTL 自增计数并在首次写入时设置过期时间
func incrWithTTL(rdb *redis.Client, key string, ttl time.Duration) (int64, error) {
	n, err := rdb.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if n == 1 {
		rdb.Expire(ctx, key, ttl)
	}
	return n, nil
}

// SendEmailCode 生成验证码并发送到指定邮箱，同时按邮箱与 IP 做多维度限流
func SendEmailCode(email string, ip string) error {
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

	// IP 与邮箱日限流
	ipHourKey := emailCodeIPHourPrefix + ip
	ipDayKey := emailCodeIPDayPrefix + ip
	emailDayKey := emailCodeEmailDayPrefix + email

	ipHourCount, err := incrWithTTL(rdb, ipHourKey, time.Hour)
	if err != nil {
		return errors.ErrInternalServer
	}
	ipDayCount, err := incrWithTTL(rdb, ipDayKey, 24*time.Hour)
	if err != nil {
		return errors.ErrInternalServer
	}
	emailDayCount, err := incrWithTTL(rdb, emailDayKey, 24*time.Hour)
	if err != nil {
		return errors.ErrInternalServer
	}
	if ipHourCount > emailCodeIPHourLimit || ipDayCount > emailCodeIPDayLimit {
		return errors.WithMessage(errors.ErrBadRequest, "当前网络发送验证码过于频繁，请稍后再试")
	}
	if emailDayCount > emailCodeEmailDayLimit {
		return errors.WithMessage(errors.ErrBadRequest, "该邮箱今日发送次数已达上限")
	}

	// 生成 6 位验证码并存入 Redis，5 分钟过期
	code, err := utils.GenerateCode()
	if err != nil {
		return errors.ErrInternalServer
	}
	if err = rdb.Set(ctx, codeKey, code, emailCodeExpire).Err(); err != nil {
		return errors.ErrInternalServer
	}

	// 发送邮件，失败则回滚限流计数与验证码，允许重试
	body := buildCodeEmailBody(code)
	if err = mailer.SendMail(email, "验证码", body); err != nil {
		rdb.Del(ctx, limitKey, codeKey)
		rdb.Decr(ctx, ipHourKey)
		rdb.Decr(ctx, ipDayKey)
		rdb.Decr(ctx, emailDayKey)
		return errors.WithMessage(errors.ErrInternalServer, "邮件发送失败，请稍后重试")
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

	err = database.Transaction(func(tx *gorm.DB) error {
		var role model.RoleModel
		if err := tx.Where("role_key = ?", config.Get().Register.DefaultRoleKey).First(&role).Error; err != nil {
			return errors.WithMessage(errors.ErrInternalServer, "默认角色不存在，请检查 register.default_role_key 配置")
		}

		if err := tx.Create(&user).Error; err != nil {
			return err
		}

		if err := tx.Create(&model.UserRoleModel{
			UserID: user.ID,
			RoleID: role.ID,
		}).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		if appErr, ok := err.(*errors.AppError); ok {
			return appErr
		}
		if stderrors.Is(err, gorm.ErrDuplicatedKey) {
			return errors.WithMessage(errors.ErrBadRequest, "用户名或邮箱已存在")
		}
		log.Printf("用户注册失败: %v", err)
		return errors.ErrInternalServer
	}
	return nil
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
