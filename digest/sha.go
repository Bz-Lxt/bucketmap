package digest

import (
	"crypto/sha256"
	"encoding/binary"
)

// Sum 对任意字节串计算 sha256，返回十六进制字符串。
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return Encode(sum[:])
}

// SumString 是 Sum 的字符串封装。
func SumString(s string) string { return Sum([]byte(s)) }

// Mix64 把若干字节段混合后取前 8 字节，返回一个 uint64 槽位号。
// 一致性哈希环用它把 (节点名, 虚拟节点序号) 映射到环上的稳定槽位。
func Mix64(parts ...[]byte) uint64 {
	h := sha256.New()
	for _, p := range parts {
		_, _ = h.Write(p)
	}
	sum := h.Sum(nil)
	return binary.BigEndian.Uint64(sum[:8])
}

// Slot 把字符串映射到 [0, RingSize) 的整数槽位。
// 固定除以 2^64，因此结果落在 uint64 全域，调用方再取模即得环位置。
func Slot(s string) uint64 {
	return Mix64([]byte(s))
}

// CRC32 是一个独立的 32 位校验，用于段文件校验头，和 sha256 路径解耦。
func CRC32(body []byte) uint32 {
	var n uint32 = 0xFFFFFFFF
	for _, b := range body {
		n ^= uint32(b)
		for i := 0; i < 8; i++ {
			if n&1 == 1 {
				n = (n >> 1) ^ 0xEDB88320
			} else {
				n >>= 1
			}
		}
	}
	return n ^ 0xFFFFFFFF
}
