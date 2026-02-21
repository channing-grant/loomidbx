# 任务: 第一阶段工程骨架

**输入**: 来自 `/specs/001-stage1-skeleton/` 的设计文档  
**前置条件**: `plan.md`、`spec.md`、`research.md`、`data-model.md`、`contracts/openapi.yaml`

**测试**: 本功能规范与实施计划明确要求测试优先（先写测试再实现），因此各用户故事均包含测试任务。  
**组织结构**: 任务按用户故事分组，保证每个故事都可独立实现、独立验收。

## 格式: `[ID] [P?] [Story] 描述`
- **[P]**: 可并行（不同文件、无直接依赖）
- **[Story]**: 用户故事标签（`[US1]`、`[US2]`、`[US3]`）

## 阶段 1: 设置（共享基础设施）

**目的**: 完成前后端工程骨架与基础开发脚手架。

- [X] T001 创建后端基础目录与入口骨架 `backend/cmd/server/main.go`、`backend/internal/api/.gitkeep`、`backend/internal/dbstore/.gitkeep`、`backend/internal/pkg/.gitkeep`
- [X] T002 初始化后端模块与依赖声明 `backend/go.mod`
- [X] T003 [P] 创建前端 Vite+Vue3 入口骨架 `frontend/package.json`、`frontend/vite.config.ts`、`frontend/src/main.ts`、`frontend/src/App.vue`
- [X] T004 [P] 创建根目录一键启动脚本与并发启动配置 `package.json`、`scripts/dev.mjs`
- [X] T005 [P] 建立基础开发命令（lint/test/build）`backend/Makefile`、`frontend/package.json`
- [X] T043 [P] 补充阶段 1 后端入口最小可启动测试（先写且先失败）`backend/tests/unit/bootstrap/main_bootstrap_test.go`
- [X] T044 [P] 补充阶段 1 前端入口最小渲染测试（先写且先失败）`frontend/tests/unit/bootstrap/app_bootstrap.spec.ts`

---

## 阶段 2: 基础（阻塞前置条件）

**目的**: 完成所有用户故事共享且阻塞实施的基础设施。

**⚠️ 关键**: 本阶段完成前不得开始用户故事任务。

- [X] T013 在实现前固化错误码规范文档（命名/分段/示例/HTTP 映射）`specs/001-stage1-skeleton/spec.md`、`specs/001-stage1-skeleton/contracts/openapi.yaml`

### 阶段 2 的测试（先写且先失败）

- [X] T045 [P] 编写 `/api/v1` 路由分组与统一响应结构测试 `backend/tests/unit/api/router_base_test.go`、`backend/tests/unit/api/response_shape_test.go`
- [X] T046 [P] 编写 Request-ID 中间件行为测试（后端生成、接收并回传；前端透传为可选场景）`backend/tests/unit/api/request_id_middleware_test.go`
- [X] T047 [P] 编写默认零出网与外部调用开关测试 `backend/tests/unit/security/egress_policy_test.go`
- [X] T052 [P] 编写最小审计事件覆盖测试（启动/停止/配置加载/迁移执行，失败场景断言错误码）`backend/tests/unit/audit/minimum_audit_events_test.go`

- [X] T006 实现统一配置加载与默认值 `backend/internal/pkg/config/config.go`、`backend/configs/dev.yaml`
- [X] T007 [P] 建立 API 路由主干与 `/api/v1` 分组 `backend/internal/api/router.go`
- [X] T008 [P] 建立统一 JSON 响应结构 `backend/internal/api/response/response.go`
- [X] T009 [P] 创建错误码包基础结构 `backend/internal/pkg/errcode/codes.go`、`backend/internal/pkg/errcode/messages.go`
- [X] T010 [P] 创建结构化日志封装骨架 `backend/internal/pkg/logger/logger.go`
- [X] T011 [P] 创建 Request-ID 中间件骨架 `backend/internal/api/middleware/request_id.go`
- [X] T012 组装服务启动流程（配置、logger、router）`backend/cmd/server/main.go`
- [X] T048 实现默认零出网策略与显式外部调用开关（默认关闭）`backend/internal/pkg/config/config.go`、`backend/internal/pkg/security/egress.go`、`backend/configs/dev.yaml`
- [X] T049 [P] 增加日志敏感信息保护规则（禁止字段值/SQL 返回内容落日志）`backend/internal/pkg/logger/logger.go`、`backend/tests/unit/logger/redaction_test.go`
- [X] T053 实现最小审计事件记录器并接入启动/配置/迁移路径 `backend/internal/pkg/audit/audit.go`、`backend/cmd/server/main.go`、`backend/internal/pkg/config/config.go`、`backend/internal/dbstore/migrator.go`

**检查点**: 基础层完成，可进入用户故事开发。

---

## 阶段 3: 用户故事 1 - 一键启动开发环境（优先级: P1）🎯 MVP

**目标**: 一条命令启动前后端，前端可访问并能调用后端健康接口。  
**独立测试**: 执行一键启动后，浏览器可打开前端页面，且前端健康检查请求返回成功。

### 用户故事 1 的测试（先写且先失败）

- [X] T014 [P] [US1] 编写后端健康端点集成测试 `backend/tests/integration/health_endpoint_test.go`
- [X] T015 [P] [US1] 编写前端健康检查交互测试 `frontend/tests/integration/health-check.spec.ts`
- [X] T016 [P] [US1] 编写前后端独立启动验收脚本 `scripts/verify-standalone-startup.mjs`

### 用户故事 1 的实施

- [X] T017 [US1] 实现健康检查 Handler（200 + status）`backend/internal/api/handlers/health_handler.go`
- [X] T018 [US1] 注册 `GET /api/v1/health` 路由 `backend/internal/api/router.go`
- [X] T019 [US1] 实现前端健康检查 API 封装 `frontend/src/services/health.ts`
- [X] T020 [US1] 在首页接入健康检查状态展示 `frontend/src/App.vue`
- [X] T021 [US1] 配置前端到后端的开发联通（baseURL/proxy）`frontend/vite.config.ts`、`frontend/.env.development`
- [X] T022 [US1] 完成一键启动命令与说明对齐 `package.json`、`scripts/dev.mjs`、`specs/001-stage1-skeleton/quickstart.md`

**检查点**: US1 可独立演示（MVP）。

---

## 阶段 4: 用户故事 2 - 配置存储可初始化且支持迁移（优先级: P2）

**目标**: 首次运行自动初始化 SQLite 配置库，支持版本化迁移并可重复执行。  
**独立测试**: 干净环境首次启动可创建配置库；重复执行迁移能安全跳过或保持幂等。

### 用户故事 2 的测试（先写且先失败）

- [ ] T023 [P] [US2] 编写配置库首次初始化测试 `backend/tests/unit/dbstore/init_test.go`
- [ ] T024 [P] [US2] 编写迁移幂等与重复执行测试 `backend/tests/unit/dbstore/migrator_test.go`

### 用户故事 2 的实施

- [ ] T025 [US2] 实现 SQLite 打开与初始化逻辑 `backend/internal/dbstore/sqlite_store.go`
- [ ] T026 [US2] 创建迁移元数据表脚本 `backend/migrations/000001_init_schema_migrations.up.sql`
- [ ] T027 [US2] 实现迁移执行器（按版本执行/跳过）`backend/internal/dbstore/migrator.go`
- [ ] T028 [US2] 在服务启动时接入自动初始化与迁移 `backend/cmd/server/main.go`
- [ ] T029 [US2] 增加配置库存储路径等配置项 `backend/internal/pkg/config/config.go`、`backend/configs/dev.yaml`

**检查点**: US2 可独立验证（初始化 + 迁移）。

---

## 阶段 5: 用户故事 3 - 统一日志与错误码（优先级: P3）

**目标**: 日志统一结构化输出，错误响应统一 `code + message`，并禁止裸控制台打印。  
**独立测试**: 触发正常/异常请求后，日志字段完整且错误响应带统一错误码。

### 用户故事 3 的测试（先写且先失败）

- [ ] T030 [P] [US3] 编写日志字段完整性测试（module/level/time/request_id/task_id/error_code）`backend/tests/unit/logger/logger_test.go`
- [ ] T031 [P] [US3] 编写错误响应结构与错误码映射测试 `backend/tests/unit/api/error_response_test.go`
- [ ] T032 [P] [US3] 编写后台任务日志 task_id 兜底测试 `backend/tests/unit/logger/task_context_test.go`

### 用户故事 3 的实施

- [ ] T033 [US3] 完善 logger 字段输出（module/level/time/request_id/task_id/error_code）`backend/internal/pkg/logger/logger.go`
- [ ] T034 [US3] 实现错误码分段常量与英文映射（STARTUP/STORAGE/API）`backend/internal/pkg/errcode/codes.go`、`backend/internal/pkg/errcode/messages.go`
- [ ] T035 [US3] 实现统一错误响应转换 `backend/internal/api/response/error.go`、`backend/internal/api/middleware/error_handler.go`
- [ ] T036 [US3] 移除并替换裸控制台打印为统一 logger `backend/cmd/server/main.go`、`backend/internal/api/handlers/health_handler.go`、`backend/internal/dbstore/migrator.go`
- [ ] T037 [US3] 在请求链路注入并回传 `X-Request-ID` `backend/internal/api/middleware/request_id.go`、`backend/internal/api/router.go`

**检查点**: US3 独立可验收（结构化日志 + 统一错误码）。

---

## 阶段 6: 完善与横切关注点

**目的**: 收尾、文档一致性与整体验收。

- [ ] T038 [P] 对齐并完善 OpenAPI 契约（固定本阶段健康端点为 `/api/v1/health`）`specs/001-stage1-skeleton/contracts/openapi.yaml`
- [ ] T039 更新阶段文档与运维说明（含独立启动步骤）`specs/001-stage1-skeleton/quickstart.md`、`specs/001-stage1-skeleton/checklists/requirements.md`
- [ ] T040 [P] 新增性能验收脚本（5 分钟硬阈值 / 2 分钟目标 / 3 秒健康接口）`scripts/perf/verify-stage1-sla.mjs`
- [ ] T041 [P] 补充跨故事回归测试入口 `backend/tests/integration/stage1_smoke_test.go`、`frontend/tests/integration/stage1_smoke.spec.ts`
- [ ] T051 [P] 新增默认零出网验收脚本并记录结果（对应 SC-006）`scripts/security/verify-zero-egress.mjs`、`specs/001-stage1-skeleton/checklists/requirements.md`
- [ ] T054 [P] 新增最小审计事件验收脚本并记录结果（对应 SC-007）`scripts/audit/verify-minimum-audit-events.mjs`、`specs/001-stage1-skeleton/checklists/requirements.md`
- [ ] T055 新增 SC-001 人工计时验收并记录结果（新成员 10 分钟内完成一键启动并访问前后端）`specs/001-stage1-skeleton/checklists/requirements.md`
- [ ] T042 执行并记录阶段验收结果（含性能指标与覆盖率）`specs/001-stage1-skeleton/checklists/requirements.md`
- [ ] T050 [P] 增加禁止裸控制台打印的静态检查与 CI 门禁 `scripts/lint/no-raw-console.mjs`、`.github/workflows/ci.yml`、`backend/Makefile`、`frontend/package.json`

---

## 依赖关系与执行顺序

### 阶段依赖关系

- 设置（阶段 1）无依赖，可立即开始
- 基础（阶段 2）依赖阶段 1，阻塞所有用户故事
- 用户故事阶段（阶段 3-5）均依赖阶段 2 完成
- 完善阶段（阶段 6）依赖目标用户故事完成

### 用户故事依赖关系图

- `US1 (P1)`：基础完成后即可开始（MVP）
- `US2 (P2)`：基础完成后可开始；与 US1 功能独立，但依赖共同启动骨架
- `US3 (P3)`：基础完成后可开始；可并行推进，但通常在 US1/US2 可运行后更易验证

建议顺序（单人实现）: `US1 -> US2 -> US3`

---

## 并行执行示例

### US1

- 可并行: `T014`、`T015`、`T016`（后端测试/前端测试/独立启动脚本）
- 可并行: `T019` 与 `T021`（前端 API 封装/联通配置）
- 串行约束: `T017 -> T018 -> T022`

### US2

- 可并行: `T023` 与 `T024`（初始化测试/迁移测试）
- 可并行: `T026` 与 `T029`（迁移脚本/配置项）
- 串行约束: `T025 -> T027 -> T028`

### US3

- 可并行: `T030`、`T031`、`T032`（日志测试/错误响应测试/task_id 兜底测试）
- 可并行: `T034` 与 `T037`（错误码体系/请求 ID 头）
- 串行约束: `T033 -> T035 -> T036`

---

## 实施策略

### MVP 优先（仅 US1）

1. 完成阶段 1-2
2. 交付阶段 3（US1）
3. 立即执行独立验收并演示

### 增量交付

1. US1：完成一键启动与健康联通，形成可演示骨架
2. US2：补齐配置库初始化与迁移能力
3. US3：收敛日志与错误码标准，提升可运维性
4. 阶段 6：统一回归与文档收口

### 并行团队策略

1. 全员先完成阶段 1-2
2. 成员 A 负责 US1，成员 B 负责 US2，成员 C 负责 US3
3. 以阶段 6 统一集成与回归验收
