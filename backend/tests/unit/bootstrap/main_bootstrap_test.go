package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"loomidbx/backend/internal/api"
	"loomidbx/backend/internal/dbstore"
	pkgaudit "loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/logger"
)

// TestServerBootstrap_MinimumStartup
// 对应 T043：校验引导流程能加载配置、执行迁移骨架并暴露健康路由。
func TestServerBootstrap_MinimumStartup(t *testing.T) {
	ctx := context.Background()
	recorder := pkgaudit.NewMemoryRecorder(logger.New("INFO", "json"))

	cfg, err := config.LoadWithAudit(ctx, "../../../configs/dev.yaml", recorder)
	if err != nil {
		t.Fatalf("expected bootstrap config load to succeed: %v", err)
	}
	if cfg.Server.Port <= 0 {
		t.Fatalf("expected bootstrap config to provide a valid server port, got %d", cfg.Server.Port)
	}

	migrator := dbstore.NewMigrator(logger.New(cfg.Log.Level, cfg.Log.Format), recorder)
	if err := migrator.Run(ctx); err != nil {
		t.Fatalf("expected bootstrap migration step to succeed: %v", err)
	}

	router := api.NewRouter(logger.New(cfg.Log.Level, cfg.Log.Format))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected bootstrap router to expose /api/v1/health, got %d", rec.Code)
	}
}
