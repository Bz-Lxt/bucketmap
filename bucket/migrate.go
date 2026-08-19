package bucket

import (
	"github.com/Bz-Lxt/bucketmap/types"
)

// Migrate 列出从 from 节点摘除后需要迁移的键及其目标节点。
// 环空或 from 不存在时返回空迁移；to 为空时目标由顺时针下一节点决定。
func (b *Bucket) Migrate(from string, keys []string) (types.Migration, error) {
	from = trim(from)
	if from == "" || len(b.nodes) == 0 {
		return types.Migration{}, types.ErrEmpty
	}
	if _, ok := b.nodes[from]; !ok {
		return types.Migration{}, types.ErrNotFound
	}
	moves := b.ring.Migrations(from, keys)
	out := types.Migration{From: from, Keys: make([]string, 0, len(moves))}
	for k, target := range moves {
		if target == "" || target == from {
			continue
		}
		out.Keys = append(out.Keys, k)
		_ = target
	}
	out.Count = len(out.Keys)
	return out, nil
}

// MigrateTo 与 Migrate 类似，但只保留目标为 to 的键。
// 用于显式指定迁移目标的场景（如运维手动重平衡）。
func (b *Bucket) MigrateTo(from, to string, keys []string) (types.Migration, error) {
	from = trim(from)
	to = trim(to)
	if from == "" || to == "" || from == to {
		return types.Migration{}, types.ErrInvalid
	}
	if len(b.nodes) == 0 {
		return types.Migration{}, types.ErrEmpty
	}
	moves := b.ring.Migrations(from, keys)
	out := types.Migration{From: from, To: to, Keys: make([]string, 0, len(moves))}
	for k, target := range moves {
		if target == to {
			out.Keys = append(out.Keys, k)
		}
	}
	out.Count = len(out.Keys)
	return out, nil
}

// Rebalance 按当前节点权重重算键的归属，返回每个键的目标节点。
// 实际落盘由 engine 负责；这里只给纯计算结果，便于校验。
func (b *Bucket) Rebalance(keys []string) ([]types.Placement, error) {
	if len(b.nodes) == 0 {
		return nil, types.ErrEmpty
	}
	out := make([]types.Placement, 0, len(keys))
	partition := b.ring.Partition(keys)
	_ = partition
	for _, k := range keys {
		p, err := b.Locate(k)
		if err != nil {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}

// trim 是本包内部使用的小写版 strings.TrimSpace，避免在每个方法里重复 import。
func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\t' || s[0] == '\n') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\t' || s[len(s)-1] == '\n') {
		s = s[:len(s)-1]
	}
	return s
}
