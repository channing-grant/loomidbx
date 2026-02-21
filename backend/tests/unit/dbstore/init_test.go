// 单元测试：配置库首次初始化（T023 [US2]）。
// 干净环境下首次打开/初始化应创建数据库文件与 schema_migrations 表，可独立验证。

package dbstore_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"loomidbx/backend/internal/dbstore"
)

func TestSQLiteStore_FirstRun_CreatesDBAndMigrationsTable(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "loomidbx.db")

	store, err := dbstore.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("database file not created: %v", err)
	}

	ctx := context.Background()
	if err := store.InitSchemaMigrations(ctx); err != nil {
		t.Fatalf("InitSchemaMigrations: %v", err)
	}

	var count int
	err = store.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&count)
	if err != nil {
		t.Fatalf("schema_migrations table missing or not readable: %v", err)
	}
	if count < 0 {
		t.Fatalf("schema_migrations should exist; count=%d", count)
	}
}

func TestSQLiteStore_Open_CreatesParentDir(t *testing.T) {
	dir := t.TempDir()
	subDir := filepath.Join(dir, "sub", "nested")
	dbPath := filepath.Join(subDir, "db.sqlite")

	store, err := dbstore.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	if _, err := os.Stat(subDir); err != nil {
		t.Fatalf("parent dir not created: %v", err)
	}
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("database file not created: %v", err)
	}
}

func TestSQLiteStore_Reopen_ExistingDB(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "existing.db")

	store1, err := dbstore.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("first OpenSQLite: %v", err)
	}
	ctx := context.Background()
	if err := store1.InitSchemaMigrations(ctx); err != nil {
		_ = store1.Close()
		t.Fatalf("InitSchemaMigrations: %v", err)
	}
	store1.Close()

	store2, err := dbstore.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("second OpenSQLite: %v", err)
	}
	defer store2.Close()

	var n int
	err = store2.DB().QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations").Scan(&n)
	if err != nil {
		t.Fatalf("reopened db: schema_migrations: %v", err)
	}
}
