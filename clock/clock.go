package clock

import (
	"sync"
	"time"
)

// Offset 是北京时间相对 UTC 的固定偏移（东八区 +08:00）。
const Offset = 8 * time.Hour

// Clock 抽象时间来源，便于在测试里注入固定/步进时钟。
type Clock interface {
	// Now 返回当前业务时间，时区恒为 Asia/Shanghai。
	Now() time.Time
}

// Beijing 是默认时钟，取系统时间并落到东八区。
// 截断到秒，避免纳秒抖动进入持久化层造成判定困难。
type Beijing struct{}

func (Beijing) Now() time.Time {
	return time.Now().In(Zone()).Truncate(time.Second)
}

// Fixed 返回一个恒定不变的时间，用于单测断言。
type Fixed struct{ T time.Time }

func (f Fixed) Now() time.Time { return f.T.In(Zone()) }

// Step 每次调用向前推进固定步长，用于需要时间递增的场景。
type Step struct {
	mu   sync.Mutex
	next time.Time
	step time.Duration
}

// NewStep 构造一个从 start 开始按 step 递增的时钟；step 非正数时退化为 1 秒。
func NewStep(start time.Time, step time.Duration) *Step {
	if step <= 0 {
		step = time.Second
	}
	return &Step{next: start.In(Zone()), step: step}
}

func (s *Step) Now() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	cur := s.next
	s.next = s.next.Add(s.step)
	return cur
}

// Manual 允许外部直接设置当前时间，便于测试按需推进。
type Manual struct {
	mu  sync.Mutex
	now time.Time
}

func NewManual(start time.Time) *Manual {
	return &Manual{now: start.In(Zone())}
}

func (m *Manual) Now() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.now
}

func (m *Manual) Set(t time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = t.In(Zone())
}

func (m *Manual) Advance(d time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = m.now.Add(d)
}

// Default 返回全局默认时钟；nil 入参时回退到 Beijing。
func Default(c Clock) Clock {
	if c == nil {
		return Beijing{}
	}
	return c
}
