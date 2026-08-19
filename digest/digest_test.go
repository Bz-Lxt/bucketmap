package digest_test

import (
	"testing"

	"github.com/Bz-Lxt/bucketmap/digest"
)

func TestSumDeterministic(t *testing.T) {
	if digest.SumString("x") != digest.SumString("x") {
		t.Fatal("sum not deterministic")
	}
	if digest.SumString("x") == digest.SumString("y") {
		t.Fatal("sum collision")
	}
}

func TestEncodeDecodeRoundTrip(t *testing.T) {
	s := digest.Encode([]byte("hello"))
	b, err := digest.Decode(s)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "hello" {
		t.Fatalf("roundtrip = %q", b)
	}
	if _, err := digest.Decode("abc"); err == nil {
		t.Fatal("odd hex should error")
	}
}

func TestShort(t *testing.T) {
	if got := digest.Short("abcdef", 3); got != "abc" {
		t.Fatalf("short = %q", got)
	}
	if got := digest.Short("ab", 5); got != "ab" {
		t.Fatalf("short = %q", got)
	}
}

func TestChainVerify(t *testing.T) {
	if !digest.VerifyChain([]string{"a", "b", "c"}) {
		t.Fatal("chain verify failed")
	}
	if !digest.VerifyChain(nil) {
		t.Fatal("empty chain should verify")
	}
}

func TestNormalizeID(t *testing.T) {
	if got := digest.NormalizeID("  A-B-C "); got != "abc" {
		t.Fatalf("normalize = %q", got)
	}
}
