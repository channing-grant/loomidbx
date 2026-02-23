// Package ulid 提供 ULID 生成，用于主键等场景，便于跨库迁移与按时间排序。
package ulid

import (
	"crypto/rand"
	"time"

	"github.com/oklog/ulid/v2"
)

// New 生成一个新的 ULID 字符串（26 字符，Crockford Base32，按时间字典序可排序）。
func New() string {
	entropy := ulid.Monotonic(rand.Reader, 0)
	return ulid.MustNew(ulid.Timestamp(time.Now()), entropy).String()
}
