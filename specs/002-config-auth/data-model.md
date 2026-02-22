# 数据模型: 配置库与认证

**功能分支**: `002-config-auth`  
**阶段 1 输出** | 实体、字段、关系与校验规则，供迁移与 API 实现使用。

---

## 1. 实体概览

| 实体               | 说明 |
|--------------------|------|
| User               | 可登录身份；本阶段仅内置 Admin，含账号、密码哈希、与会话关联 |
| Session            | 会话；关联 User，有过期时间 |
| Environment        | 环境；名称全局唯一，为一组 Connection 的归属 |
| Connection         | 数据源连接；归属某一 Environment，含主机、端口、账号、凭证密文等 |
| security_audit_log | 安全审计日志；记录登录/登出、环境与连接 CRUD、配置库切换与迁移 |

---

## 2. User

| 字段       | 类型     | 约束       | 说明 |
|------------|----------|------------|------|
| id         | 主键     | 自增或 UUID | 唯一标识 |
| username   | 字符串   | 非空、唯一 | 登录账号 |
| password_hash | 字符串 | 非空       | bcrypt 哈希，不存明文 |
| role       | 字符串   | 非空       | 本阶段固定为 "admin" |
| created_at | 时间     | 非空       | 创建时间 |
| updated_at | 时间     | 非空       | 更新时间 |

**验证规则**:
- 登录时：凭证校验；连续失败达阈值后限流，不校验密码直接拒绝。

---

## 3. Session

| 字段       | 类型     | 约束       | 说明 |
|------------|----------|------------|------|
| id         | 主键     | 唯一 token | 会话 ID（如 UUID），发给客户端 |
| user_id    | 外键     | → User.id  | 所属用户 |
| expires_at | 时间     | 非空       | 过期时间；默认创建时间 + 8 小时 |
| created_at | 时间     | 非空       | 创建时间 |

**验证规则**:
- 会话过期时间可配置，默认 8 小时。
- 请求鉴权时：若 Session 不存在或已过期，视为未登录。

---

## 4. Environment

| 字段       | 类型     | 约束       | 说明 |
|------------|----------|------------|------|
| id         | 主键     | 自增或 UUID | 唯一标识 |
| name       | 字符串   | 非空、全局唯一 | 环境名称 |
| created_at | 时间     | 非空       | 创建时间 |
| updated_at | 时间     | 非空       | 更新时间 |

**验证规则**:
- 创建/更新时：name 不得与已有环境重名（全局唯一）。

**关系**:
- 一对多 Connection（一个 Environment 下多条 Connection）。删除 Environment 时级联删除其下全部 Connection。

---

## 5. Connection

| 字段          | 类型     | 约束       | 说明 |
|---------------|----------|------------|------|
| id            | 主键     | 自增或 UUID | 唯一标识 |
| environment_id| 外键     | → Environment.id | 所属环境 |
| name          | 字符串   | 非空       | 连接显示名（可环境内唯一） |
| driver        | 字符串   | 非空       | 如 mysql, postgres, sqlserver, oracle |
| host          | 字符串   | 非空       | 主机 |
| port          | 整数     | 1–65535    | 端口 |
| username      | 字符串   | 非空       | 数据库账号 |
| password_enc  | 字符串   | 非空       | 加密后的密码（不可逆或对称加密+密钥管理） |
| database      | 字符串   | 可选       | 数据库名/服务名 |
| created_at    | 时间     | 非空       | 创建时间 |
| updated_at    | 时间     | 非空       | 更新时间 |

**验证规则**:
- 必填项：name, driver, host, port, username, password_enc（或密码在提交时加密后存）。
- 测试连接时：使用当前表单/请求中的连接信息尝试连通，不暴露明文密码到响应。

**关系**:
- 多对一 Environment。

---

## 6. security_audit_log

| 字段       | 类型     | 约束       | 说明 |
|------------|----------|------------|------|
| id         | 主键     | 自增或 UUID | 唯一标识 |
| event_type | 字符串   | 非空       | 见下表 |
| module     | 字符串   | 非空       | 如 auth, environments, connections, dbstore |
| result     | 字符串   | 非空       | success / failed |
| error_code | 字符串   | 可选       | 失败时机器可读错误码 |
| message    | 字符串   | 可选       | 简短摘要，不包含敏感字段值 |
| user_id    | 外键/空  | 可选       | 若可识别则记录，登录失败可为空 |
| request_id | 字符串   | 可选       | 请求追踪 |
| created_at | 时间     | 非空       | 事件时间（UTC） |

**event_type 枚举（扩展 audit.EventType）**:
- `LOGIN_SUCCESS`, `LOGIN_FAILED`, `LOGOUT`
- `ENVIRONMENT_CREATE`, `ENVIRONMENT_UPDATE`, `ENVIRONMENT_DELETE`
- `CONNECTION_CREATE`, `CONNECTION_UPDATE`, `CONNECTION_DELETE`
- `CONFIG_STORE_SWITCH`, `CONFIG_STORE_MIGRATION_START`, `CONFIG_STORE_MIGRATION_SUCCESS`, `CONFIG_STORE_MIGRATION_FAILED`

---

## 7. 配置库迁移与“来源”区分

- **迁移时**：在 Connection/Environment 上增加可选字段，例如 `migrated_at`（迁移写入时间）或 `source`（`"migrated"` | `"local"`），以便列表/查询中区分“本次迁移”与“目标端原有”。
- **合并策略**：目标端已有数据保留；迁移数据插入并打标；不静默覆盖。

---

## 8. 状态与行为摘要

- **User**：无复杂状态机；仅登录/登出与限流。
- **Session**：创建（登录成功）→ 使用 → 过期或登出删除。
- **Environment / Connection**：标准 CRUD；删除为硬删除，不从存储恢复。删除环境时级联删除其下全部连接。
- **security_audit_log**：仅追加，不修改不删除。

---

## 9. 与现有代码的对应

- `internal/auth`：User、Session、登录/登出、限流、密码 bcrypt。
- `internal/environments`：Environment CRUD。
- `internal/connections`：Connection CRUD、测试连接、密码加密存储。
- `internal/dbstore`：多后端抽象、迁移脚本、配置库切换与迁移流程。
- `internal/pkg/audit`：扩展 EventType，新增持久化 Recorder 写 `security_audit_log`。
