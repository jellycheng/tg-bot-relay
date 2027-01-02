package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"tg-bot-relay/pkg/db"
	"tg-bot-relay/pkg/logger"
	"tg-bot-relay/pkg/redis"
	"tg-bot-relay/pkg/utils"

	"github.com/go-sql-driver/mysql"
	"github.com/goccy/go-yaml"
	"github.com/joho/godotenv"
)

// Config 全局配置。
type Config struct {
	App      AppConfig      `yaml:"app"`
	Database DatabaseConfig `yaml:"database"`
	Redis    RedisConfig    `yaml:"redis"`
	Log      logger.Config  `yaml:"log"`
	Admin    AdminConfig    `yaml:"admin"`
	OpenAPI  OpenAPIConfig  `yaml:"openapi"`
	ManageUI ManageUIConfig `yaml:"manage_ui"`
	Crypto   CryptoConfig   `yaml:"crypto"`
	Telegram TelegramConfig `yaml:"telegram"`
}

// telegramWebhookPathFormat 与路由 POST /tgwebhook/:name 一致，name 为 telegram{id}。
const telegramWebhookPathFormat = "/tgwebhook/telegram%d"

// TelegramConfig Telegram 回调地址。环境变量可覆盖 YAML。
// WebhookURL 是对外访问本服务的根地址（scheme + host，可选端口），不含路径。
type TelegramConfig struct {
	WebhookURL string `yaml:"webhook_url"`
}

// CryptoConfig 加解密密钥。环境变量可覆盖 YAML。
// 服务正式使用后不要修改此值，否则已加密数据无法解密。
type CryptoConfig struct {
	Secret string `yaml:"secret"`
}

// OpenAPIConfig 控制是否通过 HTTP 提供 openapi.yaml。环境变量可覆盖 YAML。
// Enabled 使用指针，是为了区分 YAML 未配置和显式关闭。未配置时默认开启。
type OpenAPIConfig struct {
	Enabled *bool `yaml:"enabled"`
}

// ManageUIConfig 控制是否通过 HTTP 在 /manage 提供 manage/dist 前端。环境变量可覆盖 YAML。
// Enabled 使用指针，未配置时默认开启。
type ManageUIConfig struct {
	Enabled *bool `yaml:"enabled"`
}

// AdminConfig 管理端账号配置。环境变量可覆盖 YAML。
type AdminConfig struct {
	SuperUsername    string `yaml:"super_username"`
	SuperPassword    string `yaml:"super_password"`
	LoginMaxFails    int    `yaml:"login_max_fails"`
	LoginLockSeconds int    `yaml:"login_lock_seconds"`
}

type AppConfig struct {
	Name        string   `yaml:"name"`
	Mode        string   `yaml:"mode"` // debug / release / test
	Host        string   `yaml:"host"`
	Port        int      `yaml:"port"`
	CORSOrigins []string `yaml:"cors_origins"`
}

type DatabaseConfig struct {
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	User            string `yaml:"user"`
	Password        string `yaml:"password"`
	DBName          string `yaml:"dbname"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"` // 秒
	LogSQL          bool   `yaml:"log_sql"`
}

type RedisConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

var current *Config

// Get 返回最近一次 Load 成功的配置。
func Get() *Config {
	return current
}

// DefaultPath 按 APP_ENV 选择配置文件，默认 configs/config.dev.yaml。
func DefaultPath() string {
	env := strings.ToLower(utils.Getenv("APP_ENV", "dev"))
	return "configs/config." + env + ".yaml"
}

// Load 读取 YAML，并用环境变量覆盖敏感项。会尝试加载 .env。
func Load(path string) (*Config, error) {
	_ = godotenv.Load()

	if strings.TrimSpace(path) == "" {
		path = DefaultPath()
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	applyDefaults(&cfg)
	applyEnvOverrides(&cfg)
	current = &cfg
	return current, nil
}

func applyDefaults(cfg *Config) {
	if cfg.App.Name == "" {
		cfg.App.Name = "tg-bot-relay"
	}
	if cfg.App.Mode == "" {
		cfg.App.Mode = "debug"
	}
	if cfg.App.Host == "" {
		cfg.App.Host = "0.0.0.0"
	}
	if cfg.App.Port == 0 {
		cfg.App.Port = 8080
	}
	if cfg.Database.Host == "" {
		cfg.Database.Host = "127.0.0.1"
	}
	if cfg.Database.Port == 0 {
		cfg.Database.Port = 3306
	}
	if cfg.Database.MaxOpenConns == 0 {
		cfg.Database.MaxOpenConns = 50
	}
	if cfg.Database.MaxIdleConns == 0 {
		cfg.Database.MaxIdleConns = 10
	}
	if cfg.Database.ConnMaxLifetime == 0 {
		cfg.Database.ConnMaxLifetime = 3600
	}
	if cfg.Redis.Host == "" {
		cfg.Redis.Host = "127.0.0.1"
	}
	if cfg.Redis.Port == 0 {
		cfg.Redis.Port = 6379
	}
	if cfg.Log.Level == "" {
		cfg.Log.Level = "info"
	}
	if cfg.Log.Format == "" {
		cfg.Log.Format = "text"
	}
	if cfg.Admin.SuperUsername == "" {
		cfg.Admin.SuperUsername = "superadmin"
	}
	if cfg.Admin.SuperPassword == "" {
		cfg.Admin.SuperPassword = "demo"
	}
	if cfg.Admin.LoginMaxFails <= 0 {
		cfg.Admin.LoginMaxFails = 5
	}
	if cfg.Admin.LoginLockSeconds <= 0 {
		cfg.Admin.LoginLockSeconds = 600
	}
	if cfg.OpenAPI.Enabled == nil {
		enabled := true
		cfg.OpenAPI.Enabled = &enabled
	}
	if cfg.ManageUI.Enabled == nil {
		enabled := true
		cfg.ManageUI.Enabled = &enabled
	}
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("APP_NAME"); v != "" {
		cfg.App.Name = v
	}
	if v := os.Getenv("APP_MODE"); v != "" {
		cfg.App.Mode = v
	}
	if v := os.Getenv("SERVER_HOST"); v != "" {
		cfg.App.Host = v
	}
	if v := os.Getenv("SERVER_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			cfg.App.Port = p
		}
	}
	if v := os.Getenv("DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v := os.Getenv("DB_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			cfg.Database.Port = p
		}
	}
	if v := os.Getenv("DB_USER"); v != "" {
		cfg.Database.User = v
	}
	if v := os.Getenv("DB_PASSWORD"); v != "" {
		cfg.Database.Password = v
	}
	if v := os.Getenv("DB_NAME"); v != "" {
		cfg.Database.DBName = v
	}
	if v := os.Getenv("REDIS_HOST"); v != "" {
		cfg.Redis.Host = v
	}
	if v := os.Getenv("REDIS_PORT"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			cfg.Redis.Port = p
		}
	}
	if v := os.Getenv("REDIS_PASSWORD"); v != "" {
		cfg.Redis.Password = v
	}
	if v := os.Getenv("REDIS_DB"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.Redis.DB = n
		}
	}
	if v := utils.Getenv("ADMIN_SUPER_USERNAME", ""); v != "" {
		cfg.Admin.SuperUsername = v
	}
	if v := utils.Getenv("ADMIN_SUPER_PASSWORD", ""); v != "" {
		cfg.Admin.SuperPassword = v
	}
	if v := utils.Getenv("ADMIN_LOGIN_MAX_FAILS", ""); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Admin.LoginMaxFails = n
		}
	}
	if v := utils.Getenv("ADMIN_LOGIN_LOCK_SECONDS", ""); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Admin.LoginLockSeconds = n
		}
	}
	if v := utils.Getenv("OPENAPI_ENABLED", ""); v != "" {
		if enabled, err := strconv.ParseBool(v); err == nil {
			cfg.OpenAPI.Enabled = &enabled
		}
	}
	if v := utils.Getenv("MANAGE_UI_ENABLED", ""); v != "" {
		if enabled, err := strconv.ParseBool(v); err == nil {
			cfg.ManageUI.Enabled = &enabled
		}
	}
	if v := utils.Getenv("CRYPTO_SECRET", ""); v != "" {
		cfg.Crypto.Secret = v
	}
	if v := utils.Getenv("TELEGRAM_WEBHOOK_URL", ""); v != "" {
		cfg.Telegram.WebhookURL = v
	}
	if v, ok := os.LookupEnv("LOG_FILENAME"); ok {
		cfg.Log.Filename = v
	}
	if v := os.Getenv("LOG_LEVEL"); v != "" {
		cfg.Log.Level = v
	}
	if v := os.Getenv("LOG_FORMAT"); v != "" {
		cfg.Log.Format = v
	}
}

// TelegramWebhookURL 用配置的根地址和 Bot id 生成 Telegram 回调地址。
func (c *Config) TelegramWebhookURL(id uint64) (string, error) {
	if c == nil {
		return "", fmt.Errorf("telegram webhook url is not configured")
	}
	base := strings.TrimSpace(c.Telegram.WebhookURL)
	base = strings.TrimRight(base, "/")
	if base == "" {
		return "", fmt.Errorf("telegram webhook url is not configured")
	}
	if !utils.IsHTTPURL(base) {
		return "", fmt.Errorf("telegram webhook url must be http or https")
	}
	built := base + fmt.Sprintf(telegramWebhookPathFormat, id)
	return built, nil
}

// OpenAPIEnabled 返回 OpenAPI 文档路由是否开启。未配置时默认开启。
func (c *Config) OpenAPIEnabled() bool {
	if c == nil || c.OpenAPI.Enabled == nil {
		return true
	}
	return *c.OpenAPI.Enabled
}

// ManageUIEnabled 返回 /manage 静态前端是否开启。未配置时默认开启。
func (c *Config) ManageUIEnabled() bool {
	if c == nil || c.ManageUI.Enabled == nil {
		return true
	}
	return *c.ManageUI.Enabled
}

func (c AppConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c DatabaseConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c DatabaseConfig) mysqlConfig(withDB bool) *mysql.Config {
	mc := mysql.NewConfig()
	mc.User = c.User
	mc.Passwd = c.Password
	mc.Net = "tcp"
	mc.Addr = c.Addr()
	mc.ParseTime = true
	mc.Loc = time.Local // 由 pkg/tz.Init 在启动时设为 Asia/Shanghai
	mc.Params = map[string]string{"charset": "utf8mb4"}
	mc.MultiStatements = true
	if withDB {
		mc.DBName = c.DBName
	}
	return mc
}

// DSN 返回带库名的 MySQL DSN。
func (c DatabaseConfig) DSN() string {
	return c.mysqlConfig(true).FormatDSN()
}

// ServerDSN 返回不带库名的 MySQL DSN，用于 CREATE DATABASE。
func (c DatabaseConfig) ServerDSN() string {
	return c.mysqlConfig(false).FormatDSN()
}

func (c DatabaseConfig) PoolConfig() db.Config {
	return db.Config{
		DSN:             c.DSN(),
		MaxOpenConns:    c.MaxOpenConns,
		MaxIdleConns:    c.MaxIdleConns,
		ConnMaxLifetime: time.Duration(c.ConnMaxLifetime) * time.Second,
		LogSQL:          c.LogSQL,
	}
}

func (c RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func (c RedisConfig) ClientConfig() redis.Config {
	return redis.Config{
		Addr:     c.Addr(),
		Password: c.Password,
		DB:       c.DB,
	}
}

// EnsureConfigDir 仅用于提示默认路径所在目录。
func EnsureConfigDir(path string) string {
	return filepath.Dir(path)
}
