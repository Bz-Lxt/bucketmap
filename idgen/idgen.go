package idgen

import (
	"fmt"
	"sync/atomic"

	"github.com/Bz-Lxt/bucketmap/clock"
	"github.com/Bz-Lxt/bucketmap/digest"
)

// seq 是进程内单调递增计数器，保证同毫秒下生成 ID 也不冲突。
var seq uint64

// Next 以 prefix 为前缀、当前北京时间与计数器为后缀，生成短摘要 ID。
func Next(prefix string, clk clock.Clock) string {
	if clk == nil {
		clk = clock.Beijing{}
	}
	n := atomic.AddUint64(&seq, 1)
	raw := fmt.Sprintf("%s|%s|%d", prefix, clock.Format(clk.Now()), n)
	return digest.SumString(raw)
}

// Short 取摘要前 16 字符做短标识。
func Short(id string) string { return digest.Short(id, 16) }

// Many 批量生成 n 个 ID；n<=0 返回 nil。
func Many(prefix string, n int) []string {
	if n <= 0 {
		return nil
	}
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		out = append(out, Next(prefix, nil))
	}
	return out
}

// Tag 生成节点标签：prefix + 索引的摘要前缀。
func Tag(prefix string, idx int) string {
	raw := fmt.Sprintf("%s|%d", prefix, idx)
	return digest.Short(digest.SumString(raw), 12)
}
