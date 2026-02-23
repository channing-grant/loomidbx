// Package crypto 提供密码 bcrypt 哈希/校验及连接凭证加密等能力。
// bcrypt.go 实现 bcrypt 哈希与校验，供认证与内置用户创建使用。

package crypto

import (
	"golang.org/x/crypto/bcrypt"
)

// DefaultBcryptCost 默认 bcrypt 成本（10 平衡安全与性能）。
const DefaultBcryptCost = bcrypt.DefaultCost

// HashPassword 对明文密码做 bcrypt 哈希。
//
// 输入：
//   - password: 明文密码。
//
// 输出：
//   - 哈希后的字符串，可直接存入 users.password_hash；
//   - 错误在 bcrypt 生成失败时非 nil。
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), DefaultBcryptCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// ComparePassword 校验明文密码与 bcrypt 哈希是否匹配。
//
// 输入：
//   - hashedPassword: 存储的 bcrypt 哈希（如 users.password_hash）。
//   - password: 用户提供的明文密码。
//
// 输出：
//   - nil 表示匹配；bcrypt.ErrMismatchedHashAndPassword 表示不匹配；其他为异常错误。
func ComparePassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}
