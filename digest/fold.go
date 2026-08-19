package digest

import "strings"

// Chain 把前一个摘要和后一个值串接再求摘要，用于构造有序哈希链。
func Chain(prev, next string) string {
	return SumString(prev + "|" + next)
}

// VerifyChain 校验一组值是否构成非空哈希链；空集视为合法。
func VerifyChain(ids []string) bool {
	if len(ids) == 0 {
		return true
	}
	acc := ids[0]
	for i := 1; i < len(ids); i++ {
		acc = Chain(acc, ids[i])
	}
	return acc != ""
}

// NormalizeID 把任意字符串压成小写十六进制字符集，剔除分隔符。
func NormalizeID(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	out := make([]byte, 0, len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') {
			out = append(out, c)
		}
	}
	return string(out)
}

// PadHex 把短十六进制串右侧补 0 到定长；超长则截断。
func PadHex(s string, n int) string {
	if len(s) >= n {
		return s[:n]
	}
	return s + strings.Repeat("0", n-len(s))
}
