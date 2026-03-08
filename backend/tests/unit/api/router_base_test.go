package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	internalapi "loomidbx/backend/internal/api"
	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/pkg/errcode"
)

// TestRouterBase_ApiV1Group 对应 T045：校验 /api/v1 分组生效且分组外路由被拒绝。
func TestRouterBase_ApiV1Group(t *testing.T) {
	router := internalapi.NewRouter(nil, nil, nil, nil, nil, 10, "", "", nil, nil, nil)

	healthReq := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	healthRec := httptest.NewRecorder()
	router.ServeHTTP(healthRec, healthReq)
	if healthRec.Code != http.StatusOK {
		t.Fatalf("expected /api/v1/health to return 200, got %d", healthRec.Code)
	}

	baseReq := httptest.NewRequest(http.MethodGet, "/health", nil)
	baseRec := httptest.NewRecorder()
	router.ServeHTTP(baseRec, baseReq)
	if baseRec.Code != http.StatusNotFound {
		t.Fatalf("expected /health to be outside /api/v1 group and return 404, got %d", baseRec.Code)
	}
}

// TestAPI_ExposedErrorPaths_UseUnifiedErrcode 对应 SC-005：对外暴露的 API 错误响应中，统一错误码覆盖率达 100%。
// 校验当前对外错误路径（NoRoute 404、panic 恢复 500）均返回 code + message 且 code 来自 errcode 包。
func TestAPI_ExposedErrorPaths_UseUnifiedErrcode(t *testing.T) {
	router := internalapi.NewRouter(nil, nil, nil, nil, nil, 10, "", "", nil, nil, nil)

	t.Run("NoRoute_404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/nonexistent", nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
		var body response.Payload
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Code != errcode.APINotImplement {
			t.Errorf("expected code %s, got %s", errcode.APINotImplement, body.Code)
		}
		if body.Message == "" {
			t.Error("expected non-empty message")
		}
	})

	t.Run("PanicRecovery_500", func(t *testing.T) {
		// 使用与生产一致的 RecoveryWithResponse，挂一条会 panic 的路由，校验返回 500 + APIInternal
		gin.SetMode(gin.TestMode)
		panicRouter := gin.New()
		panicRouter.Use(middleware.RecoveryWithResponse(nil))
		panicRouter.GET("/api/v1/panic", func(c *gin.Context) { panic("test") })
		req := httptest.NewRequest(http.MethodGet, "/api/v1/panic", nil)
		rec := httptest.NewRecorder()
		panicRouter.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", rec.Code)
		}
		var body response.Payload
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		if body.Code != errcode.APIInternal {
			t.Errorf("expected code %s, got %s", errcode.APIInternal, body.Code)
		}
		if body.Message == "" {
			t.Error("expected non-empty message")
		}
	})
}
