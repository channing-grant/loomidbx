// Package dbstore 的 bootstrap 提供启动时创建/校验内置管理员等逻辑。

package dbstore

import (
	"context"
	"log/slog"
	"time"

	"loomidbx/backend/internal/pkg/config"
	"loomidbx/backend/internal/pkg/crypto"
)

// BuiltinAdminUsername 为内置管理员用户名（与 data-model.md 一致）。
const BuiltinAdminUsername = "admin"

// EnsureBuiltinAdmin 确保内置管理员用户存在；若不存在则创建（username=admin, role=admin, 密码来自配置或默认）。
//
// 输入：
//   - ctx: 执行上下文。
//   - store: 已打开的 Store。
//   - cfg: 运行时配置（用于 AdminInitialPassword）。
//
// 输出：
//   - 成功为 nil；创建或查询失败时返回非 nil 错误。
func EnsureBuiltinAdmin(ctx context.Context, store Store, cfg config.Config) error {
	u, err := store.GetUserByUsername(ctx, BuiltinAdminUsername)
	if err != nil {
		return err
	}
	if u != nil {
		return nil
	}
	password := cfg.Security.AdminInitialPassword
	if password == "" {
		password = "admin"
	}
	hash, err := crypto.HashPassword(password)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	admin := &User{
		Username:     BuiltinAdminUsername,
		PasswordHash: hash,
		Role:         "admin",
		CreatedAt:    DateTime(now),
		UpdatedAt:    DateTime(now),
	}
	return store.CreateUser(ctx, admin)
}

// EnsureBuiltinAdminWithLog 在 EnsureBuiltinAdmin 成功后打一条日志。
func EnsureBuiltinAdminWithLog(ctx context.Context, store Store, cfg config.Config, log *slog.Logger) error {
	err := EnsureBuiltinAdmin(ctx, store, cfg)
	if err != nil {
		return err
	}
	if log != nil {
		log.InfoContext(ctx, "built-in admin user ensured", "username", BuiltinAdminUsername)
	}
	return nil
}
