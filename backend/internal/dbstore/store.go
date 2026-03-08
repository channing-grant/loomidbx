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

// SchemaScanJob 为一次 Schema 扫描任务的持久化记录，对齐 specs/003-schema-scan/data-model.md。
type SchemaScanJob struct {
	ID             string   `gorm:"column:id;primaryKey" db:"id"`
	ConnectionID   string   `gorm:"column:connection_id" db:"connection_id"`
	DatasourceType string   `gorm:"column:datasource_type" db:"datasource_type"`
	RequestedBy    string   `gorm:"column:requested_by" db:"requested_by"`
	RequestedAt    DateTime `gorm:"column:requested_at" db:"requested_at"`
	StartedAt      *DateTime `gorm:"column:started_at" db:"started_at"`
	CompletedAt    *DateTime `gorm:"column:completed_at" db:"completed_at"`
	Status         string   `gorm:"column:status" db:"status"`
	Mode           string   `gorm:"column:mode" db:"mode"`
	Filter         string   `gorm:"column:filter" db:"filter"` // JSON 文本，空字符串表示未设置过滤。

	TablesScanned  int     `gorm:"column:tables_scanned" db:"tables_scanned"`
	ColumnsScanned int     `gorm:"column:columns_scanned" db:"columns_scanned"`
	ErrorCode      *string `gorm:"column:error_code" db:"error_code"`
	ErrorMessage   *string `gorm:"column:error_message" db:"error_message"`
	SnapshotID     *string `gorm:"column:snapshot_id" db:"snapshot_id"`
}

// SchemaSnapshot 为某连接在一次扫描后的 Schema 快照记录，仅保留每个 connection_id 的最新成功快照。
type SchemaSnapshot struct {
	ID               string   `gorm:"column:id;primaryKey" db:"id"`
	ConnectionID     string   `gorm:"column:connection_id" db:"connection_id"`
	DatasourceType   string   `gorm:"column:datasource_type" db:"datasource_type"`
	ScanJobID        string   `gorm:"column:scan_job_id" db:"scan_job_id"`
	CreatedAt        DateTime `gorm:"column:created_at" db:"created_at"`
	SchemaVersion    *string  `gorm:"column:schema_version" db:"schema_version"`
	TablesCount      int      `gorm:"column:tables_count" db:"tables_count"`
	ColumnsCount     int      `gorm:"column:columns_count" db:"columns_count"`
	HasRelationships bool     `gorm:"column:has_relationships" db:"has_relationships"`
}

// SchemaTable 为 Schema 快照中的业务表记录。
type SchemaTable struct {
	ID         string  `gorm:"column:id;primaryKey" db:"id"`
	SnapshotID string  `gorm:"column:snapshot_id" db:"snapshot_id"`
	SchemaName *string `gorm:"column:schema_name" db:"schema_name"`
	TableName  string  `gorm:"column:table_name" db:"table_name"`
	RowEstimate *int64 `gorm:"column:row_estimate" db:"row_estimate"`
	Comment    *string `gorm:"column:comment" db:"comment"`
}

// SchemaColumn 为 Schema 表中的列记录。
type SchemaColumn struct {
	ID                 string  `gorm:"column:id;primaryKey" db:"id"`
	TableID            string  `gorm:"column:table_id" db:"table_id"`
	ColumnName         string  `gorm:"column:column_name" db:"column_name"`
	OrdinalPosition    int     `gorm:"column:ordinal_position" db:"ordinal_position"`
	DataType           string  `gorm:"column:data_type" db:"data_type"`
	NativeType         string  `gorm:"column:native_type" db:"native_type"`
	IsNullable         bool    `gorm:"column:is_nullable" db:"is_nullable"`
	IsPrimaryKey       bool    `gorm:"column:is_primary_key" db:"is_primary_key"`
	PKConstraintID     *string `gorm:"column:pk_constraint_id" db:"pk_constraint_id"`
	IsUnique           bool    `gorm:"column:is_unique" db:"is_unique"`
	UniqueConstraintID *string `gorm:"column:unique_constraint_id" db:"unique_constraint_id"`
	IsAutoIncrement    bool    `gorm:"column:is_auto_increment" db:"is_auto_increment"`
	DefaultValue       *string `gorm:"column:default_value" db:"default_value"`
	Comment            *string `gorm:"column:comment" db:"comment"`
}

// SchemaConstraint 为多列主键/多列唯一约束记录，单列约束仅依赖列上的标志位。
type SchemaConstraint struct {
	ID      string   `gorm:"column:id;primaryKey" db:"id"`
	TableID string   `gorm:"column:table_id" db:"table_id"`
	Name    *string  `gorm:"column:name" db:"name"`
	Type    string   `gorm:"column:type" db:"type"` // primary_key | unique
	Columns string   `gorm:"column:columns" db:"columns"` // JSON 序列化的列名有序列表。
}

// SchemaRelationship 为表间引用关系记录，来源可为自动识别(auto)或用户手动(user)。
type SchemaRelationship struct {
	ID             string  `gorm:"column:id;primaryKey" db:"id"`
	SnapshotID     string  `gorm:"column:snapshot_id" db:"snapshot_id"`
	Source         string  `gorm:"column:source" db:"source"` // auto | user
	FromTableID    string  `gorm:"column:from_table_id" db:"from_table_id"`
	ToTableID      string  `gorm:"column:to_table_id" db:"to_table_id"`
	FKConstraintID *string `gorm:"column:fk_constraint_id" db:"fk_constraint_id"`
	FromColumns    string  `gorm:"column:from_columns" db:"from_columns"` // JSON 序列化列名列表
	ToColumns      string  `gorm:"column:to_columns" db:"to_columns"`     // JSON 序列化列名列表
	ViaTableID     *string `gorm:"column:via_table_id" db:"via_table_id"`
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

	// Schema 扫描任务与快照。

	// CreateSchemaScanJob 插入新的 Schema 扫描任务记录；ID 为空时由实现生成 ULID。
	CreateSchemaScanJob(ctx context.Context, j *SchemaScanJob) error

	// UpdateSchemaScanJob 更新 Schema 扫描任务记录，按主键覆盖可变字段。
	UpdateSchemaScanJob(ctx context.Context, j *SchemaScanJob) error

	// GetSchemaScanJobByID 按 ID 查询 Schema 扫描任务；不存在返回 (nil, nil)。
	GetSchemaScanJobByID(ctx context.Context, id string) (*SchemaScanJob, error)

	// ListSchemaScanJobs 列表查询 Schema 扫描任务；支持按 connection_id 与 status 过滤，返回分页数据与总数。
	// status 为空字符串时不按状态过滤。
	ListSchemaScanJobs(ctx context.Context, connectionID, status string, limit, offset int) ([]SchemaScanJob, int64, error)

	// ListSchemaSnapshots 列出 Schema 快照，支持按 connection_id 过滤，返回分页数据与总数。
	ListSchemaSnapshots(ctx context.Context, connectionID string, limit, offset int) ([]SchemaSnapshot, int64, error)

	// ListSchemaTablesBySnapshotID 列出指定快照下的表列表，支持按表名模糊搜索与 schema 过滤，返回分页数据与总数。
	ListSchemaTablesBySnapshotID(ctx context.Context, snapshotID, search, schema string, limit, offset int) ([]SchemaTable, int64, error)

	// GetSchemaTableByID 按 ID 查询单个表记录；不存在返回 (nil, nil)。
	GetSchemaTableByID(ctx context.Context, id string) (*SchemaTable, error)

	// ListSchemaColumnsByTableID 列出指定表下的全部列，按 ordinal_position 升序。
	ListSchemaColumnsByTableID(ctx context.Context, tableID string) ([]SchemaColumn, error)

	// ListSchemaConstraintsByTableID 列出指定表下的全部多列约束。
	ListSchemaConstraintsByTableID(ctx context.Context, tableID string) ([]SchemaConstraint, error)

	// ListSchemaRelationshipsByTableID 列出与指定表相关的全部关系（from_table_id 或 to_table_id 等于该表）。
	ListSchemaRelationshipsByTableID(ctx context.Context, tableID string) ([]SchemaRelationship, error)

	// ListSchemaRelationshipsBySnapshotID 列出指定快照下的全部关系。
	ListSchemaRelationshipsBySnapshotID(ctx context.Context, snapshotID string) ([]SchemaRelationship, error)

	// GetSchemaSnapshotByID 按 ID 查询单个快照；不存在返回 (nil, nil)。
	GetSchemaSnapshotByID(ctx context.Context, id string) (*SchemaSnapshot, error)

	// GetSchemaRelationshipByID 按 ID 查询单个关系；不存在返回 (nil, nil)。
	GetSchemaRelationshipByID(ctx context.Context, id string) (*SchemaRelationship, error)

	// CreateSchemaRelationship 插入一条关系记录；ID 为空时由实现生成 ULID。
	CreateSchemaRelationship(ctx context.Context, r *SchemaRelationship) error

	// UpdateSchemaRelationship 更新关系记录（from_columns、to_columns 等可变字段）。
	UpdateSchemaRelationship(ctx context.Context, r *SchemaRelationship) error

	// DeleteSchemaRelationship 按 ID 删除关系记录。
	DeleteSchemaRelationship(ctx context.Context, id string) error

	// ReplaceSchemaSnapshotAggregate 将某连接的 Schema 快照及其子对象整体替换为给定聚合：
	// - 若该连接已有快照，则在事务中删除旧快照及其表/列/约束/关系记录；
	// - 插入新的快照及其表/列/约束/关系。
	ReplaceSchemaSnapshotAggregate(
		ctx context.Context,
		snapshot *SchemaSnapshot,
		tables []SchemaTable,
		columns []SchemaColumn,
		constraints []SchemaConstraint,
		relationships []SchemaRelationship,
	) error
}
