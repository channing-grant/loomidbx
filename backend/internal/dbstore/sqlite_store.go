// Package dbstore 提供配置存储的打开、初始化与迁移能力。

package dbstore

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

// SQLiteStore 封装 SQLite 连接与 schema_migrations 初始化。
type SQLiteStore struct {
	db   *sql.DB
	path string
}

// OpenSQLite 打开或创建 SQLite 数据库，必要时创建父目录。
// 不会自动创建 schema_migrations 表，需调用 InitSchemaMigrations 或通过迁移执行。
func OpenSQLite(path string) (*SQLiteStore, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &SQLiteStore{db: db, path: path}, nil
}

// Close 关闭数据库连接。
func (s *SQLiteStore) Close() error {
	if s.db == nil {
		return nil
	}
	return s.db.Close()
}

// DB 返回底层 *sql.DB，供迁移器或测试使用。
func (s *SQLiteStore) DB() *sql.DB {
	return s.db
}

// InitSchemaMigrations 确保 schema_migrations 表存在（CREATE TABLE IF NOT EXISTS）。
// 与 migrations/000001_init_schema_migrations.up.sql 结构一致。
func (s *SQLiteStore) InitSchemaMigrations(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`)
	return err
}
