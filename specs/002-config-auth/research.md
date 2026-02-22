# 研究纪要: 配置库与认证

**功能分支**: `002-config-auth`  
**阶段 0 输出** | 用于解决技术选型与最佳实践，支撑 data-model 与 contracts。

---

## 1. 会话实现：服务端 Session vs JWT

**Decision**: 采用**服务端 Session**（Session ID 存于 Cookie 或 Authorization 头），会话数据存于配置库或进程内缓存。

**Rationale**:
- 规范允许“会话在服务端或客户端安全保持，具体实现不限”。
- 服务端 Session 便于即时失效（登出、改密、限流后 revoke），且不暴露敏感信息给前端。
- 单实例部署下，存于配置库的 session 表即可；后续若多实例可引入 Redis 等（当前阶段不考虑多实例）。

**Alternatives considered**:
- JWT：无状态、易水平扩展，但登出/限流需黑名单或短 TTL，本阶段优先实现简单、可撤销的会话，故不首选。
- 纯 Cookie 存敏感信息：不安全，不采纳。

---

## 2. 密码存储与校验

**Decision**: 使用 **bcrypt** 存储密码哈希；校验时 `bcrypt.CompareHashAndPassword`，不存储明文。

**Rationale**:
- 章程与 stage.md 明确要求“不可逆加密或等效安全方式”“使用 bcrypt”。
- Go 标准库 `golang.org/x/crypto/bcrypt` 已满足需求，cost 可配置（建议 10–12）。

**Alternatives considered**:
- scrypt/argon2：更抗 GPU，但 bcrypt 已足够且项目已约定，本阶段不引入额外依赖。

---

## 3. 登录失败限流

**Decision**: **按账号限流**：同一账号在配置时间窗（如 5 分钟）内连续失败达到阈值（如 5 次）后，禁止该账号再次尝试登录，并返回明确提示；阈值与时间窗可配置。

**Rationale**:
- 规范要求“5 次失败后 5 分钟内禁止该账号再次尝试”。
- 单实例下使用**进程内**结构（如 map[username]struct{ count, until }）即可；重启后清零可接受，本阶段不持久化限流状态。

**Alternatives considered**:
- 持久化到 DB：可做，本阶段从简，后续若多实例再迁到 Redis/DB（当前阶段不考虑多实例）。

---

## 4. 安全审计日志持久化

**Decision**: 扩展 `audit.EventType`，新增登录成功/失败、环境与连接 CRUD、配置库切换与迁移等事件类型；新增**持久化 Recorder**，将安全类事件写入配置库表 `security_audit_log`；生命周期类事件（服务启动/停止、迁移等）可继续使用现有 MemoryRecorder 或一并写入 DB。

**Rationale**:
- 规范要求“关键操作须写入审计日志，便于事后追溯与合规”；“可仅存储、不要求界面查询”。
- 现有 `internal/pkg/audit` 已有 `Event` 与 `Recorder` 抽象，仅需扩展事件类型并实现 DB 持久化。

**Alternatives considered**:
- 仅内存：重启丢失，不符合“事后追溯”；故至少安全审计落库。

---

## 5. 配置库切换与迁移策略

**Decision**: 
- **切换**：通过配置（环境变量/配置文件）指定当前使用的存储类型与连接串；应用启动时根据配置连接对应后端。
- **迁移**：提供明确“迁移”流程：选择目标后端 → 选择“是否迁移数据” → 若迁移，则从当前库读取环境/连接等数据，写入目标库（合并策略：目标端已有数据保留，迁移数据插入并打标“来源=迁移”，列表可区分）；切换完成后新请求走新后端。

**Rationale**:
- 规范要求“可切换且数据可迁移”“合并并可区分来源”。
- 实现上：当前存储抽象为 `dbstore.Store` 接口，不同驱动（SQLite/MySQL/…）实现同一接口；迁移时用两个 Store 实例，读源写目标，并写入 `migrated_at` 或 `source` 字段以便区分。

**Alternatives considered**:
- 静默覆盖目标端：与规范“不做静默覆盖”冲突，不采纳。

---

## 6. 前端 UI 与路由

**Decision**: 严格参照 **`docs/ui-skeleton`**：登录页使用 `AuthLayout`，主功能使用 `AppLayout`；路由通过 `meta.requiresAuth` 驱动守卫；登录/环境/连接页面组件与 PrimeVue 选型按 `components.md`、`router.md`、`navigator.md` 执行。

**Rationale**:
- 用户明确要求“如果涉及到 UI 设计，可以参考 UI 框架方案 @docs/ui-skeleton”。
- 骨架已定义登录、环境列表、连接列表、表单弹窗、测试连接状态机与 Toast 约定，本阶段实现与之一致即可。

**Alternatives considered**:
- 自建布局与组件：与项目约定不一致，不采纳。

---

## 7. 连接测试超时与错误暴露

**Decision**: 连接测试设置**合理超时**（如 10 秒）；失败时返回**可理解的错误类型**（如连接被拒绝、认证失败、超时），**不**在响应中暴露明文密码或完整连接串。

**Rationale**:
- 规范要求“10 秒内返回失败并给出可理解的提示”“不暴露敏感信息”。
- 实现上：使用 `context.WithTimeout` 控制 dial/ ping；错误信息仅包含类型与简短 message，不含 host/port 以外的敏感字段。

---

## 总结

| 主题           | 选择                     |
|----------------|--------------------------|
| 会话           | 服务端 Session，存配置库 |
| 密码           | bcrypt                   |
| 登录限流       | 进程内按账号限流，可配置 |
| 安全审计       | 扩展 EventType + DB 持久化 |
| 配置库切换/迁移| 配置驱动 + 迁移流程合并可区分来源 |
| 前端           | 遵循 docs/ui-skeleton   |
| 连接测试       | 10s 超时，错误信息脱敏   |

以上决策无未解决的 NEEDS CLARIFICATION，可进入阶段 1 设计与合同输出。
