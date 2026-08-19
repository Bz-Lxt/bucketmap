package web_test

import (
	"strings"
	"testing"

	"github.com/Bz-Lxt/bucketmap/web"
)

func TestIndexContainsTitle(t *testing.T) {
	b := web.Index()
	if len(b) == 0 {
		t.Fatal("index empty")
	}
	if !strings.Contains(string(b), "bucketmap") {
		t.Fatalf("index missing title")
	}
}

func TestFSReadable(t *testing.T) {
	if web.FS() == nil {
		t.Fatal("FS nil")
	}
}
