package metric

import "sync/atomic"

// Counter 是单个整型计数器，原子更新。
type Counter struct {
	name  string
	value int64
}

func newCounter(name string) *Counter { return &Counter{name: name} }

// Name 返回计数器名。
func (c *Counter) Name() string { return c.name }

// Add 增加一个值并返回新值。
func (c *Counter) Add(n int64) int64 { return atomic.AddInt64(&c.value, n) }

// Value 返回当前值。
func (c *Counter) Value() int64 { return atomic.LoadInt64(&c.value) }

// Reset 归零。
func (c *Counter) Reset() int64 { return atomic.SwapInt64(&c.value, 0) }
