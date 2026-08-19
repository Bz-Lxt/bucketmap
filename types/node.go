package types

// DefaultVNodes 是每个单位权重对应的虚拟节点数下限。
// 权重越大，环上分布的虚拟节点越多，键的分布越均匀。
const DefaultVNodes = 64

// MaxWeight 限制单节点权重上限，避免构造数百万虚拟槽。
const MaxWeight = 64

// MaxKeyLen 限制单键最大字节长度。
const MaxKeyLen = 512

// MaxNodeName 限制节点名长度。
const MaxNodeName = 128

// DefaultReplica 是 Migrate 列举迁出键时的默认批次大小。
const DefaultReplica = 256

// ApplyWeight 把用户输入的权重归一化到 [1, MaxWeight]。
// 零或负数退化成 1，避免节点在环上没有任何槽位。
func ApplyWeight(w int) int {
	if w < 1 {
		return 1
	}
	if w > MaxWeight {
		return MaxWeight
	}
	return w
}

// VNodeCount 按权重计算虚拟节点数量：权重 * 默认倍数，但不少于默认倍数。
func VNodeCount(weight int) int {
	w := ApplyWeight(weight)
	n := w * DefaultVNodes
	if n < DefaultVNodes {
		n = DefaultVNodes
	}
	return n
}

// CloneNode 返回节点的副本，防止外部拿到内部结构后就地修改。
func CloneNode(n Node) Node { return n }

// CloneNodes 返回节点切片的深拷贝。
func CloneNodes(in []Node) []Node {
	if len(in) == 0 {
		return nil
	}
	out := make([]Node, len(in))
	copy(out, in)
	return out
}

// CloneStrings 返回字符串切片的深拷贝。
func CloneStrings(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	out := make([]string, len(in))
	copy(out, in)
	return out
}

// SumWeight 汇总节点切片的总权重。
func SumWeight(nodes []Node) int {
	var sum int
	for _, n := range nodes {
		sum += n.Weight
	}
	return sum
}

// FindNode 在节点切片里按名字查找；未找到返回 nil。
func FindNode(nodes []Node, name string) *Node {
	for i := range nodes {
		if nodes[i].Name == name {
			return &nodes[i]
		}
	}
	return nil
}
