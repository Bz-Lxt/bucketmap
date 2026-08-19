package digest

import (
	"encoding/hex"
	"fmt"
	"strings"
)

// Encode 把字节切片做十六进制编码。
func Encode(b []byte) string { return hex.EncodeToString(b) }

// Decode 把十六进制字符串还原为字节；长度必须是偶数。
func Decode(s string) ([]byte, error) {
	s = strings.TrimSpace(strings.ToLower(s))
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd hex length")
	}
	return hex.DecodeString(s)
}

// Short 截断摘要到 n 字符；n<=0 时不截断。
func Short(s string, n int) string {
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// EqualFold 忽略大小写与首尾空白比较两个摘要。
func EqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
