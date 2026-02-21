package audit

import (
	"time"
)

// audit 包用于记录最小生命周期审计事件。

// EventType 为单条审计事件的机器可读类型。
type EventType string

// 本阶段仅要求最小审计事件，覆盖已实现能力，不扩展到尚未实现的业务域能力。
const (
	ServiceStart     EventType = "SERVICE_START"     // 服务启动
	ServiceStop      EventType = "SERVICE_STOP"      // 服务停止
	ConfigLoad       EventType = "CONFIG_LOAD"       // 配置加载
	MigrationStart   EventType = "MIGRATION_START"   // 迁移开始
	MigrationSuccess EventType = "MIGRATION_SUCCESS" // 迁移成功
	MigrationFailed  EventType = "MIGRATION_FAILED"  // 迁移失败
)

// Event 为运行时生命周期操作产生的一条审计记录。
type Event struct {
	// Type 标识审计事件种类。
	Type EventType

	// Module 标识产生事件的模块。
	Module string

	// Result 通常为 "success" 或 "failed"。
	Result string

	// ErrorCode 在 Result 为 failed 时存放机器可读错误码。
	ErrorCode string

	// Message 为不含敏感内容的简短摘要。
	Message string

	// At 为事件发生时间（UTC）。
	At time.Time
}
