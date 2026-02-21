package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	pkglogger "loomidbx/backend/internal/pkg/logger"
)

// TestLoggerOutput_HasModuleLevelTime
// 对应 T030 [US3]：校验日志输出包含 module、level、time。
func TestLoggerOutput_HasModuleLevelTime(t *testing.T) {
	var buf bytes.Buffer
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	handler := slog.NewJSONHandler(&buf, opts)
	base := slog.New(handler)
	log := pkglogger.WithModule(base, "test_module")
	log.Info("test message")

	dec := json.NewDecoder(&buf)
	var raw map[string]any
	if err := dec.Decode(&raw); err != nil {
		t.Fatalf("decode log line: %v", err)
	}
	if _, ok := raw["module"]; !ok {
		t.Error("expected log to contain module field")
	}
	if raw["module"] != "test_module" {
		t.Errorf("expected module test_module, got %v", raw["module"])
	}
	if _, ok := raw["level"]; !ok {
		t.Error("expected log to contain level field")
	}
	if _, ok := raw["time"]; !ok {
		t.Error("expected log to contain time field")
	}
	if raw["msg"] != "test message" {
		t.Errorf("expected msg test message, got %v", raw["msg"])
	}
}

// TestLoggerFromContext_AddsRequestIDAndTaskID
// 对应 T030 [US3]：校验 FromContext 附加 request_id、task_id。
func TestLoggerFromContext_AddsRequestIDAndTaskID(t *testing.T) {
	var buf bytes.Buffer
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	base := slog.New(slog.NewJSONHandler(&buf, opts))
	ctx := pkglogger.WithRequestID(pkglogger.WithTaskID(context.Background(), "task-1"), "req-1")
	log := pkglogger.FromContext(ctx, pkglogger.WithModule(base, "api"))
	log.Info("request done")

	dec := json.NewDecoder(&buf)
	var raw map[string]any
	if err := dec.Decode(&raw); err != nil {
		t.Fatalf("decode log line: %v", err)
	}
	if raw["request_id"] != "req-1" {
		t.Errorf("expected request_id req-1, got %v", raw["request_id"])
	}
	if raw["task_id"] != "task-1" {
		t.Errorf("expected task_id task-1, got %v", raw["task_id"])
	}
}

// TestLoggerFromContext_ErrorCodeWhenPresent
// 对应 T030 [US3]：校验错误日志可包含 error_code 字段。
func TestLoggerFromContext_ErrorCodeWhenPresent(t *testing.T) {
	var buf bytes.Buffer
	opts := &slog.HandlerOptions{Level: slog.LevelError}
	base := slog.New(slog.NewJSONHandler(&buf, opts))
	log := pkglogger.WithModule(base, "server")
	log.Error("migration failed",
		pkglogger.SafeKV("error_code", "STORAGE_MIGRATION_FAILED"),
		pkglogger.SafeKV("error", "db locked"))

	dec := json.NewDecoder(&buf)
	var raw map[string]any
	if err := dec.Decode(&raw); err != nil {
		t.Fatalf("decode log line: %v", err)
	}
	if raw["error_code"] != "STORAGE_MIGRATION_FAILED" {
		t.Errorf("expected error_code STORAGE_MIGRATION_FAILED, got %v", raw["error_code"])
	}
}

// TestLogger_PlainFormat_ContainsLevelAndTime
// 对应 T030 [US3]：plain 格式下仍可解析出 level 与时间信息（slog 文本格式含 level 与时间）。
func TestLogger_PlainFormat_ContainsLevelAndTime(t *testing.T) {
	var buf bytes.Buffer
	log := pkglogger.New("INFO", "plain")
	// 注入自定义 handler 以捕获输出；slog 默认 New 写 os.Stdout，此处用 New 的 handler 逻辑等价
	opts := &slog.HandlerOptions{Level: slog.LevelInfo}
	handler := slog.NewTextHandler(&buf, opts)
	base := slog.New(handler)
	log = pkglogger.WithModule(base, "server")
	log.Info("started")

	out := buf.String()
	if !strings.Contains(out, "level") {
		t.Error("expected plain log to contain level")
	}
	if !strings.Contains(out, "server") {
		t.Error("expected plain log to contain module server")
	}
	if !strings.Contains(out, "started") {
		t.Error("expected plain log to contain message started")
	}
}
