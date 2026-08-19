package segment_test

import (
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/bucketmap/segment"
	"github.com/Bz-Lxt/bucketmap/types"
)

func TestWriteReadLatest(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "segments")
	d, err := segment.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	s1 := types.Snapshot{Seq: 1, Stamp: "a", Nodes: []types.Node{{Name: "x"}}}
	if _, err := d.Write(s1); err != nil {
		t.Fatal(err)
	}
	s2 := types.Snapshot{Seq: 2, Stamp: "b", Nodes: []types.Node{{Name: "y"}}}
	if _, err := d.Write(s2); err != nil {
		t.Fatal(err)
	}
	got, _, err := d.Latest()
	if err != nil {
		t.Fatal(err)
	}
	if got.Seq != 2 {
		t.Fatalf("latest seq = %d, want 2", got.Seq)
	}
	list, err := d.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("list = %d, want 2", len(list))
	}
	read, err := d.Read(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(read.Nodes) != 1 || read.Nodes[0].Name != "x" {
		t.Fatalf("read s1 = %+v", read)
	}
}

func TestTruncateBefore(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "segments")
	d, err := segment.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	for i := uint64(1); i <= 5; i++ {
		if _, err := d.Write(types.Snapshot{Seq: i, Stamp: "s"}); err != nil {
			t.Fatal(err)
		}
	}
	n, err := d.TruncateBefore(4)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Fatalf("truncated = %d, want 3", n)
	}
	list, _ := d.List()
	if len(list) != 2 {
		t.Fatalf("after truncate = %d, want 2", len(list))
	}
}

func TestLatestEmpty(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "segments")
	d, err := segment.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.Latest(); err != types.ErrNotFound {
		t.Fatalf("empty latest err = %v, want ErrNotFound", err)
	}
}
