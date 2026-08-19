package config

import (
	"fmt"
	"os"
	"strings"
)

// Config 描述服务运行配置。所有字段均可从环境变量覆盖。
type Config struct {
	Dir  string // 数据目录，存放 sqlite 与 wal
	Addr string // 监听地址，如 :8080
	Web  string // 静态页目录或 embed 前缀（保留字段）
}

// FromEnv 用环境变量覆盖 base 里的字段。变量名前缀取自 EnvPrefix。
func FromEnv(base Config) Config {
	p := EnvPrefix()
	if v := os.Getenv(p + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(p + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(p + "_WEB"); v != "" {
		base.Web = v
	}
	return base
}

// Normalize 补默认值并做最小校验。Addr 必须含端口号。
func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if strings.TrimSpace(c.Web) == "" {
		c.Web = "web"
	}
	if !ValidAddr(c.Addr) {
		return c, fmt.Errorf("addr must include port, got %q", c.Addr)
	}
	if !ValidDir(c.Dir) {
		return c, fmt.Errorf("dir must be a non-empty path, got %q", c.Dir)
	}
	return c, nil
}

// EnvPrefix 返回环境变量前缀，本仓固定为 BUCKETMAP。
func EnvPrefix() string { return "BUCKETMAP" }
