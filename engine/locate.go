package engine

import (
	"context"

	"github.com/Bz-Lxt/bucketmap/types"
)

// Locate 返回 key 所属节点。环空时返回 ErrEmpty。
// 只读路径，不写 WAL。
func (e *Engine) Locate(ctx context.Context, key string) (types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return types.Placement{}, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.bucket.Locate(key)
}

// LocateMany 批量定位。
func (e *Engine) LocateMany(ctx context.Context, keys []string) ([]types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.locateManyLocked(keys)
}

// locateManyLocked 在锁内执行批量定位。调用方必须已持有 e.mu，
// 它本身不再加锁，避免可重入依赖导致的自死锁。
func (e *Engine) locateManyLocked(keys []string) ([]types.Placement, error) {
	return e.bucket.LocateMany(keys)
}

// LocateBatch 把 keys 按 batch 一批切片定位，整段在锁内完成，保证多次
// 批量定位看到的环视图一致。每片复用 locateManyLocked 锁内入口，既避免
// 逻辑分叉，也避免在已持锁时再次加锁造成自死锁。
func (e *Engine) LocateBatch(ctx context.Context, keys []string, batch int) ([]types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	if batch <= 0 {
		batch = types.DefaultReplica
	}
	out := make([]types.Placement, 0, len(keys))
	e.mu.Lock()
	defer e.mu.Unlock()
	for i := 0; i < len(keys); i += batch {
		j := i + batch
		if j > len(keys) {
			j = len(keys)
		}
		chunk := keys[i:j]
		ps, err := e.locateManyLocked(chunk)
		if err != nil {
			return out, err
		}
		out = append(out, ps...)
		if err := ctx.Err(); err != nil {
			return out, types.ErrCanceled
		}
	}
	return out, nil
}
