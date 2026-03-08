// Package main 为 LoomiDBX 后端 HTTP 服务入口。
// 该文件为程序入口：
// - 初始化上下文、日志和审计记录器
// - 加载配置
// - 执行数据库迁移
// - 启动 HTTP 服务并监听系统信号实现优雅停机
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"loomidbx/backend/internal/api"
	"loomidbx/backend/internal/auth"
	"loomidbx/backend/internal/connections"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/environments"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/logger"
	schemaSvc "loomidbx/backend/internal/services/schema"
)

func main() {
	ctx := context.Background()

	// 先加载配置（不记审计），以便用同一 log.format 创建所有日志器，避免启动阶段 JSON/plain 混用
	cfg, loadErr := config.Load("configs/dev.yaml")
	if loadErr != nil {
		// 配置加载失败时仅用环境变量或默认值创建日志器，记录审计后退出
		logFormat := os.Getenv("LOOMIDBX_LOG_FORMAT")
		if logFormat == "" {
			logFormat = "plain"
		}
		logLevel := os.Getenv("LOOMIDBX_LOG_LEVEL")
		if logLevel == "" {
			logLevel = "INFO"
		}
		baseLogger := logger.New(logLevel, logFormat)
		auditRecorder := audit.NewMemoryRecorder(logger.WithModule(baseLogger, "audit"))
		auditRecorder.Record(ctx, audit.Event{
			Type:      audit.ConfigLoad,
			Module:    "config",
			Result:    "failed",
			ErrorCode: errcode.StartupConfigLoadFail,
			Message:   loadErr.Error(),
		})
		baseLogger.Error("failed to load config",
			logger.SafeKV("error_code", errcode.StartupConfigLoadFail),
			logger.SafeKV("error", loadErr.Error()))
		os.Exit(1)
	}

	logFormat := cfg.Log.Format
	if logFormat == "" {
		logFormat = os.Getenv("LOOMIDBX_LOG_FORMAT")
	}
	baseLogger := logger.New(cfg.Log.Level, logFormat)
	auditRecorder := audit.NewMemoryRecorder(logger.WithModule(baseLogger, "audit"))
	auditRecorder.Record(ctx, audit.Event{
		Type:    audit.ConfigLoad,
		Module:  "config",
		Result:  "success",
		Message: "config loaded",
	})

	// 应用级日志器与 base 使用同一级别与格式
	appLogger := logger.New(cfg.Log.Level, cfg.Log.Format)
	// 为服务器模块创建子日志器，便于日志按模块分组
	serverLogger := logger.WithModule(appLogger, "server")

	// 记录服务启动事件到审计记录器
	auditRecorder.Record(ctx, audit.Event{
		Type:    audit.ServiceStart,
		Module:  "server",
		Result:  "success",
		Message: "service starting",
	})

	storagePath := cfg.Storage.EffectiveStoragePath()
	// 创建并运行数据库迁移器：首次运行自动初始化配置库并应用迁移，重复执行幂等
	migrator := dbstore.NewMigrator(logger.WithModule(appLogger, "dbstore"), auditRecorder)
	if err := migrator.RunWithPath(ctx, storagePath, "migrations"); err != nil {
		// 迁移失败时记录失败事件并退出
		_ = migrator.RecordFailure(ctx, err)
		serverLogger.Error("migration failed",
			logger.SafeKV("error_code", errcode.StorageMigrationFailed),
			logger.SafeKV("error", err.Error()))
		os.Exit(1)
	}

	// 打开配置库 Store，供会话解析与后续 API 使用
	store, err := dbstore.OpenSQLite(storagePath)
	if err != nil {
		serverLogger.Error("failed to open dbstore",
			logger.SafeKV("error_code", errcode.StorageInitFailed),
			logger.SafeKV("error", err.Error()))
		os.Exit(1)
	}
	defer store.Close()

	// 创建或校验内置管理员用户（username=admin, role=admin）
	if err := dbstore.EnsureBuiltinAdminWithLog(ctx, store, cfg, logger.WithModule(appLogger, "dbstore")); err != nil {
		serverLogger.Error("failed to ensure built-in admin",
			logger.SafeKV("error_code", errcode.StorageInitFailed),
			logger.SafeKV("error", err.Error()))
		os.Exit(1)
	}

	// 认证、环境、连接、Schema 服务与 HTTP 路由
	authSvc := auth.NewService(store, auditRecorder, cfg.Security)
	envSvc := environments.NewService(store, auditRecorder)
	connSvc := connections.NewService(store, auditRecorder, nil)
	schemaLogger := schemaSvc.NewLogger(appLogger, auditRecorder)
	schemaService := schemaSvc.NewService(store, schemaLogger)
	connectionResolver := schemaSvc.NewConnectionResolver(store)
	schemaUsecase := schemaSvc.NewScanUsecase(connectionResolver, schemaService, schemaLogger, cfg.Schema.Scan.MaxDurationSeconds)
	connTestTimeout := cfg.Security.ConnectionTestTimeoutSeconds
	if connTestTimeout <= 0 {
		connTestTimeout = 10
	}
	configPath := "configs/dev.yaml"
	if p := os.Getenv("LOOMIDBX_CONFIG_PATH"); p != "" {
		configPath = p
	}
	router := api.NewRouter(
		logger.WithModule(appLogger, "api"),
		store,
		authSvc,
		envSvc,
		connSvc,
		connTestTimeout,
		configPath,
		"migrations",
		auditRecorder,
		schemaUsecase,
		schemaService,
	)
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:    addr,
		Handler: router,
	}

	// 异步启动 HTTP 服务，使主协程可以继续处理信号等工作
	go func() {
		// 启动监听
		serverLogger.Info("http server listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			// 如果出现非关闭相关的错误（例如端口被占用），记录并退出
			serverLogger.Error("http server failed", logger.SafeKV("error_code", errcode.StartupPortInUse), logger.SafeKV("error", err.Error()))
			os.Exit(1)
		}
	}()

	// 监听系统中断信号（SIGINT、SIGTERM），用于触发优雅停机
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	// 使用带超时的上下文进行优雅停机，避免无限等待挂起的连接
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		// 如果优雅停机失败，记录错误，但不强制退出（程序随后结束）
		serverLogger.Error("graceful shutdown failed", logger.SafeKV("error", err.Error()))
	}

	// 记录服务停止事件到审计记录器
	auditRecorder.Record(ctx, audit.Event{
		Type:    audit.ServiceStop,
		Module:  "server",
		Result:  "success",
		Message: "service stopped",
	})
}
