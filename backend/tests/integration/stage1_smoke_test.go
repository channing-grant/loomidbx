// 阶段 1 跨故事回归测试入口，对应 T041。
// 汇总本阶段关键集成校验：健康端点、路由与响应结构等。

package integration

import (
	"testing"
)

func TestStage1Smoke(t *testing.T) {
	t.Run("HealthEndpoint", TestHealthEndpoint_Returns200AndStatusOk)
}
