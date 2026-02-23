// Package auth 的 rate_limit 提供进程内按账号的登录失败限流（5 次/5 分钟）。

package auth

import (
	"sync"
	"time"
)

// RateLimiter 进程内按 username 记录失败时间，超过 maxAttempts 次在 window 内则拒绝。
type RateLimiter struct {
	mu            sync.Mutex
	attempts      map[string][]time.Time
	maxAttempts   int
	windowMinutes int
}

// NewRateLimiter 创建限流器。maxAttempts 与 windowMinutes 通常来自配置（如 5 次/5 分钟）。
func NewRateLimiter(maxAttempts, windowMinutes int) *RateLimiter {
	if maxAttempts <= 0 {
		maxAttempts = 5
	}
	if windowMinutes <= 0 {
		windowMinutes = 5
	}
	return &RateLimiter{
		attempts:      make(map[string][]time.Time),
		maxAttempts:   maxAttempts,
		windowMinutes: windowMinutes,
	}
}

// RecordFailure 记录一次登录失败（在密码校验失败后调用）。
func (r *RateLimiter) RecordFailure(username string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	r.attempts[username] = append(r.attempts[username], now)
	r.prune(username, now)
}

// IsLimited 返回该账号当前是否被限流（在密码校验前调用）；若被限流应直接拒绝并写审计。
func (r *RateLimiter) IsLimited(username string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	r.prune(username, now)
	return len(r.attempts[username]) >= r.maxAttempts
}

func (r *RateLimiter) prune(username string, now time.Time) {
	cutoff := now.Add(-time.Duration(r.windowMinutes) * time.Minute)
	list := r.attempts[username]
	j := 0
	for _, t := range list {
		if t.After(cutoff) {
			list[j] = t
			j++
		}
	}
	if j == 0 {
		delete(r.attempts, username)
		return
	}
	r.attempts[username] = list[:j]
}
