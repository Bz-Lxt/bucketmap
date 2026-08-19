package metric

import (
	"sync"
	"time"
)

// Rate 在计数基础上提供单位时间内的速率快照，用于运维页展示。
type Rate struct {
	mu      sync.Mutex
	window  time.Duration
	total   int64
	bucket  int64
	since   time.Time
	clk     func() time.Time
}

// NewRate 构造一个以 window 为窗口的速率计；window<=0 退化为 1 分钟。
func NewRate(window time.Duration, now func() time.Time) *Rate {
	if window <= 0 {
		window = time.Minute
	}
	if now == nil {
		now = time.Now
	}
	return &Rate{window: window, since: now(), clk: now}
}

// Add 累加一次事件，并按窗口滚动清零。
func (r *Rate) Add(n int64) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tick()
	r.total += n
	r.bucket += n
	return r.total
}

// PerSecond 返回当前窗口内的近似每秒速率。
func (r *Rate) PerSecond() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tick()
	elapsed := r.clk().Sub(r.since)
	if elapsed <= 0 {
		return 0
	}
	return float64(r.bucket) / elapsed.Seconds()
}

// Total 返回累计事件数。
func (r *Rate) Total() int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.total
}

// tick 在锁内调用：窗口过半则重置窗口起点与桶。
func (r *Rate) tick() {
	now := r.clk()
	if now.Sub(r.since) >= r.window {
		r.since = now
		r.bucket = 0
	}
}
