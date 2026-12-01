package storage

import (
	"context"
	"fmt"
	"main/pkg/config"

	"github.com/redis/go-redis/v9"
)

// 全局客户端（单例，不要每次请求都新建连接）
var rdb *redis.Client

// 上下文（v9版本强制要求使用context）
var ctx = context.Background()

// 初始化Redis连接
func InitRedis(cfg *config.RedisConfig) error {
	// 创建客户端
	rdb = redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,         // Redis地址:端口
		Password:     cfg.Password,     // Redis密码（无密码留空）
		DB:           cfg.DB,           // 使用的数据库编号（默认0）
		PoolSize:     cfg.PoolSize,     // 连接池最大连接数
		MinIdleConns: cfg.MinIdleConns, // 连接池最小空闲连接数
		DialTimeout:  cfg.DialTimeout,  // 连接超时时间（秒）
		ReadTimeout:  cfg.ReadTimeout,  // 读取超时时间（秒）
		WriteTimeout: cfg.WriteTimeout, // 写入超时时间（秒）
	})

	// Ping测试连接是否成功
	_, err := rdb.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Redis 连接失败: %v\n", err)
		return fmt.Errorf("failed to connect to redis: %w", err)
	}
	fmt.Println(" Redis 连接成功")
	return nil
}

func GetRedisClient() *redis.Client {
	return rdb
}

// CloseRedis 关闭 Redis 连接
func CloseRedis() error {
	if rdb == nil {
		return nil
	}
	return rdb.Close()
}
