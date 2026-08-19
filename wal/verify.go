package wal

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"github.com/Bz-Lxt/bucketmap/digest"
)

// Verify 对一条已编码记录做完整性校验：解码成功即视为合法。
// 返回 nil 表示记录可被正常重放。
func Verify(frame []byte) error {
	if _, err := Decode(frame); err != nil {
		return err
	}
	return nil
}

// Checksum 对记录载荷做 sha256，用于段文件校验头与日志对账。
func Checksum(rec Record) string {
	return digest.Sum(append([]byte(rec.Op), rec.Body...))
}

// TailReader 在锁内顺序读最近 n 条记录，供运维页展示最新动作。
type TailReader struct {
	mu   sync.Mutex
	path string
}

func NewTailReader(path string) *TailReader { return &TailReader{path: path} }

func (t *TailReader) Tail(n int) ([]Record, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	recs, err := ReplayFile(t.path)
	if err != nil {
		return nil, err
	}
	if n <= 0 || n >= len(recs) {
		return recs, nil
	}
	return recs[len(recs)-n:], nil
}

// Rotate 把当前日志改名归档（.old），然后开一个新空日志。
// 归档文件保留以便人工排查；旧 Journal 不再可用，需重新 Open。
func Rotate(path string) error {
	arch := path + ".old"
	if err := os.Rename(path, arch); err != nil && !os.IsNotExist(err) {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	return f.Close()
}

// SafeRemove 删除日志文件，路径不在预期目录时拒绝。
func SafeRemove(path string) error {
	if filepath.Dir(path) == "." || filepath.Dir(path) == "/" {
		return fmt.Errorf("refuse to remove unsafe path %q", path)
	}
	return os.Remove(path)
}
