package utils

import (
	"os"
	"strings"
)

// Getenv 读取环境变量。未设置或值为空白时返回 defaultValue。
func Getenv(key, defaultValue string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return defaultValue
	}
	return value
}
