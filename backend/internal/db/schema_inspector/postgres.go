package schema_inspector

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"loomidbx/backend/internal/pkg/model"
	"loomidbx/backend/internal/pkg/ulid"
)

// PostgresInspector 实现基于 information_schema 的 PostgreSQL Schema 适配器。
// 排除 information_schema、pg_catalog 等系统 schema，仅扫描 BASE TABLE。
type PostgresInspector struct{}

// NewPostgresInspector 创建 PostgreSQL SchemaInspector 实例。
func NewPostgresInspector() *PostgresInspector {
	return &PostgresInspector{}
}

// Inspect 从给定的只读 *sql.DB 中拉取表/列/约束/关系并归一化为 SchemaSnapshotAggregate。
func (p *PostgresInspector) Inspect(ctx context.Context, db *sql.DB, opts InspectOptions) (*model.SchemaSnapshotAggregate, error) {
	if db == nil {
		return nil, fmt.Errorf("db is nil")
	}

	// 获取当前 search_path 中的第一个 schema，或使用 public。
	var currentSchema sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT COALESCE(current_schema(), 'public')").Scan(&currentSchema); err != nil {
		return nil, err
	}
	if !currentSchema.Valid || currentSchema.String == "" {
		currentSchema.String = "public"
	}
	schemaFilter := currentSchema.String

	snapshotID := ulid.New()
	snapshot := model.SchemaSnapshot{
		ID:             snapshotID,
		ConnectionID:   opts.ConnectionID,
		DatasourceType: opts.DatasourceType,
		ScanJobID:      "",
	}

	type tableKey struct {
		schema string
		name   string
	}

	tableIDByKey := make(map[tableKey]string)
	var tables []model.Table

	// 1. 表列表（排除 information_schema、pg_catalog，仅 BASE TABLE）。
	// 使用 information_schema 避免 pg_class 权限问题；row_estimate/comment 可选。
	tableRows, err := db.QueryContext(ctx, `
SELECT
    table_schema,
    table_name,
    NULL::bigint AS row_estimate,
    NULL::text AS table_comment
FROM information_schema.tables
WHERE table_type = 'BASE TABLE'
  AND table_schema = $1
  AND table_schema NOT IN ('information_schema', 'pg_catalog')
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
	colRows, err := db.QueryContext(ctx, `
SELECT
    table_schema,
    table_name,
    column_name,
    ordinal_position,
    data_type,
    udt_name,
    is_nullable,
    column_default
FROM information_schema.columns
WHERE table_schema = $1
  AND table_schema NOT IN ('information_schema', 'pg_catalog')
ORDER BY table_schema, table_name, ordinal_position
`, schemaFilter)
	if err != nil {
		return nil, err
	}
	defer colRows.Close()

	var columns []model.Column
	for colRows.Next() {
		var schemaName, tableName, columnName, dataType, udtName, isNullable string
		var ordinal int
		var columnDefault sql.NullString

		if err := colRows.Scan(
			&schemaName,
			&tableName,
			&columnName,
			&ordinal,
			&dataType,
			&udtName,
			&isNullable,
			&columnDefault,
		); err != nil {
			return nil, err
		}

		key := tableKey{schema: schemaName, name: tableName}
		tableID, ok := tableIDByKey[key]
		if !ok {
			continue
		}

		id := ulid.New()
		nativeType := udtName
		if dataType == "USER-DEFINED" || dataType == "ARRAY" {
			// 保留 udt_name 作为原生类型
		} else {
			nativeType = dataType
		}

		var defaultPtr *string
		if columnDefault.Valid {
			v := columnDefault.String
			defaultPtr = &v
		}

		columns = append(columns, model.Column{
			ID:                 id,
			TableID:            tableID,
			ColumnName:         columnName,
			OrdinalPosition:    ordinal,
			DataType:           dataType,
			NativeType:         nativeType,
			IsNullable:         isNullable == "YES",
			IsPrimaryKey:       false, // 由后续约束填充
			PKConstraintID:     nil,
			IsUnique:           false,
			UniqueConstraintID: nil,
			IsAutoIncrement:    false, // 由后续检查
			DefaultValue:       defaultPtr,
			Comment:            nil,
		})
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	// 3. 主键/唯一约束（单列与多列）。
	// 先填充单列主键/唯一标识。
	colKey := func(schema, table, col string) string { return schema + "." + table + "." + col }
	pkCols := make(map[string]bool)
	uniqueCols := make(map[string]bool)

	type constraintKey struct {
		schema string
		table  string
		name   string
		ctype  string
	}
	constraintColumns := make(map[constraintKey][]string)

	constRows, err := db.QueryContext(ctx, `
SELECT
    tc.table_schema,
    tc.table_name,
    tc.constraint_name,
    tc.constraint_type,
    kcu.column_name,
    kcu.ordinal_position
FROM information_schema.table_constraints AS tc
JOIN information_schema.key_column_usage AS kcu
  ON tc.constraint_schema = kcu.constraint_schema
 AND tc.table_name = kcu.table_name
 AND tc.constraint_name = kcu.constraint_name
WHERE tc.constraint_type IN ('PRIMARY KEY', 'UNIQUE')
  AND tc.table_schema = $1
  AND tc.table_schema NOT IN ('information_schema', 'pg_catalog')
ORDER BY tc.table_schema, tc.table_name, tc.constraint_name, kcu.ordinal_position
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
	for ck, cols := range constraintColumns {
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
		if len(cols) <= 1 {
			for _, col := range cols {
				k := colKey(ck.schema, ck.table, col)
				if ctype == "primary_key" {
					pkCols[k] = true
				} else {
					uniqueCols[k] = true
				}
			}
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
		for _, col := range cols {
			k := colKey(ck.schema, ck.table, col)
			if ctype == "primary_key" {
				pkCols[k] = true
			} else {
				uniqueCols[k] = true
			}
		}
	}

	// 构建 tableID -> (schema, table) 映射。
	tableKeyByID := make(map[string]tableKey)
	for k, id := range tableIDByKey {
		tableKeyByID[id] = k
	}

	// 填充列的主键/唯一标志。
	for i := range columns {
		col := &columns[i]
		key, ok := tableKeyByID[col.TableID]
		if !ok {
			continue
		}
		ck := colKey(key.schema, key.name, col.ColumnName)
		if pkCols[ck] {
			col.IsPrimaryKey = true
		}
		if uniqueCols[ck] {
			col.IsUnique = true
		}
	}

	// 填充多列主键/唯一的 Constraint ID 到列（仅多列约束）。
	for _, c := range constraints {
		if len(c.Columns) <= 1 {
			continue
		}
		for i := range columns {
			if columns[i].TableID != c.TableID {
				continue
			}
			for _, colName := range c.Columns {
				if columns[i].ColumnName == colName {
					if c.Type == "primary_key" {
						columns[i].PKConstraintID = &c.ID
					} else {
						columns[i].UniqueConstraintID = &c.ID
					}
					break
				}
			}
		}
	}

	// 检测自增：PostgreSQL 中 SERIAL/IDENTITY 或 default 含 nextval。
	for i := range columns {
		if columns[i].DefaultValue != nil && strings.Contains(*columns[i].DefaultValue, "nextval") {
			columns[i].IsAutoIncrement = true
		}
	}

	// 4. 外键关系 -> Relationship。
	type relKey struct {
		schema     string
		table      string
		constraint string
		refSchema  string
		refTable   string
	}
	relCols := make(map[relKey]struct {
		from []string
		to  []string
	})

	fkRows, err := db.QueryContext(ctx, `
SELECT
    kcu.table_schema,
    kcu.table_name,
    kcu.constraint_name,
    tc_ref.table_schema AS referenced_schema,
    tc_ref.table_name AS referenced_table,
    kcu.column_name,
    kcu_ref.column_name AS referenced_column,
    kcu.ordinal_position
FROM information_schema.key_column_usage kcu
JOIN information_schema.referential_constraints rc
  ON kcu.constraint_schema = rc.constraint_schema
 AND kcu.constraint_name = rc.constraint_name
JOIN information_schema.table_constraints tc_ref
  ON rc.unique_constraint_schema = tc_ref.constraint_schema
 AND rc.unique_constraint_name = tc_ref.constraint_name
JOIN information_schema.key_column_usage kcu_ref
  ON tc_ref.constraint_schema = kcu_ref.constraint_schema
 AND tc_ref.constraint_name = kcu_ref.constraint_name
 AND kcu_ref.table_schema = tc_ref.table_schema
 AND kcu_ref.table_name = tc_ref.table_name
 AND kcu.position_in_unique_constraint = kcu_ref.ordinal_position
WHERE kcu.table_schema = $1
  AND kcu.table_schema NOT IN ('information_schema', 'pg_catalog')
ORDER BY kcu.table_schema, kcu.table_name, kcu.constraint_name, kcu.ordinal_position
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
