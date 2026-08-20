package engine_test

// 评判命令（在工作区根目录执行；本文件位于 .gogo/hidden/）：
//   基线 + 本判据（期望全红）:
//     go test -race -count=20 -v -run TestMigrateRejectsMissingTarget ./engine/
//   正解 + 本判据（期望全绿）:
//     go test -race -count=20 -v -run TestMigrateRejectsMissingTarget ./engine/
//
// 若评测把本文件留在 .gogo/hidden/ 而未拷入 engine/，可改用:
//   go test -race -count=20 -v -run TestMigrateRejectsMissingTarget ./.gogo/hidden/
//
// 本判据只断言公开 API 行为：显式迁移目标不存在时 Migrate 必须返回 ErrNotFound，
// 而不是让该次调用在内部异常退出。调用被 recover 兜住并记成一次确定的失败，
// 避免 panic 把整次测试进程带走，使连跑 N 次能稳定得到 N 次失败。

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/Bz-Lxt/bucketmap/config"
	"github.com/Bz-Lxt/bucketmap/engine"
	"github.com/Bz-Lxt/bucketmap/types"
)

// TestMigrateRejectsMissingTarget 要求把键迁移到一个不在环上的目标节点时，
// Migrate 返回 ErrNotFound。当显式目标分支把目标节点的查找结果直接解引用而
// 不校验是否存在时，目标缺失会让该次调用异常退出；判据兜住退出并判失败。
func TestMigrateRejectsMissingTarget(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	eng, err := engine.Open(config.Config{Dir: dir, Addr: ":0", Web: "web"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer eng.Close()
	ctx := context.Background()

	// 加入两个真实节点，使环非空、from 真实存在。
	if _, err := eng.Join(ctx, "alpha", 2); err != nil {
		t.Fatalf("join alpha: %v", err)
	}
	if _, err := eng.Join(ctx, "bravo", 3); err != nil {
		t.Fatalf("join bravo: %v", err)
	}

	// 目标 ghost 不在环上：Migrate 必须拒绝并返回 ErrNotFound。
	var (
		mig     types.Migration
		merr    error
		paniced = true
	)
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("Migrate panicked for missing target instead of returning ErrNotFound: %v", r)
			}
		}()
		mig, merr = eng.Migrate(ctx, "alpha", "ghost")
		paniced = false
	}()
	if paniced {
		return
	}
	if merr != types.ErrNotFound {
		t.Fatalf("migrate to missing target: err = %v, want ErrNotFound (mig=%+v)", merr, mig)
	}
}
