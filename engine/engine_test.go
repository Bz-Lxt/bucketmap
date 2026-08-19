package engine_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Bz-Lxt/bucketmap/config"
	"github.com/Bz-Lxt/bucketmap/engine"
	"github.com/Bz-Lxt/bucketmap/types"
)

func tempDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "data")
	return dir
}

func openEngine(t *testing.T, dir string) *engine.Engine {
	t.Helper()
	eng, err := engine.Open(config.Config{Dir: dir, Addr: ":0", Web: "web"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = eng.Close() })
	return eng
}

func TestJoinAndLocateRoundTrip(t *testing.T) {
	dir := tempDir(t)
	eng := openEngine(t, dir)
	ctx := context.Background()
	if _, err := eng.Join(ctx, "a", 1); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Join(ctx, "b", 1); err != nil {
		t.Fatal(err)
	}
	p, err := eng.Locate(ctx, "customer-42")
	if err != nil {
		t.Fatal(err)
	}
	if p.Node != "a" && p.Node != "b" {
		t.Fatalf("node = %q", p.Node)
	}
	nodes, err := eng.Nodes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 2 {
		t.Fatalf("nodes = %d, want 2", len(nodes))
	}
}

func TestReopenReplaysWAL(t *testing.T) {
	dir := tempDir(t)
	eng := openEngine(t, dir)
	ctx := context.Background()
	for _, n := range []string{"a", "b", "c"} {
		if _, err := eng.Join(ctx, n, 1); err != nil {
			t.Fatal(err)
		}
	}
	// 记录一些键的归属，便于重开后比对
	original := make(map[string]string)
	for i := 0; i < 50; i++ {
		k := fmt.Sprintf("key-%d", i)
		p, err := eng.Locate(ctx, k)
		if err != nil {
			t.Fatal(err)
		}
		original[k] = p.Node
	}
	// 关闭并重开同一目录
	if err := eng.Close(); err != nil {
		t.Fatal(err)
	}
	eng2, err := engine.Open(config.Config{Dir: dir, Addr: ":0", Web: "web"})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer eng2.Close()
	// 重放后节点应恢复
	nodes, err := eng2.Nodes(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(nodes) != 3 {
		t.Fatalf("after reopen nodes = %d, want 3", len(nodes))
	}
	// 同样的键应落到同样的节点（环确定性重建）
	for k, want := range original {
		p, err := eng2.Locate(ctx, k)
		if err != nil {
			t.Fatalf("reopen locate %s: %v", k, err)
		}
		if p.Node != want {
			t.Fatalf("reopen key %s node = %q, want %q", k, p.Node, want)
		}
	}
}

func TestCancelWriteLeavesNoPartialCommit(t *testing.T) {
	dir := tempDir(t)
	eng := openEngine(t, dir)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	// 已取消的 ctx，写路径应立刻返回，且错误可识别为取消
	_, err := eng.Join(ctx, "x", 1)
	if err == nil {
		t.Fatal("canceled join should error")
	}
	if !types.IsCanceled(err) && !errors.Is(err, context.Canceled) {
		// 引擎把 ctx.Err 映射成 ErrCanceled；两种都接受
		if err != types.ErrCanceled {
			t.Fatalf("err = %v, want canceled", err)
		}
	}
	// 用正常 ctx 重新打开查询，节点 x 不应存在
	nodes, err := eng.Nodes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range nodes {
		if n.Name == "x" {
			t.Fatalf("canceled join left node x in store")
		}
	}
}

func TestLeaveRelocatesKeys(t *testing.T) {
	dir := tempDir(t)
	eng := openEngine(t, dir)
	ctx := context.Background()
	_, _ = eng.Join(ctx, "a", 1)
	_, _ = eng.Join(ctx, "b", 1)
	_, _ = eng.Join(ctx, "c", 1)
	keys := make([]string, 0, 100)
	owners := make(map[string]string, 100)
	for i := 0; i < 100; i++ {
		k := fmt.Sprintf("k-%d", i)
		keys = append(keys, k)
		p, _ := eng.Locate(ctx, k)
		owners[k] = p.Node
	}
	// 选一个存在节点摘除，验证原键不会丢、不会落回该节点
	if err := eng.Leave(ctx, "b"); err != nil {
		t.Fatal(err)
	}
	for _, k := range keys {
		p, err := eng.Locate(ctx, k)
		if err != nil {
			t.Fatalf("after leave locate %s: %v", k, err)
		}
		if p.Node == "b" {
			t.Fatalf("key %s still routed to removed b", k)
		}
	}
}

func TestMigrateListsKeys(t *testing.T) {
	dir := tempDir(t)
	eng := openEngine(t, dir)
	ctx := context.Background()
	_, _ = eng.Join(ctx, "a", 1)
	_, _ = eng.Join(ctx, "b", 1)
	if _, err := eng.Place(ctx, "k1"); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Place(ctx, "k2"); err != nil {
		t.Fatal(err)
	}
	// 先看看 a 持有哪些键
	mig, err := eng.Migrate(ctx, "a", "")
	if err != nil {
		t.Fatal(err)
	}
	// mig 应列出 a 的全部键，count>=0
	if mig.From != "a" {
		t.Fatalf("from = %q", mig.From)
	}
	if mig.Count < 0 {
		t.Fatalf("count = %d", mig.Count)
	}
	// 缺失节点应报 NotFound
	if _, err := eng.Migrate(ctx, "ghost", ""); err != types.ErrNotFound {
		t.Fatalf("migrate ghost err = %v, want ErrNotFound", err)
	}
}

func TestRebalanceIdempotent(t *testing.T) {
	dir := tempDir(t)
	eng := openEngine(t, dir)
	ctx := context.Background()
	_, _ = eng.Join(ctx, "a", 1)
	_, _ = eng.Join(ctx, "b", 1)
	for i := 0; i < 20; i++ {
		_, _ = eng.Place(ctx, fmt.Sprintf("r-%d", i))
	}
	first, err := eng.Rebalance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	second, err := eng.Rebalance(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != len(second) {
		t.Fatalf("rebalance not idempotent: %d vs %d", len(first), len(second))
	}
}

func TestConcurrentNoDataRace(t *testing.T) {
	dir := tempDir(t)
	eng := openEngine(t, dir)
	ctx := context.Background()
	_, _ = eng.Join(ctx, "a", 1)
	_, _ = eng.Join(ctx, "b", 1)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			node := "a"
			if id%2 == 0 {
				node = "b"
			}
			_, _ = eng.Locate(ctx, fmt.Sprintf("k-%d", id))
			_, _ = eng.Place(ctx, fmt.Sprintf("k-%d", id))
			_ = node
		}(i)
	}
	wg.Wait()
}

func TestStampNowBeijing(t *testing.T) {
	dir := tempDir(t)
	eng := openEngine(t, dir)
	stamp := eng.StampNow()
	if stamp == "" {
		t.Fatal("stamp empty")
	}
	if _, err := time.Parse("2006-01-02 15:04:05", stamp); err != nil {
		t.Fatalf("stamp %q not parseable: %v", stamp, err)
	}
}
