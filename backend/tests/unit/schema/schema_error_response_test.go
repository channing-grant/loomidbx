package schema_test

import (
	"testing"

	apiSchema "loomidbx/backend/internal/api/handlers/schema"
	"loomidbx/backend/internal/pkg/errcode"
)

// TestSchemaErrorResponse_BasicStructure 校验 Schema ErrorResponse 结构与 errcode 映射。
func TestSchemaErrorResponse_BasicStructure(t *testing.T) {
	hintText := "check connection configuration"
	resp := apiSchema.NewErrorResponse(errcode.SchemaConnectionFailed, hintText)

	if resp.ErrorCode != errcode.SchemaConnectionFailed {
		t.Fatalf("expected ErrorCode=%s, got %s", errcode.SchemaConnectionFailed, resp.ErrorCode)
	}
	if resp.Message == "" {
		t.Fatalf("expected non-empty Message for schema error code")
	}
	if resp.Message == "Unknown error" {
		t.Fatalf("expected Message to be resolved by errcode.Message, got %q", resp.Message)
	}
	if resp.Hint == nil || *resp.Hint != hintText {
		t.Fatalf("expected Hint=%q, got %#v", hintText, resp.Hint)
	}
}

