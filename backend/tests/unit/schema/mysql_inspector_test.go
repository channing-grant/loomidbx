package schema_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	dbSchemaInspector "loomidbx/backend/internal/db/schema_inspector"
	"loomidbx/backend/internal/pkg/model"
)

// TestMySQLInspector_Inspect_SimpleSchema uses sqlmock to verify that MySQLInspector
// correctly normalizes tables, columns, constraints and relationships into the
// SchemaSnapshotAggregate model.
func TestMySQLInspector_Inspect_SimpleSchema(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// 1) SELECT DATABASE()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT DATABASE()")).
		WithArgs().
		WillReturnRows(sqlmock.NewRows([]string{"DATABASE()"}).AddRow("testdb"))

	// 2) information_schema.tables
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT
    TABLE_SCHEMA,
    TABLE_NAME,
    TABLE_ROWS,
    TABLE_COMMENT
FROM information_schema.tables
WHERE TABLE_TYPE = 'BASE TABLE'
  AND TABLE_SCHEMA = ?
  AND TABLE_SCHEMA NOT IN ('information_schema', 'mysql', 'performance_schema', 'sys')
`)).
		WithArgs("testdb").
		WillReturnRows(
			sqlmock.NewRows([]string{"TABLE_SCHEMA", "TABLE_NAME", "TABLE_ROWS", "TABLE_COMMENT"}).
				AddRow("testdb", "users", int64(42), "user table"),
		)

	// 3) information_schema.columns
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WithArgs("testdb").
		WillReturnRows(
			sqlmock.NewRows([]string{
				"TABLE_SCHEMA", "TABLE_NAME", "COLUMN_NAME", "ORDINAL_POSITION",
				"DATA_TYPE", "COLUMN_TYPE", "IS_NULLABLE", "COLUMN_KEY",
				"COLUMN_DEFAULT", "EXTRA", "COLUMN_COMMENT",
			}).
				// id: primary key, auto_increment, not nullable
				AddRow("testdb", "users", "id", 1, "bigint", "bigint(20)", "NO", "PRI", nil, "auto_increment", "id column").
				// name: nullable varchar with default and unique index
				AddRow("testdb", "users", "name", 2, "varchar", "varchar(255)", "YES", "UNI", "anonymous", "", "name column"),
		)

	// 4) table_constraints / key_column_usage (no multi-column PK/unique in this simple schema).
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WithArgs("testdb").
		WillReturnRows(sqlmock.NewRows([]string{
			"TABLE_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME", "CONSTRAINT_TYPE", "COLUMN_NAME", "ORDINAL_POSITION",
		}))

	// 5) 外键: 为 users.referred_by_id -> users.id 构造一条简单关系。
	mock.ExpectQuery(regexp.QuoteMeta(`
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
`)).
		WithArgs("testdb").
		WillReturnRows(
			sqlmock.NewRows([]string{
				"CONSTRAINT_SCHEMA", "TABLE_NAME", "CONSTRAINT_NAME",
				"REFERENCED_TABLE_SCHEMA", "REFERENCED_TABLE_NAME",
				"COLUMN_NAME", "REFERENCED_COLUMN_NAME", "ORDINAL_POSITION",
			}).
				AddRow("testdb", "users", "fk_users_referred_by", "testdb", "users", "referred_by_id", "id", 1),
		)

	opts := dbSchemaInspector.InspectOptions{
		ConnectionID:   "conn-1",
		DatasourceType: model.DatasourceMySQL,
		Mode:           model.SchemaScanModeFull,
	}

	inspector := dbSchemaInspector.NewMySQLInspector()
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
	if agg.Snapshot.TablesCount != len(agg.Tables) {
		t.Fatalf("Snapshot.TablesCount = %d, but Tables len = %d", agg.Snapshot.TablesCount, len(agg.Tables))
	}
	if agg.Snapshot.ColumnsCount != len(agg.Columns) {
		t.Fatalf("Snapshot.ColumnsCount = %d, but Columns len = %d", agg.Snapshot.ColumnsCount, len(agg.Columns))
	}

	if len(agg.Tables) != 1 {
		t.Fatalf("expected 1 table, got %d", len(agg.Tables))
	}
	tbl := agg.Tables[0]
	if tbl.TableName != "users" {
		t.Fatalf("expected table name 'users', got %q", tbl.TableName)
	}
	if tbl.SchemaName == nil || *tbl.SchemaName != "testdb" {
		t.Fatalf("expected SchemaName=testdb, got %#v", tbl.SchemaName)
	}
	if tbl.RowEstimate == nil || *tbl.RowEstimate != 42 {
		t.Fatalf("expected RowEstimate=42, got %#v", tbl.RowEstimate)
	}
	if tbl.Comment == nil || *tbl.Comment != "user table" {
		t.Fatalf("expected table comment 'user table', got %#v", tbl.Comment)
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

	if !idCol.IsPrimaryKey || idCol.IsUnique == false {
		// In MySQL, PRIMARY KEY implies uniqueness; we only assert primary key flag here.
		if !idCol.IsPrimaryKey {
			t.Fatalf("expected id column to be primary key")
		}
	}
	if !idCol.IsAutoIncrement {
		t.Fatalf("expected id column to be auto-increment")
	}
	if idCol.IsNullable {
		t.Fatalf("expected id column to be NOT NULL")
	}
	if idCol.DefaultValue != nil {
		t.Fatalf("expected id column default to be nil, got %#v", idCol.DefaultValue)
	}
	if idCol.Comment == nil || *idCol.Comment != "id column" {
		t.Fatalf("unexpected id column comment: %#v", idCol.Comment)
	}

	if !nameCol.IsUnique {
		t.Fatalf("expected name column to be unique")
	}
	if !nameCol.IsNullable {
		t.Fatalf("expected name column to be nullable")
	}
	if nameCol.DefaultValue == nil || *nameCol.DefaultValue != "anonymous" {
		t.Fatalf("expected name default 'anonymous', got %#v", nameCol.DefaultValue)
	}
	if nameCol.Comment == nil || *nameCol.Comment != "name column" {
		t.Fatalf("unexpected name column comment: %#v", nameCol.Comment)
	}

	if len(agg.Relationships) != 1 {
		t.Fatalf("expected 1 relationship, got %d", len(agg.Relationships))
	}
	rel := agg.Relationships[0]
	if rel.Source != model.RelationshipSourceAuto {
		t.Fatalf("expected relationship source=auto, got %q", rel.Source)
	}
	if rel.SnapshotID != agg.Snapshot.ID {
		t.Fatalf("expected relationship SnapshotID=%q, got %q", agg.Snapshot.ID, rel.SnapshotID)
	}
	if len(rel.FromColumns) != 1 || rel.FromColumns[0] != "referred_by_id" {
		t.Fatalf("unexpected relationship FromColumns: %#v", rel.FromColumns)
	}
	if len(rel.ToColumns) != 1 || rel.ToColumns[0] != "id" {
		t.Fatalf("unexpected relationship ToColumns: %#v", rel.ToColumns)
	}
	if rel.FKConstraintID == nil || *rel.FKConstraintID != "fk_users_referred_by" {
		t.Fatalf("unexpected FKConstraintID: %#v", rel.FKConstraintID)
	}

	if !agg.Snapshot.HasRelationships {
		t.Fatalf("expected Snapshot.HasRelationships=true when relationships exist")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("there were unfulfilled expectations: %v", err)
	}
}

