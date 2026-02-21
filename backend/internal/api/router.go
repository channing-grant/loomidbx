package api

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/pkg/errcode"
)

// NewRouter 构建根 Gin 引擎，挂载共用中间件与基础路由。
//
// 输入：
//   - log: 可选的结构化日志，用于引导期日志。
//
// 输出：
//   - *gin.Engine: 已配置的 HTTP 路由器。
func NewRouter(log *slog.Logger) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.RequestID())

	apiV1 := router.Group("/api/v1")
	apiV1.GET("/health", func(c *gin.Context) {
		response.Success(c, http.StatusOK, gin.H{"status": "ok"})
	})

	router.NoRoute(func(c *gin.Context) {
		response.ErrorByCode(c, http.StatusNotFound, errcode.APINotImplement)
	})

	if log != nil {
		log.Info("router initialized", "base_path", "/api/v1")
	}
	return router
}
