// Package schema_inspector 定义 SchemaInspector 接口及各数据库的元数据适配实现。

package schema_inspector

import (
	"context"
	"database/sql"

	"loomidbx/backend/internal/pkg/model"
)

// InspectOptions 描述一次 Schema 扫描所需的上下文信息。
// 具体实现可根据需要选择性使用 Filter 等字段。
type InspectOptions struct {
	// ConnectionID 为配置库中的连接 ID（用于在结果中回填快照的 ConnectionID）。
	ConnectionID string

	// DatasourceType 为数据源类型（mysql/postgres/sqlserver/oracle），对齐 model.DatasourceType。
	DatasourceType model.DatasourceType

	// Mode 为扫描模式（full/filtered），对齐 model.SchemaScanMode。
	Mode model.SchemaScanMode

	// Filter 为可选过滤条件（schemas、table_prefix 等），由调用方约定具体键名。
	Filter map[string]any
}

// SchemaInspector 定义从外部数据库拉取表/列/约束/关系并归一化为统一抽象模型的接口。
// 实现必须遵守只读约束，仅访问信息架构/系统表，不对目标库执行写操作。
type SchemaInspector interface {
	// Inspect 以只读方式从 db 中拉取 Schema 元数据并返回统一抽象模型聚合。
	// 返回值中的 Snapshot/Tables/Columns/Constraints/Relationships 均应使用 ULID 作为 ID。
	Inspect(ctx context.Context, db *sql.DB, opts InspectOptions) (*model.SchemaSnapshotAggregate, error)
}
