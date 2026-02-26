---
description: "Schema 扫描与浏览功能实现任务列表"
---

# 任务: Schema 扫描与浏览

**输入**: 来自 `specs/003-schema-scan/` 的设计文档  
**前置条件**: plan.md、spec.md、research.md、data-model.md、contracts/openapi.yaml、quickstart.md  

**测试**: 章程要求所有新增/变更代码具备单元测试，遵循「红-绿-重构」；本任务列表包含单元测试与集成测试任务。  

**组织结构**: 任务按用户故事分组，便于每个故事独立实施与验证。

## 格式: `[ID] [P?] [Story] 描述`
- **[P]**: 可并行执行（不同文件、无未完成依赖）
- **[Story]**: 所属用户故事（US1、US2、US3）
- 描述中包含确切文件/目录路径

## 路径约定（本功能）
- **后端**: `backend/internal/`（handlers、services、db/schema_inspector）、`backend/pkg/model`、`backend/tests/`
- **前端**: `frontend/src/pages/schema/`、`frontend/src/components/schema/`、`frontend/src/services/schemaApi.ts`、`frontend/tests/`

---

## 阶段 1: 设置（共享基础设施）

**目的**: 项目初始化和 Schema 模块目录与基础配置

- [ ] T001 根据 plan.md 在 backend 与 frontend 中创建 Schema 相关目录结构（backend/internal/api/handlers/schema、backend/internal/services/schema、backend/internal/db/schema_inspector、backend/tests/unit/schema、backend/tests/integration/schema、frontend/src/pages/schema、frontend/src/components/schema、frontend/tests/unit/schema）
- [ ] T002 在 backend 中配置 Schema 模块的日志与审计埋点（章程要求：模块=SchemaScan，连接 ID、数据源类型、表/列数统计、耗时、错误码）
- [ ] T003 [P] 在 backend/pkg/model 或 backend/internal 中定义 Schema 抽象模型结构体与枚举（SchemaScanJob、SchemaSnapshot、Table、Column、Constraint、Relationship；status/mode/datasource_type/source 等枚举，对齐 data-model.md，并包含满足 SC-001/SC-002 所需的统计字段，如 `startedAt`、`completedAt`、`tablesScanned` 等）

---

## 阶段 2: 基础（阻塞前置条件）

**目的**: 在任何用户故事可实施前必须完成的扫描与快照基础设施

**⚠️ 关键**: 本阶段完成前无法开始任何用户故事

- [ ] T004 在 backend/internal/db/schema_inspector 中定义 SchemaInspector 接口（按连接拉取表/列/约束/关系，返回统一抽象模型）
- [ ] T005 在 backend/internal/db/schema_inspector 中实现 MySQL Schema 适配器（基于信息架构/系统表查询，排除 information_schema 等系统 schema）
- [ ] T006 在 backend/internal/services/schema 中实现扫描任务与快照持久化（创建/更新 SchemaScanJob，写入或覆盖 SchemaSnapshot 到配置库，每 connection_id 仅保留最新成功快照，并记录 startedAt/completedAt/表/列/关系数量等信息以支撑 SC-001/SC-002 的验证；当扫描过程中断开时，将本次任务标记为 failed 且 errorCode=CONNECTION_FAILED，但不写入新的快照）
- [ ] T007 在 backend 中实现按 connection_id 解析数据源连接与类型的配置解析（复用现有配置模块，获取连接句柄与 datasource_type）
- [ ] T008 在 backend 中定义 Schema 相关统一错误码（如 CONNECTION_FAILED、TIMEOUT、PERMISSION_DENIED、UNSUPPORTED_DATASOURCE_TYPE，供 API、日志与前端错误提示使用，并约定错误响应体统一包含 `errorCode`、`message`、可选 `hint` 字段，对齐 FR-006）
- [ ] T008A [P] 在 backend 中实现 Schema 模块性能相关配置的读取与校验（如 `schema.scan.maxDurationSeconds`、`schema.tableList.defaultLimit`、`schema.tableList.maxLimit`），包括默认值、允许范围以及超出范围时的处理策略（回退至边界值或返回验证错误），与 plan.md 中的性能参数约束保持一致

**检查点**: 基础就绪 — 可开始实施用户故事（先 US1，再 US2/US3）

---

## 阶段 3: 用户故事 1 - 连接数据源并查看表与字段结构（优先级: P1）🎯 MVP

**目标**: 用户选择已配置连接并触发扫描后，在界面中浏览该数据源下所有表、每表的列名/数据类型及约束（主键、外键、唯一、非空、默认值），与数据库元数据一致。

**独立测试**: 配置可用数据源连接并执行一次扫描后，在 Schema 浏览界面中能逐表展开看到列清单、类型与约束，且与数据库客户端中查到的元数据一致；空库时展示空表列表或「当前无表」且不报错。

### 用户故事 1 的测试

- [ ] T009 [P] [US1] 在 backend/tests/unit/schema 中为扫描任务与快照持久化服务编写单元测试
- [ ] T010 [P] [US1] 在 backend/tests/unit/schema 中为 MySQL schema_inspector 编写单元测试（可基于 mock 或本地/容器化 MySQL）

### 用户故事 1 的实施

- [ ] T011 [US1] 在 backend/internal/services/schema 中实现扫描用例（调用 SchemaInspector、生成 SchemaSnapshot/Table/Column/Constraint/Relationship、更新 SchemaScanJob 状态与计数）
- [ ] T012 [US1] 在 backend/internal/api/handlers/schema 中实现 POST /schema/scan、GET /schema/scan/jobs、GET /schema/scan/jobs/{jobId}（对齐 contracts/openapi.yaml，含 409 已有任务中时返回）
- [ ] T013 [US1] 在 backend/internal/api/handlers/schema 中实现 GET /schema/snapshots、GET /schema/snapshots/{snapshotId}/tables、GET /schema/tables/{tableId}（表列表支持 search/schema/limit/offset；表详情含列/约束/关系列表）
      其中：在仅有部分库/表访问权限时，通过布尔字段（如 permissionLimited）标记结果被裁剪，不返回无权限对象的名称或数量。
- [ ] T014 [US1] 在 frontend/src/services/schemaApi.ts 中实现 Schema API 客户端（triggerSchemaScan、listSchemaScanJobs、getSchemaScanJob、listSchemaSnapshots、listTablesInSnapshot、getTableDetail，并统一处理包含 `errorCode` / `message` / `hint` 的错误响应）
- [ ] T015 [US1] 在 frontend/src/pages/schema 中实现 Schema 浏览器入口页（选择连接、触发扫描、展示快照概览与任务状态，并在扫描失败时基于统一错误响应结构展示可理解且不泄露敏感信息的错误提示，对齐 FR-006/SC-004）
- [ ] T016 [US1] 在 frontend/src/components/schema 中实现表/列树形或列表组件及表详情面板（列名、数据类型、主键/外键/唯一/非空/默认值标识）
- [ ] T017 [US1] 在 backend/tests/integration/schema 中为扫描与表列表/表详情 API 编写集成或契约测试（可选：对真实/容器化数据库，覆盖 SC-001/SC-002/SC-004 的端到端验证）

**检查点**: 用户故事 1 可独立验证 — 连接→扫描→浏览表与列结构

---

## 阶段 4: 用户故事 2 - 查看表与表之间的关系（优先级: P2）

**目标**: 用户在 Schema 浏览中查看表间引用关系（外键指向的表与列）以及引用方向；支持用户手动维护关系；无外键时展示「未检测到表间关系」且不推断。

**独立测试**: 在 Schema 浏览中能查看表间引用关系及方向；对于通过中间表连接的典型结构, 能展示完整的引用链路（如 A ↔ 关联表 ↔ B）；无外键时展示空关系或明确提示；手动关系的增删改仅针对 source=user 的关系。

### 用户故事 2 的测试

- [ ] T018 [P] [US2] 在 backend/tests/unit/schema 中为关系列表与 ER 图投影服务编写单元测试

### 用户故事 2 的实施

- [ ] T019 [US2] 在 backend/internal/services/schema 中实现关系列表与 ER 图投影（RelationshipListView、ERGraphView：节点表、边关系，对齐 data-model.md 视图定义）
- [ ] T020 [US2] 在 backend/internal/api/handlers/schema 中实现 GET /schema/relationships、GET /schema/graphs/er（支持 snapshotId 或 connectionId 取最新快照）
- [ ] T021 [US2] 在 backend/internal/api/handlers/schema 中实现 POST /schema/relationships/manual、PUT /schema/relationships/{relationshipId}、DELETE /schema/relationships/{relationshipId}（仅允许 source=user 的修改与删除）
- [ ] T022 [US2] 在 frontend/src/services/schemaApi.ts 中增加 listRelationships、getErGraph 及手动关系的 create/update/delete 调用
- [ ] T023 [US2] 在 frontend/src/components/schema 中实现关系列表视图与 ER 图组件（使用 v-network-graph，消费 ER 图节点/边数据；支持缩放、平移、高亮，只读不编辑 Schema）
- [ ] T024 [US2] 在 frontend/src/pages/schema 中集成关系列表与 ER 图视图（右侧详情区的关系列表与 ER 图标签/子视图；预留生成器配置区域占位）

**检查点**: 用户故事 2 可独立验证 — 查看关系列表与 ER 图、维护手动关系

---

## 阶段 5: 用户故事 3 - 支持多种常见关系型数据源（优先级: P2）

**目标**: 对 MySQL、PostgreSQL、SQL Server、Oracle 四种数据库均能连接并正确扫描表/列/约束/关系并以统一抽象展示；对未支持类型给出明确提示；连接错误时在合理时间内报错。

**独立测试**: 在四种数据库中分别建立连接并执行扫描，Schema 浏览中表/列/类型/约束/关系正确；对未支持类型扫描时得到明确提示；错误连接时得到可理解的错误信息且不长时间挂起。

### 用户故事 3 的实施

- [ ] T025 [P] [US3] 在 backend/internal/db/schema_inspector 中实现 PostgreSQL Schema 适配器（信息架构/系统目录查询，归一化到统一 Table/Column/Constraint/Relationship 模型）
- [ ] T026 [P] [US3] 在 backend/internal/db/schema_inspector 中实现 SQL Server Schema 适配器（系统表/视图查询，同上归一化）
- [ ] T027 [P] [US3] 在 backend/internal/db/schema_inspector 中实现 Oracle Schema 适配器（数据字典查询，同上归一化）
- [ ] T028 [US3] 在 backend 中实现未支持数据源类型的检测与统一错误返回（UNSUPPORTED_DATASOURCE_TYPE，与 T008 错误码一致）
- [ ] T029 [P] [US3] 在 backend/tests/unit/schema 中为 PostgreSQL、SQL Server、Oracle 的 schema_inspector 分别编写单元测试（mock 或容器化）
- [ ] T030 [US3] 在 backend 中根据 connection 的 datasource_type 路由到对应 SchemaInspector 实现（工厂或注册表，与 T011 扫描用例集成）

**检查点**: 四种关系型数据源均可完成扫描与浏览；未支持类型有明确提示

---

## 阶段 6: 完善与横切关注点

**目的**: 文档、端到端验证与章程合规

- [ ] T031 [P] 在 docs 或 specs/003-schema-scan 中更新文档并核对 quickstart.md 中的验证步骤
- [ ] T032 运行 quickstart.md 端到端验证（连接→扫描→浏览表/列/关系，含多数据库与错误场景，并核对 SC-001/SC-002/SC-004/SC-005 等成功标准是否通过）
- [ ] T033 [P] 代码清理与章程要求的日志/审计合规检查（SchemaScan 模块日志、任务/安全审计记录谁何时对哪连接发起扫描及结果）

---

## 依赖关系与执行顺序

### 阶段依赖

- **阶段 1（设置）**: 无依赖，可立即开始
- **阶段 2（基础）**: 依赖阶段 1 完成，阻塞所有用户故事
- **阶段 3（US1）**: 依赖阶段 2，MVP 优先
- **阶段 4（US2）**: 依赖阶段 3（需有表/快照与表详情 API 以展示关系）
- **阶段 5（US3）**: 依赖阶段 2（接口与持久化已就绪），可与阶段 4 并行（不同文件：适配器 vs 关系 API/前端）
- **阶段 6（完善）**: 依赖阶段 3～5 中计划交付的故事完成

### 用户故事依赖

- **US1（P1）**: 基础完成后即可开始，无其他故事依赖
- **US2（P2）**: 依赖 US1（快照、表列表、表详情为关系视图与 ER 图的数据基础）
- **US3（P2）**: 依赖基础阶段（接口与持久化），与 US2 无强顺序，可并行开发

### 故事内顺序

- 测试（T009/T010、T018）在对应实施任务前编写并保持红-绿-重构
- 后端：模型/接口 → 适配器/持久化 → 服务用例 → HTTP 处理器
- 前端：API 客户端 → 页面与组件

### 并行机会

- 阶段 1：T003 [P]
- 阶段 2：无（顺序执行以保证接口与 MySQL 适配器、持久化、配置、错误码就绪）
- US1：T009 与 T010 [P]；T014 与 T015/T016 可部分并行（先 API 再页面/组件）
- US2：T018 [P]；T025、T026、T027、T029 中同类型任务可 [P]
- 阶段 6：T031 与 T033 [P]

---

## 并行示例: 用户故事 1

```bash
# 可并行：US1 单元测试
任务 T009: "在 backend/tests/unit/schema 中为扫描任务与快照持久化服务编写单元测试"
任务 T010: "在 backend/tests/unit/schema 中为 MySQL schema_inspector 编写单元测试"

# 顺序：T011 → T012 → T013（后端）；T014 → T015/T016（前端）
```

---

## 并行示例: 用户故事 3

```bash
# 可并行：三种新适配器实现与对应单测
任务 T025: "在 backend/internal/db/schema_inspector 中实现 PostgreSQL Schema 适配器"
任务 T026: "在 backend/internal/db/schema_inspector 中实现 SQL Server Schema 适配器"
任务 T027: "在 backend/internal/db/schema_inspector 中实现 Oracle Schema 适配器"
# T029 可在 T025～T027 之后并行：为三种适配器分别编写单元测试
```

---

## 实施策略

### 仅 MVP（仅用户故事 1）

1. 完成阶段 1：设置  
2. 完成阶段 2：基础（含 MySQL 适配器与快照持久化）  
3. 完成阶段 3：用户故事 1（扫描 API、快照/表/表详情 API、前端 Schema 浏览器与表/列视图）  
4. **停止并验证**：独立测试「连接→扫描→浏览表与列结构」  
5. 可部署/演示 MVP  

### 增量交付

1. 设置 + 基础 → 基础就绪  
2. 完成 US1 → 独立测试 → 部署/演示（MVP）  
3. 完成 US2 → 独立测试（关系列表与 ER 图）→ 部署/演示  
4. 完成 US3 → 独立测试（四类数据源）→ 部署/演示  
5. 每故事在不破坏已交付能力的前提下增加价值  

### 并行团队

- 基础完成后：  
  - 开发者 A：US1（扫描与表/列浏览）  
  - US1 完成后开发者 B：US2（关系与 ER 图）  
  - 开发者 C：US3（PostgreSQL/SQL Server/Oracle 适配器）可与 US2 并行  

---

## 注意事项

- [P] 任务：不同文件、无未完成依赖方可并行  
- [Story] 标签用于可追溯性，便于按故事交付与回归  
- 每个用户故事应可独立完成与验证  
- 测试先写、验证失败再实现（红-绿-重构）  
- 建议每任务或逻辑组后提交  
- 在检查点处可暂停并独立验证对应故事  
- 避免：模糊任务、同文件并发修改、跨故事强耦合依赖  
