# LoomiDBX 阶段开发计划

> **参考文档**：
> - 数据生成引擎需求：`docs/data-generation-engine.md` (G2.1-G2.20)
> - 回滚机制方案：`docs/rollback-solution.md` (Saga模式/补偿事务)
> - 功能需求：`.specify/memory/functional_requirements.md`
> - 项目章程：`.specify/memory/constitution.md`

---

## Stage 1: 工程骨架 (2天)

**任务内容**：
- 创建标准 Go + Vue3 工程结构（按 `project.md` 代码结构）
- 后端 Gin API 框架 + 前端 Vite 开发模式
- 配置库抽象层（`internal/dbstore`）+ SQLite3 初始化
- 基础依赖安装（Gorm/gin/go-i18n/sqlx）+ Makefile
- 统一 logger（`internal/pkg/logger`，禁止 fmt.Println）
- 错误码体系（`internal/pkg/errcode`）

**里程碑**：`make dev` 一键启动，前后端分离正常访问，基础日志/错误处理可用

**验收标准**：
- ✅ 前后端可独立启动，API 连通性正常
- ✅ 配置库 SQLite3 可初始化，迁移框架就绪
- ✅ Logger 统一输出格式（模块/级别/时间/请求ID）

**风险**：依赖冲突，开发环境配置复杂  
**缓解**：使用标准版本锁定（go.mod/pnpm-lock.yaml），提供 Docker Compose 开发环境

**依赖**：无

---

## Stage 2: 配置库 + 认证 (3天)

**任务内容**：
- 用户表（User）+ 内置 Admin 账号初始化
- JWT/Session 登录鉴权（`internal/auth`）
- 密码加密存储（`internal/pkg/crypto`）
- 配置库切换支持（SQLite3/MySQL/PostgreSQL/SQLServer/Oracle）
- 环境（Environment）基本 CRUD（`internal/environments`）
- 连接（Connection）基本 CRUD（`internal/connections`）
- 连接测试功能（Test Connection）
- 前端登录页 + 基础路由守卫

**里程碑**：Admin 登录 → 创建环境 → 添加连接 → 连接测试成功 → 配置库切换成功

**验收标准**：
- ✅ Admin 账号可登录，Session 保持
- ✅ 环境/连接 CRUD 正常，密码加密存储
- ✅ 连接测试可验证 MySQL/PostgreSQL/SQLServer/Oracle 连通性
- ✅ 配置库可在 SQLite3/MySQL 间切换，数据迁移正常

**风险**：密码加密算法选择，数据库迁移失败  
**缓解**：使用 bcrypt，迁移脚本版本化，提供回滚机制

**依赖**：Stage 1

---

## Stage 3: Schema 扫描 + 基础数据生成 (8天)

**任务内容**：

### 3.1 Schema 扫描（3天）
- Schema 扫描引擎（`internal/schema`）
  - 表/字段/类型/约束扫描（主键/外键/唯一/非空/默认值）
  - 表间关系识别（外键关系、一对多、多对多中间表）
  - 语义推断（email/phone/name/address/id_number/amount/timestamp）
  - 多数据库适配（MySQL/PostgreSQL 优先, 确保无误后再适配 SQLServer/Oracle）
- 前端 Schema 浏览器基础页面（`frontend/src/pages/SchemaBrowser`）

### 3.2 基础类型生成器（4天）
- 数据生成引擎框架（`internal/generator`）
- **基础数据类型支持（G2.1）**：
  - 数值：整数（有/无符号）、浮点数、定点小数
  - 字符串：定长/变长、文本
  - 布尔类型
  - 日期/时间：日期、时间、日期时间（带/不带时区）
  - 数组类型（PostgreSQL array）
  - 枚举（enum）
  - IP 地址（IPv4/IPv6）
  - UUID
  - bit/bit varying
- **正则表达式生成（G2.2）**：订单号、业务编码等格式
- **SQL 函数支持（G2.3）**：NOW()、CURRENT_TIMESTAMP、UUID()、RANDOM()
- 单表批量 INSERT（分批写入，可配置批次大小）
- 自增主键处理（RETURN_GENERATED_KEYS）

### 3.3 生成预览（1天）
- Dry-Run 模式（仅生成不写入）
- 前端生成预览页面（`frontend/src/pages/Generation`）
- 连接测试 + 生成预览集成

**里程碑**：连接 MySQL → 扫描 Schema → 配置规则 → 预览数据 → 生成 1000 行数据成功写入

**验收标准**：
- ✅ Schema 扫描可识别表结构、主键、外键、约束
- ✅ 语义推断准确率 >80%（email/phone/amount 等）
- ✅ 所有基础类型可成功生成并通过数据库类型校验
- ✅ 正则表达式生成符合约束
- ✅ SQL 函数正确执行
- ✅ 单表批量 INSERT 成功，自增主键可获取

**风险**：数据库类型兼容性，自增主键处理，正则性能  
**缓解**：针对 MySQL/PostgreSQL 充分测试，正则复杂度限制，提供性能警告。针对 SQLServer/Oracle 简单测试

**依赖**：Stage 2

**对应需求**：G2.1, G2.2, G2.3

---

## Stage 4: 高级生成引擎 (12天)

**任务内容**：

### 4.1 概率分布（3天）
- **基础概率分布（G2.5）**：
  - 均匀分布
  - 正态分布（可配置均值/标准差）
  - 伯努利/二项分布
  - 泊松分布
- **条件分布/相关性（G2.7）**：
  - 条件字段 → 目标字段的条件分布配置
  - 示例：gender → height，country → salary

### 4.2 表达式引擎（3天）
- **简单表达式引擎（G2.4）**：
  - 基本算术运算（+ - * /）
  - 条件表达式（IF/CASE WHEN）
  - 访问本行其他字段值
  - 字段依赖顺序检测
- **跨字段约束（G2.9）**：
  - start_time < end_time
  - age >= 18
  - discount_price <= origin_price
  - 约束违反重生成机制

### 4.3 数据集与语义（3天）
- **自定义数据集（G2.13）**：上传值列表，采样方式（均匀/权重）
- **内置公共数据集（G2.14）**：
  - 国家/城市名称（按国家分组）
  - 公司/企业名称
  - 金融工具名称
  - 常见医疗产品名称（抽象级别）
- **Locale 支持（G2.17）**：zh-CN、en-US，姓名/地址格式差异

### 4.4 异常控制（2天）
- **缺失与异常比例（G2.15）**：
  - NULL 比例配置
  - 格式错误比例（邮箱缺少@等）
  - 异常值比例（极大/极小/负数）
- **脏数据模式（G2.16）**：
  - 名称多余空格/错别字
  - 地址字段顺序混乱
  - 电话号位数不一致

### 4.5 业务规则（1天）
- **状态机约束（G2.10）**：简单状态流转（created → paid → shipped → completed）
- 状态比例控制

**里程碑**：复杂业务规则生成，100% 约束满足率，多分布/表达式/数据集可用

**验收标准**：
- ✅ 概率分布抽样统计符合配置参数（允许误差）
- ✅ 表达式引擎正确执行，依赖顺序检测有效
- ✅ 跨字段约束满足率接近 100%
- ✅ 数据集生成符合语义（城市/公司名等）
- ✅ Locale 切换呈现明显地域差异
- ✅ 异常比例配置生效，脏数据模式可生成

**风险**：约束求解性能，表达式解析错误，分布计算精度  
**缓解**：约束重试上限，表达式语法验证，分布参数范围检查

**依赖**：Stage 3

**对应需求**：G2.4, G2.5, G2.7, G2.9, G2.10, G2.13, G2.14, G2.15, G2.16, G2.17

---

## Stage 5: 多表关系 + 回滚机制（Saga模式）(10天)

**任务内容**：

### 5.1 多表关系与引用完整性（3天）
- **外键驱动生成（G2.8）**：
  - 外键拓扑排序（先主表后子表）
  - 子表从主表主键集采样
  - 支持手动指定外键关系（数据库未显式定义时）
- 多表批量生成（按拓扑顺序）
- 引用完整性验证

### 5.2 回滚机制 - Saga模式实现（5天）
- **undo_job/undo_row 表结构设计**（`internal/undo`）：
  - `undo_job(job_id, status, created_at, cancel_requested_at, ...)`
  - `undo_row(job_id, seq, target_db_conn_id, table_name, pk_json, state, last_error, created_at, ...)`
- **正向写入流程（补偿事务准备）**：
  - INSERT 后获取主键（自增/UUID/复合键）
  - 在同一事务内写入 `undo_row`（job_id/seq/table_name/pk_json/state=DONE）
  - seq 生成顺序与插入顺序一致（先父后子）
  - 分批 COMMIT（先写 undo_row 再提交目标库，缩小窗口）
- **撤销流程（补偿删除）**：
  - 将 `undo_job.status` 置为 `CANCEL_REQUESTED`
  - 按 `seq DESC` 逆序读取 `undo_row`
  - 逐条执行 `DELETE FROM {table_name} WHERE (pk 条件)`
  - 成功：`state=COMPENSATED`，失败：记录 `last_error`，支持重试
- 部分补偿失败处理（记录失败行，支持人工干预）

### 5.3 任务执行与监控（2天）
- 任务执行调度（`internal/tasks`）
- 任务状态管理（pending/running/completed/failed/cancelled）
- 进度跟踪（表级/行级统计）
- 前端任务列表 + 执行详情页面（`frontend/src/pages/Tasks`）
- 撤销操作 UI

**里程碑**：多表生成（外键关系）→ 完整撤销 → 数据恢复正常 → 部分补偿失败可重试

**验收标准**：
- ✅ 多表生成按拓扑顺序，外键约束不失败
- ✅ 每行 INSERT 后正确记录 undo_row，seq 顺序正确
- ✅ 撤销按 seq DESC 逆序执行，数据完全恢复
- ✅ 部分补偿失败可重试，失败行可人工处理
- ✅ 任务进度实时更新，撤销操作可监控

**风险**：跨库一致性，撤销顺序错误，事务窗口期数据丢失  
**缓解**：严格事务顺序（先 undo_row 再提交），seq 严格递增，补偿失败告警

**依赖**：Stage 4

**对应需求**：G2.8, 回滚方案文档全部要求

---

## Stage 6: Web UI + 模板管理 (8天)

**任务内容**：

### 6.1 Schema 浏览器增强（2天）
- 完整 Schema 浏览器（表/字段/类型/约束展示）
- 关系可视化（外键关系图）
- 语义标签展示（email/phone/amount 等）

### 6.2 生成配置与预览（2天）
- 规则配置页面（字段级规则选择）
- 生成预览（Dry-Run 模式）
- 分布/表达式/数据集配置 UI
- 异常比例配置

### 6.3 模板管理（2天）
- **配置模板与快照（G2.19）**：
  - 模板 CRUD（`internal/templates`）
  - 模板版本记录
  - 配置导入/导出（JSON/YAML）
  - 模板跨环境复用
- 前端模板管理页面（`frontend/src/pages/Templates`）

### 6.4 任务监控与审计（1天）
- 任务列表 + 实时进度展示
- 任务详情（统计/错误/撤销状态）
- 任务审计日志基础展示（`frontend/src/pages/Audit`）

### 6.5 UI 完善（1天）
- 响应式设计（PrimeVue + TailwindCSS）
- 国际化（i18n）基础支持（zh-CN/en）
- 用户管理页面（Admin，`frontend/src/pages/Users`）
- 系统设置页面（`frontend/src/pages/Settings`）

**里程碑**：端到端 Web 流程（登录 → 扫描 → 配置 → 执行 → 撤销）完整可用，模板可导入导出

**验收标准**：
- ✅ Schema 浏览器可展示表结构、关系图、语义标签
- ✅ 规则配置页面支持所有生成器类型
- ✅ 模板可保存/加载/导入/导出，跨环境复用正常
- ✅ 任务监控实时更新，撤销操作可执行
- ✅ UI 响应式，i18n 切换正常

**风险**：UI/UX 一致性，前端性能，关系图渲染性能  
**缓解**：使用 PrimeVue 组件库保证一致性，大数据量虚拟滚动，关系图节点限制

**依赖**：Stage 5

**对应需求**：G2.19，功能需求中的 UI 要求

---

## Stage 7: 审计日志 + 测试 + 优化 (12天)

**任务内容**：

### 7.1 审计日志完善（2天）
- **运行日志**（`internal/pkg/logger`）：
  - 模块/级别/时间/任务ID/请求ID/错误码/摘要
  - 不记录字段值或 SQL 返回内容
- **任务审计日志**（`internal/audit`）：
  - `task_audit_log` 表：用户/环境/连接/表级统计/耗时/操作类型
  - 不记录字段值
- **安全审计日志**：
  - `security_audit_log` 表：登录/登出/用户管理/配置变更
- 前端审计日志页面（过滤/分页/导出）

### 7.2 可复现性（1天）
- **随机种子控制（G2.18）**：任务级 seed 配置，相同配置+seed → 相同结果
- Seed 配置 UI

### 7.3 性能优化（2天）
- **规模与性能控制（G2.20）**：
  - 按行数/倍数/数据量（MB/GB）指定规模
  - 分批生成与写入（批大小可配置）
  - 并发度配置（线程/连接数）
- 性能测试（百万行级）
- 性能瓶颈优化

### 7.4 测试（5天）
- **说明**：单元测试随各阶段完成（见章程「测试优先」原则）；本阶段不单独做单元测试。
- 集成测试（数据库连接/生成/回滚全流程）
- E2E 测试（端到端 Web 流程）
- 边界 case 与回归测试（异常比例/约束违反/撤销失败等）

### 7.5 CLI + 文档（2天）
- CLI 接口（`cmd/cli`）：CI/CD 集成
- REST API 文档完善
- 用户文档（快速开始/典型流程）
- Docker 部署配置

**里程碑**：v1.0.0 生产就绪发布，审计日志完整，测试覆盖充分，性能达标

**验收标准**：
- ✅ 运行日志/任务审计/安全审计完整记录，无敏感信息泄露
- ✅ Seed 控制可复现生成结果
- ✅ 百万行级生成在可接受时间内完成（<30分钟）
- ✅ 集成测试与 E2E 测试全流程覆盖，边界与回归用例通过
- ✅ CLI 可集成到 CI/CD，文档完整

**风险**：遗漏边界 case，性能瓶颈，审计日志性能影响  
**缓解**：充分测试用例设计，性能 profiling，审计日志异步写入

**依赖**：Stage 6

**对应需求**：G2.18, G2.20，审计日志要求，非功能需求

---

## 阶段依赖关系图

```
Stage 1 (工程骨架)
    ↓
Stage 2 (配置库+认证)
    ↓
Stage 3 (Schema+基础生成)
    ↓
Stage 4 (高级生成引擎)
    ↓
Stage 5 (多表+回滚)
    ↓
Stage 6 (Web UI+模板)
    ↓
Stage 7 (审计+测试+优化)
```

**并行机会**：
- Stage 6 的部分前端工作可与 Stage 5 后端并行（Schema 浏览器、规则配置 UI）
- Stage 7 的测试工作可与 Stage 6 UI 完善并行

---

## 总计与建议

**总计**：55 天，**约 8 周开发周期**（考虑缓冲）

**关键里程碑检查点**：
- ✅ Stage 3 结束：基础生成可用，单表数据可写入
- ✅ Stage 5 结束：多表+回滚完整可用，核心功能就绪
- ✅ Stage 7 结束：生产就绪，可发布 v1.0.0

**测试策略**：单元测试随各阶段完成（见章程 VI. 测试优先）；Stage 7 仅做集成/E2E/回归测试，不集中补写单元测试。

**风险缓解建议**：
1. **Stage 3/5 安排额外 Buffer**（各 +1-2 天）：数据生成和回滚是核心难点
2. **每个阶段结束完成该阶段单元测试 + Demo 评审**：确保质量不累积
3. **Stage 4 可拆分**：先实现核心分布/表达式，数据集和异常控制可延后
4. **AI 辅助生成（G2.11-G2.12）延后**：v1.1+ 实现，需明确隐私合规方案

**可选功能延后（v1.1+）**：
- G2.6：从真实数据估计分布
- G2.11-G2.12：AI 文本生成（需隐私合规方案）
- 复杂状态机约束扩展
- 更多数据库类型支持（SQL Server/Oracle）

**与章程一致性检查**：
- ✅ 隐私与安全：默认零出网，日志脱敏（Stage 7 审计日志）
- ✅ 回滚机制：Saga 模式完整实现（Stage 5）
- ✅ 代码质量：Go/Vue3 规范（全程）
- ✅ 可扩展性：配置/插件化（Stage 4/6 模板管理）