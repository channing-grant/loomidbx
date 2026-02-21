package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/response"
)

// TestResponseShape_UsesUnifiedJSONContract
// 对应 T045：校验成功与错误响应符合统一 JSON 契约。
func TestResponseShape_UsesUnifiedJSONContract(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/ok", func(c *gin.Context) {
		response.Success(c, http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/err", func(c *gin.Context) {
		response.Error(c, http.StatusBadRequest, "API_BAD_REQUEST", "Bad request")
	})

	okReq := httptest.NewRequest(http.MethodGet, "/ok", nil)
	okRec := httptest.NewRecorder()
	router.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected success response status 200, got %d", okRec.Code)
	}
	var okBody map[string]any
	if err := json.Unmarshal(okRec.Body.Bytes(), &okBody); err != nil {
		t.Fatalf("failed to decode success body: %v", err)
	}
	if _, hasData := okBody["data"]; !hasData {
		t.Fatalf("expected unified success body to include data field")
	}
	if _, hasCode := okBody["code"]; hasCode {
		t.Fatalf("did not expect code field in success body")
	}

	errReq := httptest.NewRequest(http.MethodGet, "/err", nil)
	errRec := httptest.NewRecorder()
	router.ServeHTTP(errRec, errReq)
	if errRec.Code != http.StatusBadRequest {
		t.Fatalf("expected error response status 400, got %d", errRec.Code)
	}
	var errBody map[string]any
	if err := json.Unmarshal(errRec.Body.Bytes(), &errBody); err != nil {
		t.Fatalf("failed to decode error body: %v", err)
	}
	if errBody["code"] != "API_BAD_REQUEST" {
		t.Fatalf("expected code API_BAD_REQUEST, got %v", errBody["code"])
	}
	if errBody["message"] != "Bad request" {
		t.Fatalf("expected message Bad request, got %v", errBody["message"])
	}
}
