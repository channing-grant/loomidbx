package config

import (
	"context"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/errcode"
	"os"
	"strconv"

	"gopkg.in/yaml.v3"
)

// Config 为根运行时配置模型。
type Config struct {
	// Server 控制 HTTP 监听地址与端口。
	Server ServerConfig `yaml:"server"`

	// Log 控制运行时日志级别。
	Log LogConfig `yaml:"log"`

	// Storage 控制配置存储后端路径。
	Storage StorageConfig `yaml:"storage"`

	// Security 控制出站策略开关。
	Security SecurityConfig `yaml:"security"`
}

// ServerConfig 存放 HTTP 监听配置。
type ServerConfig struct {
	// Host 为 HTTP 服务监听地址。
	Host string `yaml:"host"`

	// Port 为 HTTP 服务监听端口。
	Port int `yaml:"port"`
}

// LogConfig 存放结构化日志配置。
type LogConfig struct {
	// Level 为最低日志级别（DEBUG/INFO/WARN/ERROR）。
	Level string `yaml:"level"`

	// Format 为输出格式：json（默认）或 plain（控制台可读）。
	Format string `yaml:"format"`
}

// StorageConfig 存放存储连接配置。
type StorageConfig struct {
	// SQLitePath 为 SQLite 数据库文件路径。
	SQLitePath string `yaml:"sqlite_path"`
}

// SecurityConfig 存放零出网相关开关。
type SecurityConfig struct {
	// AllowExternalEgress 为 true 时允许出站访问外网。
	AllowExternalEgress bool `yaml:"allow_external_egress"`
}

// Default 返回阶段 2 基线配置值。
//
// 输入：无。
// 输出：Config 默认配置对象。
func Default() Config {
	return Config{
		Server: ServerConfig{
			Host: "0.0.0.0",
			Port: 8080,
		},
		Log: LogConfig{
			Level:  "INFO",
			Format: "json",
		},
		Storage: StorageConfig{
			SQLitePath: "data/loomidbx.db",
		},
		Security: SecurityConfig{
			AllowExternalEgress: false,
		},
	}
}

// Load 读取 YAML 配置并应用环境变量覆盖。
//
// 输入：
//   - path: 为 YAML 配置文件路径。
//
// 输出：
//   - Config: 为加载后的配置（读取失败时返回默认值）。
//   - error: 在文件读取或 YAML 解析失败时非 nil。
func Load(path string) (Config, error) {
	cfg := Default()
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return cfg, err
	}
	applyEnvOverrides(&cfg)
	return cfg, nil
}

// LoadWithAudit 加载配置并记录配置加载审计事件。
//
// 输入：
//   - ctx: 为审计记录器使用的执行上下文。
//   - path: 为 YAML 配置路径。
//   - recorder: 为可选审计记录器。
//
// 输出：
//   - Config: 为加载后的配置（失败时为默认值）。
//   - error: 在加载失败时非 nil。
func LoadWithAudit(ctx context.Context, path string, recorder audit.Recorder) (Config, error) {
	cfg, err := Load(path)
	if recorder == nil {
		return cfg, err
	}

	if err != nil {
		recorder.Record(ctx, audit.Event{
			Type:      audit.ConfigLoad,
			Module:    "config",
			Result:    "failed",
			ErrorCode: errcode.StartupConfigLoadFail,
			Message:   err.Error(),
		})
		return cfg, err
	}

	recorder.Record(ctx, audit.Event{
		Type:    audit.ConfigLoad,
		Module:  "config",
		Result:  "success",
		Message: "config loaded",
	})
	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	// 环境变量始终覆盖文件/默认值，便于本地调试与 CI。
	if portVal := os.Getenv("LOOMIDBX_SERVER_PORT"); portVal != "" {
		if parsed, err := strconv.Atoi(portVal); err == nil {
			cfg.Server.Port = parsed
		}
	}

	if logLevel := os.Getenv("LOOMIDBX_LOG_LEVEL"); logLevel != "" {
		cfg.Log.Level = logLevel
	}
	if logFormat := os.Getenv("LOOMIDBX_LOG_FORMAT"); logFormat != "" {
		cfg.Log.Format = logFormat
	}

	if dbPath := os.Getenv("LOOMIDBX_SQLITE_PATH"); dbPath != "" {
		cfg.Storage.SQLitePath = dbPath
	}

	if allow := os.Getenv("LOOMIDBX_ALLOW_EXTERNAL_EGRESS"); allow == "true" {
		cfg.Security.AllowExternalEgress = true
	}
}
