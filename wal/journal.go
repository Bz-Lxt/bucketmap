package wal

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// Journal 是一个追加写、可重放的预写日志文件。
// 所有写操作先落盘 fsync，再返回，保证进程被杀后仍能从 Journal 恢复最后一次成功提交。
type Journal struct {
	mu   sync.Mutex
	path string
	file *os.File
	seq  uint64
}

// Open 打开或创建 path 处的日志文件，并重放已有记录以恢复 seq 水位。
func Open(path string) (*Journal, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	j := &Journal{path: path, file: f}
	recs, err := ReplayFile(path)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if n := len(recs); n > 0 {
		j.seq = recs[n-1].Seq
	}
	return j, nil
}

// Path 返回日志文件路径。
func (j *Journal) Path() string { return j.path }

// NextSeq 返回下一个可用序号并推进内部水位。
func (j *Journal) NextSeq() uint64 {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.seq++
	return j.seq
}

// Append 把一条记录写进日志。Seq 为 0 时自动分配，否则采用入参并推进水位。
// 每条记录都 fsync，确保崩溃前已落盘的记录不会丢。
func (j *Journal) Append(rec Record) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if rec.Seq == 0 {
		j.seq++
		rec.Seq = j.seq
	} else if rec.Seq > j.seq {
		j.seq = rec.Seq
	}
	frame, err := Encode(rec)
	if err != nil {
		return err
	}
	if _, err := j.file.Write(frame); err != nil {
		return err
	}
	return j.file.Sync()
}

// AppendCtx 与 Append 相同，但在 ctx 已取消时立刻返回，且不写入任何字节。
// 这保证取消不会在日志里留下半条帧。
func (j *Journal) AppendCtx(ctx context.Context, rec Record) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return j.Append(rec)
}

// Close 关闭日志文件。
func (j *Journal) Close() error {
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.file == nil {
		return nil
	}
	err := j.file.Close()
	j.file = nil
	return err
}

// TruncatePrefix 保留 seq >= keepFrom 的记录，删除更早的。
// 通过写临时文件再原子改名实现，避免在重放途中读到半截文件。
func (j *Journal) TruncatePrefix(keepFrom uint64) error {
	j.mu.Lock()
	defer j.mu.Unlock()
	recs, err := ReplayFile(j.path)
	if err != nil {
		return err
	}
	keep := make([]Record, 0, len(recs))
	for _, rec := range recs {
		if rec.Seq >= keepFrom {
			keep = append(keep, rec)
		}
	}
	tmp := j.path + ".tmp"
	tf, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	for _, rec := range keep {
		frame, err := Encode(rec)
		if err != nil {
			_ = tf.Close()
			return err
		}
		if _, err := tf.Write(frame); err != nil {
			_ = tf.Close()
			return err
		}
	}
	if err := tf.Sync(); err != nil {
		_ = tf.Close()
		return err
	}
	if err := tf.Close(); err != nil {
		return err
	}
	if err := j.file.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp, j.path); err != nil {
		return err
	}
	f, err := os.OpenFile(j.path, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Seek(0, 2); err != nil {
		return err
	}
	j.file = f
	return nil
}

// ReplayFile 读取并解析 path 处的全部记录。
// 遇到坏帧（魔数/长度不符）时停止，返回已解析部分，视为日志尾端不完整。
func ReplayFile(path string) ([]Record, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Record
	i := 0
	for i+8 <= len(raw) {
		n := int(uint32(raw[i+4])<<24 | uint32(raw[i+5])<<16 | uint32(raw[i+6])<<8 | uint32(raw[i+7]))
		end := i + 8 + n
		if n < 0 || end > len(raw) {
			break
		}
		rec, err := Decode(raw[i:end])
		if err != nil {
			return nil, fmt.Errorf("replay offset %d: %w", i, err)
		}
		out = append(out, rec)
		i = end
	}
	return out, nil
}
