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
	"loomidbx/backend/internal/api"
	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/logger"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx := context.Background()

	// 初始化基础日志器（用于启动阶段的日志输出）
	baseLogger := logger.New("INFO")
	// 初始化内存审计记录器，审计模块也使用日志器记录内部信息
	auditRecorder := audit.NewMemoryRecorder(logger.WithModule(baseLogger, "audit"))

	// 从配置文件加载应用配置，同时将加载过程的结果通过审计记录器记录
	cfg, err := config.LoadWithAudit(ctx, "configs/dev.yaml", auditRecorder)
	if err != nil {
		// 如果加载配置失败，记录错误码并退出进程
		baseLogger.Error("failed to load config",
			logger.SafeKV("error_code", errcode.StartupConfigLoadFail),
			logger.SafeKV("error", err.Error()))
		os.Exit(1)
	}

	// 根据配置创建应用级日志器
	appLogger := logger.New(cfg.Log.Level)
	// 为服务器模块创建子日志器，便于日志按模块分组
	serverLogger := logger.WithModule(appLogger, "server")

	// 记录服务启动事件到审计记录器
	auditRecorder.Record(ctx, audit.Event{
		Type:    audit.ServiceStart,
		Module:  "server",
		Result:  "success",
		Message: "service starting",
	})

	// 创建并运行数据库迁移器（如果需要执行迁移）
	migrator := dbstore.NewMigrator(logger.WithModule(appLogger, "dbstore"), auditRecorder)
	if err := migrator.Run(ctx); err != nil {
		// 迁移失败时记录失败事件并退出
		_ = migrator.RecordFailure(ctx, err)
		serverLogger.Error("migration failed",
			logger.SafeKV("error_code", errcode.StorageMigrationFailed),
			logger.SafeKV("error", err.Error()))
		os.Exit(1)
	}

	// 创建 HTTP 路由并初始化 HTTP 服务器
	router := api.NewRouter(logger.WithModule(appLogger, "api"))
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
