// Package auth 的 session_bcrypt_test 为 bcrypt 校验与 Session 过期逻辑编写单元测试（T013 [US1]）。

package auth_test

import (
	"testing"
	"time"

	"loomidbx/backend/internal/auth"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/crypto"
)

func TestComparePassword_Match_ReturnsNil(t *testing.T) {
	plain := "secret"
	hashed, err := crypto.HashPassword(plain)
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if err := crypto.ComparePassword(hashed, plain); err != nil {
		t.Errorf("ComparePassword(match): %v", err)
	}
}

func TestComparePassword_Mismatch_ReturnsError(t *testing.T) {
	hashed, err := crypto.HashPassword("secret")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if err := crypto.ComparePassword(hashed, "wrong"); err == nil {
		t.Error("ComparePassword(mismatch): expected error")
	}
}

func TestSessionExpired_NilSession_ReturnsTrue(t *testing.T) {
	if !auth.SessionExpired(nil) {
		t.Error("SessionExpired(nil) should be true")
	}
}

func TestSessionExpired_ExpiresAtInPast_ReturnsTrue(t *testing.T) {
	s := &dbstore.Session{
		ID:        "s1",
		UserID:    "u1",
		ExpiresAt: dbstore.DateTime(time.Now().UTC().Add(-time.Minute)),
		CreatedAt: dbstore.DateTime(time.Now().UTC().Add(-time.Hour)),
	}
	if !auth.SessionExpired(s) {
		t.Error("SessionExpired(past) should be true")
	}
}

func TestSessionExpired_ExpiresAtInFuture_ReturnsFalse(t *testing.T) {
	s := &dbstore.Session{
		ID:        "s1",
		UserID:    "u1",
		ExpiresAt: dbstore.DateTime(time.Now().UTC().Add(time.Hour)),
		CreatedAt: dbstore.DateTime(time.Now().UTC()),
	}
	if auth.SessionExpired(s) {
		t.Error("SessionExpired(future) should be false")
	}
}
