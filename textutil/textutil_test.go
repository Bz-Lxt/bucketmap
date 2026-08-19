package textutil_test

import (
	"testing"

	"github.com/Bz-Lxt/bucketmap/textutil"
)

func TestClip(t *testing.T) {
	if textutil.Clip("hello", 3) != "hel" {
		t.Fatal("clip")
	}
	if textutil.Clip("  hi  ", 0) != "hi" {
		t.Fatal("clip trim")
	}
}

func TestNonEmpty(t *testing.T) {
	if !textutil.NonEmpty("x") || textutil.NonEmpty("  ") {
		t.Fatal("nonempty")
	}
}

func TestSplitJoinCSV(t *testing.T) {
	got := textutil.SplitCSV("a, b ,, c")
	if len(got) != 3 || got[2] != "c" {
		t.Fatalf("split = %v", got)
	}
	if textutil.JoinCSV([]string{"a", "", "b"}) != "a,b" {
		t.Fatal("join")
	}
}

func TestChunkConcat(t *testing.T) {
	parts := textutil.Chunk([]byte("abcdef"), 2)
	if len(parts) != 3 {
		t.Fatalf("chunk len = %d", len(parts))
	}
	if string(textutil.Concat(parts)) != "abcdef" {
		t.Fatal("concat")
	}
}

func TestDedup(t *testing.T) {
	got := textutil.Dedup([]string{"a", "b", "a", "c"})
	if len(got) != 3 || got[1] != "b" {
		t.Fatalf("dedup = %v", got)
	}
}
