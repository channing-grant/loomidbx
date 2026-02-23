package logger

import (
	"testing"

	pkglogger "loomidbx/backend/internal/pkg/logger"
)

// TestSafeKV_RedactsSensitiveFields
// 对应 T049：校验敏感 key（如 password）被脱敏。
func TestSafeKV_RedactsSensitiveFields(t *testing.T) {
	attr := pkglogger.SafeKV("password", "plain")
	if got := attr.Value.Any(); got != "[REDACTED]" {
		t.Fatalf("expected redacted password, got %v", got)
	}
}

// TestSafeKV_RedactsSQLContent
// 对应 T049：校验与 SQL 相关的 key 被脱敏，避免泄露查询结果。
func TestSafeKV_RedactsSQLContent(t *testing.T) {
	attr := pkglogger.SafeKV("sql_result", "SELECT * FROM users")
	if got := attr.Value.Any(); got != "[REDACTED]" {
		t.Fatalf("expected redacted sql content, got %v", got)
	}
}

// TestSafeKV_RedactsDSN 校验 dsn/dsn_or_path 等 key 被脱敏，避免泄露连接串（T043 安全加固）。
func TestSafeKV_RedactsDSN(t *testing.T) {
	attr := pkglogger.SafeKV("dsn_or_path", "file:secret.db")
	if got := attr.Value.Any(); got != "[REDACTED]" {
		t.Fatalf("expected redacted dsn, got %v", got)
	}
}
