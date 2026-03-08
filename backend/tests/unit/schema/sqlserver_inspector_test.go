package schema_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	dbSchemaInspector "loomidbx/backend/internal/db/schema_inspector"
	"loomidbx/backend/internal/pkg/model"
)

// TestSQLServerInspector_Inspect_SimpleSchema 使用 sqlmock 验证 SQLServerInspector
// 正确将表/列/约束/关系归一化为 SchemaSnapshotAggregate。
func TestSQLServerInspector_Inspect_SimpleSchema(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// 1) sys.tables + sys.schemas
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT
    s.name AS schema_name,
    t.name AS table_name,
    NULL AS row_estimate
FROM sys.tables t
JOIN sys.schemas s ON t.schema_id = s.schema_id
WHERE t.is_ms_shipped = 0
`)).
		WillReturnRows(
			sqlmock.NewRows([]string{"schema_name", "table_name", "row_estimate"}).
				AddRow("dbo", "users", nil),
		)

	// 2) sys.columns
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"schema_name", "table_name", "column_name", "ordinal_position",
				"data_type", "max_length", "precision", "scale", "is_nullable", "is_identity",
			}).
				AddRow("dbo", "users", "id", 1, "bigint", nil, nil, nil, false, int64(1)).
				AddRow("dbo", "users", "name", 2, "nvarchar", int64(255), nil, nil, true, nil),
		)

	// 3) sys.key_constraints
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WillReturnRows(
			sqlmock.NewRows([]string{
				"schema_name", "table_name", "constraint_name", "type_desc", "column_name", "key_ordinal",
			}).
				AddRow("dbo", "users", "PK_users", "PRIMARY KEY", "id", 1),
		)

	// 4) sys.foreign_keys
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WillReturnRows(sqlmock.NewRows([]string{
			"schema_name", "table_name", "constraint_name",
			"ref_schema", "ref_table", "column_name", "ref_column", "constraint_column_id",
		}))

	opts := dbSchemaInspector.InspectOptions{
		ConnectionID:   "conn-1",
		DatasourceType: model.DatasourceSQLServer,
		Mode:           model.SchemaScanModeFull,
	}

	inspector := dbSchemaInspector.NewSQLServerInspector()
	agg, err := inspector.Inspect(ctx, db, opts)
	if err != nil {
		t.Fatalf("Inspect returned error: %v", err)
	}

	if agg == nil {
		t.Fatalf("expected non-nil aggregate")
	}
	if agg.Snapshot.ConnectionID != opts.ConnectionID {
		t.Fatalf("Snapshot.ConnectionID = %q, want %q", agg.Snapshot.ConnectionID, opts.ConnectionID)
	}
	if agg.Snapshot.DatasourceType != opts.DatasourceType {
		t.Fatalf("Snapshot.DatasourceType = %q, want %q", agg.Snapshot.DatasourceType, opts.DatasourceType)
	}
	if len(agg.Tables) != 1 {
		t.Fatalf("expected 1 table, got %d", len(agg.Tables))
	}
	tbl := agg.Tables[0]
	if tbl.TableName != "users" {
		t.Fatalf("expected table name 'users', got %q", tbl.TableName)
	}
	if tbl.SchemaName == nil || *tbl.SchemaName != "dbo" {
		t.Fatalf("expected SchemaName=dbo, got %#v", tbl.SchemaName)
	}
	if len(agg.Columns) != 2 {
		t.Fatalf("expected 2 columns, got %d", len(agg.Columns))
	}
	var idCol, nameCol *model.Column
	for i := range agg.Columns {
		col := &agg.Columns[i]
		switch col.ColumnName {
		case "id":
			idCol = col
		case "name":
			nameCol = col
		}
	}
	if idCol == nil || nameCol == nil {
		t.Fatalf("expected to find both id and name columns")
	}
	if !idCol.IsPrimaryKey {
		t.Fatalf("expected id column to be primary key")
	}
	if !idCol.IsAutoIncrement {
		t.Fatalf("expected id column to be identity/auto-increment")
	}
	if idCol.IsNullable {
		t.Fatalf("expected id column to be NOT NULL")
	}
	if !nameCol.IsNullable {
		t.Fatalf("expected name column to be nullable")
	}
	if len(agg.Relationships) != 0 {
		t.Fatalf("expected 0 relationships, got %d", len(agg.Relationships))
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("there were unfulfilled expectations: %v", err)
	}
}
