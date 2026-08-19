package textutil

import "strings"

// Clip 把字符串裁剪到 n 字节并去首尾空白；n<=0 表示不截断。
func Clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if n <= 0 || len(s) <= n {
		return s
	}
	return s[:n]
}

// NonEmpty 判断去空白后是否非空。
func NonEmpty(s string) bool { return strings.TrimSpace(s) != "" }

// SplitCSV 把逗号分隔字符串切成干净切片，剔除空白与空项。
func SplitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// JoinCSV 把字符串切片用逗号拼成一行，剔除空白项。
func JoinCSV(items []string) string {
	clean := make([]string, 0, len(items))
	for _, it := range items {
		it = strings.TrimSpace(it)
		if it != "" {
			clean = append(clean, it)
		}
	}
	return strings.Join(clean, ",")
}

// Lower 去空白后转小写。
func Lower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// EqualFold 去空白后忽略大小写比较。
func EqualFold(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
