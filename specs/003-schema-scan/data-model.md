# 数据模型设计: Schema 扫描与浏览

> 目标: 定义统一的 Schema 抽象模型和扫描任务模型, 作为后端实现与 API 契约的基础。

## 1. 核心实体概览

- **DataSourceConnectionRef**: 已配置的数据源连接引用(引用现有配置域中的连接, 不在此功能中新增结构)。  
- **SchemaScanJob**: 一次 Schema 扫描任务, 负责从外部数据库拉取元数据并生成规范化快照。  
- **SchemaSnapshot**: 某数据源在某次扫描生成的完整 Schema 快照(缓存结果), 与连接一对一地保留「最新版本」。  
- **Table**: 目标数据库中的可写表(本阶段仅关心可写表), 属于某个 `SchemaSnapshot`。  
- **Column**: 表中的列, 包含名称、数据类型、约束(含是否自增)等。  
- **Constraint**: 仅用于**多列主键**与**多列唯一约束**的表述; 单列主键/唯一/非空/默认值均在 Column 上表述, 外键由 Relationship 表述。  
- **Relationship**: 表与表之间的引用关系, 来源可为**自动识别(外键)**或**用户手动指定**, 二者在系统中一视同仁。

下文中的模型为**逻辑模型**, 具体持久化结构可在实现时根据配置库选型(SQLite3 等)做适配。

---

## 2. Schema 扫描任务模型 (`SchemaScanJob`)

- **字段**  
  - `id: ULID` — 扫描任务唯一标识。  
  - `connection_id: string` — 引用已有的数据源连接配置主键(不包含凭据明文)。  
  - `datasource_type: enum` — 数据源类型, 枚举: `mysql | postgres | sqlserver | oracle`。  
  - `requested_by: string` — 触发扫描的用户标识。  
  - `requested_at: datetime` — 任务创建时间。  
  - `started_at: datetime?` — 实际开始时间。  
  - `completed_at: datetime?` — 完成时间。  
  - `status: enum` — `pending | running | succeeded | failed | cancelled`。  
  - `mode: enum` — `full`(全量扫描) 或 `filtered`(按库/schema/前缀过滤)。  
  - `filter: jsonb?` — 过滤条件, 例如 `{ "schemas": ["public"], "table_prefix": "user_" }`。  
  - `tables_scanned: int` — 已扫描表数量(完成后为总数)。  
  - `columns_scanned: int` — 已扫描列数量。  
  - `error_code: string?` — 统一错误码, 如 `CONNECTION_FAILED`, `TIMEOUT`, `PERMISSION_DENIED`。  
  - `error_message: string?` — 错误摘要(不含敏感信息)。  
  - `snapshot_id: ULID?` — 成功时指向生成的 `SchemaSnapshot`。

- **状态机(简要)**  
  - `pending → running → succeeded`  
  - `pending → running → failed`  
  - `pending → cancelled` 或 `running → cancelled`  
  - 取消/超时由上层 context 控制, 对应 `status = cancelled` 或 `failed` + `error_code = TIMEOUT`。

---

## 3. Schema 快照模型 (`SchemaSnapshot`)

- **字段**  
  - `id: ULID` — 快照唯一标识。  
  - `connection_id: string` — 关联的数据源连接。  
  - `datasource_type: enum` — 数据源类型。  
  - `scan_job_id: ULID` — 生成该快照的扫描任务 ID。  
  - `created_at: datetime` — 快照创建时间。  
  - `schema_version: string?` — 可选, 从数据库获取的 Schema 版本信息/描述。  
  - `tables_count: int` — 表数量。  
  - `columns_count: int` — 列数量。  
  - `has_relationships: bool` — 是否检测到至少一条表间关系。  
  - `raw_metadata: jsonb?` — 可选, 存储**快照或表级别**的、未在 Table/Column 中归一化的原始元数据, 仅用于调试或「原始信息」展示。例如: MySQL 的 `table_comment`、`engine`、`table_collation`, 或 Oracle 的 `tablespace_name`、`logging`; 各库信息架构中列上的 `extra`(如 `on update CURRENT_TIMESTAMP`)等。**注意**: 列的原生数据类型已在 `Column.native_type` 中表达, 此处不重复存「原生数据类型名」; 若实现中不需要调试面板可省略该字段。  

- **关系**  
  - `SchemaSnapshot` 1 - N `Table`  
  - `SchemaSnapshot` 1 - N `Relationship`

- **连接与快照的约束**  
  - 每个 `connection_id` 在同一时间仅保留一条「最新」快照(可通过唯一索引 `unique(connection_id)` + 覆盖更新实现)。  
  - 历史快照如需保留, 将在未来版本中引入单独的保留策略, 本阶段默认覆盖。

---

## 4. 表与列模型 (`Table`, `Column`)

### 4.1 `Table`

- **字段**  
  - `id: ULID` — 内部表标识。  
  - `snapshot_id: ULID` — 所属的快照。  
  - `schema_name: string?` — 所属 schema/库名(如 `public`, `dbo`)。  
  - `table_name: string` — 表名。  
  - `row_estimate: int64?` — 可选, 从统计信息推断的行数估计(如可用)。  
  - `comment: string?` — 表注释(如可用, 注意不在日志中记录)。  

- **说明**  
  - 本阶段仅处理**用户业务表**(可写 base table), 明确排除视图和系统/内部 schema 中的对象(如 `information_schema`, `pg_catalog` 等), 因此不设 `table_type` 字段。  
  - 多列主键/多列唯一约束通过 `Constraint` 关联; 表关系通过 `Relationship` 关联。

### 4.2 `Column`

- **字段**  
  - `id: ULID` — 内部列标识。  
  - `table_id: ULID` — 所属表。  
  - `column_name: string` — 列名。  
  - `ordinal_position: int` — 列在表中的序号。  
  - `data_type: string` — 归一化数据类型(如 `integer`, `varchar`, `timestamp` 等)。  
  - `native_type: string` — 数据库原生类型(如 `NUMBER(10,2)`, `NVARCHAR(255)`), 用于展示与调试。  
  - `is_nullable: bool` — 是否允许 NULL。  
  - `is_primary_key: bool` — 是否主键列。  
  - `pk_constraint_id: ULID?` — 若为 null 且 `is_primary_key=true` 表示单列主键, 无需查 Constraint; 若非 null 表示参与多列主键, 对应 `Constraint.id`。  
  - `is_unique: bool` — 是否参与唯一约束。  
  - `unique_constraint_id: ULID?` — **若为 null 且 `is_unique=true`**, 表示**单列唯一**, 无对应 `Constraint` 记录, **无需查询 Constraint**; **若非 null**, 表示该列参与一条**多列唯一**约束, 对应 `Constraint.id`, 仅在需要「列顺序/同组列」时再查该条 Constraint。  
  - `is_auto_increment: bool` — 是否为自增列(IDENTITY/AUTO_INCREMENT 等), 对数据生成时的主键/外键策略有重要意义。  
  - `default_value: string?` — 默认值表达式(原样存储, 不解析具体含义)。  
  - `comment: string?` — 列注释(如可用, 不在日志中记录)。  

- **说明**  
  - **单列 vs 多列判断(不依赖 Constraint 查询)**:  
    - 主键: `is_primary_key=true` 且 `pk_constraint_id==null` → 单列主键; `pk_constraint_id` 非空 → 多列主键中的一列, 需时再按 id 查 Constraint。  
    - 唯一: `is_unique=true` 且 `unique_constraint_id==null` → 单列唯一; `unique_constraint_id` 非空 → 多列唯一中的一列, 需时再按 id 查 Constraint。  
  - 多列主键、多列唯一约束的「列顺序」与分组由 `Constraint` 实体表述; 单列主键/单列唯一不创建任何 `Constraint` 记录。

---

## 5. 约束与关系模型 (`Constraint`, `Relationship`)

### 5.1 `Constraint`(仅多列主键/多列唯一)

- **设计结论**: 单列主键、单列唯一、非空、默认值已在 `Column` 中充分表述; 外键由 `Relationship` 表述。**仅当存在多列主键或多列唯一约束时**, 才需要本实体记录「哪些列组成该约束及顺序」, 以便数据生成与 UI 正确理解复合键。

- **字段**(仅用于 `type in [primary_key, unique]`)  
  - `id: ULID` — 约束标识。  
  - `table_id: ULID` — 所属表。  
  - `name: string?` — 数据库中的约束名称(如可用)。  
  - `type: enum` — `primary_key | unique`。  
  - `columns: string[]` — 参与该约束的列名列表, **保持顺序**。  

- **说明**  
  - 若表中仅有**单列主键**与**单列唯一**, 则不需要任何 `Constraint` 记录, 仅依赖 `Column.is_primary_key` / `Column.is_unique` 即可, 查询与存储更省。  
  - 对多列主键/多列唯一, 每一参与列的 `Column.is_primary_key` / `Column.is_unique` 均为 true, 具体「哪几列属于同一组」由本实体的 `columns` 列表界定。

### 5.2 `Relationship`

- **字段**  
  - `id: ULID` — 关系标识。  
  - `snapshot_id: ULID` — 所属快照。  
  - `source: enum` — `auto`(扫描时从外键约束自动识别) 或 `user`(用户手动指定)。手动关系与自动识别的关系在系统中一视同仁, 均用于依赖顺序与数据生成。  
  - `from_table_id: ULID` — 源表(外键所在表或逻辑上的「从表」)。  
  - `to_table_id: ULID` — 目标表(被引用表或逻辑上的「主表」)。  
  - `fk_constraint_id: ULID?` — 仅当 `source=auto` 时可能非空, 对应数据库中的外键约束(若实现层有单独存储)。  
  - `from_columns: string[]` — 源表上的列名列表(外键列或用户指定的关联列)。  
  - `to_columns: string[]` — 目标表上的列名列表(被引用主键/唯一键列或用户指定的关联列)。  
  - `via_table_id: ULID?` — 当关系通过中间表建模且满足严格结构条件**或由用户显式标记**时, 可选记录该中间表 ID; 本阶段不基于表名/列名/索引做任何启发式推断。  

- **说明**  
  - 许多表设计不显式定义外键, 而是在应用内隐含关联。系统除保存自动识别的表关系外, **必须提供途径允许用户手动添加/编辑/删除表关系**; 手动与自动关系使用同一套存储与展示逻辑。
  - Schema 扫描阶段仅基于数据库中真实存在的外键生成 `Relationship`; 是否将某表视作“中间表”并设置 `via_table_id`, 要么满足极其严格的结构约束, 要么由用户在后续阶段明确指定, 以避免不可靠的自动猜测。

---

## 6. 视图与派生结构(供前端与 API 使用)

为支持前端的使用场景, 在逻辑模型上定义若干常用的派生视图/投影:

1. **SchemaOverview** — 用于连接级概览:  
   - 输入: `connection_id`  
   - 输出: 表数量、列数量、包含关系的表数量、最近扫描时间、数据源类型等。

2. **TableDetailView** — 用于表详情页:  
   - 输入: `table_id` 或 `(connection_id, schema_name, table_name)`  
   - 输出: 表基础信息、列清单(含数据类型/约束/是否自增)、多列约束列表(若有)、与其它表的关系列表(作为源表/目标表, 含自动与手动关系)。

3. **RelationshipViews** — 用于关系与 ER 图视图:  
   - **RelationshipListView**:  
     - 输入: `connection_id` 或 `snapshot_id`  
     - 输出: 扁平的关系记录列表, 直接映射 `Relationship` 实体, 供表详情页与关系列表使用。  
   - **ERGraphView**:  
     - 输入: `connection_id` 或 `snapshot_id`  
     - 输出: 适配前端 ER 图组件的节点/边结构:  
       - 节点: 表节点, 至少包含 `table_id`, `schema_name`, `table_name`, 可选包含 `row_estimate`、入度/出度等统计字段;  
       - 边: 关系边, 至少包含 `relationship_id`, `from_table_id`, `to_table_id`, `source`, 可选包含 `via_table_id` 等。  
     - 该视图是对 `Table` 与 `Relationship` 的只读投影, 不单独持久化, 供前端如 `v-network-graph` 之类组件直接消费。

以上视图可以在实现时通过 SQL 视图或代码层聚合实现, 不强制要求物理化。  
**说明**: 语义推断不在 Schema 扫描阶段进行, 移至后续「生成模拟数据」阶段再由用户决断, 故不提供 SemanticSummaryView。

---

## 7. 与既有实体的关系与边界

- **数据源连接配置**  
  - 本数据模型仅引用现有的「数据源连接」实体(例如 `connection_id`), 不改变连接配置的存储结构与安全策略。  
  - 所有连接凭据与敏感配置继续由现有配置模块负责, Schema 扫描仅使用抽象连接句柄。

- **任务与审计**  
  - `SchemaScanJob` 可被纳入通用「任务/审计」模型中(若已有), 以便在统一界面查看任务历史;  
  - 审计记录仅引用任务 ID、连接 ID 与结果状态, 不冗余存储表/列/语义推断等细节。

- **后续扩展空间**  
  - 若未来需要支持 Hive/MongoDB 等非关系型数据源, 可以在 `Table`/`Column` 抽象层新增适配, 或在模型上增加 `entity_type` 等扩展字段, 但不改变现有关系型场景的语义。  
  - Schema 历史版本管理可在当前 `SchemaSnapshot` 模型基础上, 引入「保留策略 + 历史标记」字段实现。

