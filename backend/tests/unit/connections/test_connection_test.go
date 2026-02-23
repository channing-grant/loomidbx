// Package connections_test 的 test_connection_test 为测试连接（成功/失败/超时、错误脱敏）编写单元测试（T031 [US3]）。

package connections_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"loomidbx/backend/internal/connections"
	"loomidbx/backend/internal/pkg/errcode"
)

// mockTester 用于单元测试的 ConnectionTester 实现。
type mockTester struct {
	err error
}

func (m *mockTester) Test(_ context.Context, _, _ string, _ int, _, _, _ string) error {
	return m.err
}

func TestConnection_TestConnection_Success(t *testing.T) {
	ctx := context.Background()
	store, rec, envID := setupConnStore(t, ctx)
	defer store.Close()

	tester := &mockTester{err: nil}
	svc := connections.NewService(store, rec, tester)

	created, err := svc.Create(ctx, connections.CreateInput{
		EnvironmentID: envID,
		Name:          "c1",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		Password:      "p",
		Database:      "db",
	}, "req-1", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	res, err := svc.TestConnection(ctx, created.ID, nil)
	if err != nil {
		t.Fatalf("TestConnection: %v", err)
	}
	if res == nil || !res.OK || res.Message == "" {
		t.Errorf("expected ok=true and message; got %+v", res)
	}
}
func TestConnection_TestConnection_Failure(t *testing.T) {
	ctx := context.Background()
	store, rec, envID := setupConnStore(t, ctx)
	defer store.Close()

	tester := &mockTester{err: errors.New("connection refused")}
	svc := connections.NewService(store, rec, tester)

	created, err := svc.Create(ctx, connections.CreateInput{
		EnvironmentID: envID,
		Name:          "c1",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		Password:      "p",
		Database:      "db",
	}, "req-1", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = svc.TestConnection(ctx, created.ID, nil)
	if err == nil {
		t.Fatal("expected error from TestConnection")
	}
	var connErr *connections.TestConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("expected TestConnectionError; got %T", err)
	}
	if connErr.Code != errcode.ConnTestFailed {
		t.Errorf("expected code %q; got %q", errcode.ConnTestFailed, connErr.Code)
	}
	if connErr.Message == "" {
		t.Error("expected non-empty sanitized message")
	}
}

func TestConnection_TestConnection_Timeout(t *testing.T) {
	ctx := context.Background()
	store, rec, envID := setupConnStore(t, ctx)
	defer store.Close()

	tester := &mockTester{err: context.DeadlineExceeded}
	svc := connections.NewService(store, rec, tester)

	created, err := svc.Create(ctx, connections.CreateInput{
		EnvironmentID: envID,
		Name:          "c1",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		Password:      "p",
		Database:      "db",
	}, "req-1", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = svc.TestConnection(ctx, created.ID, nil)
	if err == nil {
		t.Fatal("expected error from TestConnection (timeout)")
	}
	var connErr *connections.TestConnectionError
	if !errors.As(err, &connErr) {
		t.Fatalf("expected TestConnectionError; got %T", err)
	}
	if !strings.Contains(strings.ToLower(connErr.Message), "timeout") && !strings.Contains(strings.ToLower(connErr.Message), "timed out") {
		t.Errorf("expected timeout-related message; got %q", connErr.Message)
	}
}

func TestConnection_TestConnection_ErrorSanitization(t *testing.T) {
	// 底层错误若包含密码，对外返回的 message 不得包含密码。
	ctx := context.Background()
	store, rec, envID := setupConnStore(t, ctx)
	defer store.Close()

	secretPassword := "mySecretPassword123"
	tester := &mockTester{err: errors.New("access denied for user 'root'@'host' (using password: YES, password was " + secretPassword + ")")}
	svc := connections.NewService(store, rec, tester)

	created, err := svc.Create(ctx, connections.CreateInput{
		EnvironmentID: envID,
		Name:          "c1",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		Password:      "p",
		Database:      "db",
	}, "req-1", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err = svc.TestConnection(ctx, created.ID, nil)
	if err == nil {
		t.Fatal("expected error from TestConnection")
	}
	msg := err.Error()
	if strings.Contains(msg, secretPassword) {
		t.Errorf("response must not contain password; message was %q", msg)
	}
}

func TestConnection_TestConnection_NotFound(t *testing.T) {
	ctx := context.Background()
	store, rec, _ := setupConnStore(t, ctx)
	defer store.Close()

	tester := &mockTester{err: nil}
	svc := connections.NewService(store, rec, tester)

	_, err := svc.TestConnection(ctx, "01HXYZ0000000000000000000", nil)
	if err == nil {
		t.Fatal("expected error for non-existent connection")
	}
	if err.Error() != errcode.ConnNotFound {
		t.Errorf("expected %q; got %q", errcode.ConnNotFound, err.Error())
	}
}

func TestConnection_TestConnection_OverrideBody_Success(t *testing.T) {
	ctx := context.Background()
	store, rec, envID := setupConnStore(t, ctx)
	defer store.Close()

	svc := connections.NewService(store, rec, nil)
	created, err := svc.Create(ctx, connections.CreateInput{
		EnvironmentID: envID,
		Name:          "c1",
		Driver:        "mysql",
		Host:          "localhost",
		Port:          3306,
		Username:      "u",
		Password:      "p",
		Database:      "db",
	}, "req-1", nil)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	tester := &mockTester{err: nil}
	svc2 := connections.NewService(store, rec, tester)
	override := &connections.TestConnectionInput{
		Driver:   "mysql",
		Host:     "otherhost",
		Port:     3306,
		Username: "u2",
		Password: "p2",
		Database: "db",
	}
	res, err := svc2.TestConnection(ctx, created.ID, override)
	if err != nil {
		t.Fatalf("TestConnection with override: %v", err)
	}
	if res == nil || !res.OK {
		t.Errorf("expected ok=true; got %+v", res)
	}
}
