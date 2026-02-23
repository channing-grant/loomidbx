// Package dbstore 的 migrate 提供从源 Store 向目标 Store 迁移环境与连接的能力；
// 采用合并策略：目标端已有数据保留，迁移记录设置 source=migrated 与 migrated_at 以区分来源。

package dbstore

import (
	"context"
	"fmt"
	"time"

	"loomidbx/backend/internal/pkg/ulid"
)

// MigrateEnvironmentsAndConnections 从 from 读取全部环境与连接，写入 to；
// 目标端已有同名环境保留并复用其 ID（连接归属该环境）；目标端已有同名连接（同环境内）则跳过不覆盖；
// 新写入的环境/连接设置 source="migrated"、migrated_at=当前时间（UTC）。
func MigrateEnvironmentsAndConnections(ctx context.Context, from, to Store) error {
	envs, err := from.ListEnvironments(ctx)
	if err != nil {
		return fmt.Errorf("list source environments: %w", err)
	}
	sourceEnvIDToTargetID := make(map[string]string)
	now := time.Now().UTC()
	migratedAt := NewDateTime(now)
	nowDt := DateTime(now)

	for _, e := range envs {
		existing, err := to.GetEnvironmentByName(ctx, e.Name)
		if err != nil {
			return fmt.Errorf("get target env by name %q: %w", e.Name, err)
		}
		if existing != nil {
			sourceEnvIDToTargetID[e.ID] = existing.ID
			continue
		}
		newEnv := Environment{
			ID:         ulid.New(),
			Name:       e.Name,
			Source:     "migrated",
			MigratedAt: migratedAt,
			CreatedAt:  nowDt,
			UpdatedAt:  nowDt,
		}
		if err := to.CreateEnvironment(ctx, &newEnv); err != nil {
			return fmt.Errorf("create target environment %q: %w", e.Name, err)
		}
		sourceEnvIDToTargetID[e.ID] = newEnv.ID
	}

	for _, e := range envs {
		targetEnvID, ok := sourceEnvIDToTargetID[e.ID]
		if !ok {
			continue
		}
		conns, err := from.ListConnectionsByEnvironmentID(ctx, e.ID)
		if err != nil {
			return fmt.Errorf("list source connections for env %q: %w", e.ID, err)
		}
		for _, c := range conns {
			targetConns, err := to.ListConnectionsByEnvironmentID(ctx, targetEnvID)
			if err != nil {
				return fmt.Errorf("list target connections for env %s: %w", targetEnvID, err)
			}
			var exists bool
			for _, tc := range targetConns {
				if tc.Name == c.Name {
					exists = true
					break
				}
			}
			if exists {
				continue
			}
			newConn := Connection{
				ID:            ulid.New(),
				EnvironmentID: targetEnvID,
				Name:          c.Name,
				Driver:        c.Driver,
				Host:          c.Host,
				Port:          c.Port,
				Username:      c.Username,
				PasswordEnc:   c.PasswordEnc,
				Database:      c.Database,
				Source:        "migrated",
				MigratedAt:    migratedAt,
				CreatedAt:     nowDt,
				UpdatedAt:     nowDt,
			}
			if err := to.CreateConnection(ctx, &newConn); err != nil {
				return fmt.Errorf("create target connection %q in env %s: %w", c.Name, targetEnvID, err)
			}
		}
	}
	return nil
}
