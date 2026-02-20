# 阶段 0 研究: 第一阶段工程骨架

**分支**: `001-stage1-skeleton` | **规范**: [spec.md](./spec.md)

本文档记录阶段 0 的技术选型与依据，用于支撑阶段 1 设计与实现。

---

## 1. 配置存储迁移方案

**Decision**: 使用**版本化 SQL 文件** + **迁移运行器**（在应用启动时或显式命令执行），迁移历史记录在配置库的 `schema_migrations` 表中，保证幂等与可重复执行。

**Rationale**:
- 章程要求配置库结构可版本化、可升级且不丢数据；可重复执行时幂等或安全跳过。
- 版本化 SQL 文件便于代码评审、回滚与跨环境一致；Gorm AutoMigrate 不适合严格版本化与审计。
- 采用“按版本号顺序执行、已应用版本跳过”的通用模式，与业界实践一致。

**Alternatives considered**:
- Gorm AutoMigrate：不提供向下迁移、版本可见性差，不适合合规与多环境一致。
- 仅手工建表无迁移：后续版本升级易出错，不予采用。

**实现要点**:
- `migrations/` 下命名如 `000001_init.up.sql`，可选 `000001_init.down.sql`；本阶段仅需 up。
- `dbstore` 包负责：打开/创建 SQLite、创建 `schema_migrations` 表、按版本号执行未应用的 up 脚本。

---

## 2. 结构化日志

**Decision**: 使用 Go 标准库 **log/slog**（Go 1.21+）作为统一日志实现，输出 JSON 或键值对格式，包含模块、级别、时间、请求 ID（若有）。

**Rationale**:
- 章程禁止 fmt.Println，要求统一日志接口且日志仅记录元信息。
- slog 零额外依赖、与标准库一致、支持 JSON 与键值对，满足“模块、级别、时间、请求/任务标识”要求。
- 便于后续与审计、日志聚合对接。

**Alternatives considered**:
- zap/zerolog：功能更强但引入依赖；本阶段需求可由 slog 满足，优先标准库。
- 自定义 logger 封装：基于 slog 做薄封装（如注入模块名、请求 ID），保留 slog 作为底层。

**实现要点**:
- `pkg/logger` 提供 FromContext(ctx) 与 WithRequestID；Handler 从 context 取 request_id 写入日志。
- 级别与 spec 一致：DEBUG / INFO / WARN / ERROR。

---

## 3. 错误码体系

**Decision**: 采用 **可读标识符**（如 `STARTUP_PORT_IN_USE`、`STORAGE_MIGRATION_FAILED`、`API_BAD_REQUEST`），对外 API 响应中同时返回 `code` 与英文 `message`；分段与 spec 一致（启动、配置/存储、API）。

**Rationale**:
- spec 允许“可读标识符或数字分段”；可读标识符便于日志与文档，且与常见 HTTP API 实践一致。
- 实现前在 spec 或本计划内文档化分段与示例，满足“事先规划并文档化”的要求。

**Alternatives considered**:
- 纯数字 E1xxx/E2xxx：可保留为后续国际化 key 的别名；首版以字符串 code 为主。

**实现要点**:
- `pkg/errcode` 定义常量与 message 映射；API 错误响应体统一为 `{ "code": "...", "message": "..." }`，HTTP 状态码按类型映射（4xx/5xx）。

---

## 4. 健康/就绪端点与请求 ID

**Decision**: 提供 **GET /api/v1/health**，返回 200 与简单 body（如 `{"status":"ok"}`）；后端为每个请求生成 **X-Request-ID**（若客户端未提供则服务端生成），并写入该请求的日志上下文。

**Rationale**:
- spec 约定健康/就绪端点返回 2xx 即视为就绪，验收可轮询；统一 base path 为 `/api/v1`。
- 请求 ID 便于排查；spec 要求后端生成并在日志中记录，前端透传为可选。

**实现要点**:
- Gin 中间件：生成或透传 Request-ID，写入 context；logger 从 context 读取并写入每条日志。
- 健康端点不依赖 DB 或外部服务即可返回 200（若需“就绪”可后续扩展检查 DB）。

---

## 5. 一键启动开发环境

**Decision**: 在仓库根目录提供 **一条命令**（如 `npm run dev` 或 `./scripts/dev.sh`），并发启动前端（Vite dev server）与后端（`go run ./cmd/server`），并确保前端通过 proxy 或 baseURL 访问 `http://localhost:<backend_port>/api/v1`。

**Rationale**:
- spec 要求一条命令启动前后端，5 分钟内可访问，前端能调用后端并得到预期响应。
- 使用 npm scripts + concurrently（或类似）可跨平台；Windows 用户规则要求不依赖 `&&`，脚本或 npm 脚本内用并发启动避免复杂 shell 逻辑。

**实现要点**:
- `package.json` 的 `dev` 脚本：同时运行 `vite` 与 `go run ./cmd/server`（或调用 backend 的 Makefile/脚本）。
- 前端 axios baseURL 指向后端（如 env `VITE_API_BASE_URL`）；后端 CORS 允许 dev 前端 origin。
- 文档在 quickstart.md 中说明依赖（Node、Go）、端口与验收步骤（打开前端、检查 GET /api/v1/health）。

---

## 6. 前端技术栈对齐

**Decision**: 本阶段前端仅实现**单页入口**（如 App.vue + 一个简单页）、**axios 封装**（baseURL `/api/v1`，可选带上 Request-ID header）、调用 **GET /api/v1/health** 并展示结果，以验证连通性；使用 Vue3 Composition API + Pinia（若需）、PrimeVue + Tailwind 按需引入。

**Rationale**:
- 章程要求 Vue3 Composition API；AGENT.md 已约定 Vite + Vue3 + PrimeVue + Tailwind + Pinia + Axios。
- 本阶段不实现业务页面，仅验证“前端可访问 + 能调通后端”，避免范围蔓延。

**实现要点**:
- 表单校验（yup）在后续有表单的阶段再引入；本阶段可不引入。
- 统一错误处理：axios 拦截器将后端 `{ code, message }` 转为用户可见提示（英文简短）。

---

## 7. 章程 III 的分阶段审计落地

**Decision**: 本阶段实现“最小审计事件集”，只覆盖已实现能力：服务启动/停止、配置加载、迁移执行开始/成功/失败；不提前实现尚未上线的登录/用户管理/连接管理审计。

**Rationale**:
- 章程 III 要求审计能力为 MUST，但本阶段功能范围是工程骨架，不包含业务域操作。
- 采用“能力上线即审计上线”的分阶段门禁，可同时满足章程合规与范围控制。

**Alternatives considered**:
- 提前实现完整任务/安全审计域模型：与本阶段范围不匹配，增加无效复杂度。
- 在本阶段忽略审计：违反章程 MUST，不可接受。

**实现要点**:
- 增加统一 audit 记录器，审计事件与日志共用脱敏规则。
- 在阶段验收中加入最小审计事件检查脚本，作为硬门禁。

---

## 研究结论汇总

| 主题           | 选择                         | 状态   |
|----------------|------------------------------|--------|
| 配置库迁移     | 版本化 SQL + 迁移运行器      | 已定   |
| 结构化日志     | log/slog + 薄封装            | 已定   |
| 错误码         | 字符串 code + 英文 message   | 已定   |
| 健康端点       | GET /api/v1/health           | 已定   |
| 请求 ID        | 中间件 + context + logger    | 已定   |
| 一键启动       | npm run dev 并发前后端       | 已定   |
| 前端范围       | 入口页 + 健康检查调用        | 已定   |

所有 NEEDS CLARIFICATION 已解决，可进入阶段 1 设计与合同编写。
