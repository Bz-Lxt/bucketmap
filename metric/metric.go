package metric

import "sync"

// Counters 是一个命名计数器集合，线程安全。
type Counters struct {
	mu       sync.RWMutex
	counters map[string]*Counter
}

// New 构造一个空集合。
func New() *Counters { return &Counters{counters: make(map[string]*Counter)} }

// Get 取或建一个计数器。
func (c *Counters) Get(name string) *Counter {
	c.mu.RLock()
	if v, ok := c.counters[name]; ok {
		c.mu.RUnlock()
		return v
	}
	c.mu.RUnlock()
	c.mu.Lock()
	defer c.mu.Unlock()
	if v, ok := c.counters[name]; ok {
		return v
	}
	v := newCounter(name)
	c.counters[name] = v
	return v
}

// Add 给指定计数器加 n。
func (c *Counters) Add(name string, n int64) int64 { return c.Get(name).Add(n) }

// Inc 给指定计数器加 1。
func (c *Counters) Inc(name string) int64 { return c.Add(name, 1) }

// Snapshot 返回所有计数器当前值的快照。
func (c *Counters) Snapshot() map[string]int64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]int64, len(c.counters))
	for k, v := range c.counters {
		out[k] = v.Value()
	}
	return out
}

// Reset 全部归零并返回旧快照。
func (c *Counters) Reset() map[string]int64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]int64, len(c.counters))
	for k, v := range c.counters {
		out[k] = v.Reset()
	}
	return out
}

// Names 返回所有计数器名，按字母序。
func (c *Counters) Names() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]string, 0, len(c.counters))
	for k := range c.counters {
		out = append(out, k)
	}
	return out
}
