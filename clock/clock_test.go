package clock_test

import (
	"testing"
	"time"

	"github.com/Bz-Lxt/bucketmap/clock"
)

func TestBeijingZone(t *testing.T) {
	now := clock.Beijing{}.Now()
	if _, off := now.Zone(); off != int(clock.Offset.Seconds()) {
		t.Fatalf("zone offset = %d, want %d", off, int(clock.Offset.Seconds()))
	}
}

func TestFormatParseRoundTrip(t *testing.T) {
	original := time.Date(2026, 8, 19, 16, 4, 6, 0, clock.Zone())
	s := clock.Format(original)
	got, err := clock.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Equal(original) {
		t.Fatalf("roundtrip %q -> %v, want %v", s, got, original)
	}
	if clock.Format(time.Time{}) != "" {
		t.Fatal("zero time should format empty")
	}
}

func TestStepClockAdvances(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone())
	s := clock.NewStep(start, time.Second)
	a := s.Now()
	b := s.Now()
	if !b.After(a) {
		t.Fatalf("step should advance: a=%v b=%v", a, b)
	}
}

func TestManualClock(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, clock.Zone())
	m := clock.NewManual(start)
	if !m.Now().Equal(start) {
		t.Fatal("manual now should equal start")
	}
	m.Advance(time.Minute)
	if m.Now().Sub(start) != time.Minute {
		t.Fatalf("after advance = %v", m.Now().Sub(start))
	}
}
