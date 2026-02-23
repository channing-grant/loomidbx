// Package dbstore 的 datetime 提供与 SQLite TEXT 时间列兼容的扫描类型。

package dbstore

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// DateTime 表示可被 SQLite TEXT 列扫描的时间；实现 sql.Scanner 与 driver.Valuer。
type DateTime time.Time

// Scan 实现 sql.Scanner，接受 string/[]byte（SQLite datetime 格式或 RFC3339）或 time.Time。
func (d *DateTime) Scan(value interface{}) error {
	if value == nil {
		*d = DateTime(time.Time{})
		return nil
	}
	switch v := value.(type) {
	case time.Time:
		*d = DateTime(v)
		return nil
	case string:
		return parseDateTimeString(d, v)
	case []byte:
		return parseDateTimeString(d, string(v))
	default:
		return fmt.Errorf("unsupported scan type for DateTime: %T", value)
	}
}

func parseDateTimeString(d *DateTime, s string) error {
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05Z07:00",
		time.RFC3339,
	} {
		if t, err := time.Parse(layout, s); err == nil {
			*d = DateTime(t)
			return nil
		}
	}
	return fmt.Errorf("invalid datetime string: %q", s)
}

// Value 实现 driver.Valuer，写入为 RFC3339 字符串。
func (d DateTime) Value() (driver.Value, error) {
	t := time.Time(d)
	if t.IsZero() {
		return nil, nil
	}
	return t.UTC().Format("2006-01-02 15:04:05"), nil
}

// Time 返回对应的 time.Time。
func (d DateTime) Time() time.Time { return time.Time(d) }

// NewDateTime 从 time.Time 构造 *DateTime，用于迁移等场景写入 migrated_at。
func NewDateTime(t time.Time) *DateTime {
	d := DateTime(t)
	return &d
}
