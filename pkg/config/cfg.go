package config

import (
	"time"
)

type Config struct {
	App      App      `mapstructure:"app"`
	Server   Server   `mapstructure:"server"`
	Database Database `mapstructure:"database"`
	Redis    Redis    `mapstructure:"redis"`
	Log      Log      `mapstructure:"log"`
	JWT      JWT      `mapstructure:"jwt"`
	WeChat   WeChat   `mapstructure:"wechat"`
	AI       []AI     `mapstructure:"ai"`
	Minio    Minio    `mapstructure:"minio"`
	Other    Other    `mapstructure:"other"`
}

// Other 其他配置
type Other map[string]string

// App 基础配置
type App struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
	Env     string `mapstructure:"env"` // dev/test/prod
}

// Server Gin 配置
type Server struct {
	Port             int           `mapstructure:"port"`
	ReadTimeout      time.Duration `mapstructure:"read_timeout"`
	WriteTimeout     time.Duration `mapstructure:"write_timeout"`
	Prefix           string        `mapstructure:"prefix"`
	PrometheusPwd    string        `mapstructure:"prometheus_pwd"`
	DisableRoleCheck bool          `mapstructure:"disable_role_check"`
	DisablePermCheck bool          `mapstructure:"disable_perm_check"`
}

// Database GORM 配置
type Database struct {
	Driver          string        `mapstructure:"driver"` // mysql/postgresql/sqlite
	DSN             string        `mapstructure:"dsn"`    // 连接字符串
	MaxOpenConns    int           `mapstructure:"max_open_conns"`
	MaxIdleConns    int           `mapstructure:"max_idle_conns"`
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
}

// Redis Go-Redis 配置
type Redis struct {
	Addr     string `mapstructure:"addr"` // "host:port"
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// Log Zap 配置
type Log struct {
	Level      string `mapstructure:"level"`       // debug/info/warn/error
	Dir        string `mapstructure:"dir"`         // 日志文件路径
	MaxSize    int    `mapstructure:"max_size"`    // 文件大小(MB)
	MaxBackups int    `mapstructure:"max_backups"` // 保留旧文件数
	MaxAge     int    `mapstructure:"max_age"`     // 保留天数
	Compress   bool   `mapstructure:"compress"`    // 是否压缩
}

// JWT 配置 (可选)
type JWT struct {
	Secret string `mapstructure:"secret"`
	Expire string `mapstructure:"expire"`
	Issuer string `mapstructure:"issuer"`
}
type WeChat map[string]struct {
	Type   string `mapstructure:"type"`
	Appid  string `mapstructure:"appid"`
	Secret string `mapstructure:"secret"`
}
type AI struct {
	URL    string `mapstructure:"url"`
	Model  string `mapstructure:"model"`
	APIKey string `mapstructure:"api_key"`
	AppID  string `mapstructure:"appid"`
	Secret string `mapstructure:"secret"`
	Type   string `mapstructure:"type"`
}
type Minio struct {
	Enable          bool   `mapstructure:"enable"`
	Endpoint        string `mapstructure:"endpoint"`
	AccessKeyID     string `mapstructure:"access_key_id"`
	SecretAccessKey string `mapstructure:"secret_access_key"`
	BucketName      string `mapstructure:"bucket_name"`
}
