// Package dbstore 的 migrator 提供迁移执行与审计日志记录能力。
package dbstore

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"loomidbx/backend/internal/pkg/audit"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/logger"
)

// Migrator 封装迁移执行及对应审计日志。
type Migrator struct {
	log   *slog.Logger
	audit audit.Recorder
}

// NewMigrator 创建迁移执行器，可选的日志与审计记录器。
//
// 输入：
//   - log: 可选的模块日志，用于迁移日志。
//   - recorder: 可选的审计记录器，用于迁移生命周期事件。
//
// 输出：
//   - *Migrator: 迁移执行器实例。
func NewMigrator(log *slog.Logger, recorder audit.Recorder) *Migrator {
	return &Migrator{
		log:   log,
		audit: recorder,
	}
}

// Run 执行当前阶段的迁移生命周期钩子（占位，调用方应使用 RunWithPath）。
//
// 输入：
//   - ctx: 为与请求无关的执行上下文。
//
// 输出：
//   - 成功为 nil；
//   - 迁移执行失败时返回非 nil 错误。
func (m *Migrator) Run(ctx context.Context) error {
	return m.RunWithPath(ctx, "", "migrations")
}

// RunWithPath 使用指定数据库路径与迁移目录执行迁移，首次运行会创建库并应用所有未应用版本，重复执行会跳过已应用版本（幂等）。
//
// 输入：
//   - ctx: 为与请求无关的执行上下文。
//   - dbPath: 为数据库文件路径。
//   - migrationsDir: 为迁移目录路径。
//
// 输出：
//   - 成功为 nil；
//   - 迁移执行失败时返回非 nil 错误。
func (m *Migrator) RunWithPath(ctx context.Context, dbPath, migrationsDir string) error {
	if dbPath == "" {
		return errors.New("db path required for migration")
	}
	if m.audit != nil {
		m.audit.Record(ctx, audit.Event{
			Type:    audit.MigrationStart,
			Module:  "dbstore",
			Result:  "success",
			Message: "migration started",
		})
	}

	store, err := OpenSQLite(dbPath)
	if err != nil {
		return err
	}
	defer store.Close()

	if err := store.InitSchemaMigrations(ctx); err != nil {
		return err
	}

	versions, err := listMigrationVersions(migrationsDir)
	if err != nil {
		return err
	}
	sort.Strings(versions)

	for _, version := range versions {
		applied, err := isVersionApplied(ctx, store.DB(), version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}
		script, err := readMigrationUp(migrationsDir, version)
		if err != nil {
			return err
		}
		if script != "" {
			if _, err := store.DB().ExecContext(ctx, script); err != nil {
				return err
			}
		}
		if err := recordVersion(ctx, store.DB(), version); err != nil {
			return err
		}
		if m.log != nil {
			logger.FromContext(ctx, m.log).Info("migration applied", "version", version)
		}
	}

	if m.audit != nil {
		m.audit.Record(ctx, audit.Event{
			Type:    audit.MigrationSuccess,
			Module:  "dbstore",
			Result:  "success",
			Message: "migration completed",
		})
	}
	if m.log != nil {
		logger.FromContext(ctx, m.log).Info("migrator run completed")
	}
	return nil
}

// RecordFailure 记录标准化的迁移失败审计事件。
//
// 输入：
//   - ctx: 与请求无关的执行上下文。
//   - err: 原始迁移错误。
//
// 输出：返回同一 err 供调用方链式处理。
func (m *Migrator) RecordFailure(ctx context.Context, err error) error {
	if m.audit != nil {
		m.audit.Record(ctx, audit.Event{
			Type:      audit.MigrationFailed,
			Module:    "dbstore",
			Result:    "failed",
			ErrorCode: errcode.StorageMigrationFailed,
			Message:   err.Error(),
		})
	}
	return err
}

// listMigrationVersions 列出指定目录下的迁移版本号。
//
// 输入：
//   - dir: 为迁移目录路径。
//
// 输出：
//   - []string: 迁移版本号列表。
//   - error: 如果读取目录失败，返回非 nil 错误。
//
// 注意：
//   - 只返回 .up.sql 文件的版本号。
//   - 版本号格式为 "000001"。
//   - 版本号不重复。
//   - 版本号按字母顺序排序。
//   - 版本号不包含下划线。
func listMigrationVersions(dir string) ([]string, error) {
	if dir == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var versions []string
	seen := make(map[string]bool)
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(name, ".up.sql") {
			continue
		}
		// 000001_xxx.up.sql -> 000001
		base := strings.TrimSuffix(name, ".up.sql")
		idx := strings.Index(base, "_")
		if idx <= 0 {
			continue
		}
		ver := base[:idx]
		if seen[ver] {
			continue
		}
		seen[ver] = true
		versions = append(versions, ver)
	}
	return versions, nil
}

// isVersionApplied 检查指定版本是否已应用。
//
// 输入：
//   - ctx: 与请求无关的执行上下文。
//   - db: 为 SQLite 数据库连接。
//   - version: 为迁移版本号。
//
// 输出：
//   - bool: 如果版本已应用，返回 true；否则返回 false。
//   - error: 如果查询失败，返回非 nil 错误。
func isVersionApplied(ctx context.Context, db *sql.DB, version string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&n)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// recordVersion 记录指定版本已应用。
//
// 输入：
//   - ctx: 与请求无关的执行上下文。
//   - db: 为 SQLite 数据库连接。
//   - version: 为迁移版本号。
//
// 输出：返回记录版本应用的错误。
func recordVersion(ctx context.Context, db *sql.DB, version string) error {
	_, err := db.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES (?)", version)
	return err
}

// readMigrationUp 读取指定版本的上迁移脚本。
//
// 输入：
//   - dir: 为迁移目录路径。
//   - version: 为迁移版本号。
//
// 输出：
//   - string: 迁移脚本内容。
//   - error: 如果读取文件失败，返回非 nil 错误。
func readMigrationUp(dir, version string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	prefix := version + "_"
	suffix := ".up.sql"
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, prefix) && strings.HasSuffix(name, suffix) {
			path := filepath.Join(dir, name)
			raw, err := os.ReadFile(path)
			if err != nil {
				return "", err
			}
			return string(raw), nil
		}
	}
	return "", nil
}
