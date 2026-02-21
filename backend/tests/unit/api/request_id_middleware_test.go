package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/middleware"
	"loomidbx/backend/internal/pkg/logger"
)

// TestRequestIDMiddleware_GenerateAcceptAndEcho
// 对应 T046：校验中间件在缺失时生成 ID、并保留客户端提供的 ID。
func TestRequestIDMiddleware_GenerateAcceptAndEcho(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.RequestID())
	router.GET("/ping", func(c *gin.Context) {
		c.String(http.StatusOK, logger.RequestIDFromContext(c.Request.Context()))
	})

	generatedReq := httptest.NewRequest(http.MethodGet, "/ping", nil)
	generatedRec := httptest.NewRecorder()
	router.ServeHTTP(generatedRec, generatedReq)
	if generatedRec.Code != http.StatusOK {
		t.Fatalf("expected generated request to return 200, got %d", generatedRec.Code)
	}
	generatedHeader := generatedRec.Header().Get(middleware.HeaderRequestID)
	if generatedHeader == "" {
		t.Fatalf("expected middleware to generate and echo X-Request-ID header")
	}
	if generatedRec.Body.String() == "" {
		t.Fatalf("expected request_id in context to be available for handler")
	}

	explicitID := "client-provided-request-id"
	echoReq := httptest.NewRequest(http.MethodGet, "/ping", nil)
	echoReq.Header.Set(middleware.HeaderRequestID, explicitID)
	echoRec := httptest.NewRecorder()
	router.ServeHTTP(echoRec, echoReq)
	if echoRec.Code != http.StatusOK {
		t.Fatalf("expected echoed request to return 200, got %d", echoRec.Code)
	}
	if got := echoRec.Header().Get(middleware.HeaderRequestID); got != explicitID {
		t.Fatalf("expected middleware to preserve provided X-Request-ID, got %s", got)
	}
	if got := echoRec.Body.String(); got != explicitID {
		t.Fatalf("expected context request_id to match provided header, got %s", got)
	}
}
