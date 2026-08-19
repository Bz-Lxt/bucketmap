package config

import "strings"

// ValidDir 校验目录字符串非空、非根、不含空字节。
func ValidDir(dir string) bool {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "/" {
		return false
	}
	return !strings.Contains(dir, "\x00")
}

// ValidAddr 校验地址含冒号（端口分隔）且不含空格。
func ValidAddr(addr string) bool {
	return strings.Contains(addr, ":") && !strings.Contains(addr, " ")
}

// SplitHostPort 把地址拆成 host 与 port 两段；缺省 host 返回空串。
// 仅做轻量拆分，真正的解析交给 net 包。
func SplitHostPort(addr string) (string, string) {
	i := strings.LastIndex(addr, ":")
	if i < 0 {
		return addr, ""
	}
	return addr[:i], addr[i+1:]
}

// CanonicalAddr 在地址前补 ::1 缺省，便于日志展示。
func CanonicalAddr(addr string) string {
	host, port := SplitHostPort(addr)
	if host == "" && port != "" {
		return "0.0.0.0:" + port
	}
	return addr
}
