package ring

import (
	"sort"

	"github.com/Bz-Lxt/bucketmap/hashfn"
)

// Interval 是环上的一段顺时针半开区间 [Start, End)，用于 Migrate 计算迁出范围。
type Interval struct {
	Start uint64
	End   uint64
}

// SlotsOf 返回节点 node 在环上的全部槽位号，升序。
func (r *Ring) SlotsOf(node string) []uint64 {
	out := make([]uint64, 0, 8)
	for _, s := range r.slots {
		if s.Node == node {
			out = append(out, s.Pos)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Intervals 返回节点 node 当前在环上拥有的顺时针区间集合。
// 相邻同节点的槽位会被合并成一个区间 [a, b)。
func (r *Ring) Intervals(node string) []Interval {
	if r.Empty() {
		return nil
	}
	var out []Interval
	var start uint64
	open := false
	for _, s := range r.slots {
		if s.Node == node {
			if !open {
				start = s.Pos
				open = true
			}
		} else if open {
			out = append(out, Interval{Start: start, End: s.Pos})
			open = false
		}
	}
	if open {
		// 节点持有了环尾到环首的回绕区间。
		if len(r.slots) > 0 {
			out = append(out, Interval{Start: start, End: r.slots[0].Pos})
		}
	}
	return out
}

// OwnerAt 返回槽位号 pos 的顺时针归属节点（与 Locate 一致）。
func (r *Ring) OwnerAt(pos uint64) (string, bool) {
	return r.Locate(pos)
}

// Partition 把 keys 按 Locate 结果分桶，返回 node -> keys 的映射。
// 用于 Rebalance 时统计每个节点当前承担的键集合。
func (r *Ring) Partition(keys []string) map[string][]string {
	out := make(map[string][]string)
	for _, k := range keys {
		node, ok := r.Locate(hashfn.Slot(k))
		if !ok {
			continue
		}
		out[node] = append(out[node], k)
	}
	return out
}

// Migrations 计算 from 节点被摘除后，其键应迁移到哪些目标节点。
// 返回每个键的目标节点；目标按顺时针下一节点确定，且排除 from 自身。
func (r *Ring) Migrations(from string, keys []string) map[string]string {
	out := make(map[string]string, len(keys))
	// 构造一个临时视图：跳过 from 节点的槽位。
	other := make([]Slot, 0, len(r.slots))
	for _, s := range r.slots {
		if s.Node == from {
			continue
		}
		other = append(other, s)
	}
	for _, k := range keys {
		ks := hashfn.Slot(k)
		idx := sort.Search(len(other), func(i int) bool {
			return other[i].Pos >= ks
		})
		if idx >= len(other) {
			idx = 0
		}
		if idx < len(other) {
			out[k] = other[idx].Node
		}
	}
	return out
}
