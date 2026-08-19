package ring

import (
	"sort"

	"github.com/Bz-Lxt/bucketmap/hashfn"
	"github.com/Bz-Lxt/bucketmap/types"
)

// Slot 是环上的一个虚拟槽位，记录槽位号与归属节点。
type Slot struct {
	Pos  uint64 `json:"pos"`
	Node string `json:"node"`
	Idx  int    `json:"idx"`
}

// Ring 是一致性哈希环的内存表示。
// slots 按 Pos 升序排列，二分查找定位键；owner[pos] -> node 反查归属。
type Ring struct {
	slots []Slot
}

// New 返回一个空环。
func New() *Ring { return &Ring{} }

// Len 返回虚拟槽位总数。
func (r *Ring) Len() int { return len(r.slots) }

// Empty 判断是否没有任何槽位。
func (r *Ring) Empty() bool { return len(r.slots) == 0 }

// Slots 返回槽位切片的副本，防止外部修改内部状态。
func (r *Ring) Slots() []Slot {
	out := make([]Slot, len(r.slots))
	copy(out, r.slots)
	return out
}

// Insert 为 node 插入 count 个虚拟槽位，槽位号由 hashfn.Slot(node#idx) 决定。
// 重复调用会累加；插入后保持升序。
func (r *Ring) Insert(node string, count int) {
	if count <= 0 {
		return
	}
	for i := 0; i < count; i++ {
		key := hashfn.VNodeKey(node, i)
		r.slots = append(r.slots, Slot{
			Pos:  hashfn.Slot(key),
			Node: node,
			Idx:  i,
		})
	}
	sort.Slice(r.slots, func(i, j int) bool {
		return r.slots[i].Pos < r.slots[j].Pos
	})
}

// Remove 删除 node 的全部虚拟槽位，返回被删数量。
func (r *Ring) Remove(node string) int {
	kept := r.slots[:0]
	removed := 0
	for _, s := range r.slots {
		if s.Node == node {
			removed++
			continue
		}
		kept = append(kept, s)
	}
	r.slots = kept
	sort.Slice(r.slots, func(i, j int) bool {
		return r.slots[i].Pos < r.slots[j].Pos
	})
	return removed
}

// Locate 顺时针找到首个槽位号 >= keySlot 的槽位，返回其归属节点。
// 环为空返回空串与 false。命中后处理回绕（取环首）。
func (r *Ring) Locate(keySlot uint64) (string, bool) {
	if r.Empty() {
		return "", false
	}
	idx := sort.Search(len(r.slots), func(i int) bool {
		return r.slots[i].Pos >= keySlot
	})
	if idx >= len(r.slots) {
		idx = 0
	}
	return r.slots[idx].Node, true
}

// LocateSlot 与 Locate 一致，但额外返回命中的槽位详情。
func (r *Ring) LocateSlot(keySlot uint64) (Slot, bool) {
	if r.Empty() {
		return Slot{}, false
	}
	idx := sort.Search(len(r.slots), func(i int) bool {
		return r.slots[i].Pos >= keySlot
	})
	if idx >= len(r.slots) {
		idx = 0
	}
	return r.slots[idx], true
}

// Owners 返回当前环上所有节点名（去重、保序）。
func (r *Ring) Owners() []string {
	seen := make(map[string]struct{}, len(r.slots))
	out := make([]string, 0, len(r.slots))
	for _, s := range r.slots {
		if _, ok := seen[s.Node]; ok {
			continue
		}
		seen[s.Node] = struct{}{}
		out = append(out, s.Node)
	}
	return out
}

// Range 在 [from, to) 顺时针区间内列举槽位，按环序返回。
// from>=to 时按回绕处理：先列 [from, end) 再列 [0, to)。
func (r *Ring) Range(from, to uint64) []Slot {
	if r.Empty() {
		return nil
	}
	out := make([]Slot, 0, 8)
	if from <= to {
		for _, s := range r.slots {
			if s.Pos >= from && s.Pos < to {
				out = append(out, s)
			}
		}
		return out
	}
	for _, s := range r.slots {
		if s.Pos >= from || s.Pos < to {
			out = append(out, s)
		}
	}
	return out
}

// Snapshot 返回环当前的可序列化快照。
func (r *Ring) Snapshot(seq uint64, stamp string) types.Snapshot {
	slots := make([]uint64, len(r.slots))
	owner := make([]string, len(r.slots))
	for i, s := range r.slots {
		slots[i] = s.Pos
		owner[i] = s.Node
	}
	owners := r.Owners()
	nodes := make([]types.Node, 0, len(owners))
	for _, name := range owners {
		nodes = append(nodes, types.Node{Name: name, Status: types.StatusActive})
	}
	return types.Snapshot{Nodes: nodes, Slots: slots, Owner: owner, Seq: seq, Stamp: stamp}
}
