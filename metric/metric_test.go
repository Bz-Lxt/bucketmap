package metric_test

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/bucketmap/metric"
)

func TestCounterAddSnapshot(t *testing.T) {
	c := metric.New()
	c.Inc("join")
	c.Inc("join")
	c.Add("leave", 2)
	snap := c.Snapshot()
	if snap["join"] != 2 {
		t.Fatalf("join = %d", snap["join"])
	}
	if snap["leave"] != 2 {
		t.Fatalf("leave = %d", snap["leave"])
	}
}

func TestCounterReset(t *testing.T) {
	c := metric.New()
	c.Inc("x")
	c.Inc("x")
	old := c.Reset()
	if old["x"] != 2 {
		t.Fatalf("reset old = %d", old["x"])
	}
	if c.Snapshot()["x"] != 0 {
		t.Fatal("reset did not clear")
	}
}

func TestRate(t *testing.T) {
	now := time.Now()
	r := metric.NewRate(time.Second, func() time.Time { return now })
	r.Add(10)
	if r.Total() != 10 {
		t.Fatalf("total = %d", r.Total())
	}
	// PerSecond 在 0 耗时下返回 0（窗口未滚动）
	if r.PerSecond() < 0 {
		t.Fatal("rate negative")
	}
}

func TestNames(t *testing.T) {
	c := metric.New()
	c.Inc("a")
	c.Inc("b")
	if len(c.Names()) != 2 {
		t.Fatalf("names = %v", c.Names())
	}
}
