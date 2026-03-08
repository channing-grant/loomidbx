package api

import (
	"log/slog"
	"net/http"
	"time"

	"loomidbx/backend/internal/api/handlers"
	schemaHandlers "loomidbx/backend/internal/api/handlers/schema"
	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/auth"
	"loomidbx/backend/internal/connections"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/environments"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/errcode"
	schemaSvc "loomidbx/backend/internal/services/schema"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// NewRouter 构建根 Gin 引擎，挂载 CORS、恢复、请求 ID、统一错误处理与 /api/v1 路由组。
// 若 store 非 nil，则为 /api/v1 挂载会话解析中间件（Cookie/Authorization → user_id），供受保护路由使用 RequireSession(store)。
// 若 authSvc 非 nil，则注册 POST /auth/login、POST /auth/logout、GET /auth/me。
// 若 connSvc 非 nil，则注册 /connections CRUD 与 POST /connections/:id/test。
// 若 schemaUsecase 与 schemaService 非 nil，则注册 Schema 扫描相关路由。
// configPath 与 migrationsDir 非空且 configStoreRecorder 非 nil 时注册 POST /config-store/switch。
// connectionTestTimeoutSeconds 为测试连接超时（秒），<=0 时使用 10。
func NewRouter(log *slog.Logger, store dbstore.Store,
	authSvc *auth.Service, envSvc *environments.Service, connSvc *connections.Service,
	connectionTestTimeoutSeconds int,
	configPath, migrationsDir string, configStoreRecorder audit.Recorder,
	schemaUsecase *schemaSvc.ScanUsecase, schemaService *schemaSvc.Service,
) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{
			"http://localhost:5173",
			"http://127.0.0.1:5173",
			"http://localhost:8080",
			"http://127.0.0.1:8080",
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
	router.Use(middleware.RecoveryWithResponse(log))
	router.Use(middleware.RequestID())

	apiV1 := router.Group("/api/v1")
	if store != nil {
		apiV1.Use(middleware.SessionParse(store))
	}
	apiV1.GET("/health", handlers.Health)

	if authSvc != nil && store != nil {
		apiV1.POST("/auth/login", handlers.AuthLogin(authSvc))
		apiV1.POST("/auth/logout", middleware.RequireSession(store), handlers.AuthLogout(authSvc))
		apiV1.GET("/auth/me", middleware.RequireSession(store), handlers.AuthMe(store))
	}
	if envSvc != nil && store != nil {
		apiV1.GET("/environments", middleware.RequireSession(store), handlers.GetEnvironments(envSvc))
		apiV1.POST("/environments", middleware.RequireSession(store), handlers.PostEnvironments(envSvc))
		apiV1.GET("/environments/:id", middleware.RequireSession(store), handlers.GetEnvironmentByID(envSvc))
		apiV1.PUT("/environments/:id", middleware.RequireSession(store), handlers.PutEnvironment(envSvc))
		apiV1.DELETE("/environments/:id", middleware.RequireSession(store), handlers.DeleteEnvironment(envSvc))
	}
	if connSvc != nil && store != nil {
		apiV1.GET("/connections", middleware.RequireSession(store), handlers.GetConnections(connSvc))
		apiV1.POST("/connections", middleware.RequireSession(store), handlers.PostConnections(connSvc))
		apiV1.POST("/connections/test-draft", middleware.RequireSession(store), handlers.PostConnectionTestDraft(connSvc, connectionTestTimeoutSeconds))
		apiV1.GET("/connections/:id", middleware.RequireSession(store), handlers.GetConnectionByID(connSvc))
		apiV1.PUT("/connections/:id", middleware.RequireSession(store), handlers.PutConnection(connSvc))
		apiV1.DELETE("/connections/:id", middleware.RequireSession(store), handlers.DeleteConnection(connSvc))
		apiV1.POST("/connections/:id/test", middleware.RequireSession(store), handlers.PostConnectionTest(connSvc, connectionTestTimeoutSeconds))
	}
	if schemaUsecase != nil && schemaService != nil && store != nil {
		apiV1.POST("/schema/scan", middleware.RequireSession(store), schemaHandlers.PostSchemaScan(schemaUsecase))
		apiV1.GET("/schema/scan/jobs", middleware.RequireSession(store), schemaHandlers.GetSchemaScanJobs(schemaService))
		apiV1.GET("/schema/scan/jobs/:jobId", middleware.RequireSession(store), schemaHandlers.GetSchemaScanJob(schemaService))
		apiV1.GET("/schema/snapshots", middleware.RequireSession(store), schemaHandlers.GetSchemaSnapshots(schemaService))
		apiV1.GET("/schema/snapshots/:snapshotId/tables", middleware.RequireSession(store), schemaHandlers.GetTablesInSnapshot(schemaService))
		apiV1.GET("/schema/tables/:tableId", middleware.RequireSession(store), schemaHandlers.GetTableDetail(schemaService))
		apiV1.GET("/schema/relationships", middleware.RequireSession(store), schemaHandlers.GetRelationships(schemaService))
		apiV1.GET("/schema/graphs/er", middleware.RequireSession(store), schemaHandlers.GetERGraph(schemaService))
		apiV1.POST("/schema/relationships/manual", middleware.RequireSession(store), schemaHandlers.PostManualRelationship(schemaService))
		apiV1.PUT("/schema/relationships/:relationshipId", middleware.RequireSession(store), schemaHandlers.PutRelationship(schemaService))
		apiV1.DELETE("/schema/relationships/:relationshipId", middleware.RequireSession(store), schemaHandlers.DeleteRelationship(schemaService))
	}
	if store != nil && configPath != "" && migrationsDir != "" && configStoreRecorder != nil {
		apiV1.POST("/config-store/switch", middleware.RequireSession(store), handlers.ConfigStoreSwitch(store, configPath, migrationsDir, configStoreRecorder))
	}

	router.NoRoute(func(c *gin.Context) {
		response.ErrorByCode(c, http.StatusNotFound, errcode.APINotImplement)
	})

	if log != nil {
		log.Info("router initialized", "base_path", "/api/v1")
	}
	return router
}
