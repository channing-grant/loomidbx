# Schema 扫描与浏览 - 端到端验证指南

本文档对应 `quickstart.md` 第 8 节的验证步骤，用于核对 SC-001/SC-002/SC-004/SC-005 成功标准。

## 自动化验证（可执行部分）

### 后端单元与集成测试

```bash
cd backend
go test ./... -count=1 -short
```

预期：所有测试通过。Schema 相关测试位于 `tests/unit/schema/` 与 `tests/integration/schema/`。

### 前端测试

```bash
cd frontend
npm run test
```

（若项目配置了 Vitest 等前端测试）

## 手动端到端验证（需本地环境）

### 前置条件

1. 启动后端：`cd backend && go run ./cmd/server`（或按 README 启动）
2. 启动前端：`cd frontend && npm run dev`
3. 已配置至少一个可用数据源连接（Connections 页面创建并测试通过）
4. 已登录 LoomiDBX

### 验证流程

| 步骤 | 操作 | 预期 | 对应标准 |
|------|------|------|----------|
| 1 | 进入 Schema 页面（侧边栏 System → Schema） | 页面加载，可选择连接 | SC-005 |
| 2 | 选择连接，点击「扫描 Schema」 | 任务创建，状态从 pending → running → succeeded | SC-001 |
| 3 | 扫描完成后查看表列表 | 显示表名，可展开 | SC-001 |
| 4 | 展开单表，查看列与约束 | 列名、类型、PK/FK/Unique/NotNull 正确 | SC-002 |
| 5 | 查看关系列表或 ER 图 | 有外键时显示关系，无外键时显示「未检测到关系」 | SC-002 |
| 6 | 使用错误连接（错误密码/端口）触发扫描 | 30 秒内返回错误，含 errorCode/message | SC-004 |
| 7 | 对 MySQL/PostgreSQL/SQL Server/Oracle 各建连接并扫描 | 四种数据库均能正确展示 | SC-002 |

### 错误场景验证

- **连接失败**：无效连接 ID 或错误连接信息 → `CONNECTION_FAILED` 或类似
- **未支持类型**：Hive/MongoDB 等 → `UNSUPPORTED_DATASOURCE_TYPE`
- **409 冲突**：同一连接已有进行中任务时再次扫描 → 409 + `existingJob`
- **空库/无外键**：无表或无外键的库 → 空列表或「未检测到关系」，不报错

## 验证完成检查表

- [ ] 后端 `go test ./...` 通过
- [ ] 前端测试通过（如有）
- [ ] 手动完成「连接 → 扫描 → 浏览表/列/关系」路径
- [ ] 至少一种数据库（如 MySQL）验证成功
- [ ] 错误场景（连接失败/409）验证通过
