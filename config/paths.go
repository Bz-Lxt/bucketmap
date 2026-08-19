package config

import (
	"os"
	"path/filepath"
)

// DefaultDir 返回相对当前工作目录的数据目录，并在需要时创建。
func DefaultDir(name string) string {
	if name == "" {
		name = "data"
	}
	_ = os.MkdirAll(name, 0o755)
	return name
}

// Resolve 把若干路径段拼接到数据目录下，返回绝对路径。
func Resolve(dir string, parts ...string) string {
	all := append([]string{dir}, parts...)
	return filepath.Join(all...)
}

// FileExists 判断路径是否是一个已存在的普通文件。
func FileExists(p string) bool {
	st, err := os.Stat(p)
	if err != nil {
		return false
	}
	return !st.IsDir()
}

// Exists 判断路径是否已存在（文件或目录）。
func Exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
