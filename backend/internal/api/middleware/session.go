// Package middleware 提供会话解析与受保护路由所需的“必须登录”中间件。
// 从 Cookie 或 Authorization 读取 session_id，校验 Session 存在且未过期并注入 user_id。

package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/errcode"
)

// CookieSessionID 为存放会话 ID 的 Cookie 名。
const CookieSessionID = "session_id"

// ContextKeyUserID 为 Gin 上下文中 user_id 的 key。
const ContextKeyUserID = "user_id"

// ContextKeySessionID 为 Gin 上下文中 session_id 的 key。
const ContextKeySessionID = "session_id"

// SessionParse 从 Cookie 或 Authorization 头解析 session_id，校验未过期并注入 user_id/session_id 到上下文。
// 若未提供或无效，不中止请求，仅不设置 user_id；受保护路由应使用 RequireSession。
func SessionParse(store dbstore.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := getSessionIDFromRequest(c)
		if sessionID == "" {
			c.Next()
			return
		}
		sess, err := store.GetSessionByID(c.Request.Context(), sessionID)
		if err != nil || sess == nil {
			c.Next()
			return
		}
		if time.Now().UTC().After(sess.ExpiresAt.Time()) {
			c.Next()
			return
		}
		c.Set(ContextKeyUserID, sess.UserID)
		c.Set(ContextKeySessionID, sess.ID)
		c.Next()
	}
}

// RequireSession 要求请求携带有效会话，否则返回 401（AUTH_UNAUTHORIZED / AUTH_SESSION_EXPIRED）。
// 应在受保护路由组上使用；会先解析 Cookie/Authorization 中的 session_id 并校验。
func RequireSession(store dbstore.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID := getSessionIDFromRequest(c)
		if sessionID == "" {
			response.ErrorByCode(c, http.StatusUnauthorized, errcode.AuthUnauthorized)
			c.Abort()
			return
		}
		sess, err := store.GetSessionByID(c.Request.Context(), sessionID)
		if err != nil {
			response.ErrorByCode(c, http.StatusInternalServerError, errcode.APIInternal)
			c.Abort()
			return
		}
		if sess == nil || time.Now().UTC().After(sess.ExpiresAt.Time()) {
			response.ErrorByCode(c, http.StatusUnauthorized, errcode.AuthSessionExpired)
			c.Abort()
			return
		}
		c.Set(ContextKeyUserID, sess.UserID)
		c.Set(ContextKeySessionID, sess.ID)
		c.Next()
	}
}

// getSessionIDFromRequest 优先从 Cookie "session_id" 读取，否则从 Authorization: Bearer <token> 读取。
func getSessionIDFromRequest(c *gin.Context) string {
	if sid, err := c.Cookie(CookieSessionID); err == nil && sid != "" {
		return sid
	}
	auth := c.GetHeader("Authorization")
	if auth == "" {
		return ""
	}
	const prefix = "Bearer "
	if !strings.HasPrefix(auth, prefix) {
		return ""
	}
	return strings.TrimSpace(auth[len(prefix):])
}

// GetUserID 从 Gin 上下文中读取已注入的 user_id（仅当 SessionParse/RequireSession 已设置时有效）；为 ULID 字符串。
func GetUserID(c *gin.Context) (string, bool) {
	v, ok := c.Get(ContextKeyUserID)
	if !ok {
		return "", false
	}
	id, ok := v.(string)
	return id, ok
}

// GetSessionID 从 Gin 上下文中读取已注入的 session_id（仅当 SessionParse/RequireSession 已设置时有效）。
func GetSessionID(c *gin.Context) (string, bool) {
	v, ok := c.Get(ContextKeySessionID)
	if !ok {
		return "", false
	}
	id, ok := v.(string)
	return id, ok
}
