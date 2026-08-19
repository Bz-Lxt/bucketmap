package segment

import (
	"fmt"
	"os"
	"path/filepath"
)

// TruncateBefore 删除 seq 小于 keepFrom 的段文件，只保留近期快照。
// 用于控制目录体积。
func (d *Dir) TruncateBefore(keepFrom uint64) (int, error) {
	files, err := d.List()
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, f := range files {
		if f.Snap.Seq < keepFrom {
			if err := os.Remove(f.Path); err != nil {
				return removed, err
			}
			removed++
		}
	}
	return removed, nil
}

// Count 返回段文件数量。
func (d *Dir) Count() (int, error) {
	files, err := d.List()
	if err != nil {
		return 0, err
	}
	return len(files), nil
}

// Remove 删除指定 seq 的段文件。
func (d *Dir) Remove(seq uint64) error {
	name := filepath.Join(d.dir, fmt.Sprintf("segment-%06d.json", seq))
	if err := os.Remove(name); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// Purge 清空整个段目录里的段文件。
func (d *Dir) Purge() error {
	files, err := d.List()
	if err != nil {
		return err
	}
	for _, f := range files {
		_ = os.Remove(f.Path)
	}
	return nil
}
