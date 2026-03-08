package config_test

import (
	"os"
	"testing"

	"loomidbx/backend/internal/pkg/config"
)

// TestSchemaConfig_Defaults 校验 SchemaConfig 默认值符合 plan.md 约定。
func TestSchemaConfig_Defaults(t *testing.T) {
	cfg := config.Default()

	if got := cfg.Schema.Scan.MaxDurationSeconds; got != 120 {
		t.Fatalf("expected default Scan.MaxDurationSeconds=120, got %d", got)
	}
	if got := cfg.Schema.TableList.DefaultLimit; got != 50 {
		t.Fatalf("expected default TableList.DefaultLimit=50, got %d", got)
	}
	if got := cfg.Schema.TableList.MaxLimit; got != 200 {
		t.Fatalf("expected default TableList.MaxLimit=200, got %d", got)
	}
}

// TestSchemaConfig_EnvOverridesAndClamp 校验环境变量覆盖后会按约束范围回退到边界值。
func TestSchemaConfig_EnvOverridesAndClamp(t *testing.T) {
	t.Setenv("LOOMIDBX_SCHEMA_SCAN_MAX_DURATION_SECONDS", "5")   // 低于下限 30
	t.Setenv("LOOMIDBX_SCHEMA_TABLELIST_DEFAULT_LIMIT", "5000")  // 大于 MaxLimit
	t.Setenv("LOOMIDBX_SCHEMA_TABLELIST_MAX_LIMIT", "1000")      // 大于全局上限 200

	// 需要一个临时空文件作为 Load 输入。
	path := t.TempDir() + "/cfg.yaml"
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("expected Load to succeed with empty yaml, got %v", err)
	}

	if got := cfg.Schema.Scan.MaxDurationSeconds; got != 30 {
		t.Fatalf("expected Scan.MaxDurationSeconds to be clamped to 30, got %d", got)
	}
	if got := cfg.Schema.TableList.MaxLimit; got != 200 {
		t.Fatalf("expected TableList.MaxLimit to be clamped to 200, got %d", got)
	}
	if got := cfg.Schema.TableList.DefaultLimit; got != 200 {
		t.Fatalf("expected TableList.DefaultLimit to be clamped to MaxLimit (200), got %d", got)
	}
}

