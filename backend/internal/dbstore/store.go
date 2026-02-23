// Package dbstore 提供配置存储的打开、初始化、迁移与 CRUD 抽象。
// store.go 定义 Store 接口及 User/Session/Environment/Connection/Audit 模型。
// 主键与关联 ID 使用 ULID 字符串，便于数据迁移与跨库唯一性。

package dbstore

import (
	"context"
)

// User 可登录身份；本阶段仅内置 Admin。
type User struct {
	ID           string   `gorm:"column:id;primaryKey" db:"id"`
	Username     string   `gorm:"column:username;uniqueIndex" db:"username"`
	PasswordHash string   `gorm:"column:password_hash" db:"password_hash"`
	Role         string   `gorm:"column:role" db:"role"`
	CreatedAt    DateTime `gorm:"column:created_at" db:"created_at"`
	UpdatedAt    DateTime `gorm:"column:updated_at" db:"updated_at"`
}

// Session 会话；关联 User，有过期时间。
type Session struct {
	ID        string   `gorm:"column:id;primaryKey" db:"id"`
	UserID    string   `gorm:"column:user_id" db:"user_id"`
	ExpiresAt DateTime `gorm:"column:expires_at" db:"expires_at"`
	CreatedAt DateTime `gorm:"column:created_at" db:"created_at"`
}

// Environment 环境；名称全局唯一。Source 与 MigratedAt 用于区分迁移来源（data-model §7）。
type Environment struct {
	ID         string    `gorm:"column:id;primaryKey" db:"id"`
	Name       string    `gorm:"column:name;uniqueIndex" db:"name"`
	Source     string    `gorm:"column:source" db:"source"`           // "local" | "migrated"
	MigratedAt *DateTime `gorm:"column:migrated_at" db:"migrated_at"` // 仅迁移写入时非空
	CreatedAt  DateTime  `gorm:"column:created_at" db:"created_at"`
	UpdatedAt  DateTime  `gorm:"column:updated_at" db:"updated_at"`
}

// Connection 数据源连接；归属某一 Environment。Source 与 MigratedAt 用于区分迁移来源（data-model §7）。
type Connection struct {
	ID            string    `gorm:"column:id;primaryKey" db:"id"`
	EnvironmentID string    `gorm:"column:environment_id" db:"environment_id"`
	Name          string    `gorm:"column:name" db:"name"`
	Driver        string    `gorm:"column:driver" db:"driver"`
	Host          string    `gorm:"column:host" db:"host"`
	Port          int       `gorm:"column:port" db:"port"`
	Username      string    `gorm:"column:username" db:"username"`
	PasswordEnc   string    `gorm:"column:password_enc" db:"password_enc"`
	Database      string    `gorm:"column:database" db:"database"`
	Source        string    `gorm:"column:source" db:"source"`           // "local" | "migrated"
	MigratedAt    *DateTime `gorm:"column:migrated_at" db:"migrated_at"` // 仅迁移写入时非空
	CreatedAt     DateTime  `gorm:"column:created_at" db:"created_at"`
	UpdatedAt     DateTime  `gorm:"column:updated_at" db:"updated_at"`
}

// AuditLogEntry 安全审计日志一条记录；仅追加。
type AuditLogEntry struct {
	ID        string   `gorm:"column:id;primaryKey" db:"id"`
	EventType string   `gorm:"column:event_type" db:"event_type"`
	Module    string   `gorm:"column:module" db:"module"`
	Result    string   `gorm:"column:result" db:"result"`
	ErrorCode *string  `gorm:"column:error_code" db:"error_code"`
	Message   *string  `gorm:"column:message" db:"message"`
	UserID    *string  `gorm:"column:user_id" db:"user_id"`
	RequestID *string  `gorm:"column:request_id" db:"request_id"`
	CreatedAt DateTime `gorm:"column:created_at" db:"created_at"`
}

// TableName 实现 GORM Tabler，表名为 security_audit_log。
func (AuditLogEntry) TableName() string {
	return "security_audit_log"
}

// Store 配置库 CRUD 抽象；支持多后端（如 SQLite）。所有 ID 为 ULID 字符串。
type Store interface {
	// User
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	CreateUser(ctx context.Context, u *User) error

	// Session
	GetSessionByID(ctx context.Context, id string) (*Session, error)
	CreateSession(ctx context.Context, s *Session) error
	DeleteSession(ctx context.Context, id string) error
	DeleteSessionsByUserID(ctx context.Context, userID string) error

	// Environment
	GetEnvironmentByID(ctx context.Context, id string) (*Environment, error)
	GetEnvironmentByName(ctx context.Context, name string) (*Environment, error)
	ListEnvironments(ctx context.Context) ([]Environment, error)
	ListEnvironmentsPaginated(ctx context.Context, offset, limit int) ([]Environment, int64, error)
	CreateEnvironment(ctx context.Context, e *Environment) error
	UpdateEnvironment(ctx context.Context, e *Environment) error
	DeleteEnvironment(ctx context.Context, id string) error

	// Connection
	GetConnectionByID(ctx context.Context, id string) (*Connection, error)
	ListConnectionsByEnvironmentID(ctx context.Context, environmentID string) ([]Connection, error)
	ListConnectionsPaginated(ctx context.Context, environmentID string, offset, limit int) ([]Connection, int64, error)
	CreateConnection(ctx context.Context, c *Connection) error
	UpdateConnection(ctx context.Context, c *Connection) error
	DeleteConnection(ctx context.Context, id string) error
	DeleteConnectionsByEnvironmentID(ctx context.Context, environmentID string) error

	// Audit
	InsertAuditLog(ctx context.Context, e *AuditLogEntry) error
}
