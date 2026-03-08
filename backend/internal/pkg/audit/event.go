package audit

import (
	"time"
)

// audit 包用于记录最小生命周期审计事件。

// EventType 为单条审计事件的机器可读类型。
type EventType string

// 生命周期与基础设施事件。
const (
	ServiceStart     EventType = "SERVICE_START"     // 服务启动
	ServiceStop      EventType = "SERVICE_STOP"      // 服务停止
	ConfigLoad       EventType = "CONFIG_LOAD"       // 配置加载
	MigrationStart   EventType = "MIGRATION_START"   // 迁移开始
	MigrationSuccess EventType = "MIGRATION_SUCCESS" // 迁移成功
	MigrationFailed  EventType = "MIGRATION_FAILED"  // 迁移失败
)

// 认证相关事件（阶段 2）。
const (
	LOGIN_SUCCESS EventType = "LOGIN_SUCCESS"
	LOGIN_FAILED  EventType = "LOGIN_FAILED"
	LOGOUT        EventType = "LOGOUT"
)

// 环境 CRUD 事件。
const (
	ENVIRONMENT_CREATE EventType = "ENVIRONMENT_CREATE"
	ENVIRONMENT_UPDATE EventType = "ENVIRONMENT_UPDATE"
	ENVIRONMENT_DELETE EventType = "ENVIRONMENT_DELETE"
)

// 连接 CRUD 事件。
const (
	CONNECTION_CREATE EventType = "CONNECTION_CREATE"
	CONNECTION_UPDATE EventType = "CONNECTION_UPDATE"
	CONNECTION_DELETE EventType = "CONNECTION_DELETE"
)

// 配置库切换与迁移事件。
const (
	CONFIG_STORE_SWITCH            EventType = "CONFIG_STORE_SWITCH"
	CONFIG_STORE_MIGRATION_START   EventType = "CONFIG_STORE_MIGRATION_START"
	CONFIG_STORE_MIGRATION_SUCCESS EventType = "CONFIG_STORE_MIGRATION_SUCCESS"
	CONFIG_STORE_MIGRATION_FAILED  EventType = "CONFIG_STORE_MIGRATION_FAILED"
)

// Schema 扫描与浏览相关事件。
const (
	// SCHEMA_SCAN 表示一次 Schema 扫描任务的审计事件（谁在何时对哪条连接发起扫描及结果）。
	SCHEMA_SCAN EventType = "SCHEMA_SCAN"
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

	// UserID 若可识别则记录（登录失败可为空）；为 ULID 字符串。
	UserID *string

	// RequestID 请求追踪 ID。
	RequestID string

	// At 为事件发生时间（UTC）。
	At time.Time
}
