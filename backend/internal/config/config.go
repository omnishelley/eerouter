// Package config loads eeRouter configuration from a YAML file with optional
// environment overrides for the most commonly changed connection settings.
package config

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"eerouter/internal/i18n"

	"gopkg.in/yaml.v3"
)

// Standard mode uses MySQL + Redis and supports cache capture; lite mode uses
// a local SQLite file with no Redis and no cache record feature.
const (
	ModeStandard = "standard"
	ModeLite     = "lite"
)

type Config struct {
	Mode    string        `yaml:"mode"`
	Server  ServerConfig  `yaml:"server"`
	Admin   AdminConfig   `yaml:"admin"`
	MySQL   MySQLConfig   `yaml:"mysql"`
	Redis   RedisConfig   `yaml:"redis"`
	SQLite  SQLiteConfig  `yaml:"sqlite"`
	Gateway GatewayConfig `yaml:"gateway"`

	// SourcePath is the config file the settings were loaded from (not a YAML field).
	SourcePath string `yaml:"-"`
}

// Lite reports whether the simplified SQLite mode is active.
func (c *Config) Lite() bool { return c.Mode == ModeLite }

type SQLiteConfig struct {
	Path string `yaml:"path"`
}

type ServerConfig struct {
	Listen              string `yaml:"listen"`
	PublicBaseURL       string `yaml:"public_base_url"`
	DistDir             string `yaml:"dist_dir"`
	StatsUTCOffsetHours int    `yaml:"stats_utc_offset_hours"`
	TrustProxyHeaders   bool   `yaml:"trust_proxy_headers"`
}

type AdminConfig struct {
	Username        string `yaml:"username"`
	Password        string `yaml:"password"`
	SessionTTLHours int    `yaml:"session_ttl_hours"`
}

type MySQLConfig struct {
	Host                   string `yaml:"host"`
	Port                   int    `yaml:"port"`
	User                   string `yaml:"user"`
	Password               string `yaml:"password"`
	Database               string `yaml:"database"`
	MaxOpenConns           int    `yaml:"max_open_conns"`
	MaxIdleConns           int    `yaml:"max_idle_conns"`
	ConnMaxLifetimeMinutes int    `yaml:"conn_max_lifetime_minutes"`
}

type RedisConfig struct {
	Host      string `yaml:"host"`
	Port      int    `yaml:"port"`
	Password  string `yaml:"password"`
	DB        int    `yaml:"db"`
	KeyPrefix string `yaml:"key_prefix"`
}

type GatewayConfig struct {
	ResponseHeaderTimeoutSeconds int     `yaml:"response_header_timeout_seconds"`
	UpstreamTimeoutSeconds       int     `yaml:"upstream_timeout_seconds"`
	CooldownSeconds              int     `yaml:"cooldown_seconds"`
	MaxRequestBodyBytes          int64   `yaml:"max_request_body_bytes"`
	MaxUpstreamErrorBytes        int64   `yaml:"max_upstream_error_bytes"`
	LatencyEWMAAlpha             float64 `yaml:"latency_ewma_alpha"`
	DefaultAnthropicVersion      string  `yaml:"default_anthropic_version"`
}

var dbNameRe = regexp.MustCompile(`^[A-Za-z0-9_]{1,64}$`)

// Load reads the YAML file, applies defaults and env overrides, then validates.
func Load(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件 %s 失败: %w", path, err)
	}
	cfg := &Config{SourcePath: path}
	if err := yaml.Unmarshal(raw, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	cfg.applyDefaults()
	cfg.applyEnv()
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) applyDefaults() {
	if c.Mode == "" {
		c.Mode = ModeStandard
	}
	if c.SQLite.Path == "" {
		c.SQLite.Path = "./eerouter.db"
	}
	if c.Server.Listen == "" {
		c.Server.Listen = ":8011"
	}
	if c.Server.PublicBaseURL == "" {
		c.Server.PublicBaseURL = "auto"
	}
	if c.Server.DistDir == "" {
		c.Server.DistDir = "./web/dist"
	}
	if c.Admin.Username == "" {
		c.Admin.Username = "admin"
	}
	if c.Admin.SessionTTLHours <= 0 {
		c.Admin.SessionTTLHours = 24
	}
	if c.MySQL.Port == 0 {
		c.MySQL.Port = 3306
	}
	if c.MySQL.Database == "" {
		c.MySQL.Database = "eerouter"
	}
	if c.MySQL.MaxOpenConns <= 0 {
		c.MySQL.MaxOpenConns = 50
	}
	if c.MySQL.MaxIdleConns <= 0 {
		c.MySQL.MaxIdleConns = 10
	}
	if c.MySQL.ConnMaxLifetimeMinutes <= 0 {
		c.MySQL.ConnMaxLifetimeMinutes = 30
	}
	if c.Redis.Port == 0 {
		c.Redis.Port = 6379
	}
	if c.Redis.KeyPrefix == "" {
		c.Redis.KeyPrefix = "eerouter:"
	}
	if c.Gateway.ResponseHeaderTimeoutSeconds <= 0 {
		c.Gateway.ResponseHeaderTimeoutSeconds = 120
	}
	if c.Gateway.UpstreamTimeoutSeconds <= 0 {
		c.Gateway.UpstreamTimeoutSeconds = 600
	}
	if c.Gateway.CooldownSeconds <= 0 {
		c.Gateway.CooldownSeconds = 30
	}
	if c.Gateway.MaxRequestBodyBytes <= 0 {
		c.Gateway.MaxRequestBodyBytes = 20 << 20
	}
	if c.Gateway.MaxUpstreamErrorBytes <= 0 {
		c.Gateway.MaxUpstreamErrorBytes = 1 << 20
	}
	if c.Gateway.LatencyEWMAAlpha <= 0 || c.Gateway.LatencyEWMAAlpha > 1 {
		c.Gateway.LatencyEWMAAlpha = 0.3
	}
	if c.Gateway.DefaultAnthropicVersion == "" {
		c.Gateway.DefaultAnthropicVersion = "2023-06-01"
	}
}

func (c *Config) applyEnv() {
	envStr("EEROUTER_MODE", &c.Mode)
	envStr("EEROUTER_SQLITE_PATH", &c.SQLite.Path)
	envStr("EEROUTER_LISTEN", &c.Server.Listen)
	envStr("EEROUTER_PUBLIC_BASE_URL", &c.Server.PublicBaseURL)
	envStr("EEROUTER_ADMIN_USERNAME", &c.Admin.Username)
	envStr("EEROUTER_ADMIN_PASSWORD", &c.Admin.Password)
	envStr("EEROUTER_MYSQL_HOST", &c.MySQL.Host)
	envInt("EEROUTER_MYSQL_PORT", &c.MySQL.Port)
	envStr("EEROUTER_MYSQL_USER", &c.MySQL.User)
	envStr("EEROUTER_MYSQL_PASSWORD", &c.MySQL.Password)
	envStr("EEROUTER_MYSQL_DATABASE", &c.MySQL.Database)
	envStr("EEROUTER_REDIS_HOST", &c.Redis.Host)
	envInt("EEROUTER_REDIS_PORT", &c.Redis.Port)
	envStr("EEROUTER_REDIS_PASSWORD", &c.Redis.Password)
	envInt("EEROUTER_REDIS_DB", &c.Redis.DB)
	envStr("EEROUTER_REDIS_KEY_PREFIX", &c.Redis.KeyPrefix)
}

func envStr(name string, dst *string) {
	if v, ok := os.LookupEnv(name); ok {
		*dst = v
	}
}

func envInt(name string, dst *int) {
	if v, ok := os.LookupEnv(name); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			*dst = n
		}
	}
}

func (c *Config) Validate() error {
	var errs []string
	if c.Mode != ModeStandard && c.Mode != ModeLite {
		errs = append(errs, "mode 只能是 standard 或 lite")
	}
	if c.Lite() {
		if strings.TrimSpace(c.SQLite.Path) == "" {
			errs = append(errs, "sqlite.path 不能为空")
		}
	} else {
		if c.MySQL.Host == "" || c.MySQL.User == "" {
			errs = append(errs, "mysql.host 与 mysql.user 不能为空")
		}
		if !dbNameRe.MatchString(c.MySQL.Database) {
			errs = append(errs, "mysql.database 只能包含字母、数字和下划线")
		}
		if c.Redis.Host == "" {
			errs = append(errs, "redis.host 不能为空")
		}
	}
	if c.Admin.Username == "" || c.Admin.Password == "" {
		errs = append(errs, "admin.username 与 admin.password 不能为空")
	}
	if c.Server.PublicBaseURL != "auto" {
		if _, err := NormalizeBaseURL(c.Server.PublicBaseURL); err != nil {
			errs = append(errs, "server.public_base_url 配置无效: "+err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, "; "))
	}
	return nil
}

// NormalizeBaseURL validates an absolute http(s) URL without query/fragment
// and returns it without a trailing slash.
func NormalizeBaseURL(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", i18n.E("url.empty")
	}
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		return "", i18n.E("url.protocol")
	}
	rest := s[strings.Index(s, "://")+3:]
	if rest == "" || strings.HasPrefix(rest, "/") {
		return "", i18n.E("url.missingHost")
	}
	if strings.ContainsAny(s, "?# \t\r\n") {
		return "", i18n.E("url.queryOrWhitespace")
	}
	if strings.Contains(rest, "//") {
		return "", i18n.E("url.invalidPath")
	}
	return strings.TrimRight(s, "/"), nil
}
