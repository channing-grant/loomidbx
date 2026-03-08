// 单元测试：阶段 1 后端入口最小可启动（引导流程）。
//
// 对应任务：specs/001-stage1-skeleton/tasks.md 中的 T043 [P] ——
// 「补充阶段 1 后端入口最小可启动测试（先写且先失败）」。
//
// 完整测试内容：
//   - 使用 LoadWithAudit 加载 dev 配置并写入审计，断言配置加载成功且 server.port 有效。
//   - 使用 Migrator.RunWithPath 在临时 DB 上执行迁移（backend/migrations），断言迁移成功。
//   - 使用 api.NewRouter 构建路由，对 GET /api/v1/health 发起请求，断言返回 200。
//   - 不真正启动 HTTP 服务，仅验证引导链路（配置 → 迁移 → 路由）与健康端点可访问。
package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"runtime"
	"testing"

	"loomidbx/backend/internal/api"
	"loomidbx/backend/internal/dbstore"
	pkgaudit "loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/logger"
)

func migrationsDir(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "migrations")
}

// TestServerBootstrap_MinimumStartup 校验引导流程能加载配置、执行迁移并暴露健康路由。
// 对应 tasks.md T043。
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
	dbPath := filepath.Join(t.TempDir(), "bootstrap.db")
	if err := migrator.RunWithPath(ctx, dbPath, migrationsDir(t)); err != nil {
		t.Fatalf("expected bootstrap migration step to succeed: %v", err)
	}

	router := api.NewRouter(logger.New(cfg.Log.Level, cfg.Log.Format), nil, nil, nil, nil, 10, "", "", nil, nil, nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected bootstrap router to expose /api/v1/health, got %d", rec.Code)
	}
}
