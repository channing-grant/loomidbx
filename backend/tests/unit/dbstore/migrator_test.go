// 单元测试：迁移幂等与重复执行（T024 [US2]）。
// 重复执行迁移应安全跳过已应用版本或保持幂等，无重复插入或错误。

package dbstore_test

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/logger"
)

// migrationsDir 返回 backend/migrations 的绝对路径（与测试所在包位置无关）。
func migrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	// .../backend/tests/unit/dbstore/migrator_test.go -> .../backend/migrations
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "migrations")
}

func TestMigrator_RunTwice_Idempotent(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "migrator_idempotent.db")
	mdir := migrationsDir(t)

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	recorder := audit.NewMemoryRecorder(logger.WithModule(log, "audit"))
	m := dbstore.NewMigrator(logger.WithModule(log, "dbstore"), recorder)

	ctx := context.Background()

	// 第一次运行
	err := m.RunWithPath(ctx, dbPath, mdir)
	if err != nil {
		t.Fatalf("first RunWithPath: %v", err)
	}

	// 第二次运行（应安全跳过，无错误）
	err = m.RunWithPath(ctx, dbPath, mdir)
	if err != nil {
		t.Fatalf("second RunWithPath (should be idempotent): %v", err)
	}

	events := recorder.Events()
	var migrationSuccess int
	for _, e := range events {
		if e.Type == audit.MigrationSuccess {
			migrationSuccess++
		}
	}
	if migrationSuccess < 1 {
		t.Errorf("expected at least one MigrationSuccess event, got %d", migrationSuccess)
	}
}

func TestMigrator_Run_RecordsAppliedVersion(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "migrator_version.db")
	mdir := migrationsDir(t)

	log := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelError}))
	m := dbstore.NewMigrator(logger.WithModule(log, "dbstore"), nil)

	ctx := context.Background()
	if err := m.RunWithPath(ctx, dbPath, mdir); err != nil {
		t.Fatalf("RunWithPath: %v", err)
	}

	store, err := dbstore.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	var version string
	err = store.DB().QueryRowContext(ctx, "SELECT version FROM schema_migrations ORDER BY version LIMIT 1").Scan(&version)
	if err != nil {
		t.Fatalf("read schema_migrations: %v", err)
	}
	if version == "" {
		t.Fatal("expected at least one version in schema_migrations")
	}
}
