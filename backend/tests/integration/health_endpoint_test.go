// 集成测试：真实路由下的健康检查端点，对应 T014 [US1]。
// 校验 GET /api/v1/health 返回 200 且响应体符合契约（data.status）。

package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"loomidbx/backend/internal/api"
)

func TestHealthEndpoint_Returns200AndStatusOk(t *testing.T) {
	router := api.NewRouter(nil, nil, nil, nil, nil, 10, "", "", nil, nil, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/health: expected status 200, got %d", rec.Code)
	}

	var body struct {
		Data struct {
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	if body.Data.Status != "ok" {
		t.Fatalf("expected data.status == \"ok\", got %q", body.Data.Status)
	}
}
