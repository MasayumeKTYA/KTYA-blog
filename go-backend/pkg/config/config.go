package config

import (
	"fmt"
	"os"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	Minio    MinioConfig    `yaml:"minio"`
	Redis    RedisConfig    `yaml:"redis"`
	JWT      JWTConfig      `yaml:"jwt"`
	Log      LogConfig      `yaml:"log"`
	Email    EmailConfig    `yaml:"email"`
	Register RegisterConfig `yaml:"register"`
	Admin    AdminConfig    `yaml:"admin"`
}

// AdminConfig 后台接口鉴权配置
type AdminConfig struct {
	RoleKeys []string `yaml:"role_keys"` // 允许访问后台接口的角色标识（sys_role.role_key）
}

type RegisterConfig struct {
	DefaultRoleKey string `yaml:"default_role_key"` // 新用户默认绑定的角色，按 sys_role.role_key 定位
}

type EmailConfig struct {
	Host     string `yaml:"host"`      // SMTP 服务器地址，如 smtp.qq.com
	Port     int    `yaml:"port"`      // 465(SSL) 或 587(STARTTLS)
	Username string `yaml:"username"`  // 发件邮箱
	Password string `yaml:"password"`  // SMTP 授权码（非登录密码）
	FromName string `yaml:"from_name"` // 发件人显示名称
}

type ServerConfig struct {
	Host string `yaml:"host"`
	Port string `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	DBName          string `yaml:"dbname"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

type MinioConfig struct {
	Host      string `yaml:"host"`
	Port      int    `yaml:"port"`
	User      string `yaml:"user"`
	Password  string `yaml:"password"`
	Bucket    string `yaml:"bucket"`
	UseSSL    bool   `yaml:"use_ssl"`
	PublicURL string `yaml:"public_url"`
}
type RedisConfig struct {
	Addr         string        `yaml:"addr"`
	Password     string        `yaml:"password"`
	DB           int           `yaml:"db"`
	PoolSize     int           `yaml:"pool_size"`      // 连接池最大连接数
	MinIdleConns int           `yaml:"min_idle_conns"` // 连接池最小空闲连接数
	DialTimeout  time.Duration `yaml:"dial_timeout"`   // 连接超时时间（秒）
	ReadTimeout  time.Duration `yaml:"read_timeout"`   // 读取超时时间（秒）
	WriteTimeout time.Duration `yaml:"write_timeout"`  // 写入超时时间（秒）
}
type JWTConfig struct {
	Secret     string `yaml:"secret"`
	ExpireTime int    `yaml:"expire_time"`
	Issuer     string `yaml:"issuer"`
}

type LogConfig struct {
	Level      string `yaml:"level"`
	Filename   string `yaml:"filename"`
	MaxSize    int    `yaml:"max_size"`
	MaxBackups int    `yaml:"max_backups"`
	MaxAge     int    `yaml:"max_age"`
	Compress   bool   `yaml:"compress"`
}

var (
	cfg     *Config
	cfgOnce sync.Once
)

func Load(configPath string) (*Config, error) {
	var err error
	cfgOnce.Do(func() {
		cfg = &Config{}
		err = loadConfig(configPath, cfg)
	})
	return cfg, err
}

func Get() *Config {
	if cfg == nil {
		panic("config not initialized, please call Load() first")
	}
	return cfg
}

func loadConfig(configPath string, cfg *Config) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("failed to parse config file: %w", err)
	}

	setDefaults(cfg)

	return nil
}

func setDefaults(cfg *Config) {
	if cfg.Server.Host == "" {
		cfg.Server.Host = "0.0.0.0"
	}
	if cfg.Server.Port == "" {
		cfg.Server.Port = "8080"
	}
	if cfg.Server.Mode == "" {
		cfg.Server.Mode = "debug"
	}

	if cfg.Database.MaxOpenConns == 0 {
		cfg.Database.MaxOpenConns = 100
	}
	if cfg.Database.MaxIdleConns == 0 {
		cfg.Database.MaxIdleConns = 10
	}
	if cfg.Database.ConnMaxLifetime == 0 {
		cfg.Database.ConnMaxLifetime = 3600
	}

	if cfg.JWT.ExpireTime == 0 {
		cfg.JWT.ExpireTime = 168
	}
	if cfg.JWT.Issuer == "" {
		cfg.JWT.Issuer = "ktya-blog"
	}

	if cfg.Log.Level == "" {
		cfg.Log.Level = "info"
	}
	if cfg.Log.MaxSize == 0 {
		cfg.Log.MaxSize = 100
	}
	if cfg.Log.MaxBackups == 0 {
		cfg.Log.MaxBackups = 3
	}

	if cfg.Redis.DB == 0 {
		cfg.Redis.DB = 0
	}
	if cfg.Redis.PoolSize == 0 {
		cfg.Redis.PoolSize = 10
	}
	if cfg.Redis.MinIdleConns == 0 {
		cfg.Redis.MinIdleConns = 2
	}
	if cfg.Redis.DialTimeout == 0 {
		cfg.Redis.DialTimeout = 5 * time.Second
	}
	if cfg.Redis.ReadTimeout == 0 {
		cfg.Redis.ReadTimeout = 5 * time.Second
	}
	if cfg.Redis.WriteTimeout == 0 {
		cfg.Redis.WriteTimeout = 5 * time.Second
	}
	if cfg.Log.MaxAge == 0 {
		cfg.Log.MaxAge = 7
	}

	if cfg.Register.DefaultRoleKey == "" {
		cfg.Register.DefaultRoleKey = "user"
	}

	if len(cfg.Admin.RoleKeys) == 0 {
		cfg.Admin.RoleKeys = []string{"ADMIN"}
	}
}
