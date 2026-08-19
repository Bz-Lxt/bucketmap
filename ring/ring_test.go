package ring

import (
	"testing"

	"github.com/Bz-Lxt/bucketmap/hashfn"
)

func TestRingEmptyLocate(t *testing.T) {
	r := New()
	if _, ok := r.Locate(hashfn.Slot("hello")); ok {
		t.Fatal("empty ring should not locate")
	}
}

func TestRingInsertAndLocate(t *testing.T) {
	r := New()
	r.Insert("a", 64)
	r.Insert("b", 64)
	r.Insert("c", 64)
	if r.Len() != 192 {
		t.Fatalf("vnode count = %d, want 192", r.Len())
	}
	node, ok := r.Locate(hashfn.Slot("customer-42"))
	if !ok || node == "" {
		t.Fatalf("locate failed: %q", node)
	}
	owners := r.Owners()
	if len(owners) != 3 {
		t.Fatalf("owners = %d, want 3", len(owners))
	}
}

func TestRingRemoveReassignsKeys(t *testing.T) {
	r := New()
	r.Insert("a", 64)
	r.Insert("b", 64)
	r.Insert("c", 64)
	ks := hashfn.Slot("customer-42")
	before, _ := r.Locate(ks)
	n := r.Remove(before)
	if n == 0 {
		t.Fatal("remove removed nothing")
	}
	after, ok := r.Locate(ks)
	if !ok {
		t.Fatal("locate after remove failed")
	}
	if after == before {
		t.Fatalf("key still on removed node %q", before)
	}
}

func TestRingMigrationsExcludesSelf(t *testing.T) {
	r := New()
	r.Insert("a", 64)
	r.Insert("b", 64)
	keys := []string{"k1", "k2", "k3", "k4"}
	moves := r.Migrations("a", keys)
	for k, target := range moves {
		if target == "a" {
			t.Fatalf("key %s routed back to removed node a", k)
		}
	}
}
