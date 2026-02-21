-- 迁移 000001: 创建迁移元数据表，用于记录已应用的版本，保证幂等与可重复执行。
CREATE TABLE IF NOT EXISTS schema_migrations (
	version TEXT PRIMARY KEY,
	applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);
