// Package auth 的 login_test 为登录成功/失败/限流与审计写入编写单元测试（T012 [US1]）。

package auth_test

import (
	"context"
	"path/filepath"
	"runtime"
	"testing"

	"loomidbx/backend/internal/auth"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/errcode"
)

func TestLogin_Success_CreatesSessionAndWritesAudit(t *testing.T) {
	ctx := context.Background()
	store, rec := setupStoreWithAdmin(t, ctx, "admin")
	defer func() { _ = store.Close() }()

	svc := auth.NewService(store, rec, config.SecurityConfig{
		SessionExpiryHours:     8,
		RateLimitMaxAttempts:   5,
		RateLimitWindowMinutes: 5,
	})

	result, err := svc.Login(ctx, "admin", "admin", "req-1")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if result.SessionID == "" || result.UserID == "" || result.Username != "admin" {
		t.Errorf("expected session and user; got %+v", result)
	}

	sess, err := store.GetSessionByID(ctx, result.SessionID)
	if err != nil || sess == nil {
		t.Fatalf("GetSessionByID: err=%v sess=%v", err, sess)
	}
	if sess.UserID != result.UserID {
		t.Errorf("session user_id mismatch: %s vs %s", sess.UserID, result.UserID)
	}

	events := rec.Events()
	var found bool
	for _, e := range events {
		if e.Type == audit.LOGIN_SUCCESS && e.Result == "success" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected LOGIN_SUCCESS audit event")
	}
}

func TestLogin_InvalidCredentials_ReturnsErrorAndWritesLOGIN_FAILED(t *testing.T) {
	ctx := context.Background()
	store, rec := setupStoreWithAdmin(t, ctx, "admin")
	defer func() { _ = store.Close() }()

	svc := auth.NewService(store, rec, config.SecurityConfig{
		SessionExpiryHours:     8,
		RateLimitMaxAttempts:   5,
		RateLimitWindowMinutes: 5,
	})

	_, err := svc.Login(ctx, "admin", "wrongpassword", "req-2")
	if err == nil {
		t.Fatal("expected error for wrong password")
	}
	if err.Error() != errcode.AuthInvalidCredentials {
		t.Errorf("expected %q, got %q", errcode.AuthInvalidCredentials, err.Error())
	}

	events := rec.Events()
	var found bool
	for _, e := range events {
		if e.Type == audit.LOGIN_FAILED && e.Result == "failed" {
			found = true
			break
		}
	}
	if !found {
		t.Error("expected LOGIN_FAILED audit event")
	}
}

func TestLogin_RateLimit_AfterFiveFailures_RejectsWithRateLimitAndNoPasswordCheck(t *testing.T) {
	ctx := context.Background()
	store, rec := setupStoreWithAdmin(t, ctx, "admin")
	defer func() { _ = store.Close() }()

	svc := auth.NewService(store, rec, config.SecurityConfig{
		SessionExpiryHours:     8,
		RateLimitMaxAttempts:   5,
		RateLimitWindowMinutes: 5,
	})

	for i := 0; i < 5; i++ {
		_, _ = svc.Login(ctx, "admin", "wrong", "req")
	}

	// 6th attempt must be rejected with rate limit (not invalid credentials)
	_, err := svc.Login(ctx, "admin", "admin", "req-6")
	if err == nil {
		t.Fatal("expected rate limit error on 6th attempt")
	}
	if err.Error() != errcode.AuthRateLimitExceeded {
		t.Errorf("expected AUTH_RATE_LIMIT_EXCEEDED, got %q", err.Error())
	}

	events := rec.Events()
	var failedCount int
	for _, e := range events {
		if e.Type == audit.LOGIN_FAILED {
			failedCount++
		}
	}
	if failedCount < 5 {
		t.Errorf("expected at least 5 LOGIN_FAILED events, got %d", failedCount)
	}
}

func setupStoreWithAdmin(t *testing.T, ctx context.Context, adminPassword string) (*dbstore.SQLiteStore, *audit.MemoryRecorder) {
	t.Helper()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	// Resolve migrations dir relative to backend root (tests/unit/auth -> backend)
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
	cfg.Security.AdminInitialPassword = adminPassword
	if err := dbstore.EnsureBuiltinAdmin(ctx, store, cfg); err != nil {
		_ = store.Close()
		t.Fatalf("EnsureBuiltinAdmin: %v", err)
	}

	rec := audit.NewMemoryRecorder(nil)
	return store, rec
}
