package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/pkg/errcode"
)

// TestRecoveryWithResponse_ReturnsUnifiedError
// 对应 T035 [US3]：panic 时恢复中间件返回统一 code + message 响应。
func TestRecoveryWithResponse_ReturnsUnifiedError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.RecoveryWithResponse(nil))
	router.GET("/panic", func(c *gin.Context) {
		panic("test panic")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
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
}
