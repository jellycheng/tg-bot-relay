package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// RandomHex 生成 n 字节随机数的十六进制字符串（长度为 2*n）。
func RandomHex(n int) (string, error) {
	if n <= 0 {
		return "", fmt.Errorf("invalid length")
	}
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}