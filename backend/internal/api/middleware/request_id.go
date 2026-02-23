package middleware

import (
	"crypto/rand"
	"encoding/hex"

	"loomidbx/backend/internal/pkg/logger"

	"github.com/gin-gonic/gin"
)

// HeaderRequestID 为用于请求关联的标准 HTTP 头名。
const HeaderRequestID = "X-Request-ID"

// RequestID 确保每个请求都有 X-Request-ID 头与 context 中的请求 ID (key: request_id)。
// 当请求没有 X-Request-ID 头时，生成一个随机 ID 并回显。
//
// 输入： 无。
//
// 输出：
//   - gin.HandlerFunc: 读取或生成请求 ID 并回显的中间件。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader(HeaderRequestID)
		if requestID == "" {
			requestID = generateRequestID()
		}

		c.Set("request_id", requestID)
		c.Writer.Header().Set(HeaderRequestID, requestID)
		c.Request = c.Request.WithContext(logger.WithRequestID(c.Request.Context(), requestID))
		c.Next()
	}
}

func generateRequestID() string {
	raw := make([]byte, 12)
	if _, err := rand.Read(raw); err != nil {
		return "request-id-fallback"
	}
	return hex.EncodeToString(raw)
}
