package config

import (
	"context"
	"os"
	"strconv"

	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/errcode"

	"gopkg.in/yaml.v3"
)

// SaveToPath 将配置写入 YAML 文件（用于配置库切换后持久化 storage 等）。
func SaveToPath(path string, cfg Config) error {
	raw, err := yaml.Marshal(&cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0644)
}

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

	// Schema 控制 Schema 扫描与浏览相关的性能与分页配置。
	Schema SchemaConfig `yaml:"schema"`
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

// StorageConfig 存放存储连接配置；支持通过环境变量/配置文件指定类型与连接串，切换后需重启生效。
type StorageConfig struct {
	// Driver 为存储驱动：sqlite（默认）、mysql、postgres 等；本阶段仅实现 sqlite。
	Driver string `yaml:"driver"`

	// DSNOrPath 为连接串或 SQLite 文件路径；与 driver 对应。
	DSNOrPath string `yaml:"dsn_or_path"`

	// SQLitePath 为 SQLite 数据库文件路径（兼容旧配置）；若 DSNOrPath 为空则使用此字段。
	SQLitePath string `yaml:"sqlite_path"`
}

// EffectiveStoragePath 返回当前驱动下用于打开存储的路径或 DSN（sqlite 为文件路径）。
// 供启动时 OpenSQLite/OpenStore 使用；Driver 为空时视为 sqlite。
func (s *StorageConfig) EffectiveStoragePath() string {
	driver := s.Driver
	if driver == "" {
		driver = "sqlite"
	}
	if driver == "sqlite" {
		if s.DSNOrPath != "" {
			return s.DSNOrPath
		}
		if s.SQLitePath != "" {
			return s.SQLitePath
		}
		return "data/loomidbx.db"
	}
	return s.DSNOrPath
}

// SecurityConfig 存放零出网、会话、限流等安全相关配置。
type SecurityConfig struct {
	// AllowExternalEgress 为 true 时允许出站访问外网。
	AllowExternalEgress bool `yaml:"allow_external_egress"`

	// SessionExpiryHours 会话过期时间（小时），默认 8。
	SessionExpiryHours int `yaml:"session_expiry_hours"`

	// RateLimitMaxAttempts 登录限流：同一账号允许的最大失败次数，默认 5。
	RateLimitMaxAttempts int `yaml:"rate_limit_max_attempts"`

	// RateLimitWindowMinutes 登录限流时间窗（分钟），默认 5。
	RateLimitWindowMinutes int `yaml:"rate_limit_window_minutes"`

	// ConnectionTestTimeoutSeconds 连接测试超时（秒），默认 10。
	ConnectionTestTimeoutSeconds int `yaml:"connection_test_timeout_seconds"`

	// AdminInitialPassword 内置管理员初始密码（仅在建库/首次创建 admin 时使用）；可被环境变量覆盖。
	AdminInitialPassword string `yaml:"admin_initial_password"`
}

// SchemaConfig 存放 Schema 扫描与浏览模块的运行参数。
type SchemaConfig struct {
	// Scan 控制一次 Schema 扫描任务的最大持续时间等参数。
	Scan SchemaScanConfig `yaml:"scan"`

	// TableList 控制表列表等分页接口的默认与最大分页大小。
	TableList SchemaTableListConfig `yaml:"tableList"`
}

// SchemaScanConfig 为扫描任务相关配置。
type SchemaScanConfig struct {
	// MaxDurationSeconds 为单次 Schema 扫描任务允许的最大持续时间（秒）。
	// 计划要求默认 120，允许范围约束在 [30, 600]，超出范围时按边界值回退。
	MaxDurationSeconds int `yaml:"maxDurationSeconds"`
}

// SchemaTableListConfig 为表列表等分页接口相关配置。
type SchemaTableListConfig struct {
	// DefaultLimit 为默认分页大小（如未显式传入 limit 时使用）。
	// 计划要求默认 50，且不得超过 MaxLimit。
	DefaultLimit int `yaml:"defaultLimit"`

	// MaxLimit 为允许的最大分页大小上限。
	// 计划要求默认 200，且不允许配置超过 200；超出范围时回退到边界值。
	MaxLimit int `yaml:"maxLimit"`
}

// normalize 规范化 SchemaConfig 中的值，确保满足计划中描述的约束与默认值。
func (s *SchemaConfig) normalize() {
	// 扫描最大时长：默认 120，限制在 [30, 600]。
	if s.Scan.MaxDurationSeconds <= 0 {
		s.Scan.MaxDurationSeconds = 120
	}
	if s.Scan.MaxDurationSeconds < 30 {
		s.Scan.MaxDurationSeconds = 30
	}
	if s.Scan.MaxDurationSeconds > 600 {
		s.Scan.MaxDurationSeconds = 600
	}

	// 表列表最大分页大小：默认 200，限制在 (0, 200]，仅允许减小不允许超过 200。
	if s.TableList.MaxLimit <= 0 {
		s.TableList.MaxLimit = 200
	}
	if s.TableList.MaxLimit > 200 {
		s.TableList.MaxLimit = 200
	}

	// 默认分页大小：默认 50，限制在 (0, MaxLimit]，超出时回退到就近边界值。
	if s.TableList.DefaultLimit <= 0 {
		s.TableList.DefaultLimit = 50
	}
	if s.TableList.DefaultLimit > s.TableList.MaxLimit {
		s.TableList.DefaultLimit = s.TableList.MaxLimit
	}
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
			Driver:     "sqlite",
			DSNOrPath:  "",
			SQLitePath: "data/loomidbx.db",
		},
		Security: SecurityConfig{
			AllowExternalEgress:          false,
			SessionExpiryHours:           8,
			RateLimitMaxAttempts:         5,
			RateLimitWindowMinutes:       5,
			ConnectionTestTimeoutSeconds: 10,
		},
		Schema: SchemaConfig{
			Scan: SchemaScanConfig{
				MaxDurationSeconds: 120,
			},
			TableList: SchemaTableListConfig{
				DefaultLimit: 50,
				MaxLimit:     200,
			},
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
	// 在应用环境变量覆盖后，对 Schema 模块相关配置做归一化校验，确保满足约束。
	cfg.Schema.normalize()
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

	if driver := os.Getenv("LOOMIDBX_STORAGE_DRIVER"); driver != "" {
		cfg.Storage.Driver = driver
	}
	if dsn := os.Getenv("LOOMIDBX_DSN_OR_PATH"); dsn != "" {
		cfg.Storage.DSNOrPath = dsn
	}
	if dbPath := os.Getenv("LOOMIDBX_SQLITE_PATH"); dbPath != "" {
		cfg.Storage.SQLitePath = dbPath
	}

	if allow := os.Getenv("LOOMIDBX_ALLOW_EXTERNAL_EGRESS"); allow == "true" {
		cfg.Security.AllowExternalEgress = true
	}
	if v := os.Getenv("LOOMIDBX_SESSION_EXPIRY_HOURS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Security.SessionExpiryHours = n
		}
	}
	if v := os.Getenv("LOOMIDBX_RATE_LIMIT_MAX_ATTEMPTS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Security.RateLimitMaxAttempts = n
		}
	}
	if v := os.Getenv("LOOMIDBX_RATE_LIMIT_WINDOW_MINUTES"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Security.RateLimitWindowMinutes = n
		}
	}
	if v := os.Getenv("LOOMIDBX_CONNECTION_TEST_TIMEOUT_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			cfg.Security.ConnectionTestTimeoutSeconds = n
		}
	}
	if v := os.Getenv("LOOMIDBX_ADMIN_INITIAL_PASSWORD"); v != "" {
		cfg.Security.AdminInitialPassword = v
	}

	// Schema 扫描最大持续时间（秒）。
	if v := os.Getenv("LOOMIDBX_SCHEMA_SCAN_MAX_DURATION_SECONDS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Schema.Scan.MaxDurationSeconds = n
		}
	}
	// 表列表默认分页大小。
	if v := os.Getenv("LOOMIDBX_SCHEMA_TABLELIST_DEFAULT_LIMIT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Schema.TableList.DefaultLimit = n
		}
	}
	// 表列表最大分页大小。
	if v := os.Getenv("LOOMIDBX_SCHEMA_TABLELIST_MAX_LIMIT"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Schema.TableList.MaxLimit = n
		}
	}
}
