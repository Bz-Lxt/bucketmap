package idgen_test

import (
	"testing"

	"github.com/Bz-Lxt/bucketmap/clock"
	"github.com/Bz-Lxt/bucketmap/idgen"
)

func TestNextUnique(t *testing.T) {
	a := idgen.Next("n", clock.Beijing{})
	b := idgen.Next("n", clock.Beijing{})
	if a == b {
		t.Fatal("next not unique")
	}
}

func TestMany(t *testing.T) {
	out := idgen.Many("n", 5)
	if len(out) != 5 {
		t.Fatalf("many len = %d", len(out))
	}
	if idgen.Many("n", 0) != nil {
		t.Fatal("many 0 should be nil")
	}
}

func TestTagStable(t *testing.T) {
	if idgen.Tag("p", 1) != idgen.Tag("p", 1) {
		t.Fatal("tag not stable")
	}
	if idgen.Tag("p", 1) == idgen.Tag("p", 2) {
		t.Fatal("tag collide")
	}
}
