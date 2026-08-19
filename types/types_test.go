package types_test

import (
	"testing"

	"github.com/Bz-Lxt/bucketmap/types"
)

func TestApplyWeight(t *testing.T) {
	if types.ApplyWeight(0) != 1 {
		t.Fatal("zero weight should become 1")
	}
	if types.ApplyWeight(-5) != 1 {
		t.Fatal("neg weight should become 1")
	}
	if types.ApplyWeight(1000) != types.MaxWeight {
		t.Fatal("large weight should cap")
	}
	if types.ApplyWeight(3) != 3 {
		t.Fatal("normal weight should pass")
	}
}

func TestVNodeCount(t *testing.T) {
	if types.VNodeCount(1) != types.DefaultVNodes {
		t.Fatal("weight 1 vnode count")
	}
	if types.VNodeCount(2) != 2*types.DefaultVNodes {
		t.Fatal("weight 2 vnode count")
	}
}

func TestCloneNodes(t *testing.T) {
	in := []types.Node{{Name: "a", Weight: 1}}
	out := types.CloneNodes(in)
	if len(out) != 1 || out[0].Name != "a" {
		t.Fatal("clone nodes")
	}
	if types.CloneNodes(nil) != nil {
		t.Fatal("clone nil")
	}
}

func TestIsCanceled(t *testing.T) {
	if !types.IsCanceled(types.ErrCanceled) {
		t.Fatal("ErrCanceled should be canceled")
	}
	if types.IsCanceled(types.ErrNotFound) {
		t.Fatal("ErrNotFound not canceled")
	}
}
