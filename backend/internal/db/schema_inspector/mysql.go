package schema_inspector

import (
	"context"
	"database/sql"
	"fmt"

	"loomidbx/backend/internal/pkg/model"
	"loomidbx/backend/internal/pkg/ulid"
)

// MySQLInspector 实现基于 information_schema 的 MySQL Schema 适配器。
// 仅读取 BASE TABLE，排除 information_schema/mysql/performance_schema/sys 等系统 schema。
type MySQLInspector struct{}

// NewMySQLInspector 创建 MySQL SchemaInspector 实例。
func NewMySQLInspector() *MySQLInspector {
	return &MySQLInspector{}
}

// Inspect 从给定的只读 *sql.DB 中拉取表/列/约束/关系并归一化为 SchemaSnapshotAggregate。
func (m *MySQLInspector) Inspect(ctx context.Context, db *sql.DB, opts InspectOptions) (*model.SchemaSnapshotAggregate, error) {
	if db == nil {
		return nil, fmt.Errorf("db is nil")
	}

	// 仅扫描当前连接默认数据库中的对象，避免跨库扫描。
	var currentSchema sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&currentSchema); err != nil {
		return nil, err
	}
	if !currentSchema.Valid || currentSchema.String == "" {
		return nil, fmt.Errorf("current database is empty; please specify database in connection")
	}
	schemaFilter := currentSchema.String

	snapshotID := ulid.New()
	snapshot := model.SchemaSnapshot{
		ID:             snapshotID,
		ConnectionID:   opts.ConnectionID,
		DatasourceType: opts.DatasourceType,
		ScanJobID:      "",
		// CreatedAt 由调用方在持久化阶段填充，避免与配置库时间源不一致。
	}

	type tableKey struct {
		schema string
		name   string
	}

	tableIDByKey := make(map[tableKey]string)
	var tables []model.Table

	// 1. 表列表（仅当前库，排除系统 schema，仅 BASE TABLE）。
	tableRows, err := db.QueryContext(ctx, `
SELECT
    TABLE_SCHEMA,
    TABLE_NAME,
    TABLE_ROWS,
    TABLE_COMMENT
FROM information_schema.tables
WHERE TABLE_TYPE = 'BASE TABLE'
  AND TABLE_SCHEMA = ?
  AND TABLE_SCHEMA NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys')
`, schemaFilter)
	if err != nil {
		return nil, err
	}
	defer tableRows.Close()

	for tableRows.Next() {
		var schemaName, tableName string
		var tableRowsEstimate sql.NullInt64
		var tableComment sql.NullString
		if err := tableRows.Scan(&schemaName, &tableName, &tableRowsEstimate, &tableComment); err != nil {
			return nil, err
		}
		id := ulid.New()
		key := tableKey{schema: schemaName, name: tableName}
		tableIDByKey[key] = id

		var rowEstimate *int64
		if tableRowsEstimate.Valid {
			v := tableRowsEstimate.Int64
			rowEstimate = &v
		}
		var comment *string
		if tableComment.Valid {
			c := tableComment.String
			comment = &c
		}

		schemaCopy := schemaName
		tables = append(tables, model.Table{
			ID:          id,
			SnapshotID:  snapshotID,
			SchemaName:  &schemaCopy,
			TableName:   tableName,
			RowEstimate: rowEstimate,
			Comment:     comment,
		})
	}
	if err := tableRows.Err(); err != nil {
		return nil, err
	}

	// 2. 列信息。
	var columns []model.Column
	colRows, err := db.QueryContext(ctx, `
SELECT
    TABLE_SCHEMA,
    TABLE_NAME,
    COLUMN_NAME,
    ORDINAL_POSITION,
    DATA_TYPE,
    COLUMN_TYPE,
    IS_NULLABLE,
    COLUMN_KEY,
    COLUMN_DEFAULT,
    EXTRA,
    COLUMN_COMMENT
FROM information_schema.columns
WHERE TABLE_SCHEMA = ?
  AND TABLE_SCHEMA NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys')
ORDER BY TABLE_SCHEMA, TABLE_NAME, ORDINAL_POSITION
`, schemaFilter)
	if err != nil {
		return nil, err
	}
	defer colRows.Close()

	for colRows.Next() {
		var schemaName, tableName, columnName string
		var ordinal int
		var dataType, columnType, isNullable, columnKey string
		var defaultValue, extra, comment sql.NullString

		if err := colRows.Scan(
			&schemaName,
			&tableName,
			&columnName,
			&ordinal,
			&dataType,
			&columnType,
			&isNullable,
			&columnKey,
			&defaultValue,
			&extra,
			&comment,
		); err != nil {
			return nil, err
		}

		key := tableKey{schema: schemaName, name: tableName}
		tableID, ok := tableIDByKey[key]
		if !ok {
			// 若列所属表不在前一步结果中（理论上不应发生），跳过该列以避免产生悬空引用。
			continue
		}

		id := ulid.New()
		isPK := columnKey == "PRI"
		isUnique := columnKey == "UNI"
		isAuto := false
		if extra.Valid {
			// MySQL 中 auto_increment 通常体现在 EXTRA 字段。
			if extra.String != "" {
				isAuto = containsIgnoreCase(extra.String, "auto_increment")
			}
		}

		var defaultPtr *string
		if defaultValue.Valid {
			v := defaultValue.String
			defaultPtr = &v
		}
		var commentPtr *string
		if comment.Valid {
			v := comment.String
			commentPtr = &v
		}

		columns = append(columns, model.Column{
			ID:                 id,
			TableID:            tableID,
			ColumnName:         columnName,
			OrdinalPosition:    ordinal,
			DataType:           dataType,
			NativeType:         columnType,
			IsNullable:         isNullable == "YES",
			IsPrimaryKey:       isPK,
			PKConstraintID:     nil, // MySQL 常见主键多为单列；复合键由后续 Constraint 补充。
			IsUnique:           isUnique,
			UniqueConstraintID: nil,
			IsAutoIncrement:    isAuto,
			DefaultValue:       defaultPtr,
			Comment:            commentPtr,
		})
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	// 3. 复合主键/唯一约束（仅在多列场景下建 Constraint）。
	type constraintKey struct {
		schema string
		table  string
		name   string
		ctype  string
	}
	constraintColumns := make(map[constraintKey][]string)

	constRows, err := db.QueryContext(ctx, `
SELECT
    tc.TABLE_SCHEMA,
    tc.TABLE_NAME,
    tc.CONSTRAINT_NAME,
    tc.CONSTRAINT_TYPE,
    kcu.COLUMN_NAME,
    kcu.ORDINAL_POSITION
FROM information_schema.table_constraints AS tc
JOIN information_schema.key_column_usage AS kcu
  ON tc.CONSTRAINT_SCHEMA = kcu.CONSTRAINT_SCHEMA
 AND tc.TABLE_NAME = kcu.TABLE_NAME
 AND tc.CONSTRAINT_NAME = kcu.CONSTRAINT_NAME
WHERE tc.CONSTRAINT_TYPE IN ('PRIMARY KEY', 'UNIQUE')
  AND tc.TABLE_SCHEMA = ?
  AND tc.TABLE_SCHEMA NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys')
ORDER BY tc.TABLE_SCHEMA, tc.TABLE_NAME, tc.CONSTRAINT_NAME, kcu.ORDINAL_POSITION
`, schemaFilter)
	if err != nil {
		return nil, err
	}
	defer constRows.Close()

	for constRows.Next() {
		var schemaName, tableName, consName, consType, columnName string
		var ordinal int
		if err := constRows.Scan(&schemaName, &tableName, &consName, &consType, &columnName, &ordinal); err != nil {
			return nil, err
		}
		ck := constraintKey{
			schema: schemaName,
			table:  tableName,
			name:   consName,
			ctype:  consType,
		}
		constraintColumns[ck] = append(constraintColumns[ck], columnName)
	}
	if err := constRows.Err(); err != nil {
		return nil, err
	}

	var constraints []model.Constraint
	// 将多列约束转为 Constraint；单列约束不生成 Constraint 记录，直接依赖 Column 标志。
	for ck, cols := range constraintColumns {
		if len(cols) <= 1 {
			continue
		}
		key := tableKey{schema: ck.schema, name: ck.table}
		tableID, ok := tableIDByKey[key]
		if !ok {
			continue
		}
		ctype := ""
		switch ck.ctype {
		case "PRIMARY KEY":
			ctype = "primary_key"
		case "UNIQUE":
			ctype = "unique"
		default:
			continue
		}
		id := ulid.New()
		name := ck.name
		constraints = append(constraints, model.Constraint{
			ID:      id,
			TableID: tableID,
			Name:    &name,
			Type:    ctype,
			Columns: cols,
		})
	}

	// 4. 外键关系 -> Relationship。
	type relKey struct {
		schema      string
		table       string
		constraint  string
		refSchema   string
		refTable    string
	}
	relCols := make(map[relKey]struct {
		from []string
		to   []string
	})

	fkRows, err := db.QueryContext(ctx, `
SELECT
    kcu.CONSTRAINT_SCHEMA,
    kcu.TABLE_NAME,
    kcu.CONSTRAINT_NAME,
    kcu.REFERENCED_TABLE_SCHEMA,
    kcu.REFERENCED_TABLE_NAME,
    kcu.COLUMN_NAME,
    kcu.REFERENCED_COLUMN_NAME,
    kcu.ORDINAL_POSITION
FROM information_schema.key_column_usage AS kcu
JOIN information_schema.referential_constraints AS rc
  ON kcu.CONSTRAINT_SCHEMA = rc.CONSTRAINT_SCHEMA
 AND kcu.CONSTRAINT_NAME = rc.CONSTRAINT_NAME
WHERE kcu.REFERENCED_TABLE_SCHEMA IS NOT NULL
  AND kcu.TABLE_SCHEMA = ?
  AND kcu.TABLE_SCHEMA NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys')
ORDER BY kcu.CONSTRAINT_SCHEMA, kcu.TABLE_NAME, kcu.CONSTRAINT_NAME, kcu.ORDINAL_POSITION
`, schemaFilter)
	if err != nil {
		return nil, err
	}
	defer fkRows.Close()

	for fkRows.Next() {
		var schemaName, tableName, consName, refSchema, refTable, colName, refCol string
		var ordinal int
		if err := fkRows.Scan(&schemaName, &tableName, &consName, &refSchema, &refTable, &colName, &refCol, &ordinal); err != nil {
			return nil, err
		}
		rk := relKey{
			schema:     schemaName,
			table:      tableName,
			constraint: consName,
			refSchema:  refSchema,
			refTable:   refTable,
		}
		entry := relCols[rk]
		entry.from = append(entry.from, colName)
		entry.to = append(entry.to, refCol)
		relCols[rk] = entry
	}
	if err := fkRows.Err(); err != nil {
		return nil, err
	}

	var relationships []model.Relationship
	for rk, cols := range relCols {
		fromKey := tableKey{schema: rk.schema, name: rk.table}
		toKey := tableKey{schema: rk.refSchema, name: rk.refTable}
		fromTableID, ok1 := tableIDByKey[fromKey]
		toTableID, ok2 := tableIDByKey[toKey]
		if !ok1 || !ok2 {
			continue
		}
		id := ulid.New()
		fkID := rk.constraint
		relationships = append(relationships, model.Relationship{
			ID:             id,
			SnapshotID:     snapshotID,
			Source:         model.RelationshipSourceAuto,
			FromTableID:    fromTableID,
			ToTableID:      toTableID,
			FKConstraintID: &fkID,
			FromColumns:    cols.from,
			ToColumns:      cols.to,
			ViaTableID:     nil,
		})
	}

	snapshot.TablesCount = len(tables)
	snapshot.ColumnsCount = len(columns)
	snapshot.HasRelationships = len(relationships) > 0

	agg := &model.SchemaSnapshotAggregate{
		Snapshot:      snapshot,
		Tables:        tables,
		Columns:       columns,
		Constraints:   constraints,
		Relationships: relationships,
	}
	return agg, nil
}

func containsIgnoreCase(s, substr string) bool {
	if substr == "" {
		return false
	}
	// 简单按小写包含判断即可满足 auto_increment 检测需求。
	var lower, lowerSub string
	for _, r := range s {
		if 'A' <= r && r <= 'Z' {
			r = r - 'A' + 'a'
		}
		lower += string(r)
	}
	for _, r := range substr {
		if 'A' <= r && r <= 'Z' {
			r = r - 'A' + 'a'
		}
		lowerSub += string(r)
	}
	return len(lowerSub) > 0 && len(lower) >= len(lowerSub) && indexOf(lower, lowerSub) >= 0
}

func indexOf(s, substr string) int {
	// 朴素实现即可，调用频率很低。
	n, m := len(s), len(substr)
	if m == 0 || n < m {
		return -1
	}
	for i := 0; i <= n-m; i++ {
		if s[i:i+m] == substr {
			return i
		}
	}
	return -1
}

