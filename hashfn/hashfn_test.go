package hashfn_test

import (
	"testing"

	"github.com/Bz-Lxt/bucketmap/hashfn"
)

func TestSlotStable(t *testing.T) {
	a := hashfn.Slot("hello")
	b := hashfn.Slot("hello")
	if a != b {
		t.Fatal("slot not stable")
	}
	if hashfn.Slot("hello") == hashfn.Slot("world") {
		t.Fatal("distinct keys collide")
	}
}

func TestVNodeKeyDistinct(t *testing.T) {
	if hashfn.VNodeKey("a", 0) == hashfn.VNodeKey("a", 1) {
		t.Fatal("vnode keys collide")
	}
	if hashfn.VNodeKey("a", 0) == hashfn.VNodeKey("b", 0) {
		t.Fatal("distinct nodes collide")
	}
}

func TestInRangeWraparound(t *testing.T) {
	if !hashfn.InRange(5, 0, 10) {
		t.Fatal("5 in [0,10)")
	}
	if hashfn.InRange(10, 0, 10) {
		t.Fatal("10 not in [0,10)")
	}
	// 回绕区间 [high, low)
	if !hashfn.InRange(hashfn.RingSize-1, hashfn.RingSize-10, 10) {
		t.Fatal("wraparound high end")
	}
	if !hashfn.InRange(5, hashfn.RingSize-10, 10) {
		t.Fatal("wraparound low end")
	}
}
