package store_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/bucketmap/clock"
	"github.com/Bz-Lxt/bucketmap/store"
	"github.com/Bz-Lxt/bucketmap/types"
	"github.com/Bz-Lxt/bucketmap/wal"
)

func openDB(t *testing.T) *store.DB {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	db, err := store.Open(filepath.Join(dir, "bucket.sqlite"), clock.Beijing{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestNodeCRUD(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	if err := db.PutNode(ctx, types.Node{Name: "a", Weight: 2, Status: types.StatusActive, VNodes: 128}); err != nil {
		t.Fatal(err)
	}
	got, err := db.GetNode(ctx, "a")
	if err != nil {
		t.Fatal(err)
	}
	if got.Weight != 2 || got.VNodes != 128 {
		t.Fatalf("node = %+v", got)
	}
	if _, err := db.GetNode(ctx, "missing"); !errors.Is(err, types.ErrNotFound) {
		t.Fatalf("missing err = %v, want ErrNotFound", err)
	}
	nodes, err := db.ListNodes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 1 {
		t.Fatalf("count = %d, want 1", len(nodes))
	}
	if err := db.DeleteNode(ctx, "a"); err != nil {
		t.Fatal(err)
	}
	if c, _ := db.CountNodes(ctx); c != 0 {
		t.Fatalf("after delete count = %d", c)
	}
}

func TestPlacementReassign(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	_ = db.PutNode(ctx, types.Node{Name: "a", Weight: 1, Status: types.StatusActive, VNodes: 64})
	_ = db.PutNode(ctx, types.Node{Name: "b", Weight: 1, Status: types.StatusActive, VNodes: 64})
	for _, k := range []string{"k1", "k2", "k3"} {
		if err := db.PutPlacement(ctx, types.Placement{Key: k, Node: "a", Slot: 1}); err != nil {
			t.Fatal(err)
		}
	}
	n, err := db.ReassignPlacement(ctx, "a", "b")
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("reassigned = %d, want 3", n)
	}
	ps, err := db.PlacementsOf(ctx, "b")
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 3 {
		t.Fatalf("b holds = %d, want 3", len(ps))
	}
}

func TestJournalRoundTrip(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	for i, op := range []string{"join", "leave", "rebalance"} {
		seq := uint64(i + 1)
		if err := db.AppendJournal(ctx, wal.Record{Seq: seq, Op: op, Body: []byte(`{}`), Stamp: "s"}); err != nil {
			t.Fatal(err)
		}
	}
	last, err := db.LastJournalSeq(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if last != 3 {
		t.Fatalf("last seq = %d, want 3", last)
	}
	all, err := db.AllJournal(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("all journal = %d, want 3", len(all))
	}
	if err := db.TruncateJournalBefore(ctx, 3); err != nil {
		t.Fatal(err)
	}
	all, _ = db.AllJournal(ctx)
	if len(all) != 1 {
		t.Fatalf("after truncate = %d, want 1", len(all))
	}
}

func TestMeta(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	if v, _ := db.Meta(ctx, "k"); v != "" {
		t.Fatalf("fresh meta = %q", v)
	}
	if err := db.SetMeta(ctx, "k", "v1"); err != nil {
		t.Fatal(err)
	}
	if v, _ := db.Meta(ctx, "k"); v != "v1" {
		t.Fatalf("meta = %q", v)
	}
	if err := db.SetMeta(ctx, "k", "v2"); err != nil {
		t.Fatal(err)
	}
	if v, _ := db.Meta(ctx, "k"); v != "v2" {
		t.Fatalf("meta = %q", v)
	}
}
