package engine_test

// 评判命令（在工作区根目录执行；本文件位于 .gogo/hidden/）：
//   基线 + 本判据（期望全红）:
//     go test -race -count=20 -v -run TestLocateBatchReturnsAllPlacements ./engine/
//   正解 + 本判据（期望全绿）:
//     go test -race -count=20 -v -run TestLocateBatchReturnsAllPlacements ./engine/
//
// 若评测把本文件留在 .gogo/hidden/ 而未拷入 engine/，可改用:
//   go test -race -count=20 -v -run TestLocateBatchReturnsAllPlacements ./.gogo/hidden/
//
// 本判据只断言公开 API 行为：LocateBatch 在限定时间内返回与输入键等长的归属列表。

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/Bz-Lxt/bucketmap/config"
	"github.com/Bz-Lxt/bucketmap/engine"
)

// TestLocateBatchReturnsAllPlacements 要求批量定位在有界时间内返回每个键的归属。
// 当批量定位在单把锁内调用会再次获取同一把锁的入口时，整个调用会卡住不返回，
// 这里的超时分支会使其失败；正常实现则会在远低于超时的时间内返回完整结果。
func TestLocateBatchReturnsAllPlacements(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	eng, err := engine.Open(config.Config{Dir: dir, Addr: ":0", Web: "web"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	// 不调用 eng.Close()：Close 会再次获取引擎锁，而批量定位入口一旦不返回就会
	// 把锁占住，收尾随之卡死，测试函数无法返回。临时目录由测试框架自动回收。
	ctx := context.Background()

	// 加入两个节点，使环非空，保证每个键都能落到一个节点上。
	if _, err := eng.Join(ctx, "alpha", 2); err != nil {
		t.Fatalf("join alpha: %v", err)
	}
	if _, err := eng.Join(ctx, "bravo", 3); err != nil {
		t.Fatalf("join bravo: %v", err)
	}

	// 准备若干键，分批定位；批大小故意取小，使循环至少跑满多片。
	keys := make([]string, 0, 16)
	for i := 0; i < 16; i++ {
		keys = append(keys, "customer-"+strconv.Itoa(i))
	}

	type result struct {
		ps  int
		err error
	}
	done := make(chan result, 1)
	go func() {
		ps, err := eng.LocateBatch(ctx, keys, 2)
		done <- result{ps: len(ps), err: err}
	}()

	select {
	case r := <-done:
		if r.err != nil {
			t.Fatalf("LocateBatch returned error: %v", r.err)
		}
		if r.ps != len(keys) {
			t.Fatalf("LocateBatch returned %d placements, want %d", r.ps, len(keys))
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("LocateBatch did not return within %s for %d keys", 2*time.Second, len(keys))
	}

	// 用一个不可能被误判的取值兜底，确保 fmt 被引用、编译期即可发现接口漂移。
	if keys[len(keys)-1] != fmt.Sprintf("customer-%d", len(keys)-1) {
		t.Fatalf("key fixture corrupted")
	}
}
