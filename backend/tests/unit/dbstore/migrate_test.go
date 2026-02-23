// 单元测试：配置库迁移流程（合并、来源打标）— T035 [P] [US4]。

package dbstore_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"loomidbx/backend/internal/dbstore"
)

// 迁移测试：空目标库，迁移后目标库应有 1 个环境、1 个连接，且 source=migrated、migrated_at 非空
func TestMigrateEnvironmentsAndConnections_EmptyTarget_CopiesAllWithSourceTag(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.db")
	dstPath := filepath.Join(dir, "target.db")

	src, err := dbstore.OpenSQLite(srcPath)
	if err != nil {
		t.Fatalf("open source: %v", err)
	}
	defer src.Close()
	if err := src.InitSchemaMigrations(ctx); err != nil {
		t.Fatalf("init source migrations: %v", err)
	}
	runMigrationsOnStore(t, ctx, src, srcPath)

	dst, err := dbstore.OpenSQLite(dstPath)
	if err != nil {
		t.Fatalf("open target: %v", err)
	}
	defer dst.Close()
	if err := dst.InitSchemaMigrations(ctx); err != nil {
		t.Fatalf("init target migrations: %v", err)
	}
	runMigrationsOnStore(t, ctx, dst, dstPath)

	// 在源库创建 1 个环境、1 个连接
	now := dbstore.DateTime(time.Now().UTC())
	env := dbstore.Environment{
		ID:        "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		Name:      "prod",
		Source:    "local",
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := src.CreateEnvironment(ctx, &env); err != nil {
		t.Fatalf("create source env: %v", err)
	}
	conn := dbstore.Connection{
		ID:            "01ARZ3NDEKTSV4RRFFQ69G5FB0",
		EnvironmentID: env.ID,
		Name:          "main-db",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		PasswordEnc:   "enc",
		Source:        "local",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := src.CreateConnection(ctx, &conn); err != nil {
		t.Fatalf("create source conn: %v", err)
	}

	err = dbstore.MigrateEnvironmentsAndConnections(ctx, src, dst)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// 目标端应有一环境、一连接，且 source=migrated、migrated_at 非空
	listEnv, err := dst.ListEnvironments(ctx)
	if err != nil {
		t.Fatalf("list target envs: %v", err)
	}
	if len(listEnv) != 1 {
		t.Fatalf("expected 1 env in target, got %d", len(listEnv))
	}
	if listEnv[0].Name != "prod" {
		t.Errorf("env name: got %q", listEnv[0].Name)
	}
	if listEnv[0].Source != "migrated" {
		t.Errorf("env source: got %q, want migrated", listEnv[0].Source)
	}
	if listEnv[0].MigratedAt == nil {
		t.Error("env migrated_at should be set")
	}

	conns, err := dst.ListConnectionsByEnvironmentID(ctx, listEnv[0].ID)
	if err != nil {
		t.Fatalf("list target conns: %v", err)
	}
	if len(conns) != 1 {
		t.Fatalf("expected 1 conn in target, got %d", len(conns))
	}
	if conns[0].Name != "main-db" {
		t.Errorf("conn name: got %q", conns[0].Name)
	}
	if conns[0].Source != "migrated" {
		t.Errorf("conn source: got %q, want migrated", conns[0].Source)
	}
	if conns[0].MigratedAt == nil {
		t.Error("conn migrated_at should be set")
	}
}

// 迁移测试：目标库已有同名环境与连接，迁移后应保留目标端数据，不覆盖
func TestMigrateEnvironmentsAndConnections_Merge_KeepsExistingTarget_DoesNotOverwrite(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.db")
	dstPath := filepath.Join(dir, "target.db")

	src, err := dbstore.OpenSQLite(srcPath)
	if err != nil {
		t.Fatalf("open source: %v", err)
	}
	defer src.Close()
	if err := src.InitSchemaMigrations(ctx); err != nil {
		t.Fatalf("init source: %v", err)
	}
	runMigrationsOnStore(t, ctx, src, srcPath)

	dst, err := dbstore.OpenSQLite(dstPath)
	if err != nil {
		t.Fatalf("open target: %v", err)
	}
	defer dst.Close()
	if err := dst.InitSchemaMigrations(ctx); err != nil {
		t.Fatalf("init target: %v", err)
	}
	runMigrationsOnStore(t, ctx, dst, dstPath)

	// 源：环境 prod + 连接 main-db
	now := dbstore.DateTime(time.Now().UTC())
	envSrc := dbstore.Environment{ID: "01ARZ3NDEKTSV4RRFFQ69G5FAV", Name: "prod", Source: "local", CreatedAt: now, UpdatedAt: now}
	if err := src.CreateEnvironment(ctx, &envSrc); err != nil {
		t.Fatalf("create source env: %v", err)
	}
	connSrc := dbstore.Connection{
		ID:            "01ARZ3NDEKTSV4RRFFQ69G5FB0",
		EnvironmentID: envSrc.ID,
		Name:          "main-db",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		PasswordEnc:   "enc",
		Source:        "local",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := src.CreateConnection(ctx, &connSrc); err != nil {
		t.Fatalf("create source conn: %v", err)
	}

	// 目标：已有同名环境 prod（local）、其下连接 main-db（local）—— 迁移后应保留目标端数据，不覆盖
	envDst := dbstore.Environment{ID: "01ARZ3NDEKTSV4RRFFQ69G5FAW", Name: "prod", Source: "local", CreatedAt: now, UpdatedAt: now}
	if err := dst.CreateEnvironment(ctx, &envDst); err != nil {
		t.Fatalf("create target env: %v", err)
	}
	connDst := dbstore.Connection{
		ID:            "01ARZ3NDEKTSV4RRFFQ69G5FB1",
		EnvironmentID: envDst.ID,
		Name:          "main-db",
		Driver:        "postgres",
		Host:          "target.example",
		Port:          5432,
		Username:      "target_u",
		PasswordEnc:   "target_enc",
		Source:        "local",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := dst.CreateConnection(ctx, &connDst); err != nil {
		t.Fatalf("create target conn: %v", err)
	}

	err = dbstore.MigrateEnvironmentsAndConnections(ctx, src, dst)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// 目标端仍应只有 1 个环境 prod、1 个连接 main-db（目标原有），且 source 仍为 local
	var listEnv []dbstore.Environment
	listEnv, err = dst.ListEnvironments(ctx)
	if err != nil {
		t.Fatalf("list envs: %v", err)
	}
	if len(listEnv) != 1 {
		t.Fatalf("expected 1 env, got %d", len(listEnv))
	}
	if listEnv[0].Source != "local" {
		t.Errorf("existing target env should remain local, got source=%q", listEnv[0].Source)
	}
	var conns []dbstore.Connection
	conns, err = dst.ListConnectionsByEnvironmentID(ctx, listEnv[0].ID)
	if err != nil {
		t.Fatalf("list conns: %v", err)
	}
	if len(conns) != 1 {
		t.Fatalf("expected 1 conn, got %d", len(conns))
	}
	if conns[0].Source != "local" || conns[0].Host != "target.example" {
		t.Errorf("existing target conn should remain local and unchanged: source=%q host=%q", conns[0].Source, conns[0].Host)
	}
}

// 迁移测试：目标库已有环境，迁移后应新增环境、连接，且 source=migrated、migrated_at 非空
func TestMigrateEnvironmentsAndConnections_Merge_AddsNewEnvAndConn_KeepsTargetExisting(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "source.db")
	dstPath := filepath.Join(dir, "target.db")

	src, err := dbstore.OpenSQLite(srcPath)
	if err != nil {
		t.Fatalf("open source: %v", err)
	}
	defer src.Close()
	if err := src.InitSchemaMigrations(ctx); err != nil {
		t.Fatalf("init source: %v", err)
	}
	runMigrationsOnStore(t, ctx, src, srcPath)

	dst, err := dbstore.OpenSQLite(dstPath)
	if err != nil {
		t.Fatalf("open target: %v", err)
	}
	defer dst.Close()
	if err := dst.InitSchemaMigrations(ctx); err != nil {
		t.Fatalf("init target: %v", err)
	}
	runMigrationsOnStore(t, ctx, dst, dstPath)

	// 源：环境 staging
	now := dbstore.DateTime(time.Now().UTC())
	envSrc := dbstore.Environment{ID: "01ARZ3NDEKTSV4RRFFQ69G5FAV", Name: "staging", Source: "local", CreatedAt: now, UpdatedAt: now}
	if err := src.CreateEnvironment(ctx, &envSrc); err != nil {
		t.Fatalf("create source env: %v", err)
	}
	connSrc := dbstore.Connection{
		ID:            "01ARZ3NDEKTSV4RRFFQ69G5FB0",
		EnvironmentID: envSrc.ID,
		Name:          "staging-db",
		Driver:        "mysql",
		Host:          "staging.local",
		Port:          3306,
		Username:      "u",
		PasswordEnc:   "enc",
		Source:        "local",
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := src.CreateConnection(ctx, &connSrc); err != nil {
		t.Fatalf("create source conn: %v", err)
	}

	// 目标：已有环境 prod（local）
	envDst := dbstore.Environment{ID: "01ARZ3NDEKTSV4RRFFQ69G5FAW", Name: "prod", Source: "local", CreatedAt: now, UpdatedAt: now}
	if err := dst.CreateEnvironment(ctx, &envDst); err != nil {
		t.Fatalf("create target env: %v", err)
	}

	err = dbstore.MigrateEnvironmentsAndConnections(ctx, src, dst)
	if err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// 目标端应有 2 个环境：prod (local)、staging (migrated)；staging 下 1 个连接 (migrated)
	var listEnv []dbstore.Environment
	listEnv, err = dst.ListEnvironments(ctx)
	if err != nil {
		t.Fatalf("list envs: %v", err)
	}
	if len(listEnv) != 2 {
		t.Fatalf("expected 2 envs, got %d", len(listEnv))
	}
	var prod, staging *dbstore.Environment
	for i := range listEnv {
		if listEnv[i].Name == "prod" {
			prod = &listEnv[i]
		}
		if listEnv[i].Name == "staging" {
			staging = &listEnv[i]
		}
	}
	if prod == nil || prod.Source != "local" {
		t.Errorf("prod should exist and be local: %v", prod)
	}
	if staging == nil || staging.Source != "migrated" {
		t.Errorf("staging should exist and be migrated: %v", staging)
	}
	var conns []dbstore.Connection
	conns, err = dst.ListConnectionsByEnvironmentID(ctx, staging.ID)
	if err != nil {
		t.Fatalf("list staging conns: %v", err)
	}
	if len(conns) != 1 {
		t.Fatalf("staging should have 1 conn, got %d", len(conns))
	}
	if conns[0].Source != "migrated" || conns[0].Name != "staging-db" {
		t.Errorf("conn source=%q name=%q", conns[0].Source, conns[0].Name)
	}
}

// migrateTestMigrationsDir 返回 backend/migrations 的绝对路径（测试可能从 backend 或 tests/unit/dbstore 运行）。
func migrateTestMigrationsDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	dir := filepath.Join(wd, "migrations")
	if _, err := os.Stat(dir); err == nil {
		return dir
	}
	// 若从 tests/unit/dbstore 运行，backend 为 ../..
	dir = filepath.Join(wd, "..", "..", "..", "migrations")
	if _, err := os.Stat(dir); err == nil {
		return dir
	}
	t.Fatalf("migrations dir not found (wd=%s)", wd)
	return ""
}

// runMigrationsOnStore 对已打开的 store 执行迁移（用于测试中目标库与源库都需 000002/000003）。
func runMigrationsOnStore(t *testing.T, ctx context.Context, store *dbstore.SQLiteStore, dbPath string) {
	t.Helper()
	migrator := dbstore.NewMigrator(nil, nil)
	if err := migrator.RunWithPath(ctx, dbPath, migrateTestMigrationsDir(t)); err != nil {
		t.Fatalf("run migrations on %s: %v", dbPath, err)
	}
}
