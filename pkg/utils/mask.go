package utils

import "strings"

// MaskSecret 对密钥做列表展示脱敏：保留前 4、后 4 字符，中间以 **** 替代；过短则固定 8 个 *。
func MaskSecret(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	runes := []rune(s)
	n := len(runes)
	if n <= 8 {
		return "********"
	}
	return string(runes[:4]) + "****" + string(runes[n-4:])
}