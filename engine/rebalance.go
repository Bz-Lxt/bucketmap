package engine

import (
	"context"

	"github.com/Bz-Lxt/bucketmap/clock"
	"github.com/Bz-Lxt/bucketmap/segment"
	"github.com/Bz-Lxt/bucketmap/types"
	"github.com/Bz-Lxt/bucketmap/wal"
)

// Rebalance 按当前节点权重重算所有 placements 的归属。
// 流程：取 SQLite 全部 placements -> 按内存环重新 Locate -> 写回 -> 落快照。
// 任何一步失败都不破坏已写入的部分（重算幂等）。
func (e *Engine) Rebalance(ctx context.Context) ([]types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.bucket.Count() == 0 {
		return nil, types.ErrEmpty
	}
	plist, err := e.db.ListPlacements(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]types.Placement, 0, len(plist))
	for _, p := range plist {
		np, lerr := e.bucket.Locate(p.Key)
		if lerr != nil {
			continue
		}
		np.Reason = "rebalance"
		if err := e.db.PutPlacement(ctx, np); err != nil {
			return out, err
		}
		out = append(out, np)
	}
	// 写一条 rebalance 记录到 WAL，记录参与键数量。
	body, _ := wal.EncodeJSON(wal.RebalanceBody{Keys: keysOf(out), Seq: e.seq})
	rec, werr := e.appendNow(ctx, types.OpRebalance, body)
	if werr == nil {
		_ = e.db.AppendJournal(ctx, rec)
	}
	// 落一份快照段，便于下次冷启直接从段恢复。
	if _, err := e.snapshotLocked(ctx); err != nil {
		return out, err
	}
	e.metric.Inc("rebalance")
	return out, nil
}

// Snapshot 显式触发一次快照写入，返回段文件路径。
func (e *Engine) Snapshot(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.snapshotLocked(ctx)
}

// snapshotLocked 在锁内把当前环写成段文件，并把 meta 指针更新到最新 seq。
func (e *Engine) snapshotLocked(ctx context.Context) (string, error) {
	seq := e.nextSeq()
	snap := e.ring.Snapshot(seq, clock.Format(e.clk.Now()))
	path, err := e.seg.Write(snap)
	if err != nil {
		return "", err
	}
	if err := e.db.SetMeta(ctx, "snapshot_seq", segment.SeqString(seq)); err != nil {
		return path, err
	}
	return path, nil
}

// keysOf 从 placements 提取键名列表。
func keysOf(ps []types.Placement) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Key)
	}
	return out
}

// SegmentDir 暴露段目录句柄，供运维层只读访问。
func (e *Engine) SegmentDir() *segment.Dir { return e.seg }
