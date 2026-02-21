package dbstore

import (
	"context"
	"log/slog"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/logger"
)

// Migrator 封装迁移执行及对应审计日志。
type Migrator struct {
	log   *slog.Logger
	audit audit.Recorder
}

// NewMigrator 创建迁移执行器，可选的日志与审计记录器。
//
// 输入：
//   - log: 可选的模块日志，用于迁移日志。
//   - recorder: 可选的审计记录器，用于迁移生命周期事件。
//
// 输出：
//   - *Migrator: 迁移执行器实例。
func NewMigrator(log *slog.Logger, recorder audit.Recorder) *Migrator {
	return &Migrator{
		log:   log,
		audit: recorder,
	}
}

// Run 执行当前阶段的迁移生命周期钩子。
//
// 输入：
//   - ctx: 为与请求无关的执行上下文。
//
// 输出：
//   - 成功为 nil；
//   - 迁移执行失败时返回非 nil 错误。
func (m *Migrator) Run(ctx context.Context) error {
	if m.audit != nil {
		m.audit.Record(ctx, audit.Event{
			Type:    audit.MigrationStart,
			Module:  "dbstore",
			Result:  "success",
			Message: "migration started",
		})
	}

	// 阶段 2 仅保留审计钩子，迁移执行为占位骨架。
	if m.audit != nil {
		m.audit.Record(ctx, audit.Event{
			Type:    audit.MigrationSuccess,
			Module:  "dbstore",
			Result:  "success",
			Message: "migration completed",
		})
	}

	if m.log != nil {
		logger.FromContext(ctx, m.log).Info("migrator run completed")
	}
	return nil
}

// RecordFailure 记录标准化的迁移失败审计事件。
//
// 输入：
//   - ctx: 与请求无关的执行上下文。
//   - err: 原始迁移错误。
//
// 输出：返回同一 err 供调用方链式处理。
func (m *Migrator) RecordFailure(ctx context.Context, err error) error {
	if m.audit != nil {
		m.audit.Record(ctx, audit.Event{
			Type:      audit.MigrationFailed,
			Module:    "dbstore",
			Result:    "failed",
			ErrorCode: errcode.StorageMigrationFailed,
			Message:   err.Error(),
		})
	}
	return err
}
