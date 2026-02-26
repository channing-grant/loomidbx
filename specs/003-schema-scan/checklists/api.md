# API 需求质量检查清单: Schema 扫描与浏览

**目的**: 用于审查 Schema 扫描与浏览相关 API / 契约层面的需求质量, 确认 OpenAPI 契约与 `spec.md`/`plan.md`/`tasks.md` 中的说明完整、清晰且自洽, 为后续实现和测试提供可靠依据。  
**创建时间**: 2026-02-25  
**功能**: `specs/003-schema-scan/spec.md`  

**注意**: 此检查清单由 `/speckit.checklist` 命令基于功能上下文和需求生成, 仅用于评估「需求是否写好」而非实现是否正确。  

## 需求完整性

- [x] CHK001 是否在 `spec.md` 与 `contracts/openapi.yaml` 中完整罗列了所有与 Schema 扫描相关的 API 端点, 并与 FR-001～FR-008 一一对应, 不存在需求里有而契约缺失的端点？[Completeness, Spec §FR-001–FR-008, Contracts]
- [x] CHK002 是否为所有扫描任务相关场景(创建任务、列出任务、查看任务详情)在契约中定义了请求/响应结构, 且与 `SchemaScanJob` 模型字段对齐(状态、计数、错误信息等)？[Completeness, Spec §FR-001, DataModel §SchemaScanJob, Contracts]
- [x] CHK003 是否在需求或契约中明确规定了「最新 Schema 快照」获取方式(按 connectionId 或 snapshotId), 包含快照概览与表列表、表详情的全部字段, 避免遗漏后续生成所需的关键信息？[Completeness, Spec §FR-001–FR-003, Contracts]
- [x] CHK004 是否为用户手动维护的表关系(创建/更新/删除)在需求与契约中都定义了必要字段(来源、方向、列列表等), 并与 Relationship 模型保持一致？[Completeness, Spec §FR-003, DataModel §Relationship, Contracts]
- [x] CHK005 是否对多数据库支持(四种 RDBMS)在需求中明确要求相同的 Schema 抽象输出(表/列/约束/关系), 并在契约里体现为统一的响应结构, 而不是隐含在实现里？[Completeness, Spec §FR-005, Plan §多数据库统一抽象]

## 需求清晰度

- [x] CHK006 是否在需求或契约中清晰区分了「扫描任务状态」与「业务错误」(如连接失败、权限不足、超时), 对不同类型的失败是否有明确字段/错误码语义说明？[Clarity, Spec §FR-006, DataModel §SchemaScanJob.errorCode]
- [x] CHK007 是否对「合理时间内结束」「不无限挂起」等表述, 在成功标准或非功能需求中给出了可以量化的时间界限(例如 SC-004 的 30 秒), 并在 API 层约定为超时行为与错误返回而不是含糊处理？[Clarity, Spec §SC-004]
- [x] CHK008 是否明确说明了在空库(无表)或无外键时, 各相关 API(快照、表列表、关系视图、ER 图)的返回结构和占位信息, 避免前端对空/缺失字段作过度猜测？[Clarity, Spec §FR-007–FR-008]
- [x] CHK009 是否在契约或说明中对 `Relationship` 的方向(from_table_id / to_table_id)及 `source`(auto / user) 字段给出了语义解释与使用场景, 以便前端与后续造数逻辑理解一致？[Clarity, DataModel §Relationship, Contracts]
- [x] CHK010 对「仅基于外键识别关系, 不做启发式推断」的要求, 是否在 API 与数据模型的说明中表达清楚(例如不返回推断关系的字段), 避免未来实现时误加入猜测逻辑？[Clarity, Spec §FR-003]

## 验收标准与可测量性

- [x] CHK011 是否建立了从成功标准 SC-001/SC-002/SC-004/SC-005 到具体 API 字段与行为的映射(例如: 扫描完成时间如何在任务/日志中体现, 多数据库正确性如何通过快照比对验证), 以便客观验证需求是否达成？[Acceptance Criteria, Spec §SC-001–SC-005]
- [x] CHK012 是否为错误提示的可理解性(如连接失败、权限不足、超时)定义了可验证的标准, 例如是否需要包含错误类型、建议动作、是否隐藏敏感细节等, 而不是笼统的「可理解」？[Measurability, Spec §FR-006]
- [x] CHK013 是否定义了在支持 500 张表/200 列的规模下, API 的分页/过滤参数(如 limit/offset/schema/search)如何配置, 以便用具体接口组合验证 SC-001 目标？[Acceptance Criteria, Spec §SC-001, Contracts `/schema/snapshots/{snapshotId}/tables`]

## 场景与边界覆盖度

- [x] CHK014 对主路径(成功扫描 + 浏览表/列/关系)以外, 是否在需求中覆盖了异常/恢复场景: 重试扫描、重新扫描覆盖旧快照、多次并发扫描同一连接(409 场景)等, 并在契约中有所体现？[Coverage, Spec §边界情况, Contracts `/schema/scan` 409]
- [x] CHK015 是否定义了在扫描过程中目标库断开或权限变化时, 任务状态、部分结果(表/列/关系)与错误信息的表现, 以避免出现「部分成功」但表达方式不明确的情况？[Coverage, Spec §边界情况] 
- [x] CHK016 是否在需求/契约中覆盖了「用户无权限访问部分库/表」的场景, 明确哪些信息在 API 层需要暴露(如有多少对象被过滤)以及如何避免泄露不该暴露的元数据？[Coverage, Spec §边界情况] 

## 非功能性与约束

- [x] CHK017 是否在需求与契约说明中明确标注 Schema 扫描 API 对目标数据库的只读约束(仅访问信息架构/系统表, 不执行写操作), 并在错误码/文档中禁止约定任何会写入目标库的行为？[Non-Functional, Plan §只读模式]
- [x] CHK018 是否明确说明了日志与审计层面对 Schema API 的记录粒度(连接 ID、数据库类型、表/列数量、耗时、错误码), 同时保证不在任何 API 响应或日志中泄露敏感数据(如行数据或过多结构细节)？[Non-Functional, Plan §日志与审计]
- [x] CHK019 是否对性能相关的参数(分页大小、扫描批次、接口超时时间)在需求或契约中给出可调整/配置的边界, 以支撑不同规模下的性能目标, 而不仅仅在实现层临时决定？[Non-Functional, Spec §SC-001, Plan §性能目标]

## 依赖关系与假设

- [x] CHK020 是否在需求中显式记录了对「数据源连接配置模块」的依赖(连接已创建且连通性已验证), 并在 API 契约或文档中说明扫描接口不负责创建/编辑连接, 仅消费现有配置？[Dependency, Spec §假设与范围]
- [x] CHK021 是否对未来可能支持的其它数据源类型(Hive、MongoDB 等)在需求中明确标注为非本阶段范围, 并约定当前 API 在收到此类类型时的行为(例如返回特定错误码), 避免歧义？[Assumption, Spec §数据源支持目标]

## 歧义与冲突

- [x] CHK022 对「最新 Schema 快照覆盖写入」「不保留多版本历史」的要求, 是否在需求与 API 文档中消除了和「任务历史/审计」之间的潜在冲突, 例如: 快照只有一份但任务可以有多条记录？[Consistency, Spec §边界情况, Plan §Schema 缓存策略]
- [x] CHK023 是否检查了 `spec.md`、`data-model.md` 与 `contracts/openapi.yaml` 中对同一字段命名/类型/可空性的描述是否一致(如 datasourceType、status 等), 避免接口与实现模型脱节？[Consistency, Spec §功能需求, DataModel, Contracts]
- [x] CHK024 是否对「仅支持通过外键识别关系」与「允许用户手动添加关系」这两种来源在需求中阐明优先级与冲突处理策略(例如展示时是否区分 source, 是否允许覆盖自动关系), 避免后续实现时产生冲突假设？[Ambiguity, Spec §FR-003, DataModel §Relationship.source]

## 审查结论（2026-02-25）

- **已勾选**: 24 项（CHK001–CHK024）。`spec.md` / `plan.md` / `tasks.md` 连同 `data-model.md` 与 `contracts/openapi.yaml` 在对应维度上, 在当前版本已在对应维度上完整、清晰且自洽。
- **当前未保留未勾选项**: 如后续规范或契约发生较大调整, 建议重新运行 `/speckit.checklist` 并据此复审。

## 备注

- 完成项目时在前缀处打勾: `[x]`  
- 建议在清单旁边记录发现的具体规范段落或需要补写的需求条目, 作为后续更新 `spec.md` / `contracts/openapi.yaml` 的输入  
- 若后续为非功能性(性能/安全等)编写专门清单, 可在同目录下新增如 `performance.md`、`security.md` 等文件  

