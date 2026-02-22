# LoomiDBX

## 项目定位
本地部署的数据库模拟数据生成工具,用于开发/测试/演示场景的快速造数。

**核心价值**
- 隐私优先:零出网,不采集业务数据,不在日志中记录敏感信息
- 自动识别表结构、主键/外键、默认值、表关系,生成逼真模拟数据
- 支持多环境复用与任务撤销(已插入数据的回滚)

## 技术栈

**后端** (单体应用)
- Go 1.22+ / Gin / Gorm / go-i18n / 标准 sqlx 包
- 配置库:SQLite3(默认),可切换MySQL/PostgreSQL/SQLServer/Oracle

**前端**
- Vite + Vue3 + PrimeVue + TailwindCSS + Pinia + Axios

**部署**
- 生产:单可执行文件(前端静态资源嵌入Go)
- 开发:前后端分离(Vite dev + Go API)

## 核心领域模型

| 实体 | 说明 |
|------|------|
| User | 本地账号,角色:Admin/普通用户 |
| Environment | 抽象运行环境(dev/test/prod),关联多个Connection |
| Connection | 具体数据库实例连接信息 |
| Schema | 扫描得到的表/字段/外键/语义标签 |
| Rule | 字段级生成规则(类型/分布/正则/约束/locale) |
| Template | 可复用的规则集,与环境解耦 |
| Task | 一次执行(生成+写入),指定环境/连接/写入模式 |
| Undo | 补偿删除,基于undo_job/undo_row表逆序DELETE |

## 代码结构

```
backend/
├── cmd/
│   ├── server/          # HTTP + 静态文件服务器入口
│   └── cli/             # CLI 入口（CI/CD 集成）
├── internal/
│   ├── api/             # Gin Handler + DTO + 路由注册 + 中间件
│   ├── auth/            # 登录/登出、Session、角色鉴权、密码管理
│   ├── connections/     # Connection CRUD、连通性测试、连接池管理
│   ├── environments/    # Environment CRUD，关联 Connection
│   ├── schema/          # Schema 扫描、语义推断（email/phone/amount等）
│   ├── generator/       # 数据生成引擎、规则解析、预览
│   │   └── rules/       # 内置规则类型（分布/正则/数据集/locale等）
│   ├── templates/       # Template CRUD、版本记录、导入导出
│   ├── tasks/           # Task 执行调度、进度管理、写入控制
│   ├── undo/            # 补偿事务：undo_job/undo_row 写入、撤销执行
│   ├── audit/           # task_audit_log + security_audit_log 读写
│   ├── dbstore/         # 配置库抽象：初始化、迁移、多DB驱动适配
│   └── pkg/             # 横切工具
│       ├── logger/      # 统一 logger（禁止 fmt.Println）
│       ├── errcode/     # 错误码与国际化错误消息
│       ├── crypto/      # 连接密码加密、临时文件加密
│       └── i18n/        # go-i18n 封装
├── configs/             # 配置文件模板（yaml/env）
├── migrations/          # SQL 迁移文件（配置库 Schema 版本管理）
└── tests/               # 单元测试与集成测试

frontend/
├── src/
│   ├── pages/
│   │   ├── Login/           # 登录页
│   │   ├── Environments/    # 环境管理（独立）
│   │   ├── Connections/     # 连接管理（独立，关联到环境）
│   │   ├── SchemaBrowser/   # Schema 浏览 + 关系可视化
│   │   ├── Generation/      # 规则配置 + 生成预览
│   │   ├── Templates/       # 模板列表 + 版本 + 导入导出
│   │   ├── Tasks/           # 任务列表 + 执行详情 + 撤销
│   │   ├── Audit/           # 任务审计 + 安全审计 + 导出
│   │   ├── Users/           # 用户管理（Admin）
│   │   └── Settings/        # 系统设置（配置库/日志策略/审计导出）
│   ├── components/          # 可复用 UI 组件（表格/表单/弹窗等）
│   ├── composables/         # 可复用逻辑 hooks（useTask, useSchema 等）
│   ├── services/            # API 请求封装（axios + 各模块 service）
│   ├── stores/              # Pinia stores（auth/task/schema等）
│   ├── locales/             # i18n 文案（zh-CN / en）
│   └── router/              # Vue Router 路由配置 + 鉴权守卫

```

## 关键约束(必须遵守)

### 隐私与安全
- **禁止**默认配置下发送业务数据到外部
- 日志仅记录元信息(表名/行数/状态),不记录字段值
- 外部服务调用必须:可配置开关 + 明确风险标注 + 默认关闭

### 回滚机制
- 仅支持纯INSERT场景
- 插入时记录undo_row(job_id, seq, table_name, pk_json)
- 撤销时按seq DESC逆序DELETE
- 必须在事务内同时写数据+undo_row

### 日志规范
- 运行日志:必须包含模块/级别/时间/任务ID或请求ID/错误码与摘要
- 任务审计:在系统提供对应任务执行能力后,记录用户/环境/连接/表级统计/耗时/操作类型,且不记录字段值
- 安全审计:在系统提供对应安全敏感操作后,记录登录/登出/用户管理/配置变更等事件
- 分阶段最小落地:任一阶段必须至少记录本阶段已实现能力的关键审计事件（如服务启动/停止、配置加载变更、迁移执行与失败）

## 开发指南

**适合AI完成**
- 扩展数据库类型/分布支持
- 优化前端UI组件与表单校验
- 增强Schema扫描逻辑
- 审计日志的过滤/分页/导出

**需要人工评审**
- 引入外部API/云服务
- 修改任务执行/回滚流程
- 涉及TRUNCATE/DELETE的默认行为

**代码规范**
- Go:使用context,错误包装,禁止fmt.Println
- Vue3:Composition API,逻辑抽离到store/service,yup校验

## 功能亮点

- Schema自动扫描与语义推断(email/phone/amount等)
- 强大生成引擎:类型/分布/正则/约束/异常控制
- 外键约束与引用完整性保持
- 模板与环境解耦,跨环境复用
- 任务执行监控与补偿撤销
- 配置版本化与导入导出
- 国际化支持(i18n)

## 典型流程

1. Admin登录 → 创建环境与连接
2. 扫描Schema → 查看表结构与关系
3. 配置生成规则 → 预览数据
4. 执行任务 → 监控进度
5. 保存为模板 → 跨环境复用
6. 必要时撤销任务 → 补偿删除

## 文档引用

1. 功能需求请参见: `.specify/memory/functional_requirements.md`
2. 非功能需求请参见: `.specify/memory/non_functional_requirements.md`
3. 隐私与安全需求请参见: `.specify/memory/security_requirement.md`
4. 数据生成方案请参见: `docs/data-generation-engine.md`
5. 数据回滚方案请参见: `docs/rollback-solution.md`
6. UI 框架请参见：`docs/ui-skeleton/skeleton_agreement.md`