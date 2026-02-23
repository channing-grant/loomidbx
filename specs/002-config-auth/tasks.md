# 任务: 配置库与认证

**输入**: 来自 `specs/002-config-auth/` 的设计文档  
**前置条件**: plan.md、spec.md、research.md、data-model.md、contracts/、quickstart.md

**测试**: 本阶段交付须含新增/变更代码的单元测试；实现时先写测试再实现（红-绿-重构）。

**组织结构**: 任务按用户故事分组，以便每个故事能够独立实施和测试。

## 格式: `[ID] [P?] [Story] 描述`
- **[P]**: 可以并行运行（不同文件，无依赖关系）
- **[Story]**: 此任务属于哪个用户故事（US1、US2、US3、US4、US5）
- 在描述中包含确切的文件路径

## 路径约定
- **后端**: `backend/internal/`、`backend/migrations/`、`backend/tests/`（单元测试置于 `backend/tests/unit/xxx`）
- **前端**: `frontend/src/`、`frontend/tests/`

---

## 阶段 1: 设置（共享基础设施）

**目的**: 项目初始化和本功能所需目录与配置

- [x] T001 在 backend/internal 下创建 auth、environments、connections 包；在 backend/internal/pkg 下确保 audit、crypto、logger、errcode 存在（参见 plan.md 项目结构）
- [x] T002 [P] 在 backend/go.mod 中确认或添加依赖：gin、gorm、golang.org/x/crypto/bcrypt、go-i18n、sqlx 等（参见 plan.md 技术背景）
- [x] T003 [P] 在 frontend 中确认 PrimeVue、Pinia、Axios、Vite、Vue 3 等依赖（参见 plan.md）；若缺失则添加
- [x] T004 根据 docs/ui-skeleton 确认或创建 frontend/src/layouts/AuthLayout 与 AppLayout 占位（可挂载路由的布局壳，含插槽或默认占位内容即可），以及 router 与导航约定

**检查点**: 目录与依赖就绪，可开始基础阶段

---

## 阶段 2: 基础（阻塞前置条件）

**目的**: 在任何用户故事可以实施之前必须完成的核心基础设施

**⚠️ 关键**: 在此阶段完成之前，无法开始任何用户故事工作

- [x] T005 在 backend/migrations 中创建配置库 Schema：users、sessions、environments、connections、security_audit_log（字段与约束见 data-model.md）
- [x] T006 在 backend/internal/dbstore 中定义 Store 接口（User/Session/Environment/Connection/Audit 的 CRUD 抽象）并实现 SQLite3 驱动
- [x] T007 [P] 在 backend/internal/pkg/crypto 中实现 bcrypt 哈希与校验；在 backend/internal/pkg/errcode 中定义本阶段错误码与 i18n key
- [x] T008 在 backend/internal/pkg/audit 中扩展 EventType（LOGIN_SUCCESS/FAILED、LOGOUT、ENVIRONMENT_*、CONNECTION_*、CONFIG_STORE_*）；实现写入 security_audit_log 的持久化 Recorder
- [x] T009 在 backend/internal/api 中注册 /api/v1 路由组、配置 CORS 与统一错误处理；在 backend/configs 或环境变量中支持会话过期时间、限流阈值与时间窗、连接测试超时等配置项
- [x] T010 在 backend/internal/api 中实现会话解析中间件（从 Cookie 或 Authorization 读取 session_id，校验 Session 存在且未过期并注入 user_id）；受保护路由使用该中间件
- [x] T011 在 backend/cmd/server 或启动流程中初始化 dbstore、执行 migrations、创建或校验内置管理员用户（username/password_hash/role 见 data-model.md）

**检查点**: 基础就绪——现在可以开始并行实施用户故事

---

## 阶段 3: 用户故事 1 - 管理员安全登录并保持会话（优先级: P1）🎯 MVP

**目标**: 管理员使用预置账号登录；会话有效期内无需重复登录；登出或过期后需重新登录；错误凭证有明确提示；连续失败触发限流。

**独立测试**: 使用管理员账号完成登录、刷新后仍已登录、登出后无法访问受保护页面；错误密码得明确提示；5 次失败后 5 分钟内限流并提示。

### 用户故事 1 的测试（先写测试，红-绿-重构）

- [x] T012 [P] [US1] 在 backend/tests/unit/auth 中为登录成功/失败/限流编写单元测试（校验 Session 创建、限流拒绝、审计写入）
- [x] T013 [P] [US1] 在 backend/tests/unit/auth 中为 bcrypt 校验与 Session 过期逻辑编写单元测试

### 用户故事 1 的实施

- [x] T014 [US1] 在 backend/internal/auth 中实现登录逻辑：校验用户名/密码（bcrypt）、限流检查（进程内按账号 5 次/5 分钟）、创建 Session、写 LOGIN_SUCCESS/LOGIN_FAILED 审计
- [x] T015 [US1] 在 backend/internal/api 中实现 POST /auth/login、POST /auth/logout、GET /auth/me（contracts/openapi.yaml）；登录成功通过 Set-Cookie 或 body 返回会话标识，不返回密码
- [x] T016 [US1] 在 frontend/src/stores/auth.store 中实现登录/登出/me 状态与 API 调用（frontend/src/services/auth.service 调用 backend /api/v1/auth/*）
- [x] T017 [US1] 在 frontend/src/pages/Login 中实现登录页（AuthLayout、账号/密码表单、提交与错误展示）；遵循 docs/ui-skeleton 组件与 Toast 约定
- [x] T018 [US1] 在 frontend 中配置登录成功后跳转至主界面（如环境列表或首页），登出后清除本地状态并跳转登录页

**检查点**: 用户故事 1 应完全可用且可独立测试（登录、会话保持、登出、限流）

---

## 阶段 4: 用户故事 5 - 未登录用户仅能访问登录入口（优先级: P2）

**目标**: 未登录访问受保护页面时重定向到登录页；已登录可正常访问；会话过期后视为未登录并重定向。

**独立测试**: 未登录直接访问受保护 URL 被重定向到登录页；登录后同一 URL 可正常访问。

### 用户故事 5 的实施

- [x] T019 [US5] 在 frontend/src/router 中为需认证路由设置 meta.requiresAuth，实现路由守卫：未认证时重定向到登录页（或等效入口）
- [x] T020 [US5] 在 frontend 中注册环境管理、连接管理等受保护路由与导航（与 docs/ui-skeleton 的 navigator 约定一致）；确保已登录用户可正常访问这些页面

**检查点**: 用户故事 5 完成——未登录仅见登录入口，已登录可访问受保护功能

---

## 阶段 5: 用户故事 2 - 管理环境与数据源连接（优先级: P2）

**目标**: 环境的创建、查看、编辑、删除（名称全局唯一）；连接的创建、查看、编辑、删除（归属环境，敏感凭证安全存储且不以明文展示或传输）。

**独立测试**: 创建环境、在环境下添加/编辑/删除连接；列表中不显示明文密码；重名环境拒绝并提示。

### 用户故事 2 的测试

- [x] T021 [P] [US2] 在 backend/tests/unit/environments 中为环境 CRUD 与名称唯一校验编写单元测试
- [x] T022 [P] [US2] 在 backend/tests/unit/connections 中为连接 CRUD 与密码不落明文、编辑时未改密码保留原凭证编写单元测试

### 用户故事 2 的实施

- [x] T023 [US2] 在 backend/internal/environments 中实现 Environment CRUD 服务与 dbstore 调用；创建/更新时校验 name 全局唯一，冲突返回 409
- [x] T024 [US2] 在 backend/internal/api 中实现 GET/POST /environments、GET/PUT/DELETE /environments/{id}（见 contracts/openapi.yaml）；删除为硬删除，删除环境时级联删除其下连接（见 spec 边界情况与 data-model.md）
- [x] T025 [US2] 在 backend/internal/connections 中实现 Connection CRUD 服务；密码以 pkg/crypto 或等效方式加密存储，响应与列表中不返回明文密码（可返回 password_set）
- [x] T026 [US2] 在 backend/internal/api 中实现 GET/POST /connections、GET/PUT/DELETE /connections/{id}；POST 时校验 environment_id 存在
- [x] T027 [US2] 在 frontend/src/stores/environments.store 与 environments.service 中实现环境列表/创建/编辑/删除与 API 调用
- [x] T028 [US2] 在 frontend/src/pages/Environments 中实现环境列表页（AppLayout、DataTable、分页、创建/编辑/删除）；表单弹窗与校验，重名时显示明确提示
- [x] T029 [US2] 在 frontend/src/stores/connections.store 与 connections.service 中实现连接列表/创建/编辑/删除与 API 调用；列表中不展示明文密码
- [x] T030 [US2] 在 frontend/src/pages/Connections 中实现连接列表页（按环境过滤、DataTable、分页）；创建/编辑连接表单弹窗（driver、host、port、username、password、database），未改密码时保留原凭证

**检查点**: 用户故事 2 完成——环境与连接可完整 CRUD，敏感信息不明文展示

---

## 阶段 6: 用户故事 3 - 验证数据源连接可用性（优先级: P2）

**目标**: 在添加或编辑连接时可触发“测试连接”；系统用当前填写信息尝试连通并返回成功或失败，错误信息可理解且不暴露敏感信息；超时约 10 秒。

**独立测试**: 正确连接信息测试成功；错误信息测试失败并有可理解说明；必填项未填时提示缺失。

### 用户故事 3 的测试

- [x] T031 [P] [US3] 在 backend/tests/unit/connections 中为测试连接（成功/失败/超时、错误脱敏）编写单元测试

### 用户故事 3 的实施

- [x] T032 [US3] 在 backend/internal/connections 中实现测试连接逻辑：支持请求体中的连接信息或已存储连接；使用 context.WithTimeout（如 10 秒）；失败时返回可理解类型与 message，不暴露明文密码
- [x] T033 [US3] 在 backend/internal/api 中实现 POST /connections/{id}/test（可选 body，见 openapi.yaml）；返回 200 成功或 400/500 及脱敏错误信息
- [x] T034 [US3] 在 frontend 连接表单中增加“测试连接”按钮；调用测试连接 API 并根据结果展示成功或失败提示（Toast）；必填项未填时禁用或提示

**检查点**: 用户故事 3 完成——测试连接在 10 秒内返回且错误信息脱敏

---

## 阶段 7: 用户故事 4 - 更换配置存储后端并迁移数据（优先级: P3）

**目标**: 支持将配置存储切换到另一后端；切换时提供“是否迁移数据”选项；若迁移则当前环境/连接写入目标端，采用合并并可区分来源策略（migrated_at 或 source 字段）；切换后使用新后端。

**独立测试**: 不迁移切换后仅见目标端数据；迁移切换后迁移数据可见且可区分来源；回滚能力或文档说明。

### 用户故事 4 的测试

- [x] T035 [P] [US4] 在 backend/tests/unit/dbstore 中为迁移流程（合并、来源打标）编写单元测试

### 用户故事 4 的实施

- [x] T036 [US4] 在 backend/internal/dbstore 中实现迁移流程：从当前 Store 读取环境与连接，写入目标 Store；为目标端已有数据保留，迁移记录设置 migrated_at 或 source 以区分来源
- [x] T037 [US4] 在 backend/internal/api 中实现 POST /config-store/switch（body: driver、dsn_or_path、migrate）；切换前若 migrate 为 true 则执行迁移再切换；写 CONFIG_STORE_* 审计
- [x] T038 [US4] 在 backend 启动或配置中支持通过环境变量/配置文件指定当前存储类型与连接串，切换后新请求使用新后端（若需重启则由实现约定并在 API 响应中说明）
- [x] T039 [US4] 在 frontend 中提供配置库切换入口（如设置页）：选择目标驱动与连接串、勾选是否迁移、提交后调用 POST /config-store/switch 并展示结果；可选提示“需重启生效”

**检查点**: 用户故事 4 完成——可切换存储并可选迁移，合并可区分来源

---

## 阶段 8: 完善与横切关注点

**目的**: 文档、验收与横切改进

- [x] T040 [P] 在 specs/002-config-auth 或 docs 中更新与本阶段实现一致的说明（如 quickstart 已满足则仅做必要修订）
- [x] T041 运行 quickstart.md 中的验收要点：认证、环境与连接、连接测试、配置库切换与迁移、前端路由与 UI；并逐项核对 spec.md 成功标准 SC-001～SC-005
- [x] T042 代码清理与重构：确保 backend 与 frontend 中本阶段新增/变更代码均有单元测试覆盖；Go 使用 context 与错误包装，Vue 使用 Composition API 与 store/service 分层
- [x] T043 [P] 安全加固复查：确认日志不记录敏感字段值、密码不明文存储与传输、连接测试错误脱敏、限流与审计按规范生效

---

## 依赖关系与执行顺序

### 阶段依赖关系

- **阶段 1 设置**: 无依赖，可立即开始
- **阶段 2 基础**: 依赖阶段 1 完成，阻塞所有用户故事
- **阶段 3 US1**: 依赖阶段 2，无其他故事依赖
- **阶段 4 US5**: 依赖阶段 2 与 US1（路由守卫依赖登录态与 /auth/me）
- **阶段 5 US2**: 依赖阶段 2 与 US1/US5（受保护 API 与页面）
- **阶段 6 US3**: 依赖阶段 2 与 US2（测试连接依赖连接数据与 API）
- **阶段 7 US4**: 依赖阶段 2 与 dbstore/迁移实现，可与 US2/US3 并行开发但验收在环境/连接就绪后
- **阶段 8 完善**: 依赖所有期望用户故事完成

### 用户故事依赖关系

- **US1 (P1)**: 基础完成后即可开始，无其他故事依赖
- **US5 (P2)**: 建议在 US1 完成后实施，以便路由守卫与登录态一致
- **US2 (P2)**: 依赖 US1/US5（受保护路由与 API）
- **US3 (P2)**: 依赖 US2（连接 CRUD 与测试连接 API）
- **US4 (P3)**: 依赖基础 dbstore 与迁移实现，与 US2/US3 无强顺序，可最后验收

### 每个用户故事内部

- 测试任务在实施前编写并保持失败直至实现完成（红-绿-重构）
- 模型/存储层在服务层之前；服务层在 API/前端调用之前
- 故事完成后再进行下一优先级故事

### 并行机会

- T002、T003、T004 可并行
- T007、T008 在 T006 之后可与 T009 等并行（不同文件）
- T012、T013 可并行；T021、T022 可并行；T031、T035 可并行
- 同一故事内多文件模型/服务可按 [P] 标记并行
- 基础完成后，US1 → US5 → US2 → US3 → US4 可按顺序实施；有多个开发者时 US2 与 US4 后端可部分并行

---

## 并行示例: 用户故事 1

```bash
# 先写测试（可并行）:
任务 T012: "在 backend/tests/unit/auth 中为登录成功/失败/限流编写单元测试"
任务 T013: "在 backend/tests/unit/auth 中为 bcrypt 校验与 Session 过期逻辑编写单元测试"

# 再实现:
任务 T014 → T015（登录/登出/me API）→ T016（auth store）→ T017（Login 页）→ T018（跳转与登出清除）
```

---

## 并行示例: 用户故事 2

```bash
# 先写测试（可并行）:
任务 T021: "在 backend/tests/unit/environments 中为环境 CRUD 与名称唯一校验编写单元测试"
任务 T022: "在 backend/tests/unit/connections 中为连接 CRUD 与密码不落明文编写单元测试"

# 后端可先做环境再连接（或同一开发者顺序）:
任务 T023 → T024（环境 API）
任务 T025 → T026（连接 API）

# 前端:
任务 T027 → T028（环境列表与表单）
任务 T029 → T030（连接列表与表单）
```

---

## 实施策略

### 仅 MVP（仅用户故事 1）

1. 完成阶段 1：设置  
2. 完成阶段 2：基础  
3. 完成阶段 3：用户故事 1（登录、会话、登出、限流）  
4. **停止并验证**: 独立测试登录、刷新保持、登出、错误提示与限流  
5. 可部署/演示“安全准入”价值  

### 增量交付

1. 设置 + 基础 → 基础就绪  
2. 用户故事 1 → 独立测试 → 演示（MVP）  
3. 用户故事 5 → 路由守卫 → 演示  
4. 用户故事 2 → 环境与连接 CRUD → 独立测试 → 演示  
5. 用户故事 3 → 测试连接 → 独立测试 → 演示  
6. 用户故事 4 → 配置库切换与迁移 → 独立测试 → 演示  
7. 每步不破坏已交付故事  

### 并行团队策略

1. 全员完成阶段 1 + 阶段 2  
2. 开发者 A：US1 + US5（认证与前端守卫）  
3. 开发者 B：US2 后端（环境与连接 API）  
4. 开发者 C：US2 前端（环境/连接页面与 store）  
5. US2 就绪后：US3（测试连接）、US4（配置库切换）可由不同人接手  

---

## 注意事项

- [P] 任务 = 不同文件、无未完成依赖  
- [Story] 标签用于可追溯性，便于按故事独立测试与交付  
- 每个用户故事应可独立完成与验收  
- 先写测试再实现（红-绿-重构），计划要求本阶段交付含单元测试  
- 每个任务或逻辑组后建议提交；在检查点停止可独立验证故事  
- 避免模糊任务、同文件并发修改、跨故事强耦合依赖  
