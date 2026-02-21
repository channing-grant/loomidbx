package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	internalapi "loomidbx/backend/internal/api"
)

// TestRouterBase_ApiV1Group 对应 T045：校验 /api/v1 分组生效且分组外路由被拒绝。
func TestRouterBase_ApiV1Group(t *testing.T) {
	router := internalapi.NewRouter(nil)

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
