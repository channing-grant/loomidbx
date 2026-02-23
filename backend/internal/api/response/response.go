package response

import (
	"net/http"

	"loomidbx/backend/internal/pkg/errcode"

	"github.com/gin-gonic/gin"
)

// Payload 为统一的 JSON 响应模型。
type Payload struct {
	// Code 机器可读错误码。
	Code string `json:"code,omitempty"`

	// Message 简短人类可读错误信息。
	Message string `json:"message,omitempty"`

	// Data 承载成功响应的业务数据。
	Data any `json:"data,omitempty"`
}

// Success 写入成功的统一响应体。
//
// 输入：
//   - c: 当前 Gin 请求上下文。
//   - status: 返回的 HTTP 状态码。
//   - data: 成功响应的数据对象。
//
// 输出：无（直接写入 JSON 到响应）。
func Success(c *gin.Context, status int, data any) {
	c.JSON(status, Payload{Data: data})
}

// Error 写入带明确 code/message 的失败统一响应体。
//
// 输入：
//   - c: 当前 Gin 请求上下文。
//   - status: 返回的 HTTP 状态码。
//   - code: 机器可读错误码。
//   - message: 简短人类可读信息。
//
// 输出：无（直接写入 JSON 到响应）。
func Error(c *gin.Context, status int, code, message string) {
	c.JSON(status, Payload{
		Code:    code,
		Message: message,
	})
}

// ErrorByCode 写入失败响应，message 由 errcode 映射表解析。
//
// 输入：
//   - c: 当前 Gin 请求上下文。
//   - status: 返回的 HTTP 状态码。
//   - code: 机器可读错误码。
//
// 输出：无（直接写入 JSON 到响应）。
func ErrorByCode(c *gin.Context, status int, code string) {
	Error(c, status, code, errcode.Message(code))
}

// InternalError 写入标准的内部错误响应体。
//
// 输入：c 为当前 Gin 请求上下文。
//
// 输出：无（直接写入 JSON 到响应）。
func InternalError(c *gin.Context) {
	ErrorByCode(c, http.StatusInternalServerError, errcode.APIInternal)
}
