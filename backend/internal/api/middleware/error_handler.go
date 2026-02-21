package middleware

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"loomidbx/backend/internal/api/response"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/logger"
)

// RecoveryWithResponse 返回 Gin 恢复中间件：panic 时记录日志并返回统一错误响应（code + message），
// 禁止裸堆栈或控制台输出。
//
// 输入：
//   - log: 可选，用于记录 panic 摘要；nil 时不记录。
//
// 输出：gin.HandlerFunc。
func RecoveryWithResponse(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				if log != nil {
					ctx := c.Request.Context()
					l := logger.FromContext(ctx, log).With(
						logger.SafeKV("error_code", errcode.APIInternal),
						logger.SafeKV("panic", err),
					)
					l.Error("panic recovered")
				}
				response.WriteInternalError(c)
				c.Abort()
			}
		}()
		c.Next()
	}
}
