package schema

import "loomidbx/backend/internal/pkg/errcode"

// ErrorResponse 为 Schema 模块统一错误响应结构，对齐 contracts/openapi.yaml 中的 ErrorResponse。
// 包含机器可读 errorCode、人类可读 message 以及可选 hint 字段。
type ErrorResponse struct {
	ErrorCode string  `json:"errorCode"`
	Message   string  `json:"message"`
	Hint      *string `json:"hint,omitempty"`
}

// NewErrorResponse 基于统一错误码与可选 hint 构造 ErrorResponse。
// message 由 errcode.Message 映射，确保前后端在同一错误语义下协同。
func NewErrorResponse(code string, hint string) ErrorResponse {
	var h *string
	if hint != "" {
		h = &hint
	}
	return ErrorResponse{
		ErrorCode: code,
		Message:   errcode.Message(code),
		Hint:      h,
	}
}

