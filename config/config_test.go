package config_test

import (
	"testing"

	"github.com/Bz-Lxt/bucketmap/config"
)

func TestNormalize(t *testing.T) {
	c, err := config.Normalize(config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Dir != "data" || c.Addr != ":8080" || c.Web != "web" {
		t.Fatalf("defaults = %+v", c)
	}
	if _, err := config.Normalize(config.Config{Dir: "x", Addr: "bad"}); err == nil {
		t.Fatal("bad addr should error")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("BUCKETMAP_DIR", "/tmp/x")
	t.Setenv("BUCKETMAP_ADDR", ":9999")
	c := config.FromEnv(config.Config{Dir: "d", Addr: ":1", Web: "w"})
	if c.Dir != "/tmp/x" || c.Addr != ":9999" || c.Web != "w" {
		t.Fatalf("env = %+v", c)
	}
}

func TestValidate(t *testing.T) {
	if !config.ValidDir("data") {
		t.Fatal("valid dir")
	}
	if config.ValidDir("/") {
		t.Fatal("root dir invalid")
	}
	if !config.ValidAddr(":8080") {
		t.Fatal("valid addr")
	}
	if config.ValidAddr("bad") {
		t.Fatal("addr without colon invalid")
	}
}

func TestSplitHostPort(t *testing.T) {
	h, p := config.SplitHostPort(":8080")
	if h != "" || p != "8080" {
		t.Fatalf("split = %s/%s", h, p)
	}
	h, p = config.SplitHostPort("127.0.0.1:8080")
	if h != "127.0.0.1" || p != "8080" {
		t.Fatalf("split = %s/%s", h, p)
	}
}
