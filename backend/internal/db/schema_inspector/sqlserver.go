package schema_inspector

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"loomidbx/backend/internal/pkg/model"
	"loomidbx/backend/internal/pkg/ulid"
)

// SQLServerInspector 实现基于系统目录视图的 SQL Server Schema 适配器。
// 排除系统表（is_ms_shipped=0），仅扫描用户表。
type SQLServerInspector struct{}

// NewSQLServerInspector 创建 SQL Server SchemaInspector 实例。
func NewSQLServerInspector() *SQLServerInspector {
	return &SQLServerInspector{}
}

// Inspect 从给定的只读 *sql.DB 中拉取表/列/约束/关系并归一化为 SchemaSnapshotAggregate。
func (s *SQLServerInspector) Inspect(ctx context.Context, db *sql.DB, opts InspectOptions) (*model.SchemaSnapshotAggregate, error) {
	if db == nil {
		return nil, fmt.Errorf("db is nil")
	}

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

	// 1. 表列表（用户表，排除系统表）。
	tableRows, err := db.QueryContext(ctx, `
SELECT
    s.name AS schema_name,
    t.name AS table_name,
    p.rows AS row_estimate
FROM sys.tables t
JOIN sys.schemas s ON t.schema_id = s.schema_id
CROSS APPLY (
    SELECT SUM(rows) AS rows FROM sys.partitions
    WHERE object_id = t.object_id AND index_id IN (0, 1)
) p
WHERE t.is_ms_shipped = 0
`)
	if err != nil {
		// 若分区统计不可用，回退到简单查询。
		tableRows, err = db.QueryContext(ctx, `
SELECT
    s.name AS schema_name,
    t.name AS table_name,
    NULL AS row_estimate
FROM sys.tables t
JOIN sys.schemas s ON t.schema_id = s.schema_id
WHERE t.is_ms_shipped = 0
`)
		if err != nil {
			return nil, err
		}
	}
	defer tableRows.Close()

	for tableRows.Next() {
		var schemaName, tableName string
		var rowEstimate sql.NullInt64

		if err := tableRows.Scan(&schemaName, &tableName, &rowEstimate); err != nil {
			return nil, err
		}
		id := ulid.New()
		key := tableKey{schema: schemaName, name: tableName}
		tableIDByKey[key] = id

		var rowEst *int64
		if rowEstimate.Valid {
			v := rowEstimate.Int64
			rowEst = &v
		}

		schemaCopy := schemaName
		tables = append(tables, model.Table{
			ID:          id,
			SnapshotID:  snapshotID,
			SchemaName:  &schemaCopy,
			TableName:   tableName,
			RowEstimate: rowEst,
			Comment:     nil,
		})
	}
	if err := tableRows.Err(); err != nil {
		return nil, err
	}

	// 2. 列信息（含主键/唯一/自增）。
	// 获取所有列。
	colRows, err := db.QueryContext(ctx, `
SELECT
    s.name AS schema_name,
    t.name AS table_name,
    c.name AS column_name,
    c.column_id AS ordinal_position,
    ty.name AS data_type,
    c.max_length,
    c.precision,
    c.scale,
    c.is_nullable,
    ic.column_id AS is_identity
FROM sys.columns c
JOIN sys.tables t ON c.object_id = t.object_id
JOIN sys.schemas s ON t.schema_id = s.schema_id
LEFT JOIN sys.identity_columns ic ON ic.object_id = c.object_id AND ic.column_id = c.column_id
JOIN sys.types ty ON c.user_type_id = ty.user_type_id
WHERE t.is_ms_shipped = 0
ORDER BY s.name, t.name, c.column_id
`)
	if err != nil {
		return nil, err
	}
	defer colRows.Close()

	var columns []model.Column
	for colRows.Next() {
		var schemaName, tableName, columnName, dataType string
		var ordinal int
		var maxLen, precision, scale sql.NullInt64
		var isNullable bool
		var isIdentity sql.NullInt64

		if err := colRows.Scan(&schemaName, &tableName, &columnName, &ordinal, &dataType,
			&maxLen, &precision, &scale, &isNullable, &isIdentity); err != nil {
			return nil, err
		}

		key := tableKey{schema: schemaName, name: tableName}
		tableID, ok := tableIDByKey[key]
		if !ok {
			continue
		}

		nativeType := buildSQLServerNativeType(dataType, maxLen, precision, scale)

		id := ulid.New()
		columns = append(columns, model.Column{
			ID:                 id,
			TableID:            tableID,
			ColumnName:         columnName,
			OrdinalPosition:    ordinal,
			DataType:           dataType,
			NativeType:         nativeType,
			IsNullable:         isNullable,
			IsPrimaryKey:       false,
			PKConstraintID:     nil,
			IsUnique:           false,
			UniqueConstraintID: nil,
			IsAutoIncrement:    isIdentity.Valid && isIdentity.Int64 > 0,
			DefaultValue:       nil,
			Comment:            nil,
		})
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	// 3. 主键/唯一约束。
	type constraintKey struct {
		schema string
		table  string
		name   string
		ctype  string
	}
	constraintColumns := make(map[constraintKey][]string)

	constRows, err := db.QueryContext(ctx, `
SELECT
    s.name AS schema_name,
    t.name AS table_name,
    kc.name AS constraint_name,
    kc.type_desc,
    c.name AS column_name,
    ic.key_ordinal
FROM sys.key_constraints kc
JOIN sys.tables t ON kc.parent_object_id = t.object_id
JOIN sys.schemas s ON t.schema_id = s.schema_id
JOIN sys.index_columns ic ON ic.object_id = kc.parent_object_id AND ic.index_id = kc.unique_index_id
JOIN sys.columns c ON c.object_id = ic.object_id AND c.column_id = ic.column_id
WHERE t.is_ms_shipped = 0
  AND kc.type IN ('PK', 'UQ')
ORDER BY s.name, t.name, kc.name, ic.key_ordinal
`)
	if err != nil {
		return nil, err
	}
	defer constRows.Close()

	for constRows.Next() {
		var schemaName, tableName, consName, typeDesc, columnName string
		var ordinal int
		if err := constRows.Scan(&schemaName, &tableName, &consName, &typeDesc, &columnName, &ordinal); err != nil {
			return nil, err
		}
		ctype := "unique"
		if typeDesc == "PRIMARY KEY" {
			ctype = "primary_key"
		}
		ck := constraintKey{schema: schemaName, table: tableName, name: consName, ctype: ctype}
		constraintColumns[ck] = append(constraintColumns[ck], columnName)
	}
	if err := constRows.Err(); err != nil {
		return nil, err
	}

	var constraints []model.Constraint
	colKey := func(schema, table, col string) string { return schema + "." + table + "." + col }
	pkCols := make(map[string]bool)
	uniqueCols := make(map[string]bool)

	for ck, cols := range constraintColumns {
		key := tableKey{schema: ck.schema, name: ck.table}
		tableID, ok := tableIDByKey[key]
		if !ok {
			continue
		}
		ctype := ""
		switch ck.ctype {
		case "primary_key":
			ctype = "primary_key"
		case "unique":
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

	tableKeyByID := make(map[string]tableKey)
	for k, id := range tableIDByKey {
		tableKeyByID[id] = k
	}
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

	// 4. 外键关系。
	type relKey struct {
		schema     string
		table      string
		constraint string
		refSchema  string
		refTable   string
	}
	relCols := make(map[relKey]struct {
		from []string
		to   []string
	})

	fkRows, err := db.QueryContext(ctx, `
SELECT
    s1.name AS schema_name,
    t1.name AS table_name,
    fk.name AS constraint_name,
    s2.name AS ref_schema,
    t2.name AS ref_table,
    c1.name AS column_name,
    c2.name AS ref_column,
    fkc.constraint_column_id
FROM sys.foreign_keys fk
JOIN sys.foreign_key_columns fkc ON fkc.constraint_object_id = fk.object_id
JOIN sys.tables t1 ON fk.parent_object_id = t1.object_id
JOIN sys.schemas s1 ON t1.schema_id = s1.schema_id
JOIN sys.columns c1 ON c1.object_id = t1.object_id AND c1.column_id = fkc.parent_column_id
JOIN sys.tables t2 ON fk.referenced_object_id = t2.object_id
JOIN sys.schemas s2 ON t2.schema_id = s2.schema_id
JOIN sys.columns c2 ON c2.object_id = t2.object_id AND c2.column_id = fkc.referenced_column_id
ORDER BY s1.name, t1.name, fk.name, fkc.constraint_column_id
`)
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

func buildSQLServerNativeType(dataType string, maxLen, precision, scale sql.NullInt64) string {
	switch strings.ToLower(dataType) {
	case "varchar", "nvarchar", "char", "nchar":
		if maxLen.Valid && maxLen.Int64 > 0 {
			if dataType == "nvarchar" || dataType == "nchar" {
				return fmt.Sprintf("%s(%d)", dataType, maxLen.Int64/2)
			}
			return fmt.Sprintf("%s(%d)", dataType, maxLen.Int64)
		}
		return dataType
	case "decimal", "numeric":
		if precision.Valid && scale.Valid {
			return fmt.Sprintf("%s(%d,%d)", dataType, precision.Int64, scale.Int64)
		}
		return dataType
	case "varbinary", "binary":
		if maxLen.Valid && maxLen.Int64 > 0 {
			return fmt.Sprintf("%s(%d)", dataType, maxLen.Int64)
		}
		return dataType
	default:
		return dataType
	}
}
