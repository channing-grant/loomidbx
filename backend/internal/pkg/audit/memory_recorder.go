package audit

import (
	"context"
	"log/slog"
	"sync"
	"time"

	// 项目本地
	"loomidbx/backend/internal/pkg/logger"
)

// Recorder 为审计事件输出的最小抽象。
type Recorder interface {
	// Record 持久化一条审计事件。
	//
	// 输入：
	//   - ctx: 为携带关联标识的执行上下文。
	//   - event: 为待持久化的审计事件。
	//
	// 输出：无。
	Record(ctx context.Context, event Event)
}

// MemoryRecorder 在内存中保存审计事件并同步写入日志。
type MemoryRecorder struct {
	log    *slog.Logger
	mu     sync.RWMutex
	events []Event
}

// NewMemoryRecorder 创建内存审计记录器。
//
// 输入：
//   - log: 为可选日志，nil 时使用 slog.Default。
//
// 输出：
//   - *MemoryRecorder: 在进程内存中保存全部事件。
func NewMemoryRecorder(log *slog.Logger) *MemoryRecorder {
	if log == nil {
		log = slog.Default()
	}
	return &MemoryRecorder{log: log}
}

// Record 追加一条事件并写一条结构化审计日志。
//
// 输入：ctx 携带请求/任务元数据；event 为待存储并记录的审计事件。
// 输出：无。
func (r *MemoryRecorder) Record(ctx context.Context, event Event) {
	event.At = time.Now().UTC()
	if event.Result == "" {
		event.Result = "success"
	}

	// 保留内存副本供测试与验收脚本断言最小审计覆盖。
	r.mu.Lock()
	r.events = append(r.events, event)
	r.mu.Unlock()

	l := logger.FromContext(ctx, r.log).With(
		"audit_event", string(event.Type),
		"result", event.Result,
		"module", event.Module,
	)
	if event.ErrorCode != "" {
		l = l.With(logger.SafeKV("error_code", event.ErrorCode))
	}
	if event.Message != "" {
		l = l.With(logger.SafeKV("message", event.Message))
	}
	l.Info("audit event recorded")
}

// Events 返回已记录事件的快照副本。
//
// 输入：无。
//
// 输出：
//   - []Event: 副本切片，可安全用于只读断言。
func (r *MemoryRecorder) Events() []Event {
	r.mu.RLock()
	defer r.mu.RUnlock()

	copied := make([]Event, len(r.events))
	copy(copied, r.events)
	return copied
}
