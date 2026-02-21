package audit

import (
	"context"
	"errors"
	"testing"

	"loomidbx/backend/internal/dbstore"
	pkgaudit "loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/logger"
)

// TestMinimumAuditEvents_CoversStage1LifecycleAndFailureCode
// 对应 T052：校验最小生命周期审计事件均被记录且失败场景带正确错误码。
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

	// migration start/success + failure
	migrator := dbstore.NewMigrator(logger.New("INFO", "json"), recorder)
	if err := migrator.Run(ctx); err != nil {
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
