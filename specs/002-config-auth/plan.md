# 实施计划: 配置库与认证

**分支**: `002-config-auth` | **日期**: 2025-02-22 | **规范**: [spec.md](./spec.md)
**输入**: 来自 `specs/002-config-auth/spec.md` 的功能规范

**注意**: 此模板由 `/speckit.plan` 命令填充. 执行工作流程请参见 `.specify/templates/commands/plan.md`.

## 摘要

本阶段实现配置库与认证：内置管理员账号与登录鉴权（服务端 Session、bcrypt 密码、登录限流）、环境与数据源连接 CRUD、连接测试、配置库切换与数据迁移（合并可区分来源）、前端登录页与路由守卫。安全审计日志持久化到配置库。UI 遵循 `docs/ui-skeleton`（AuthLayout/AppLayout、PrimeVue 组件、路由与导航约定）。技术选型见 [research.md](./research.md)。

## 技术背景

**Language/Version**: Go 1.22+（backend，与章程一致）、TypeScript + Vue 3（frontend）
**主要依赖**: 后端 Gin、Gorm、go-i18n、sqlx、golang.org/x/crypto/bcrypt；前端 Vite、Vue 3、PrimeVue、TailwindCSS、Pinia、Axios
**存储**: 配置库 SQLite3（默认），可切换 MySQL/PostgreSQL/SQL Server/Oracle；会话与安全审计落库
**测试**: Go testing、前端 Vitest；本阶段交付须含新增/变更代码的单元测试
**目标平台**: 开发为前后端分离（Vite dev + Go API）；生产为单可执行文件（前端嵌入）
**项目类型**: Web 应用（backend/ + frontend/）
**性能目标**: 登录/列表/CRUD 以 quickstart 验收体验为准，无明确延迟上限；连接测试 10 秒内返回
**约束条件**: 日志不记录字段值；密码不明文存储与传输；连接测试错误信息脱敏
**规模/范围**: 本阶段不约定环境数/连接数上限，列表分页即可

## 章程检查

*门控: 必须在阶段 0 研究前通过. 阶段 1 设计后重新检查. *

基于 `.specify/memory/constitution.md` 的 LoomiDBX 项目章程, 必须验证以下合规性:

- **隐私与安全**: 未引入外部服务/出网；日志仅记录元信息与错误码/摘要，不记录字段值；密码 bcrypt 存储，不在界面/接口/日志暴露明文。✅
- **回滚机制**: 本阶段为配置与认证 CRUD，不涉及“造数任务”的 INSERT/undo_row；配置库迁移为运维能力，回滚由实现或运维备份/还原提供。✅
- **日志与审计**: 安全审计扩展 EventType，关键操作（登录成功/失败、环境与连接 CRUD、配置库切换与迁移）写入 security_audit_log；不记录敏感字段值。✅
- **代码质量**: Go 使用 context、错误包装；Vue3 使用 Composition API，逻辑在 store/service，表单校验使用 yup（与章程 IV 一致）；本阶段无 TRUNCATE/DELETE 默认行为变更，无需额外人工评审。✅
- **可扩展性**: 配置存储通过 dbstore 抽象与配置切换，支持多后端；环境/连接为配置数据，支持迁移与跨库。✅
- **测试优先**: 本阶段交付须含该阶段新增/变更代码的单元测试；实现时先写测试再实现（红-绿-重构）。✅

如违反任何原则, 必须在"复杂度跟踪"部分说明理由.

## 项目结构

### 文档(此功能)

```
specs/[###-feature]/
├── plan.md              # 此文件 (/speckit.plan 命令输出)
├── research.md          # 阶段 0 输出 (/speckit.plan 命令)
├── data-model.md        # 阶段 1 输出 (/speckit.plan 命令)
├── quickstart.md        # 阶段 1 输出 (/speckit.plan 命令)
├── contracts/           # 阶段 1 输出 (/speckit.plan 命令)
└── tasks.md             # 阶段 2 输出 (/speckit.tasks 命令 - 非 /speckit.plan 创建)
```

### 源代码(仓库根目录)

```
backend/
├── cmd/server/              # HTTP + 静态文件入口
├── internal/
│   ├── api/                 # Gin Handler、路由、中间件（含鉴权中间件）
│   ├── auth/                # 登录/登出、Session、限流、密码校验
│   ├── environments/        # Environment CRUD
│   ├── connections/         # Connection CRUD、测试连接
│   ├── dbstore/             # 配置库抽象、多后端、迁移与切换
│   └── pkg/
│       ├── audit/           # 扩展 EventType、security_audit_log 持久化
│       ├── crypto/          # 密码 bcrypt、连接密码加密
│       ├── logger/          # 统一 logger
│       └── errcode/         # 错误码与 i18n
├── configs/
├── migrations/              # 配置库 Schema（users, sessions, environments, connections, security_audit_log）
└── tests/

frontend/
├── src/
│   ├── layouts/             # AuthLayout、AppLayout
│   ├── router/              # 路由、守卫、nav 注册
│   ├── pages/
│   │   ├── Login/
│   │   ├── Environments/
│   │   └── Connections/
│   ├── components/
│   ├── stores/              # auth, environments, connections
│   ├── services/            # auth.service, environments.service, connections.service
│   └── composables/
└── tests/
```

**结构决策**: Web 应用（backend/ + frontend/），与 `.specify/memory/project.md` 及 Stage 2 一致；本阶段新增 `internal/auth`、`internal/environments`、`internal/connections`，扩展 `internal/dbstore` 与 `internal/pkg/audit`。

## 复杂度跟踪

*仅在章程检查有必须证明的违规时填写*

| 违规 | 为什么需要 | 拒绝更简单替代方案的原因 |
|-----------|------------|-------------------------------------|
| （本阶段无） | — | — |
