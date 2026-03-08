package schema

import (
	"context"
	"errors"
	"strings"

	"loomidbx/backend/internal/dbstore"
	"loomidbx/backend/internal/pkg/crypto"
	"loomidbx/backend/internal/pkg/errcode"
	"loomidbx/backend/internal/pkg/model"
)

// ConnectionHandle 表示为一次 Schema 扫描解析出的连接配置与数据源类型。
// 不直接持有 *sql.DB 句柄，由调用方基于其中信息构造具体数据库连接。
type ConnectionHandle struct {
	ConnectionID   string
	DatasourceType model.DatasourceType

	Driver   string
	Host     string
	Port     int
	Username string
	Password string
	Database string
}

// ConnectionResolver 负责基于 connection_id 从配置库解析出连接配置与 DatasourceType。
// 该解析逻辑复用既有 Connection 存储与加密策略，避免在 Schema 模块中重复实现。
type ConnectionResolver struct {
	store dbstore.Store
}

// NewConnectionResolver 创建基于给定 Store 的连接解析器。
func NewConnectionResolver(store dbstore.Store) *ConnectionResolver {
	return &ConnectionResolver{store: store}
}

// Resolve 根据 connectionID 从配置库解析连接配置与数据源类型。
// 不存在时返回错误 errcode.ConnNotFound。
// 若驱动类型不受支持则返回错误 errcode.SchemaUnsupportedDatasourceType。
func (r *ConnectionResolver) Resolve(ctx context.Context, connectionID string) (*ConnectionHandle, error) {
	if r == nil || r.store == nil {
		return nil, errors.New("schema connection resolver not initialized")
	}
	if connectionID == "" {
		return nil, errors.New("connectionID is required")
	}

	conn, err := r.store.GetConnectionByID(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	if conn == nil {
		return nil, errors.New(errcode.ConnNotFound)
	}

	datasourceType, driver, err := mapDatasourceType(conn.Driver)
	if err != nil {
		return nil, err
	}

	password := ""
	if conn.PasswordEnc != "" {
		password, err = crypto.DecryptConnectionPassword(conn.PasswordEnc)
		if err != nil {
			return nil, err
		}
	}

	handle := &ConnectionHandle{
		ConnectionID:   conn.ID,
		DatasourceType: datasourceType,
		Driver:         driver,
		Host:           conn.Host,
		Port:           conn.Port,
		Username:       conn.Username,
		Password:       password,
		Database:       conn.Database,
	}
	return handle, nil
}

// mapDatasourceType 将连接配置中的 driver 字段归一化为 DatasourceType 与 database/sql driver 名称。
// 不支持的 driver 返回错误 errcode.SchemaUnsupportedDatasourceType。
func mapDatasourceType(driver string) (model.DatasourceType, string, error) {
	d := strings.TrimSpace(strings.ToLower(driver))
	switch d {
	case "mysql":
		return model.DatasourceMySQL, "mysql", nil
	case "postgres", "postgresql":
		return model.DatasourcePostgres, "postgres", nil
	case "sqlserver", "sql_server":
		return model.DatasourceSQLServer, "sqlserver", nil
	case "oracle":
		return model.DatasourceOracle, "oracle", nil
	default:
		return "", "", errors.New(errcode.SchemaUnsupportedDatasourceType)
	}
}

