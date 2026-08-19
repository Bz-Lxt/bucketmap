package engine

import (
	"context"

	"github.com/Bz-Lxt/bucketmap/clock"
	"github.com/Bz-Lxt/bucketmap/types"
	"github.com/Bz-Lxt/bucketmap/wal"
)

// Join 把一个节点加入环。
// 顺序：校验取消 -> 内存试 Join -> WAL 写 join -> SQLite 写 nodes -> 提交计数。
// 内存试失败（重名）直接返回，不写任何持久层。
func (e *Engine) Join(ctx context.Context, node string, weight int) (types.Node, error) {
	if err := ctx.Err(); err != nil {
		return types.Node{}, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.bucket.Join(node, weight); err != nil {
		return types.Node{}, err
	}
	n := e.lookupLocked(node)
	body, err := wal.EncodeJoin(node, weight)
	if err != nil {
		return n, err
	}
	rec, err := e.appendNow(ctx, types.OpJoin, body)
	if err != nil {
		// WAL 写失败：回滚内存改动，保持内存与持久层一致。
		_ = e.bucket.Leave(node)
		return n, err
	}
	_ = e.db.AppendJournal(ctx, rec)
	if err := e.db.PutNode(ctx, n); err != nil {
		// SQLite 写失败：WAL 已写，下次重启重放会补上，这里不回滚内存。
		return n, err
	}
	e.metric.Inc("join")
	return n, nil
}

// Leave 摘除一个节点。
func (e *Engine) Leave(ctx context.Context, node string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.bucket.Has(node) {
		return types.ErrNotFound
	}
	body, err := wal.EncodeLeave(node)
	if err != nil {
		return err
	}
	rec, err := e.appendNow(ctx, types.OpLeave, body)
	if err != nil {
		return err
	}
	_ = e.db.AppendJournal(ctx, rec)
	if err := e.db.DeleteNode(ctx, node); err != nil {
		return err
	}
	if err := e.bucket.Leave(node); err != nil {
		return err
	}
	e.metric.Inc("leave")
	return nil
}

// lookupLocked 在锁内返回节点详情。
func (e *Engine) lookupLocked(node string) types.Node {
	for _, n := range e.bucket.Nodes() {
		if n.Name == node {
			return n
		}
	}
	return types.Node{}
}

// Nodes 返回当前所有节点（按名升序），只读。
func (e *Engine) Nodes(ctx context.Context) ([]types.Node, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	out := e.bucket.SortedNodes()
	if len(out) == 0 {
		return out, nil
	}
	return out, nil
}

// StampNow 返回当前业务时间字符串，供 HTTP 层打时间戳。
func (e *Engine) StampNow() string { return clock.Format(e.clk.Now()) }
