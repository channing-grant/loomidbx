package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/pkg/errcode"
)

// TestErrorResponse_Structure
// 对应 T031 [US3]：校验错误响应为统一 code + message 结构。
func TestErrorResponse_Structure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/err", func(c *gin.Context) {
		response.ErrorByCode(c, http.StatusBadRequest, errcode.APIBadRequest)
	})

	req := httptest.NewRequest(http.MethodGet, "/err", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	var body response.Payload
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Code == "" {
		t.Error("expected error response to have code")
	}
	if body.Message == "" {
		t.Error("expected error response to have message")
	}
	if body.Data != nil {
		t.Error("expected error response to omit or have nil data")
	}
}

// TestErrorResponse_ErrcodeMapping
// 对应 T031 [US3]：校验已知错误码均有英文映射 message。
func TestErrorResponse_ErrcodeMapping(t *testing.T) {
	codes := []string{
		errcode.StartupPortInUse,
		errcode.StartupConfigLoadFail,
		errcode.StorageInitFailed,
		errcode.StorageMigrationFailed,
		errcode.APIBadRequest,
		errcode.APIInternal,
		errcode.APINotImplement,
		errcode.SchemaConnectionFailed,
		errcode.SchemaTimeout,
		errcode.SchemaPermissionDenied,
		errcode.SchemaUnsupportedDatasourceType,
		errcode.SchemaSnapshotNotFound,
		errcode.SchemaRelationshipNotFound,
		errcode.SchemaRelationshipNotEditable,
	}
	for _, code := range codes {
		msg := errcode.Message(code)
		if msg == "" {
			t.Errorf("errcode %q must have non-empty message", code)
		}
		if msg == "Unknown error" {
			t.Errorf("errcode %q must be registered in messages map, got %q", code, msg)
		}
	}
}

// TestErrorResponse_UnknownCode_ReturnsUnknownMessage
// 对应 T031 [US3]：未注册错误码返回 "Unknown error"。
func TestErrorResponse_UnknownCode_ReturnsUnknownMessage(t *testing.T) {
	msg := errcode.Message("UNKNOWN_CODE_XYZ")
	if msg != "Unknown error" {
		t.Errorf("expected Unknown error for unknown code, got %q", msg)
	}
}

// TestErrorResponse_ErrorByCode_MatchesMessageMap
// 对应 T031 [US3]：ErrorByCode 返回的 message 与 errcode.Message 一致。
func TestErrorResponse_ErrorByCode_MatchesMessageMap(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/internal", func(c *gin.Context) {
		response.ErrorByCode(c, http.StatusInternalServerError, errcode.APIInternal)
	})

	req := httptest.NewRequest(http.MethodGet, "/internal", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var body response.Payload
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	expectedMsg := errcode.Message(errcode.APIInternal)
	if body.Code != errcode.APIInternal {
		t.Errorf("expected code %s, got %s", errcode.APIInternal, body.Code)
	}
	if body.Message != expectedMsg {
		t.Errorf("expected message %q, got %q", expectedMsg, body.Message)
	}
}
