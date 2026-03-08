package model

import "time"

// SchemaScanStatus 表示 Schema 扫描任务状态。
type SchemaScanStatus string

const (
	SchemaScanStatusPending   SchemaScanStatus = "pending"
	SchemaScanStatusRunning   SchemaScanStatus = "running"
	SchemaScanStatusSucceeded SchemaScanStatus = "succeeded"
	SchemaScanStatusFailed    SchemaScanStatus = "failed"
	SchemaScanStatusCancelled SchemaScanStatus = "cancelled"
)

// SchemaScanMode 表示扫描模式。
type SchemaScanMode string

const (
	SchemaScanModeFull     SchemaScanMode = "full"
	SchemaScanModeFiltered SchemaScanMode = "filtered"
)

// DatasourceType 表示受支持的数据源类型。
type DatasourceType string

const (
	DatasourceMySQL      DatasourceType = "mysql"
	DatasourcePostgres   DatasourceType = "postgres"
	DatasourceSQLServer  DatasourceType = "sqlserver"
	DatasourceOracle     DatasourceType = "oracle"
)

// RelationshipSource 表示关系来源（自动识别或用户手动）。
type RelationshipSource string

const (
	RelationshipSourceAuto RelationshipSource = "auto"
	RelationshipSourceUser RelationshipSource = "user"
)

// SchemaScanJob 表示一次 Schema 扫描任务的生命周期与统计信息。
// 对齐 specs/003-schema-scan/data-model.md 中的 SchemaScanJob。
type SchemaScanJob struct {
	ID             string           `json:"id"`
	ConnectionID   string           `json:"connectionId"`
	DatasourceType DatasourceType   `json:"datasourceType"`
	RequestedBy    string           `json:"requestedBy"`
	RequestedAt    time.Time        `json:"requestedAt"`
	StartedAt      *time.Time       `json:"startedAt,omitempty"`
	CompletedAt    *time.Time       `json:"completedAt,omitempty"`
	Status         SchemaScanStatus `json:"status"`
	Mode           SchemaScanMode   `json:"mode"`
	Filter         map[string]any   `json:"filter,omitempty"`
	TablesScanned  int              `json:"tablesScanned"`
	ColumnsScanned int              `json:"columnsScanned"`
	ErrorCode      string           `json:"errorCode,omitempty"`
	ErrorMessage   string           `json:"errorMessage,omitempty"`
	SnapshotID     string           `json:"snapshotId,omitempty"`
}

// SchemaSnapshot 表示某连接在一次扫描后生成的 Schema 快照。
type SchemaSnapshot struct {
	ID               string         // ULID
	ConnectionID     string         // 关联的数据源连接
	DatasourceType   DatasourceType // 数据源类型
	ScanJobID        string         // 生成该快照的扫描任务 ID
	CreatedAt        time.Time      // 快照创建时间
	SchemaVersion    string         // 可选的 Schema 版本信息
	TablesCount      int            // 表数量
	ColumnsCount     int            // 列数量
	HasRelationships bool           // 是否存在至少一条表间关系
}

// Table 表示快照中的一张业务表（不包含系统表/视图）。
type Table struct {
	ID          string  `json:"id"`                    // 内部表标识（ULID）
	SnapshotID  string  `json:"snapshotId"`            // 所属快照 ID
	SchemaName  *string `json:"schemaName,omitempty"`  // 所属 schema/库名
	TableName   string  `json:"tableName"`             // 表名
	RowEstimate *int64  `json:"rowEstimate,omitempty"` // 估算行数（可选）
	Comment     *string `json:"comment,omitempty"`     // 表注释（可选）
}

// Column 表示表中的一列。
type Column struct {
	ID                 string  `json:"id"`                            // 内部列标识（ULID）
	TableID            string  `json:"tableId"`                       // 所属表 ID
	ColumnName         string  `json:"columnName"`                    // 列名
	OrdinalPosition    int     `json:"ordinalPosition"`               // 列序号
	DataType           string  `json:"dataType"`                      // 归一化数据类型
	NativeType         string  `json:"nativeType"`                    // 数据库原生类型
	IsNullable         bool    `json:"isNullable"`                    // 是否允许 NULL
	IsPrimaryKey       bool    `json:"isPrimaryKey"`                  // 是否主键列
	PKConstraintID     *string `json:"pkConstraintId,omitempty"`      // 多列主键信息的约束 ID；单列主键为 nil
	IsUnique           bool    `json:"isUnique"`                      // 是否唯一约束列
	UniqueConstraintID *string `json:"uniqueConstraintId,omitempty"`  // 多列唯一约束 ID；单列唯一为 nil
	IsAutoIncrement    bool    `json:"isAutoIncrement"`               // 是否自增列
	DefaultValue       *string `json:"defaultValue,omitempty"`        // 默认值表达式（原样存储）
	Comment            *string `json:"comment,omitempty"`             // 列注释
}

// Constraint 仅用于多列主键/多列唯一约束。
type Constraint struct {
	ID      string   `json:"id"`                 // 约束 ID（ULID）
	TableID string   `json:"tableId"`            // 所属表
	Name    *string  `json:"name,omitempty"`     // 约束名称（可选）
	Type    string   `json:"type"`               // primary_key | unique
	Columns []string `json:"columns"`            // 按顺序排列的列名
}

// Relationship 表示两张表之间的引用关系。
type Relationship struct {
	ID             string             `json:"id"`                        // 关系 ID（ULID）
	SnapshotID     string             `json:"snapshotId"`                // 所属快照
	Source         RelationshipSource `json:"source"`                    // auto | user
	FromTableID    string             `json:"fromTableId"`               // 源表（外键所在表）
	ToTableID      string             `json:"toTableId"`                 // 目标表（被引用表）
	FKConstraintID *string            `json:"fkConstraintId,omitempty"`  // 数据库外键约束 ID（可选）
	FromColumns    []string           `json:"fromColumns"`               // 源表列名列表
	ToColumns      []string           `json:"toColumns"`                 // 目标表列名列表
	ViaTableID     *string            `json:"viaTableId,omitempty"`      // 中间表 ID（可选）
}

// SchemaSnapshotAggregate 为一次扫描得到的聚合结果，方便在内存中组合快照与其子对象。
type SchemaSnapshotAggregate struct {
	Snapshot      SchemaSnapshot
	Tables        []Table
	Columns       []Column
	Constraints   []Constraint
	Relationships []Relationship
}

// ErGraphNode 为 ER 图中的表节点，对齐 data-model.md 的 ERGraphView。
type ErGraphNode struct {
	TableID                 string  `json:"tableId"`
	SchemaName              *string `json:"schemaName,omitempty"`
	TableName               string  `json:"tableName"`
	RowEstimate             *int64  `json:"rowEstimate,omitempty"`
	HasOutgoingRelationships bool   `json:"hasOutgoingRelationships"`
	HasIncomingRelationships bool   `json:"hasIncomingRelationships"`
}

// ErGraphEdge 为 ER 图中的关系边。
type ErGraphEdge struct {
	RelationshipID string             `json:"relationshipId"`
	FromTableID    string             `json:"fromTableId"`
	ToTableID      string             `json:"toTableId"`
	Source         RelationshipSource `json:"source"`
	ViaTableID     *string            `json:"viaTableId,omitempty"`
}

// ErGraph 为 ER 图投影，包含节点与边，供前端 v-network-graph 消费。
type ErGraph struct {
	SnapshotID   string       `json:"snapshotId"`
	ConnectionID string       `json:"connectionId"`
	Nodes        []ErGraphNode `json:"nodes"`
	Edges        []ErGraphEdge `json:"edges"`
}

