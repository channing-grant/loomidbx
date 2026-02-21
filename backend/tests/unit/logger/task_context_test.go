package logger

import (
	"context"
	"testing"

	pkglogger "loomidbx/backend/internal/pkg/logger"
)

// TestTaskIDFromContext_Empty_ReturnsDash
// 对应 T032 [US3]：后台任务日志 task_id 兜底，无 task_id 时返回 "-"。
func TestTaskIDFromContext_Empty_ReturnsDash(t *testing.T) {
	ctx := context.Background()
	got := pkglogger.TaskIDFromContext(ctx)
	if got != "-" {
		t.Errorf("expected task_id fallback \"-\", got %q", got)
	}
}

// TestTaskIDFromContext_Set_ReturnsValue
// 对应 T032 [US3]：设置 task_id 后 FromContext 使用该值。
func TestTaskIDFromContext_Set_ReturnsValue(t *testing.T) {
	ctx := pkglogger.WithTaskID(context.Background(), "task-abc")
	got := pkglogger.TaskIDFromContext(ctx)
	if got != "task-abc" {
		t.Errorf("expected task_id task-abc, got %q", got)
	}
}

// TestFromContext_NoTaskID_LogsDash
// 对应 T032 [US3]：FromContext 在无 task_id 时附加的 task_id 为 "-"。
func TestFromContext_NoTaskID_LogsDash(t *testing.T) {
	ctx := context.Background()
	log := pkglogger.FromContext(ctx, nil)
	if log == nil {
		t.Fatal("FromContext must not return nil logger")
	}
	got := pkglogger.TaskIDFromContext(ctx)
	if got != "-" {
		t.Errorf("expected task_id \"-\" when not set, got %q", got)
	}
}

// TestTaskIDFromContext_EmptyString_ReturnsDash
// 对应 T032 [US3]：task_id 为空字符串时按缺省处理为 "-"。
func TestTaskIDFromContext_EmptyString_ReturnsDash(t *testing.T) {
	ctx := pkglogger.WithTaskID(context.Background(), "")
	got := pkglogger.TaskIDFromContext(ctx)
	if got != "-" {
		t.Errorf("expected empty task_id to fallback to \"-\", got %q", got)
	}
}
