// Package handlers 的 auth_handler 实现 POST /auth/login、POST /auth/logout、GET /auth/me。

package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/auth"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/errcode"
)

// LoginRequest 登录请求体（contracts/openapi.yaml）。
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginSuccessPayload 登录成功响应（user + expires_at，不返回密码）。
type LoginSuccessPayload struct {
	User      UserInfoPayload `json:"user"`
	ExpiresAt string          `json:"expires_at"` // RFC3339
}

// UserInfoPayload 用户信息（id, username, role）。
type UserInfoPayload struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

// AuthLogin 处理 POST /api/v1/auth/login；成功时 Set-Cookie session_id 并返回 200 body。
func AuthLogin(svc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req LoginRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
			return
		}
		requestID, _ := c.Get("request_id")
		reqIDStr, _ := requestID.(string)

		result, err := svc.Login(c.Request.Context(), req.Username, req.Password, reqIDStr)
		if err != nil {
			switch err.Error() {
			case errcode.AuthRateLimitExceeded:
				response.ErrorByCode(c, http.StatusTooManyRequests, errcode.AuthRateLimitExceeded)
				return
			case errcode.AuthInvalidCredentials:
				response.ErrorByCode(c, http.StatusUnauthorized, errcode.AuthInvalidCredentials)
				return
			default:
				response.ErrorByCode(c, http.StatusInternalServerError, errcode.APIInternal)
				return
			}
		}

		// Set-Cookie 会话标识（HttpOnly）
		c.SetCookie(
			middleware.CookieSessionID,
			result.SessionID,
			0, // maxAge 由 expires_at 表达；会话过期由服务端校验
			"/",
			"",
			false, // secure：开发环境可 false，生产建议 true
			true,  // httpOnly
		)
		c.JSON(http.StatusOK, gin.H{
			"data": LoginSuccessPayload{
				User: UserInfoPayload{
					ID:       result.UserID,
					Username: result.Username,
					Role:     result.Role,
				},
				ExpiresAt: result.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
			},
		})
	}
}

// AuthLogout 处理 POST /api/v1/auth/logout；需已认证，使当前会话失效。
func AuthLogout(svc *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		sessionID, ok := middleware.GetSessionID(c)
		if !ok {
			response.ErrorByCode(c, http.StatusUnauthorized, errcode.AuthUnauthorized)
			return
		}
		userID, _ := middleware.GetUserID(c)
		requestID, _ := c.Get("request_id")
		reqIDStr, _ := requestID.(string)

		if err := svc.Logout(c.Request.Context(), sessionID, userID, reqIDStr); err != nil {
			response.ErrorByCode(c, http.StatusInternalServerError, errcode.APIInternal)
			return
		}
		c.Status(http.StatusOK)
	}
}

// AuthMe 处理 GET /api/v1/auth/me；需已认证，返回当前用户信息（不含密码）。
func AuthMe(store dbstore.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := middleware.GetUserID(c)
		if !ok {
			response.ErrorByCode(c, http.StatusUnauthorized, errcode.AuthUnauthorized)
			return
		}
		u, err := store.GetUserByID(c.Request.Context(), userID)
		if err != nil {
			response.ErrorByCode(c, http.StatusInternalServerError, errcode.APIInternal)
			return
		}
		if u == nil {
			response.ErrorByCode(c, http.StatusUnauthorized, errcode.AuthSessionExpired)
			return
		}
		response.Success(c, http.StatusOK, UserInfoPayload{
			ID:       u.ID,
			Username: u.Username,
			Role:     u.Role,
		})
	}
}
