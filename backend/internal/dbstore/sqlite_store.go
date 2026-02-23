// Package dbstore 提供配置存储的打开、初始化与迁移能力。
// SQLiteStore 使用 GORM 做 CRUD，底层 *sql.DB 供迁移器执行版本化 SQL。

package dbstore

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

// SQLiteStore 封装 GORM 连接与 schema_migrations 初始化；CRUD 走 GORM，迁移走底层 *sql.DB。
type SQLiteStore struct {
	db   *gorm.DB
	path string
}

// OpenSQLite 打开或创建 SQLite 数据库，必要时创建父目录。
// 使用 GORM + 纯 Go 驱动（glebarez/sqlite）。不会自动创建 schema_migrations 表，需调用 InitSchemaMigrations 或通过迁移执行。
func OpenSQLite(path string) (*SQLiteStore, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	if sqlDB, err := db.DB(); err != nil {
		return nil, err
	} else if err := sqlDB.Ping(); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &SQLiteStore{db: db, path: path}, nil
}

// Close 关闭数据库连接。
func (s *SQLiteStore) Close() error {
	if s.db == nil {
		return nil
	}
	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

// DB 返回底层 *sql.DB，供迁移器或测试执行原始 SQL。
func (s *SQLiteStore) DB() *sql.DB {
	if s.db == nil {
		return nil
	}
	sqlDB, _ := s.db.DB()
	return sqlDB
}

// GormDB 返回 *gorm.DB，供 CRUD 实现使用。
func (s *SQLiteStore) GormDB() *gorm.DB {
	return s.db
}

// InitSchemaMigrations 确保 schema_migrations 表存在（CREATE TABLE IF NOT EXISTS）。
// 与 migrations/000001_init_schema_migrations.up.sql 结构一致。
func (s *SQLiteStore) InitSchemaMigrations(ctx context.Context) error {
	sqlDB := s.DB()
	if sqlDB == nil {
		return errors.New("db is nil")
	}
	_, err := sqlDB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`)
	return err
}
