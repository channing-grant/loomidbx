// Package crypto 的 encrypt 提供连接密码的对称加密/解密（AES-256-GCM），供 connections 存储 password_enc 使用。

package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"os"
)

const (
	nonceSizeGCM = 12
	gcmTagSize   = 16
)

// EncryptConnectionPassword 使用 AES-256-GCM 加密明文密码，返回 base64 密文（含 nonce，可解密）。
// 密钥来自环境变量 LOOMIDBX_CONNECTION_ENCRYPTION_KEY（base64 解码后 32 字节）；未设置时使用默认开发密钥。
func EncryptConnectionPassword(plain string) (string, error) {
	key, err := getConnectionEncryptionKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, nonceSizeGCM)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := aesgcm.Seal(nil, nonce, []byte(plain), nil)
	// 格式: nonce(12) + ciphertext
	out := make([]byte, nonceSizeGCM+len(ciphertext))
	copy(out[:nonceSizeGCM], nonce)
	copy(out[nonceSizeGCM:], ciphertext)
	return base64.StdEncoding.EncodeToString(out), nil
}

// DecryptConnectionPassword 解密 EncryptConnectionPassword 产生的 base64 密文，返回明文密码。
func DecryptConnectionPassword(encoded string) (string, error) {
	key, err := getConnectionEncryptionKey()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	if len(raw) < nonceSizeGCM+gcmTagSize {
		return "", errors.New("ciphertext too short")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := raw[:nonceSizeGCM]
	ciphertext := raw[nonceSizeGCM:]
	plain, err := aesgcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func getConnectionEncryptionKey() ([]byte, error) {
	if k := os.Getenv("LOOMIDBX_CONNECTION_ENCRYPTION_KEY"); k != "" {
		key, err := base64.StdEncoding.DecodeString(k)
		if err != nil {
			return nil, err
		}
		if len(key) != 32 {
			return nil, errors.New("LOOMIDBX_CONNECTION_ENCRYPTION_KEY must be base64 of 32 bytes")
		}
		return key, nil
	}
	// 默认开发用 32 字节密钥（生产必须设置环境变量）
	return []byte("loomidbx-dev-connection-enc!!!!!"), nil
}
