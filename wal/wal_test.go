package wal_test

import (
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/bucketmap/wal"
)

func TestAppendAndReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	recs, err := wal.ReplayFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 0 {
		t.Fatalf("fresh replay = %d, want 0", len(recs))
	}
	if err := j.Append(wal.Record{Op: "join", Body: []byte(`{"name":"a"}`), Stamp: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := j.Append(wal.Record{Op: "leave", Body: []byte(`{"name":"a"}`), Stamp: "y"}); err != nil {
		t.Fatal(err)
	}
	recs, err = wal.ReplayFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 2 {
		t.Fatalf("replay = %d, want 2", len(recs))
	}
	if recs[0].Op != "join" || recs[1].Op != "leave" {
		t.Fatalf("ops = %q,%q", recs[0].Op, recs[1].Op)
	}
	if wal.LastSeq(recs) != recs[1].Seq {
		t.Fatal("LastSeq mismatch")
	}
}

func TestTruncatePrefix(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "journal.wal")
	j, err := wal.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer j.Close()
	for i := 0; i < 5; i++ {
		if err := j.Append(wal.Record{Op: "join", Body: []byte(`{}`), Stamp: "s"}); err != nil {
			t.Fatal(err)
		}
	}
	recs, _ := wal.ReplayFile(path)
	keep := recs[2].Seq
	if err := j.TruncatePrefix(keep); err != nil {
		t.Fatal(err)
	}
	recs, _ = wal.ReplayFile(path)
	if len(recs) != 3 {
		t.Fatalf("after truncate = %d, want 3", len(recs))
	}
	for _, r := range recs {
		if r.Seq < keep {
			t.Fatalf("kept seq %d < keep %d", r.Seq, keep)
		}
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	rec := wal.Record{Op: "join", Seq: 7, Body: []byte(`{"name":"a","weight":3}`), Stamp: "now"}
	frame, err := wal.Encode(rec)
	if err != nil {
		t.Fatal(err)
	}
	got, err := wal.Decode(frame)
	if err != nil {
		t.Fatal(err)
	}
	if got.Op != rec.Op || got.Seq != rec.Seq || string(got.Body) != string(rec.Body) {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
}

func TestDecodeBadMagic(t *testing.T) {
	_, err := wal.Decode([]byte{0, 0, 0, 0, 0, 0, 0, 1, 'x'})
	if err == nil {
		t.Fatal("bad magic should error")
	}
}
