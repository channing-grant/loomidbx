-- 迁移 000002: 配置库与认证 Schema（users、sessions、environments、connections、security_audit_log）
-- 主键与关联外键采用 ULID（TEXT，26 字符），便于数据迁移与跨库唯一性；字段与约束见 specs/002-config-auth/data-model.md

-- users: 可登录身份，本阶段仅内置 Admin
CREATE TABLE IF NOT EXISTS users (
	id TEXT PRIMARY KEY,
	username TEXT NOT NULL UNIQUE,
	password_hash TEXT NOT NULL,
	role TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- sessions: 会话，关联 User，有过期时间
CREATE TABLE IF NOT EXISTS sessions (
	id TEXT PRIMARY KEY,
	user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	expires_at TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);

-- environments: 环境，名称全局唯一
CREATE TABLE IF NOT EXISTS environments (
	id TEXT PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);

-- connections: 数据源连接，归属某一 Environment
CREATE TABLE IF NOT EXISTS connections (
	id TEXT PRIMARY KEY,
	environment_id TEXT NOT NULL REFERENCES environments(id) ON DELETE CASCADE,
	name TEXT NOT NULL,
	driver TEXT NOT NULL,
	host TEXT NOT NULL,
	port INTEGER NOT NULL CHECK (port >= 1 AND port <= 65535),
	username TEXT NOT NULL,
	password_enc TEXT NOT NULL,
	database TEXT,
	created_at TEXT NOT NULL DEFAULT (datetime('now')),
	updated_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_connections_environment_id ON connections(environment_id);

-- security_audit_log: 安全审计日志，仅追加
CREATE TABLE IF NOT EXISTS security_audit_log (
	id TEXT PRIMARY KEY,
	event_type TEXT NOT NULL,
	module TEXT NOT NULL,
	result TEXT NOT NULL,
	error_code TEXT,
	message TEXT,
	user_id TEXT,
	request_id TEXT,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
);
CREATE INDEX IF NOT EXISTS idx_audit_created_at ON security_audit_log(created_at);
