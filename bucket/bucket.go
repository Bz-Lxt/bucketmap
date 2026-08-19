package bucket

import (
	"errors"
	"strings"

	"github.com/Bz-Lxt/bucketmap/hashfn"
	"github.com/Bz-Lxt/bucketmap/ring"
	"github.com/Bz-Lxt/bucketmap/types"
)

// Bucket 是一致性哈希桶的领域门面：维护节点表 + 环，
// 对外暴露 Join/Leave/Locate/Migrate/Rebalance 的纯内存语义。
// 它不碰持久化，状态变更由 engine 在落盘后调用本包接口。
type Bucket struct {
	nodes map[string]types.Node
	ring  *ring.Ring
}

// New 构造一个空桶。
func New(r *ring.Ring) *Bucket {
	if r == nil {
		r = ring.New()
	}
	return &Bucket{nodes: make(map[string]types.Node), ring: r}
}

// Join 加入一个节点。重名返回 ErrExist；weight 被 ApplyWeight 归一化。
func (b *Bucket) Join(node string, weight int) error {
	node = strings.TrimSpace(node)
	if node == "" || len(node) > types.MaxNodeName {
		return errors.New("invalid node name")
	}
	if _, ok := b.nodes[node]; ok {
		return types.ErrExist
	}
	w := types.ApplyWeight(weight)
	n := types.Node{
		Name:   node,
		Weight: w,
		Status: types.StatusActive,
		VNodes: types.VNodeCount(w),
	}
	b.nodes[node] = n
	b.ring.Insert(node, n.VNodes)
	return nil
}

// Leave 摘除一个节点。不存在返回 ErrNotFound。
func (b *Bucket) Leave(node string) error {
	node = strings.TrimSpace(node)
	n, ok := b.nodes[node]
	if !ok {
		return types.ErrNotFound
	}
	_ = n
	delete(b.nodes, node)
	b.ring.Remove(node)
	return nil
}

// Locate 返回 key 所属节点；环空返回 ErrEmpty。
func (b *Bucket) Locate(key string) (types.Placement, error) {
	if len(b.nodes) == 0 {
		return types.Placement{}, types.ErrEmpty
	}
	slot := hashfn.Slot(key)
	node, ok := b.ring.Locate(slot)
	if !ok || node == "" {
		return types.Placement{}, types.ErrEmpty
	}
	return types.Placement{Key: key, Node: node, Slot: slot}, nil
}

// LocateMany 批量定位；环空时返回 ErrEmpty。
func (b *Bucket) LocateMany(keys []string) ([]types.Placement, error) {
	if len(b.nodes) == 0 {
		return nil, types.ErrEmpty
	}
	out := make([]types.Placement, 0, len(keys))
	for _, k := range keys {
		slot := hashfn.Slot(k)
		node, ok := b.ring.Locate(slot)
		if !ok || node == "" {
			continue
		}
		out = append(out, types.Placement{Key: k, Node: node, Slot: slot})
	}
	return out, nil
}

// Nodes 返回所有节点的副本，按名字排序。
func (b *Bucket) Nodes() []types.Node {
	out := make([]types.Node, 0, len(b.nodes))
	for _, n := range b.nodes {
		out = append(out, n)
	}
	return out
}

// Has 判断节点是否存在。
func (b *Bucket) Has(node string) bool {
	_, ok := b.nodes[strings.TrimSpace(node)]
	return ok
}

// Count 返回活跃节点数。
func (b *Bucket) Count() int { return len(b.nodes) }

// WeightOf 返回节点权重；不存在返回 0。
func (b *Bucket) WeightOf(node string) int {
	n, ok := b.nodes[strings.TrimSpace(node)]
	if !ok {
		return 0
	}
	return n.Weight
}

// Ring 返回内部环的只读引用，供 Migrate/Rebalance 使用。
func (b *Bucket) Ring() *ring.Ring { return b.ring }

// Reset 清空所有节点与环。
func (b *Bucket) Reset() {
	b.nodes = make(map[string]types.Node)
}

// ApplySnapshot 用持久层恢复的快照重建内存状态。
func (b *Bucket) ApplySnapshot(s types.Snapshot) {
	b.Reset()
	for _, n := range s.Nodes {
		b.nodes[n.Name] = n
		b.ring.Insert(n.Name, types.VNodeCount(n.Weight))
	}
}
