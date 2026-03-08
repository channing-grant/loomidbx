package schema_inspector

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"loomidbx/backend/internal/pkg/model"
	"loomidbx/backend/internal/pkg/ulid"
)

// OracleInspector 实现基于数据字典的 Oracle Schema 适配器。
// 使用 ALL_TABLES、ALL_TAB_COLUMNS、ALL_CONSTRAINTS 等视图，排除 SYS、SYSTEM 等系统 schema。
type OracleInspector struct{}

// NewOracleInspector 创建 Oracle SchemaInspector 实例。
func NewOracleInspector() *OracleInspector {
	return &OracleInspector{}
}

// Inspect 从给定的只读 *sql.DB 中拉取表/列/约束/关系并归一化为 SchemaSnapshotAggregate。
func (o *OracleInspector) Inspect(ctx context.Context, db *sql.DB, opts InspectOptions) (*model.SchemaSnapshotAggregate, error) {
	if db == nil {
		return nil, fmt.Errorf("db is nil")
	}

	// 获取当前用户作为 schema 过滤（Oracle 中 owner 即 schema）。
	var currentUser sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT USER FROM DUAL").Scan(&currentUser); err != nil {
		return nil, err
	}
	schemaFilter := "ALL"
	if currentUser.Valid && currentUser.String != "" {
		schemaFilter = currentUser.String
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

	// 1. 表列表（排除 SYS、SYSTEM 等系统 schema）。
	tableRows, err := db.QueryContext(ctx, `
SELECT
    t.OWNER,
    t.TABLE_NAME,
    t.NUM_ROWS,
    c.COMMENTS
FROM ALL_TABLES t
LEFT JOIN ALL_TAB_COMMENTS c ON t.OWNER = c.OWNER AND t.TABLE_NAME = c.TABLE_NAME AND c.TABLE_TYPE = 'TABLE'
WHERE t.OWNER NOT IN ('SYS', 'SYSTEM', 'OUTLN', 'DBSNMP', 'WMSYS', 'XDB', 'CTXSYS', 'MDSYS', 'ORACLE_OCM')
`)
	if err != nil {
		// 若 ALL_TAB_COMMENTS 不可用，回退到简单查询。
		tableRows, err = db.QueryContext(ctx, `
SELECT
    OWNER,
    TABLE_NAME,
    NUM_ROWS,
    NULL AS COMMENTS
FROM ALL_TABLES
WHERE OWNER NOT IN ('SYS', 'SYSTEM', 'OUTLN', 'DBSNMP', 'WMSYS', 'XDB', 'CTXSYS', 'MDSYS', 'ORACLE_OCM')
`)
		if err != nil {
			return nil, err
		}
	}
	defer tableRows.Close()

	for tableRows.Next() {
		var schemaName, tableName string
		var numRows sql.NullInt64
		var comments sql.NullString

		if err := tableRows.Scan(&schemaName, &tableName, &numRows, &comments); err != nil {
			return nil, err
		}
		// 若指定了 schema 过滤且非 ALL，则只扫描该 schema。
		if schemaFilter != "ALL" && schemaFilter != schemaName {
			continue
		}

		id := ulid.New()
		key := tableKey{schema: schemaName, name: tableName}
		tableIDByKey[key] = id

		var rowEst *int64
		if numRows.Valid {
			v := numRows.Int64
			rowEst = &v
		}
		var comment *string
		if comments.Valid {
			c := comments.String
			comment = &c
		}

		schemaCopy := schemaName
		tables = append(tables, model.Table{
			ID:          id,
			SnapshotID:  snapshotID,
			SchemaName:  &schemaCopy,
			TableName:   tableName,
			RowEstimate: rowEst,
			Comment:     comment,
		})
	}
	if err := tableRows.Err(); err != nil {
		return nil, err
	}

	// 2. 列信息。
	colQuery := `
SELECT
    OWNER,
    TABLE_NAME,
    COLUMN_NAME,
    COLUMN_ID,
    DATA_TYPE,
    DATA_TYPE AS NATIVE_TYPE,
    DATA_LENGTH,
    DATA_PRECISION,
    DATA_SCALE,
    NULLABLE,
    DATA_DEFAULT
FROM ALL_TAB_COLUMNS
WHERE OWNER NOT IN ('SYS', 'SYSTEM', 'OUTLN', 'DBSNMP', 'WMSYS', 'XDB', 'CTXSYS', 'MDSYS', 'ORACLE_OCM')
ORDER BY OWNER, TABLE_NAME, COLUMN_ID
`
	if schemaFilter != "ALL" {
		colQuery = `
SELECT
    OWNER,
    TABLE_NAME,
    COLUMN_NAME,
    COLUMN_ID,
    DATA_TYPE,
    DATA_TYPE AS NATIVE_TYPE,
    DATA_LENGTH,
    DATA_PRECISION,
    DATA_SCALE,
    NULLABLE,
    DATA_DEFAULT
FROM ALL_TAB_COLUMNS
WHERE OWNER = :1
ORDER BY OWNER, TABLE_NAME, COLUMN_ID
`
	}

	var colRows *sql.Rows
	if schemaFilter != "ALL" {
		colRows, err = db.QueryContext(ctx, colQuery, schemaFilter)
	} else {
		colRows, err = db.QueryContext(ctx, colQuery)
	}
	if err != nil {
		return nil, err
	}
	defer colRows.Close()

	var columns []model.Column
	for colRows.Next() {
		var schemaName, tableName, columnName, dataType, nativeType, nullable string
		var ordinal int
		var dataLength, dataPrecision, dataScale sql.NullInt64
		var dataDefault sql.NullString

		if err := colRows.Scan(&schemaName, &tableName, &columnName, &ordinal, &dataType, &nativeType,
			&dataLength, &dataPrecision, &dataScale, &nullable, &dataDefault); err != nil {
			return nil, err
		}

		key := tableKey{schema: schemaName, name: tableName}
		tableID, ok := tableIDByKey[key]
		if !ok {
			continue
		}

		native := buildOracleNativeType(dataType, dataLength, dataPrecision, dataScale)

		var defaultPtr *string
		if dataDefault.Valid {
			v := strings.TrimSpace(dataDefault.String)
			defaultPtr = &v
		}

		id := ulid.New()
		columns = append(columns, model.Column{
			ID:                 id,
			TableID:            tableID,
			ColumnName:         columnName,
			OrdinalPosition:    ordinal,
			DataType:           dataType,
			NativeType:         native,
			IsNullable:         nullable == "Y",
			IsPrimaryKey:       false,
			PKConstraintID:     nil,
			IsUnique:           false,
			UniqueConstraintID: nil,
			IsAutoIncrement:    false, // Oracle 12c+ IDENTITY 需查 ALL_TAB_IDENTITY_COLS
			DefaultValue:       defaultPtr,
			Comment:            nil,
		})
	}
	if err := colRows.Err(); err != nil {
		return nil, err
	}

	// 检测 Oracle 12c+ IDENTITY 列。
	identityRows, err := db.QueryContext(ctx, `
SELECT OWNER, TABLE_NAME, COLUMN_NAME
FROM ALL_TAB_IDENTITY_COLS
WHERE OWNER NOT IN ('SYS', 'SYSTEM')
`)
	if err == nil {
		identityCols := make(map[string]bool)
		for identityRows.Next() {
			var owner, tbl, col string
			if err := identityRows.Scan(&owner, &tbl, &col); err != nil {
				break
			}
			identityCols[owner+"."+tbl+"."+col] = true
		}
		identityRows.Close()
		tableKeyByID := make(map[string]tableKey)
		for k, id := range tableIDByKey {
			tableKeyByID[id] = k
		}
		for i := range columns {
			key, ok := tableKeyByID[columns[i].TableID]
			if !ok {
				continue
			}
			if identityCols[key.schema+"."+key.name+"."+columns[i].ColumnName] {
				columns[i].IsAutoIncrement = true
			}
		}
	}

	// 3. 主键/唯一约束。
	type constraintKey struct {
		schema string
		table  string
		name   string
		ctype  string
	}
	constraintColumns := make(map[constraintKey][]string)

	constQuery := `
SELECT
    c.OWNER,
    c.TABLE_NAME,
    c.CONSTRAINT_NAME,
    c.CONSTRAINT_TYPE,
    cc.COLUMN_NAME,
    cc.POSITION
FROM ALL_CONSTRAINTS c
JOIN ALL_CONS_COLUMNS cc ON c.OWNER = cc.OWNER AND c.CONSTRAINT_NAME = cc.CONSTRAINT_NAME AND c.TABLE_NAME = cc.TABLE_NAME
WHERE c.CONSTRAINT_TYPE IN ('P', 'U')
  AND c.OWNER NOT IN ('SYS', 'SYSTEM', 'OUTLN', 'DBSNMP', 'WMSYS', 'XDB', 'CTXSYS', 'MDSYS', 'ORACLE_OCM')
ORDER BY c.OWNER, c.TABLE_NAME, c.CONSTRAINT_NAME, cc.POSITION
`
	if schemaFilter != "ALL" {
		constQuery = `
SELECT
    c.OWNER,
    c.TABLE_NAME,
    c.CONSTRAINT_NAME,
    c.CONSTRAINT_TYPE,
    cc.COLUMN_NAME,
    cc.POSITION
FROM ALL_CONSTRAINTS c
JOIN ALL_CONS_COLUMNS cc ON c.OWNER = cc.OWNER AND c.CONSTRAINT_NAME = cc.CONSTRAINT_NAME AND c.TABLE_NAME = cc.TABLE_NAME
WHERE c.CONSTRAINT_TYPE IN ('P', 'U')
  AND c.OWNER = :1
ORDER BY c.OWNER, c.TABLE_NAME, c.CONSTRAINT_NAME, cc.POSITION
`
	}

	var constRows *sql.Rows
	if schemaFilter != "ALL" {
		constRows, err = db.QueryContext(ctx, constQuery, schemaFilter)
	} else {
		constRows, err = db.QueryContext(ctx, constQuery)
	}
	if err != nil {
		return nil, err
	}
	defer constRows.Close()

	for constRows.Next() {
		var schemaName, tableName, consName, consType, columnName string
		var position int
		if err := constRows.Scan(&schemaName, &tableName, &consName, &consType, &columnName, &position); err != nil {
			return nil, err
		}
		ctype := "unique"
		if consType == "P" {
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

	fkQuery := `
SELECT
    c.OWNER,
    c.TABLE_NAME,
    c.CONSTRAINT_NAME,
    r.OWNER AS R_OWNER,
    r.TABLE_NAME AS R_TABLE,
    cc.COLUMN_NAME,
    rcc.COLUMN_NAME AS R_COLUMN,
    cc.POSITION
FROM ALL_CONSTRAINTS c
JOIN ALL_CONS_COLUMNS cc ON c.OWNER = cc.OWNER AND c.CONSTRAINT_NAME = cc.CONSTRAINT_NAME AND c.TABLE_NAME = cc.TABLE_NAME
JOIN ALL_CONSTRAINTS r ON c.R_OWNER = r.OWNER AND c.R_CONSTRAINT_NAME = r.CONSTRAINT_NAME
JOIN ALL_CONS_COLUMNS rcc ON r.OWNER = rcc.OWNER AND r.CONSTRAINT_NAME = rcc.CONSTRAINT_NAME AND r.TABLE_NAME = rcc.TABLE_NAME
 AND cc.POSITION = rcc.POSITION
WHERE c.CONSTRAINT_TYPE = 'R'
  AND c.OWNER NOT IN ('SYS', 'SYSTEM', 'OUTLN', 'DBSNMP', 'WMSYS', 'XDB', 'CTXSYS', 'MDSYS', 'ORACLE_OCM')
ORDER BY c.OWNER, c.TABLE_NAME, c.CONSTRAINT_NAME, cc.POSITION
`
	if schemaFilter != "ALL" {
		fkQuery = `
SELECT
    c.OWNER,
    c.TABLE_NAME,
    c.CONSTRAINT_NAME,
    r.OWNER AS R_OWNER,
    r.TABLE_NAME AS R_TABLE,
    cc.COLUMN_NAME,
    rcc.COLUMN_NAME AS R_COLUMN,
    cc.POSITION
FROM ALL_CONSTRAINTS c
JOIN ALL_CONS_COLUMNS cc ON c.OWNER = cc.OWNER AND c.CONSTRAINT_NAME = cc.CONSTRAINT_NAME AND c.TABLE_NAME = cc.TABLE_NAME
JOIN ALL_CONSTRAINTS r ON c.R_OWNER = r.OWNER AND c.R_CONSTRAINT_NAME = r.CONSTRAINT_NAME
JOIN ALL_CONS_COLUMNS rcc ON r.OWNER = rcc.OWNER AND r.CONSTRAINT_NAME = rcc.CONSTRAINT_NAME AND r.TABLE_NAME = rcc.TABLE_NAME
 AND cc.POSITION = rcc.POSITION
WHERE c.CONSTRAINT_TYPE = 'R'
  AND c.OWNER = :1
ORDER BY c.OWNER, c.TABLE_NAME, c.CONSTRAINT_NAME, cc.POSITION
`
	}

	var fkRows *sql.Rows
	if schemaFilter != "ALL" {
		fkRows, err = db.QueryContext(ctx, fkQuery, schemaFilter)
	} else {
		fkRows, err = db.QueryContext(ctx, fkQuery)
	}
	if err != nil {
		return nil, err
	}
	defer fkRows.Close()

	for fkRows.Next() {
		var schemaName, tableName, consName, refSchema, refTable, colName, refCol string
		var position int
		if err := fkRows.Scan(&schemaName, &tableName, &consName, &refSchema, &refTable, &colName, &refCol, &position); err != nil {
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

func buildOracleNativeType(dataType string, dataLength, dataPrecision, dataScale sql.NullInt64) string {
	switch strings.ToUpper(dataType) {
	case "VARCHAR2", "CHAR", "NVARCHAR2", "NCHAR":
		if dataLength.Valid && dataLength.Int64 > 0 {
			return fmt.Sprintf("%s(%d)", dataType, dataLength.Int64)
		}
		return dataType
	case "NUMBER":
		if dataPrecision.Valid {
			if dataScale.Valid && dataScale.Int64 > 0 {
				return fmt.Sprintf("NUMBER(%d,%d)", dataPrecision.Int64, dataScale.Int64)
			}
			return fmt.Sprintf("NUMBER(%d)", dataPrecision.Int64)
		}
		return "NUMBER"
	default:
		return dataType
	}
}
