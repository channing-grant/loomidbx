// Package auth 的 service 实现登录逻辑：校验用户名/密码、限流、创建 Session、写审计。

package auth

import (
	"context"
	"errors"
	"time"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/crypto"
	"loomidbx/backend/internal/pkg/errcode"

	"golang.org/x/crypto/bcrypt"
)

// Service 提供登录、登出与会话校验依赖的 store、审计与限流。
type Service struct {
	store    dbstore.Store
	recorder audit.Recorder
	limiter  *RateLimiter
	cfg      config.SecurityConfig
}

// NewService 创建认证服务。cfg 提供会话过期与限流参数。
func NewService(store dbstore.Store, recorder audit.Recorder, cfg config.SecurityConfig) *Service {
	maxAttempts := cfg.RateLimitMaxAttempts
	windowMin := cfg.RateLimitWindowMinutes
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	if windowMin <= 0 {
		windowMin = 5
	}
	return &Service{
		store:    store,
		recorder: recorder,
		limiter:  NewRateLimiter(maxAttempts, windowMin),
		cfg:      cfg,
	}
}

// LoginResult 登录成功时返回会话 ID 与过期时间。
type LoginResult struct {
	SessionID string
	ExpiresAt time.Time
	UserID    string
	Username  string
	Role      string
}

// Login 校验用户名/密码（bcrypt）、限流检查、创建 Session、写 LOGIN_SUCCESS/LOGIN_FAILED 审计。
// requestID 用于审计追踪；可为空。
func (s *Service) Login(ctx context.Context, username, password, requestID string) (*LoginResult, error) {
	if s.limiter.IsLimited(username) {
		s.recordLoginFailed(ctx, username, requestID, errcode.AuthRateLimitExceeded)
		return nil, errors.New(errcode.AuthRateLimitExceeded)
	}

	u, err := s.store.GetUserByUsername(ctx, username)
	if err != nil {
		s.recordLoginFailed(ctx, username, requestID, errcode.APIInternal)
		return nil, err
	}
	if u == nil {
		s.limiter.RecordFailure(username)
		s.recordLoginFailed(ctx, username, requestID, errcode.AuthInvalidCredentials)
		return nil, errors.New(errcode.AuthInvalidCredentials)
	}

	if err := crypto.ComparePassword(u.PasswordHash, password); err != nil {
		s.limiter.RecordFailure(username)
		s.recordLoginFailed(ctx, username, requestID, errcode.AuthInvalidCredentials)
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, errors.New(errcode.AuthInvalidCredentials)
		}
		return nil, err
	}

	expiryHours := s.cfg.SessionExpiryHours
	if expiryHours <= 0 {
		expiryHours = 8
	}
	expiresAt := time.Now().UTC().Add(time.Duration(expiryHours) * time.Hour)
	now := time.Now().UTC()
	sess := &dbstore.Session{
		UserID:    u.ID,
		ExpiresAt: dbstore.DateTime(expiresAt),
		CreatedAt: dbstore.DateTime(now),
	}
	if err := s.store.CreateSession(ctx, sess); err != nil {
		s.recordLoginFailed(ctx, username, requestID, errcode.APIInternal)
		return nil, err
	}

	s.recorder.Record(ctx, audit.Event{
		Type:      audit.LOGIN_SUCCESS,
		Module:    "auth",
		Result:    "success",
		UserID:    &u.ID,
		RequestID: requestID,
		At:        time.Now().UTC(),
	})

	return &LoginResult{
		SessionID: sess.ID,
		ExpiresAt: expiresAt,
		UserID:    u.ID,
		Username:  u.Username,
		Role:      u.Role,
	}, nil
}

func (s *Service) recordLoginFailed(ctx context.Context, username, requestID, errorCode string) {
	s.recorder.Record(ctx, audit.Event{
		Type:      audit.LOGIN_FAILED,
		Module:    "auth",
		Result:    "failed",
		ErrorCode: errorCode,
		Message:   "login failed for user",
		RequestID: requestID,
		At:        time.Now().UTC(),
	})
}

// Logout 使当前会话失效并写 LOGOUT 审计。
func (s *Service) Logout(ctx context.Context, sessionID, userID, requestID string) error {
	if err := s.store.DeleteSession(ctx, sessionID); err != nil {
		return err
	}
	uid := userID
	s.recorder.Record(ctx, audit.Event{
		Type:      audit.LOGOUT,
		Module:    "auth",
		Result:    "success",
		UserID:    &uid,
		RequestID: requestID,
		At:        time.Now().UTC(),
	})
	return nil
}
