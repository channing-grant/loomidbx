package schema_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	dbSchemaInspector "loomidbx/backend/internal/db/schema_inspector"
	"loomidbx/backend/internal/pkg/model"
)

// TestPostgresInspector_Inspect_SimpleSchema 使用 sqlmock 验证 PostgresInspector
// 正确将表/列/约束/关系归一化为 SchemaSnapshotAggregate。
func TestPostgresInspector_Inspect_SimpleSchema(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// 1) current_schema
	mock.ExpectQuery(regexp.QuoteMeta("SELECT COALESCE(current_schema(), 'public')")).
		WillReturnRows(sqlmock.NewRows([]string{"current_schema"}).AddRow("public"))

	// 2) information_schema.tables
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT
    table_schema,
    table_name,
    NULL::bigint AS row_estimate,
    NULL::text AS table_comment
FROM information_schema.tables
WHERE table_type = 'BASE TABLE'
  AND table_schema = $1
  AND table_schema NOT IN ('information_schema', 'pg_catalog')
`)).
		WithArgs("public").
		WillReturnRows(
			sqlmock.NewRows([]string{"table_schema", "table_name", "row_estimate", "table_comment"}).
				AddRow("public", "users", nil, nil),
		)

	// 3) information_schema.columns
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WithArgs("public").
		WillReturnRows(
			sqlmock.NewRows([]string{
				"table_schema", "table_name", "column_name", "ordinal_position",
				"data_type", "udt_name", "is_nullable", "column_default",
			}).
				AddRow("public", "users", "id", 1, "bigint", "int8", "NO", "nextval('users_id_seq'::regclass)").
				AddRow("public", "users", "name", 2, "character varying", "varchar", "YES", nil),
		)

	// 4) table_constraints + key_column_usage
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WithArgs("public").
		WillReturnRows(
			sqlmock.NewRows([]string{
				"table_schema", "table_name", "constraint_name", "constraint_type", "column_name", "ordinal_position",
			}).
				AddRow("public", "users", "users_pkey", "PRIMARY KEY", "id", 1),
		)

	// 5) 外键
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WithArgs("public").
		WillReturnRows(sqlmock.NewRows([]string{
			"table_schema", "table_name", "constraint_name",
			"referenced_schema", "referenced_table",
			"column_name", "referenced_column", "ordinal_position",
		}))

	opts := dbSchemaInspector.InspectOptions{
		ConnectionID:   "conn-1",
		DatasourceType: model.DatasourcePostgres,
		Mode:           model.SchemaScanModeFull,
	}

	inspector := dbSchemaInspector.NewPostgresInspector()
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
	if tbl.SchemaName == nil || *tbl.SchemaName != "public" {
		t.Fatalf("expected SchemaName=public, got %#v", tbl.SchemaName)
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
		t.Fatalf("expected id column to be auto-increment (nextval)")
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
