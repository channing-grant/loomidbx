-- 迁移 000004: Schema 扫描与浏览相关持久化结构
-- 定义:
--   - schema_scan_jobs        : Schema 扫描任务
--   - schema_snapshots        : 每连接最新成功 Schema 快照
--   - schema_tables           : 快照下的业务表
--   - schema_columns          : 表中的列
--   - schema_constraints      : 多列主键/多列唯一约束
--   - schema_relationships    : 表间引用关系（自动 + 手动）

CREATE TABLE IF NOT EXISTS schema_scan_jobs (
    id TEXT PRIMARY KEY,
    connection_id TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
    datasource_type TEXT NOT NULL,
    requested_by TEXT NOT NULL,
    requested_at TEXT NOT NULL,
    started_at TEXT,
    completed_at TEXT,
    status TEXT NOT NULL,
    mode TEXT NOT NULL,
    filter TEXT,
    tables_scanned INTEGER NOT NULL DEFAULT 0,
    columns_scanned INTEGER NOT NULL DEFAULT 0,
    error_code TEXT,
    error_message TEXT,
    snapshot_id TEXT
);

CREATE INDEX IF NOT EXISTS idx_schema_scan_jobs_connection_id ON schema_scan_jobs(connection_id);
CREATE INDEX IF NOT EXISTS idx_schema_scan_jobs_status ON schema_scan_jobs(status);

CREATE TABLE IF NOT EXISTS schema_snapshots (
    id TEXT PRIMARY KEY,
    connection_id TEXT NOT NULL REFERENCES connections(id) ON DELETE CASCADE,
    datasource_type TEXT NOT NULL,
    scan_job_id TEXT NOT NULL REFERENCES schema_scan_jobs(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    schema_version TEXT,
    tables_count INTEGER NOT NULL DEFAULT 0,
    columns_count INTEGER NOT NULL DEFAULT 0,
    has_relationships INTEGER NOT NULL DEFAULT 0
);

-- 每个 connection_id 仅保留一条最新成功快照。
CREATE UNIQUE INDEX IF NOT EXISTS uq_schema_snapshots_connection_id ON schema_snapshots(connection_id);

CREATE TABLE IF NOT EXISTS schema_tables (
    id TEXT PRIMARY KEY,
    snapshot_id TEXT NOT NULL REFERENCES schema_snapshots(id) ON DELETE CASCADE,
    schema_name TEXT,
    table_name TEXT NOT NULL,
    row_estimate INTEGER,
    comment TEXT
);

CREATE INDEX IF NOT EXISTS idx_schema_tables_snapshot_id ON schema_tables(snapshot_id);
CREATE INDEX IF NOT EXISTS idx_schema_tables_snapshot_table ON schema_tables(snapshot_id, table_name);

CREATE TABLE IF NOT EXISTS schema_columns (
    id TEXT PRIMARY KEY,
    table_id TEXT NOT NULL REFERENCES schema_tables(id) ON DELETE CASCADE,
    column_name TEXT NOT NULL,
    ordinal_position INTEGER NOT NULL,
    data_type TEXT NOT NULL,
    native_type TEXT NOT NULL,
    is_nullable INTEGER NOT NULL,
    is_primary_key INTEGER NOT NULL,
    pk_constraint_id TEXT,
    is_unique INTEGER NOT NULL,
    unique_constraint_id TEXT,
    is_auto_increment INTEGER NOT NULL,
    default_value TEXT,
    comment TEXT
);

CREATE INDEX IF NOT EXISTS idx_schema_columns_table_id ON schema_columns(table_id);

CREATE TABLE IF NOT EXISTS schema_constraints (
    id TEXT PRIMARY KEY,
    table_id TEXT NOT NULL REFERENCES schema_tables(id) ON DELETE CASCADE,
    name TEXT,
    type TEXT NOT NULL,
    columns TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_schema_constraints_table_id ON schema_constraints(table_id);

CREATE TABLE IF NOT EXISTS schema_relationships (
    id TEXT PRIMARY KEY,
    snapshot_id TEXT NOT NULL REFERENCES schema_snapshots(id) ON DELETE CASCADE,
    source TEXT NOT NULL,
    from_table_id TEXT NOT NULL REFERENCES schema_tables(id) ON DELETE CASCADE,
    to_table_id TEXT NOT NULL REFERENCES schema_tables(id) ON DELETE CASCADE,
    fk_constraint_id TEXT,
    from_columns TEXT NOT NULL,
    to_columns TEXT NOT NULL,
    via_table_id TEXT
);

CREATE INDEX IF NOT EXISTS idx_schema_relationships_snapshot_id ON schema_relationships(snapshot_id);
CREATE INDEX IF NOT EXISTS idx_schema_relationships_tables ON schema_relationships(from_table_id, to_table_id);

