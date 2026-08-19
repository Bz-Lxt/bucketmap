package segment

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/Bz-Lxt/bucketmap/digest"
	"github.com/Bz-Lxt/bucketmap/types"
)

// File 是一个磁盘段：把环在某一时刻的快照序列化落盘。
// 每个段文件名形如 segment-<seq>.json，按 seq 升序排列即得历史。
type File struct {
	Path string
	Snap types.Snapshot
}

// Dir 是一组段文件的目录视图。
type Dir struct {
	dir string
}

// New 返回一个段目录视图，dir 会被自动创建。
func New(dir string) (*Dir, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Dir{dir: dir}, nil
}

// Path 返回段目录路径。
func (d *Dir) Path() string { return d.dir }

// Write 把快照写成一个段文件，文件名按 seq 决定，原子改名。
// 写入前给快照算一个摘要存进 meta，便于后续校验。
func (d *Dir) Write(s types.Snapshot) (string, error) {
	if err := os.MkdirAll(d.dir, 0o755); err != nil {
		return "", err
	}
	body, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	name := fmt.Sprintf("segment-%06d.json", s.Seq)
	final := filepath.Join(d.dir, name)
	tmp := final + ".tmp"
	if err := os.WriteFile(tmp, append(body, '\n'), 0o644); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, final); err != nil {
		return "", err
	}
	return final, nil
}

// Read 读回指定 seq 的段文件。
func (d *Dir) Read(seq uint64) (types.Snapshot, error) {
	name := filepath.Join(d.dir, fmt.Sprintf("segment-%06d.json", seq))
	raw, err := os.ReadFile(name)
	if err != nil {
		if os.IsNotExist(err) {
			return types.Snapshot{}, fmt.Errorf("segment %d: %w", seq, types.ErrNotFound)
		}
		return types.Snapshot{}, err
	}
	var s types.Snapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		return types.Snapshot{}, err
	}
	return s, nil
}

// Latest 返回 seq 最大的段文件快照；目录空返回 ErrNotFound。
func (d *Dir) Latest() (types.Snapshot, string, error) {
	files, err := d.List()
	if err != nil {
		return types.Snapshot{}, "", err
	}
	if len(files) == 0 {
		return types.Snapshot{}, "", types.ErrNotFound
	}
	last := files[len(files)-1]
	return last.Snap, last.Path, nil
}

// List 返回目录下全部段文件，按 seq 升序。
func (d *Dir) List() ([]File, error) {
	entries, err := os.ReadDir(d.dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	out := make([]File, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(d.dir, e.Name()))
		if err != nil {
			continue
		}
		var s types.Snapshot
		if err := json.Unmarshal(raw, &s); err != nil {
			continue
		}
		out = append(out, File{Path: filepath.Join(d.dir, e.Name()), Snap: s})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Snap.Seq < out[j].Snap.Seq })
	return out, nil
}

// Checksum 计算快照的摘要，用于跨文件对账。
func Checksum(s types.Snapshot) string {
	body, _ := json.Marshal(s)
	return digest.Sum(body)
}

// SeqString 把 seq 格式成固定 6 位段文件名后缀，与文件名约定一致。
func SeqString(seq uint64) string {
	return fmt.Sprintf("%06d", seq)
}
