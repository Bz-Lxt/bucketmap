package hashfn

import (
	"crypto/sha256"
	"encoding/binary"
	"hash/fnv"
)

// RingSize 是哈希环的虚拟空间大小，等于 2^64。
// 用 uint64 的最大值代表环空间上界（开区间）。
const RingSize uint64 = ^uint64(0)

// HashFNV 用 FNV-1a 把字节串映射到 uint64，速度快、分布均匀，
// 适合一致性哈希里给键与虚拟节点定位槽位。
func HashFNV(data []byte) uint64 {
	h := fnv.New64a()
	_, _ = h.Write(data)
	return h.Sum64()
}

// HashSHA 用 sha256 取前 8 字节做 uint64，分布更雪崩，用于校验与段文件。
func HashSHA(data []byte) uint64 {
	sum := sha256.Sum256(data)
	return binary.BigEndian.Uint64(sum[:8])
}

// VNodeKey 构造虚拟节点在环上的定位键：节点名 + "#" + 序号。
// 固定分隔符确保不同节点名不会产生冲突的前缀。
func VNodeKey(node string, idx int) string {
	return node + "#" + itoa(idx)
}

// Slot 把任意键映射到 [0, RingSize) 的槽位。FNV 已落在 64 位全域。
func Slot(key string) uint64 {
	return HashFNV([]byte(key))
}

// itoa 是一个不依赖 strconv 的轻量整数转字符串，避免在热路径里分配。
func itoa(n int) string {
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

// Distance 计算两个槽位在环上的顺时针距离 (to - from + R) % R。
func Distance(from, to uint64) uint64 {
	if to >= from {
		return to - from
	}
	return RingSize - from + to + 1
}

// InRange 判断 slot 是否落在 [start, end) 的顺时针区间，处理回绕。
func InRange(slot, start, end uint64) bool {
	if start == end {
		return slot != start
	}
	if start < end {
		return slot >= start && slot < end
	}
	return slot >= start || slot < end
}
