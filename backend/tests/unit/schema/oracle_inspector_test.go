package schema_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	dbSchemaInspector "loomidbx/backend/internal/db/schema_inspector"
	"loomidbx/backend/internal/pkg/model"
)

// TestOracleInspector_Inspect_SimpleSchema 使用 sqlmock 验证 OracleInspector
// 正确将表/列/约束/关系归一化为 SchemaSnapshotAggregate。
func TestOracleInspector_Inspect_SimpleSchema(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("failed to create sqlmock: %v", err)
	}
	defer db.Close()

	ctx := context.Background()

	// 1) USER FROM DUAL
	mock.ExpectQuery(regexp.QuoteMeta("SELECT USER FROM DUAL")).
		WillReturnRows(sqlmock.NewRows([]string{"USER"}).AddRow("SCOTT"))

	// 2) ALL_TABLES
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT
    t.OWNER,
    t.TABLE_NAME,
    t.NUM_ROWS,
    c.COMMENTS
FROM ALL_TABLES t
LEFT JOIN ALL_TAB_COMMENTS c ON t.OWNER = c.OWNER AND t.TABLE_NAME = c.TABLE_NAME AND c.TABLE_TYPE = 'TABLE'
WHERE t.OWNER NOT IN ('SYS', 'SYSTEM', 'OUTLN', 'DBSNMP', 'WMSYS', 'XDB', 'CTXSYS', 'MDSYS', 'ORACLE_OCM')
`)).
		WillReturnRows(
			sqlmock.NewRows([]string{"OWNER", "TABLE_NAME", "NUM_ROWS", "COMMENTS"}).
				AddRow("SCOTT", "USERS", int64(100), "user table"),
		)

	// 3) ALL_TAB_COLUMNS (with schema filter, Oracle 使用 :1 占位符)
	mock.ExpectQuery(`SELECT.*FROM ALL_TAB_COLUMNS.*WHERE OWNER = :1.*ORDER BY`).
		WithArgs("SCOTT").
		WillReturnRows(
			sqlmock.NewRows([]string{
				"OWNER", "TABLE_NAME", "COLUMN_NAME", "COLUMN_ID",
				"DATA_TYPE", "NATIVE_TYPE", "DATA_LENGTH", "DATA_PRECISION", "DATA_SCALE",
				"NULLABLE", "DATA_DEFAULT",
			}).
				AddRow("SCOTT", "USERS", "ID", 1, "NUMBER", "NUMBER", int64(22), int64(10), int64(0), "N", nil).
				AddRow("SCOTT", "USERS", "NAME", 2, "VARCHAR2", "VARCHAR2", int64(255), nil, nil, "Y", nil),
		)

	// 4) ALL_TAB_IDENTITY_COLS (may fail on older Oracle, we ignore)
	mock.ExpectQuery(regexp.QuoteMeta(`
SELECT OWNER, TABLE_NAME, COLUMN_NAME
FROM ALL_TAB_IDENTITY_COLS
WHERE OWNER NOT IN ('SYS', 'SYSTEM')
`)).
		WillReturnRows(sqlmock.NewRows([]string{"OWNER", "TABLE_NAME", "COLUMN_NAME"}))

	// 5) ALL_CONSTRAINTS + ALL_CONS_COLUMNS (Oracle :1)
	mock.ExpectQuery(`ALL_CONSTRAINTS.*ALL_CONS_COLUMNS.*OWNER = :1`).
		WithArgs("SCOTT").
		WillReturnRows(
			sqlmock.NewRows([]string{
				"OWNER", "TABLE_NAME", "CONSTRAINT_NAME", "CONSTRAINT_TYPE", "COLUMN_NAME", "POSITION",
			}).
				AddRow("SCOTT", "USERS", "PK_USERS", "P", "ID", 1),
		)

	// 6) 外键 (Oracle :1)
	mock.ExpectQuery(`CONSTRAINT_TYPE = 'R'.*OWNER = :1`).
		WithArgs("SCOTT").
		WillReturnRows(sqlmock.NewRows([]string{
			"OWNER", "TABLE_NAME", "CONSTRAINT_NAME",
			"R_OWNER", "R_TABLE", "COLUMN_NAME", "R_COLUMN", "POSITION",
		}))

	opts := dbSchemaInspector.InspectOptions{
		ConnectionID:   "conn-1",
		DatasourceType: model.DatasourceOracle,
		Mode:           model.SchemaScanModeFull,
	}

	inspector := dbSchemaInspector.NewOracleInspector()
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
	if tbl.TableName != "USERS" {
		t.Fatalf("expected table name 'USERS', got %q", tbl.TableName)
	}
	if tbl.SchemaName == nil || *tbl.SchemaName != "SCOTT" {
		t.Fatalf("expected SchemaName=SCOTT, got %#v", tbl.SchemaName)
	}
	if tbl.RowEstimate == nil || *tbl.RowEstimate != 100 {
		t.Fatalf("expected RowEstimate=100, got %#v", tbl.RowEstimate)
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
		case "ID":
			idCol = col
		case "NAME":
			nameCol = col
		}
	}
	if idCol == nil || nameCol == nil {
		t.Fatalf("expected to find both id and name columns")
	}
	if !idCol.IsPrimaryKey {
		t.Fatalf("expected id column to be primary key")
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
