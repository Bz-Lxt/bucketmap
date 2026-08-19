package web

import (
	"embed"
	"io/fs"
)

//go:embed index.html
var fsys embed.FS

// FS 返回包含运维页的嵌入文件系统。
func FS() fs.FS { sub, _ := fs.Sub(fsys, "."); return sub }

// Index 返回运维页 index.html 的字节内容。
func Index() []byte {
	b, err := fsys.ReadFile("index.html")
	if err != nil {
		return fallback
	}
	return b
}

var fallback = []byte(`<!doctype html><html><body><h1>bucketmap</h1><p>ops</p></body></html>`)
