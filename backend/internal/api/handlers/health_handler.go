// Package handlers 提供 HTTP 请求处理函数。
package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/response"
)

// Health 处理 GET /api/v1/health，返回 200 与统一响应体中的 status。
// 契约见 contracts/openapi.yaml HealthResponse。
func Health(c *gin.Context) {
	response.Success(c, http.StatusOK, gin.H{"status": "ok"})
}
