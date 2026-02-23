// Package logger 提供结构化日志与脱敏辅助。
//
// 运行日志必须包含以下字段（章程 III）：
//   - module: 由 WithModule 附加；
//   - level/time: 由 slog 默认输出；
//   - request_id/task_id: 由 FromContext 从 context 附加，task_id 缺省为 "-"；
//   - error_code: 错误场景下由调用方通过 SafeKV("error_code", code) 附加。
package logger

import (
	"context"
	"log/slog"
	"os"
	"strings"
)

// contextKey 为 context 中的键类型。
type contextKey string

const (
	requestIDKey contextKey = "request_id"
	taskIDKey    contextKey = "task_id"
	redacted                = "[REDACTED]"
)

// New 使用指定级别与格式创建 slog 日志器。
//
// 输入：
//   - level: 为文本级别（DEBUG/INFO/WARN/ERROR）。
//   - format: 为 "json"（默认）或 "plain"/"text"（控制台可读）；空字符串视为 "json"。
//
// 输出：
//   - *slog.Logger: 已配置的结构化日志器。
func New(level string, format string) *slog.Logger {
	opts := &slog.HandlerOptions{Level: parseLevel(level)}
	var handler slog.Handler
	if isPlainFormat(format) {
		handler = slog.NewTextHandler(os.Stdout, opts)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}
	return slog.New(handler)
}

// isPlainFormat 判断是否为人类可读格式（plain 或 text）。
func isPlainFormat(format string) bool {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "plain", "text":
		return true
	default:
		return false
	}
}

// WithModule 返回附带 module 字段的日志器。
//
// 输入：
//   - base: 为源日志器。
//   - module: 为要附加的模块名。
//
// 输出：
//   - *slog.Logger: 附带 module 的日志器。
func WithModule(base *slog.Logger, module string) *slog.Logger {
	return base.With("module", module)
}

// WithRequestID 将请求 ID 存入 context。
//
// 输入：
//   - ctx: 为父 context。
//   - requestID: 为请求标识值。
//
// 输出：
//   - context.Context: 携带 request id 的派生 context。
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// RequestIDFromContext 从 context 取出请求 ID。
//
// 输入：
//   - ctx: 为可能携带 request id 的 context。
//
// 输出：
//   - string: 请求 ID，不存在时为空字符串。
func RequestIDFromContext(ctx context.Context) string {
	requestID, _ := ctx.Value(requestIDKey).(string)
	return requestID
}

// WithTaskID 将任务 ID 存入 context。
//
// 输入：
//   - ctx: 为父 context。
//   - taskID: 为任务标识值。
//
// 输出：
//   - context.Context: 携带 task id 的派生 context。
func WithTaskID(ctx context.Context, taskID string) context.Context {
	return context.WithValue(ctx, taskIDKey, taskID)
}

// TaskIDFromContext 从 context 取出任务 ID，缺省为 "-"。
//
// 输入：
//   - ctx: 为可能携带 task id 的 context。
//
// 输出：
//   - string: 任务 ID，不存在时为 "-"。
func TaskIDFromContext(ctx context.Context) string {
	taskID, _ := ctx.Value(taskIDKey).(string)
	if taskID == "" {
		return "-"
	}
	return taskID
}

// FromContext 将 request_id/task_id 附加到日志器。
//
// 输入：
//   - ctx: 携带请求/任务标识。
//   - base: 为源日志器，nil 时使用 slog.Default。
//
// 输出：
//   - *slog.Logger: 附带上下文字段的日志器。
func FromContext(ctx context.Context, base *slog.Logger) *slog.Logger {
	if base == nil {
		base = slog.Default()
	}

	log := base.With("task_id", TaskIDFromContext(ctx))
	if reqID := RequestIDFromContext(ctx); reqID != "" {
		log = log.With("request_id", reqID)
	}
	return log
}

// SafeKV 根据 key 模式对敏感值脱敏后生成 slog 属性。
//
// 输入：
//   - key: 为字段名。
//   - value: 为字段值。
//
// 输出：
//   - slog.Attr: 可能已脱敏的 slog.Attr。
func SafeKV(key string, value any) slog.Attr {
	// 按 key 名脱敏，便于调用方安全记录元数据。
	return slog.Any(key, sanitizeValue(key, value))
}

// sanitizeValue 根据 key 名对敏感值脱敏。
//
// 输入：
//   - key: 为字段名。
//   - value: 为字段值。
//
// 输出：
//   - any: 可能已脱敏的值。
//
// 规则：
//   - 如果 key 包含 "password"、"secret"、"token"、"credential"、"sql"、"result"、"value"、"dsn"，则脱敏。
//   - 否则返回原值。
func sanitizeValue(key string, value any) any {
	lowerKey := strings.ToLower(key)
	sensitiveKeys := []string{
		"password", "secret", "token", "credential", "sql", "result", "value", "dsn",
	}
	for _, part := range sensitiveKeys {
		if strings.Contains(lowerKey, part) {
			return redacted
		}
	}
	return value
}

func parseLevel(level string) slog.Level {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return slog.LevelDebug
	case "WARN":
		return slog.LevelWarn
	case "ERROR":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
