// Package connections 的 conn_test 为连接 CRUD、密码不落明文、编辑时未改密码保留原凭证编写单元测试（T022 [US2]）。
// 连接 CRUD、响应与列表仅含 password_set 无明文、编辑时未改密码保留原凭证、新建时 environment_id 不存在返回 EnvNotFound。

package connections_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"

	"loomidbx/backend/internal/connections"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/crypto"
	"loomidbx/backend/internal/pkg/errcode"
)

func setupConnStore(t *testing.T, ctx context.Context) (*dbstore.SQLiteStore, *audit.MemoryRecorder, string) {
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
	env := &dbstore.Environment{Name: "test-env"}
	if err := store.CreateEnvironment(ctx, env); err != nil {
		_ = store.Close()
		t.Fatalf("CreateEnvironment: %v", err)
	}
	envID := env.ID
	if envID == "" {
		list, err := store.ListEnvironments(ctx)
		if err != nil || len(list) == 0 {
			_ = store.Close()
			t.Fatalf("no env: %v", err)
		}
		envID = list[0].ID
	}
	return store, audit.NewMemoryRecorder(nil), envID
}

func TestConnection_Create_List_Get_Update_Delete(t *testing.T) {
	ctx := context.Background()
	store, rec, envID := setupConnStore(t, ctx)
	defer store.Close()

	svc := connections.NewService(store, rec, nil)

	created, err := svc.Create(ctx, connections.CreateInput{
		EnvironmentID: envID,
		Name:          "conn-mysql",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "root",
		Password:      "secret",
		Database:      "app",
	}, "req-1", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == "" || created.Name != "conn-mysql" || !created.PasswordSet {
		t.Errorf("expected id, name, password_set; got %+v", created)
	}
	// 响应与列表中不返回明文
	if created.PasswordSet != true {
		t.Error("password_set should be true when password was set")
	}

	list, total, err := svc.ListPaginated(ctx, envID, 1, 20)
	if err != nil {
		t.Fatalf("ListPaginated: %v", err)
	}
	if total != 1 || len(list) != 1 {
		t.Errorf("ListPaginated: total=%d len=%d", total, len(list))
	}
	if list[0].PasswordSet != true {
		t.Error("list item must have password_set, no plaintext")
	}

	got, err := svc.GetByID(ctx, created.ID)
	if err != nil || got == nil {
		t.Fatalf("GetByID: err=%v got=%v", err, got)
	}
	if got.PasswordSet != true {
		t.Error("GetByID must not return plaintext, only password_set")
	}

	updated, err := svc.Update(ctx, created.ID, connections.UpdateInput{
		Name: "conn-mysql-updated", Driver: "mysql", Host: "127.0.0.1", Port: 3306, Username: "root", Database: "app",
		Password: "", // 未改密码，保留原凭证
	}, "req-2", nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "conn-mysql-updated" || !updated.PasswordSet {
		t.Errorf("Update: name=%s password_set=%v", updated.Name, updated.PasswordSet)
	}
	// 验证库中密码仍为原加密值（可解密为 "secret"）
	raw, _ := store.GetConnectionByID(ctx, created.ID)
	if raw == nil || raw.PasswordEnc == "" {
		t.Fatal("stored connection should still have password_enc")
	}
	dec, err := crypto.DecryptConnectionPassword(raw.PasswordEnc)
	if err != nil || dec != "secret" {
		t.Errorf("update without password should keep original; dec=%q err=%v", dec, err)
	}

	if err := svc.Delete(ctx, created.ID, "req-3", nil); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got2, _ := svc.GetByID(ctx, created.ID)
	if got2 != nil {
		t.Error("expected nil after Delete")
	}
}

func TestConnection_Create_InvalidEnvironmentID_ReturnsEnvNotFound(t *testing.T) {
	ctx := context.Background()
	store, rec, _ := setupConnStore(t, ctx)
	defer store.Close()

	svc := connections.NewService(store, rec, nil)
	_, err := svc.Create(ctx, connections.CreateInput{
		EnvironmentID: "01HXYZ0000000000000000000",
		Name:          "c1",
		Driver:        "mysql",
		Host:          "h",
		Port:          3306,
		Username:      "u",
		Password:      "p",
		Database:      "d",
	}, "req-1", nil)
	if err == nil {
		t.Fatal("expected error for non-existent environment")
	}
	if err.Error() != errcode.EnvNotFound {
		t.Errorf("expected %q, got %q", errcode.EnvNotFound, err.Error())
	}
}

func TestConnection_Update_WithNewPassword_ReplacesCredential(t *testing.T) {
	ctx := context.Background()
	store, rec, envID := setupConnStore(t, ctx)
	defer store.Close()

	svc := connections.NewService(store, rec, nil)
	created, _ := svc.Create(ctx, connections.CreateInput{
		EnvironmentID: envID,
		Name:          "c1",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		Password:      "oldpass",
		Database:      "db",
	}, "req-1", nil)

	_, err := svc.Update(ctx, created.ID, connections.UpdateInput{
		Name: "c1", Driver: "mysql", Host: "localhost", Port: 3306, Username: "u", Database: "db",
		Password: "newpass",
	}, "req-2", nil)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	raw, _ := store.GetConnectionByID(ctx, created.ID)
	if raw == nil {
		t.Fatal("connection not found after update")
	}
	dec, err := crypto.DecryptConnectionPassword(raw.PasswordEnc)
	if err != nil || dec != "newpass" {
		t.Errorf("expected newpass after update; dec=%q err=%v", dec, err)
	}
}
