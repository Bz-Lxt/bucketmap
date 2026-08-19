package bucket_test

import (
	"testing"

	"github.com/Bz-Lxt/bucketmap/bucket"
	"github.com/Bz-Lxt/bucketmap/ring"
	"github.com/Bz-Lxt/bucketmap/types"
)

func TestJoinLeaveLocate(t *testing.T) {
	b := bucket.New(ring.New())
	if _, err := b.Locate("key1"); err != types.ErrEmpty {
		t.Fatalf("empty locate err = %v, want ErrEmpty", err)
	}
	if err := b.Join("a", 1); err != nil {
		t.Fatal(err)
	}
	if err := b.Join("b", 2); err != nil {
		t.Fatal(err)
	}
	if err := b.Join("a", 1); err != types.ErrExist {
		t.Fatalf("dup join err = %v, want ErrExist", err)
	}
	p, err := b.Locate("customer-42")
	if err != nil {
		t.Fatal(err)
	}
	if p.Node != "a" && p.Node != "b" {
		t.Fatalf("node = %q, want a or b", p.Node)
	}
	if err := b.Leave("a"); err != nil {
		t.Fatal(err)
	}
	if err := b.Leave("missing"); err != types.ErrNotFound {
		t.Fatalf("leave missing err = %v, want ErrNotFound", err)
	}
	p2, err := b.Locate("customer-42")
	if err != nil {
		t.Fatal(err)
	}
	if p2.Node != "b" {
		t.Fatalf("after leave node = %q, want b", p2.Node)
	}
}

func TestJoinFewKeysChange(t *testing.T) {
	b := bucket.New(ring.New())
	_ = b.Join("a", 1)
	keys := make([]string, 0, 200)
	owner := make(map[string]int, 200)
	for i := 0; i < 200; i++ {
		k := "item-" + itoa(i)
		keys = append(keys, k)
		p, _ := b.Locate(k)
		owner[p.Node]++
	}
	if owner["a"] != 200 {
		t.Fatalf("single node should own all 200 keys, got %d", owner["a"])
	}
	_ = b.Join("b", 1)
	moved := 0
	for _, k := range keys {
		p, _ := b.Locate(k)
		if p.Node == "b" {
			moved++
		}
	}
	if moved == 0 || moved == 200 {
		t.Fatalf("join b moved %d keys, expected some between 0 and 200", moved)
	}
}

func TestLeaveOriginalKeysSurvive(t *testing.T) {
	b := bucket.New(ring.New())
	_ = b.Join("a", 1)
	_ = b.Join("b", 1)
	_ = b.Join("c", 1)
	keys := make([]string, 0, 300)
	for i := 0; i < 300; i++ {
		keys = append(keys, "item-"+itoa(i))
	}
	survive := make(map[string]bool, len(keys))
	for _, k := range keys {
		p, _ := b.Locate(k)
		survive[k] = true
		_ = p
	}
	_ = b.Leave("b")
	for _, k := range keys {
		p, err := b.Locate(k)
		if err != nil {
			t.Fatalf("after leave, key %s lost: %v", k, err)
		}
		if p.Node == "b" {
			t.Fatalf("key %s still on removed node b", k)
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
