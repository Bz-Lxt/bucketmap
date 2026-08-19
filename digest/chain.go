package digest

// Prefix 给一段摘要加上可读前缀，便于日志里快速识别来源。
func Prefix(name, sum string) string {
	return name + "/" + Short(sum, 8)
}

// Join 把若干摘要用分隔符拼成一行，便于持久化成单字段。
func Join(items []string, sep string) string {
	if len(items) == 0 {
		return ""
	}
	out := ""
	for i, it := range items {
		if i > 0 {
			out += sep
		}
		out += it
	}
	return out
}

// Combine 把多个独立摘要再求一次摘要，得到聚合摘要。
func Combine(items []string) string {
	if len(items) == 0 {
		return ""
	}
	acc := items[0]
	for i := 1; i < len(items); i++ {
		acc = Chain(acc, items[i])
	}
	return acc
}
