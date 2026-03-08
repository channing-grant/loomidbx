package schema_integration

import "testing"

// TestSchemaEndpoints_ScanAndBrowse 对应 T017：
// 在单元层已覆盖大部分行为的前提下，这里做一条端到端的契约级验证：
// - POST /api/v1/schema/scan 接受任务请求并返回任务；
// - GET /api/v1/schema/snapshots 与 /api/v1/schema/snapshots/{id}/tables、
//   /api/v1/schema/tables/{id} 返回与 data-model 与 contracts 中一致的字段。
func TestSchemaEndpoints_ScanAndBrowse(t *testing.T) {
	t.Skip("TODO: 结合实际 dbstore 与 schema_inspector 实现补充端到端集成测试（Docker 化数据库或内存 stub）")
}

