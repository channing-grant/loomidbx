# 任务回滚（撤销）方案

约束条件：

- 纯 insert
- 分批 COMMIT
- 不能改目标库结构
- 允许在配置数据库中（可能与目标数据库不同）记录日志

可撤销方案就是“补偿事务/补偿删除”：每插入成功一行就把该行的主键信息写入日志库；人工撤销时按逆序用主键 `DELETE` 回去。learn.microsoft+1

## 简短实现方案

## 1) 约定与前提

- 一旦某批次已 `COMMIT`，数据库层面无法再“回滚”已提交内容；撤销只能靠逻辑补偿（执行反向操作）。[[learn.microsoft](https://learn.microsoft.com/en-us/azure/architecture/patterns/compensating-transaction)]
- 接受极端故障：“目标库已提交但日志库没记上”的那部分视为不可撤销（因此必须先写日志再提交目标库，尽量缩小窗口）。[[learn.microsoft](https://learn.microsoft.com/en-us/azure/architecture/patterns/compensating-transaction)]

## 2) 日志库表结构（最小化）

在日志库建两张表（不需要改目标库）：

- `undo_job(job_id, status, created_at, cancel_requested_at, ...)`
- `undo_row(job_id, seq, target_db_conn_id, table_name, pk_json, state, last_error, created_at, ...)`

其中 `pk_json` 存主键列名与值（支持自增/UUID/snowflake/复合主键），`seq` 为递增序号，用于撤销时严格逆序。oneuptime+1

## 3) 正向写入流程（分批提交）

对每个批次、每张表、每一行：

1. 在目标库执行 `INSERT`。
2. 取得该行主键：若主键你可预先生成（UUID/snowflake/复合键），直接使用；若是自增，则在插入后取回生成键（例如 JDBC `RETURN_GENERATED_KEYS` + `getGeneratedKeys()`）。[[baeldung](https://www.baeldung.com/jdbc-returning-generated-keys)]
3. 在日志库插入 `undo_row`（写入 `job_id/seq/table_name/pk_json/state=DONE`）。
4. 批次结束后 `COMMIT` 目标库该批次（日志库可独立提交）。

备注：为保证能“按依赖逆序删”，建议 `seq` 的生成顺序与真实插入顺序一致（先父后子插时，撤销就会先删子再删父）。[[oneuptime](https://oneuptime.com/blog/post/2026-01-25-saga-pattern-distributed-transactions-go/view)]

## 4) 人工撤销流程（补偿删除）

1. 将 `undo_job.status` 置为 `CANCEL_REQUESTED`。
2. 补偿器读取该 job 的 `undo_row`，按 `seq DESC` 逐条执行：`DELETE FROM {table_name} WHERE (pk 条件)`。
3. 每条删除成功就把对应 `undo_row.state` 改为 `COMPENSATED`；失败则记录 `last_error`，可重试或人工处理（补偿模式通常需要可重试与记录失败）。oneuptime+1

