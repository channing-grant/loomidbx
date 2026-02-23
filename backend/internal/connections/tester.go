// Package connections 的 tester 定义连接测试接口与错误脱敏。
// 调用方通过 context.WithTimeout 控制超时；失败时返回可理解信息且不暴露明文密码。

package connections

import (
	"context"
	"errors"
	"strings"

	"loomidbx/backend/internal/pkg/errcode"
)

// ConnectionTester 用于测试数据源连通性；可注入以便单元测试。
type ConnectionTester interface {
	Test(ctx context.Context, driver, host string, port int, username, password, database string) error
}

// TestConnectionInput 可选请求体，用于用表单/请求中的连接信息测试（未保存时）。
// 若提供且字段齐全则优先于已存储连接。
type TestConnectionInput struct {
	Driver   string
	Host     string
	Port     int
	Username string
	Password string
	Database string
}

// TestConnectionResult 测试连接成功时的返回。
type TestConnectionResult struct {
	OK      bool   `json:"ok"`
	Message string `json:"message,omitempty"`
}

// SanitizeConnectionError 将底层错误转为可对外展示的说明，不包含密码等敏感信息。
func SanitizeConnectionError(err error) (code, message string) {
	if err == nil {
		return "", ""
	}
	code = errcode.ConnTestFailed
	msg := err.Error()
	// 超时
	if errors.Is(err, context.DeadlineExceeded) || strings.Contains(strings.ToLower(msg), "timeout") {
		message = "Connection test timed out"
		return code, message
	}
	// 常见可理解类型（脱敏：不包含密码、连接串）
	lower := strings.ToLower(msg)
	switch {
	case strings.Contains(lower, "connection refused") || strings.Contains(lower, "connect: connection refused"):
		message = "Connection refused (check host and port)"
	case strings.Contains(lower, "no such host") || strings.Contains(lower, "unknown host"):
		message = "Unknown host (check host name)"
	case strings.Contains(lower, "access denied") || strings.Contains(lower, "authentication failed") || strings.Contains(lower, "password"):
		message = "Authentication failed (check username and password)"
	case strings.Contains(lower, "network is unreachable"):
		message = "Network unreachable"
	case strings.Contains(lower, "driver"):
		message = "Unsupported or invalid driver"
	default:
		// 通用：只返回简短摘要，避免泄露 DSN/密码
		message = "Connection test failed"
	}
	return code, message
}
