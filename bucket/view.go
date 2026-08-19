package bucket

import (
	"sort"

	"github.com/Bz-Lxt/bucketmap/types"
)

// SortedNodes 返回按名字升序的节点副本，便于持久化与展示时稳定顺序。
func (b *Bucket) SortedNodes() []types.Node {
	out := b.Nodes()
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Names 返回节点名列表，升序。
func (b *Bucket) Names() []string {
	out := make([]string, 0, len(b.nodes))
	for n := range b.nodes {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// TotalWeight 返回全部节点权重之和。
func (b *Bucket) TotalWeight() int {
	var sum int
	for _, n := range b.nodes {
		sum += n.Weight
	}
	return sum
}

// Describe 返回桶的简短描述：节点数 / 权重和 / 虚拟槽位总数。
func (b *Bucket) Describe() string {
	return itoa2(b.Count()) + "/" + itoa2(b.TotalWeight()) + "/" + itoa2(b.ring.Len())
}

func itoa2(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
