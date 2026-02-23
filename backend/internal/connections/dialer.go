// Package connections 的 dialer 提供默认的 ConnectionTester 实现，通过 database/sql 与各驱动 Ping。
// 支持 mysql、postgres；其他驱动返回明确错误。调用方需使用 context.WithTimeout 控制超时。

package connections

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
)

// DefaultDialer 使用 database/sql 与已注册驱动进行连接测试。
type DefaultDialer struct{}

// NewDefaultDialer 创建默认拨测器。
func NewDefaultDialer() *DefaultDialer {
	return &DefaultDialer{}
}

// Test 使用 driver、host、port、username、password、database 尝试连通；尊重 ctx 超时。
func (d *DefaultDialer) Test(ctx context.Context, driver, host string, port int, username, password, database string) error {
	dsn, err := buildDSN(driver, host, port, username, password, database)
	if err != nil {
		return err
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	return db.PingContext(ctx)
}

func buildDSN(driver, host string, port int, username, password, database string) (string, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	if database == "" {
		database = "test"
	}
	switch driver {
	case "mysql":
		// 使用 DSN 格式，避免密码出现在可读错误中由驱动直接返回
		return fmt.Sprintf("%s:%s@tcp(%s)/%s?timeout=9s", username, password, addr, database), nil
	case "postgres", "postgresql":
		return fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=disable&connect_timeout=9", username, password, addr, database), nil
	default:
		return "", fmt.Errorf("unsupported driver %q for connection test", driver)
	}
}
