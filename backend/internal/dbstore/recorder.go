// Package dbstore 的 recorder 实现将审计事件写入 security_audit_log 的持久化 Recorder。

package dbstore

import (
	"context"
	"log/slog"
	"time"

	"loomidbx/backend/internal/pkg/audit"
)

// DBRecorder 将审计事件写入 Store 的 security_audit_log 表。
type DBRecorder struct {
	store Store
	log   *slog.Logger
}

// NewDBRecorder 创建持久化审计记录器。
//
// 输入：
//   - store: 实现 Store 的实例（如 *SQLiteStore）。
//   - log: 可选日志，nil 时使用 slog.Default。
//
// 输出：
//   - *DBRecorder: 实现 audit.Recorder，Record 时写入 security_audit_log。
func NewDBRecorder(store Store, log *slog.Logger) *DBRecorder {
	if log == nil {
		log = slog.Default()
	}
	return &DBRecorder{store: store, log: log}
}

// Record 将事件写入 security_audit_log；若写入失败仅打日志，不阻塞调用方。
func (r *DBRecorder) Record(ctx context.Context, event audit.Event) {
	at := event.At
	if at.IsZero() {
		at = time.Now().UTC()
	}
	result := event.Result
	if result == "" {
		result = "success"
	}
	entry := &AuditLogEntry{
		EventType: string(event.Type),
		Module:    event.Module,
		Result:    result,
		CreatedAt: DateTime(at),
	}
	if event.ErrorCode != "" {
		entry.ErrorCode = &event.ErrorCode
	}
	if event.Message != "" {
		entry.Message = &event.Message
	}
	entry.UserID = event.UserID
	if event.RequestID != "" {
		entry.RequestID = &event.RequestID
	}
	if err := r.store.InsertAuditLog(ctx, entry); err != nil && r.log != nil {
		r.log.ErrorContext(ctx, "audit log insert failed", "error", err, "event_type", event.Type)
	}
}

// 确保 DBRecorder 实现 audit.Recorder。
var _ audit.Recorder = (*DBRecorder)(nil)
