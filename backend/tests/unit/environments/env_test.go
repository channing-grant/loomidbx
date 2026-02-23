// Package environments 的 env_test 为环境 CRUD 与名称唯一校验编写单元测试（T021 [US2]）。
// 环境 CRUD、名称唯一（创建/更新重名返回 409）、Get 不存在返回 nil、删除级联连接。

package environments_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/environments"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/errcode"
)

func setupEnvStore(t *testing.T, ctx context.Context) (*dbstore.SQLiteStore, *audit.MemoryRecorder) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	_, thisFile, _, _ := runtime.Caller(0)
	backendRoot := filepath.Join(filepath.Dir(thisFile), "..", "..", "..")
	migrationsDir := filepath.Join(backendRoot, "migrations")

	mig := dbstore.NewMigrator(nil, nil)
	if err := mig.RunWithPath(ctx, dbPath, migrationsDir); err != nil {
		t.Fatalf("migrations: %v", err)
	}
	store, err := dbstore.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	cfg := config.Default()
	if err := dbstore.EnsureBuiltinAdmin(ctx, store, cfg); err != nil {
		_ = store.Close()
		t.Fatalf("EnsureBuiltinAdmin: %v", err)
	}
	return store, audit.NewMemoryRecorder(nil)
}

func TestEnvironment_Create_List_Get_Update_Delete(t *testing.T) {
	ctx := context.Background()
	store, rec := setupEnvStore(t, ctx)
	defer store.Close()

	svc := environments.NewService(store, rec)

	// Create
	created, err := svc.Create(ctx, "env-alpha", "req-1", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" || created.Name != "env-alpha" {
		t.Errorf("expected id and name; got %+v", created)
	}

	// List
	list, total, err := svc.ListPaginated(ctx, 1, 20)
	if err != nil {
		t.Fatalf("ListPaginated: %v", err)
	}
	if total != 1 || len(list) != 1 || list[0].Name != "env-alpha" {
		t.Errorf("ListPaginated: total=%d len=%d; want 1, env-alpha", total, len(list))
	}

	// Get
	got, err := svc.GetByID(ctx, created.ID)
	if err != nil || got == nil {
		t.Fatalf("GetByID: err=%v got=%v", err, got)
	}
	if got.Name != "env-alpha" {
		t.Errorf("GetByID name: got %s", got.Name)
	}

	// Update
	updated, err := svc.Update(ctx, created.ID, "env-beta", "req-2", nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "env-beta" {
		t.Errorf("Update name: got %s", updated.Name)
	}

	// Delete
	if err := svc.Delete(ctx, created.ID, "req-3", nil); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got2, _ := svc.GetByID(ctx, created.ID)
	if got2 != nil {
		t.Error("expected nil after Delete")
	}
}

func TestEnvironment_Create_DuplicateName_Returns409(t *testing.T) {
	ctx := context.Background()
	store, rec := setupEnvStore(t, ctx)
	defer store.Close()

	svc := environments.NewService(store, rec)
	_, err := svc.Create(ctx, "prod", "req-1", nil)
	if err != nil {
		t.Fatalf("first Create: %v", err)
	}

	_, err = svc.Create(ctx, "prod", "req-2", nil)
	if err == nil {
		t.Fatal("expected error for duplicate name")
	}
	if err.Error() != errcode.EnvNameConflict {
		t.Errorf("expected %q, got %q", errcode.EnvNameConflict, err.Error())
	}
}

func TestEnvironment_Update_ToExistingName_Returns409(t *testing.T) {
	ctx := context.Background()
	store, rec := setupEnvStore(t, ctx)
	defer store.Close()

	svc := environments.NewService(store, rec)
	a, _ := svc.Create(ctx, "env-a", "req-1", nil)
	_, _ = svc.Create(ctx, "env-b", "req-2", nil)

	_, err := svc.Update(ctx, a.ID, "env-b", "req-3", nil)
	if err == nil {
		t.Fatal("expected error when updating to existing other name")
	}
	if err.Error() != errcode.EnvNameConflict {
		t.Errorf("expected %q, got %q", errcode.EnvNameConflict, err.Error())
	}
}

func TestEnvironment_GetByID_NotFound_ReturnsNilAndNil(t *testing.T) {
	ctx := context.Background()
	store, rec := setupEnvStore(t, ctx)
	defer store.Close()

	svc := environments.NewService(store, rec)
	got, err := svc.GetByID(ctx, "01HXYZ0000000000000000000")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for non-existent id, got %+v", got)
	}
}

func TestEnvironment_Delete_CascadesConnections(t *testing.T) {
	ctx := context.Background()
	store, rec := setupEnvStore(t, ctx)
	defer store.Close()

	svc := environments.NewService(store, rec)
	env, _ := svc.Create(ctx, "cascade-env", "req-1", nil)
	// 插入一条连接（通过 dbstore，因 connections 服务依赖 crypto 等）
	conn := &dbstore.Connection{
		EnvironmentID: env.ID,
		Name:          "conn1",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		PasswordEnc:   "enc",
		Database:      "db",
	}
	if err := store.CreateConnection(ctx, conn); err != nil {
		t.Fatalf("CreateConnection: %v", err)
	}

	if err := svc.Delete(ctx, env.ID, "req-2", nil); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	list, _ := store.ListConnectionsByEnvironmentID(ctx, env.ID)
	if len(list) != 0 {
		t.Errorf("expected 0 connections after env delete, got %d", len(list))
	}
}
