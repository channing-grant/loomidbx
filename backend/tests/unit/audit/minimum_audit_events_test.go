// 单元测试：阶段 1 最小审计事件覆盖。
//
// 对应任务：specs/001-stage1-skeleton/tasks.md 中的 T052 [P] ——
// 「编写最小审计事件覆盖测试（启动/停止/配置加载/迁移执行，失败场景断言错误码）」
//
// 完整测试内容：
//   - 模拟并记录本阶段要求的最小审计事件：服务启动、配置加载成功、迁移开始/成功、迁移失败（模拟）、服务停止。
//   - 通过 LoadWithAudit 与 Migrator.RunWithPath/RecordFailure 触发真实审计记录。
//   - 断言六类事件均被记录：SERVICE_START、SERVICE_STOP、CONFIG_LOAD、MIGRATION_START、MIGRATION_SUCCESS、MIGRATION_FAILED。
//   - 断言迁移失败场景下审计事件携带正确错误码（errcode.StorageMigrationFailed）。
package audit

import (
	"context"
	"errors"
	"path/filepath"
	"runtime"
	"testing"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/logger"

	pkgaudit "loomidbx/backend/internal/pkg/audit"
)

func migrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "migrations")
}

// TestMinimumAuditEvents_CoversStage1LifecycleAndFailureCode
// 校验最小生命周期审计事件均被记录，且失败场景带正确错误码。
// 对应 tasks.md T052。
func TestMinimumAuditEvents_CoversStage1LifecycleAndFailureCode(t *testing.T) {
	ctx := context.Background()
	recorder := pkgaudit.NewMemoryRecorder(logger.New("INFO", "json"))

	// service start
	recorder.Record(ctx, pkgaudit.Event{
		Type:    pkgaudit.ServiceStart,
		Module:  "server",
		Result:  "success",
		Message: "service starting",
	})

	// config load success
	_, err := config.LoadWithAudit(ctx, "../../../configs/dev.yaml", recorder)
	if err != nil {
		t.Fatalf("expected config load to succeed in audit coverage test: %v", err)
	}

	// migration start/success + failure（使用临时 DB 与 backend/migrations 目录）
	migrator := dbstore.NewMigrator(logger.New("INFO", "json"), recorder)
	dbPath := filepath.Join(t.TempDir(), "audit_migrator.db")
	if err := migrator.RunWithPath(ctx, dbPath, migrationsDir(t)); err != nil {
		t.Fatalf("expected migrator run to succeed in stage-2 skeleton: %v", err)
	}
	_ = migrator.RecordFailure(ctx, errors.New("forced migration error"))

	// service stop
	recorder.Record(ctx, pkgaudit.Event{
		Type:    pkgaudit.ServiceStop,
		Module:  "server",
		Result:  "success",
		Message: "service stopped",
	})

	events := recorder.Events()
	required := map[pkgaudit.EventType]bool{
		pkgaudit.ServiceStart:     false,
		pkgaudit.ServiceStop:      false,
		pkgaudit.ConfigLoad:       false,
		pkgaudit.MigrationStart:   false,
		pkgaudit.MigrationSuccess: false,
		pkgaudit.MigrationFailed:  false,
	}

	var failureCode string
	for _, event := range events {
		if _, ok := required[event.Type]; ok {
			required[event.Type] = true
		}
		if event.Type == pkgaudit.MigrationFailed {
			failureCode = event.ErrorCode
		}
	}

	for eventType, seen := range required {
		if !seen {
			t.Fatalf("expected minimum audit event %s to be recorded", eventType)
		}
	}

	if failureCode != errcode.StorageMigrationFailed {
		t.Fatalf("expected migration failure code %s, got %s", errcode.StorageMigrationFailed, failureCode)
	}
}
