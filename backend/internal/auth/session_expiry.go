// Package auth 的 session_expiry 提供会话是否过期的判断，与中间件一致。

package auth

import (
	"time"

	"loomidbx/backend/internal/dbstore"
)

// SessionExpired 判断会话是否已过期（当前时间晚于 ExpiresAt 视为过期）。
func SessionExpired(s *dbstore.Session) bool {
	if s == nil {
		return true
	}
	return time.Now().UTC().After(s.ExpiresAt.Time())
}
