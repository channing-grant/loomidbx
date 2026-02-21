package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/pkg/errcode"
)

// WriteInternalError 将请求上下文写入统一内部错误响应（code + message）。
// 用于 panic 恢复、未分类错误等场景，保证所有错误路径返回统一结构。
//
// 输入：c 为当前 Gin 请求上下文。
// 输出：无（直接写入 JSON 并中止后续处理由调用方保证）。
func WriteInternalError(c *gin.Context) {
	ErrorByCode(c, http.StatusInternalServerError, errcode.APIInternal)
}
