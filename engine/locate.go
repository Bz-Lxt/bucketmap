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
	return e.bucket.LocateMany(keys)
}

// LocateBatch 把 keys 按 batch 一批切片定位，避免大批量时长时间持锁。
// 每片单独加锁、直接调用桶层定位，不经过会再次获取同一把锁的公共入口，
// 否则锁会在同一 goroutine 内被重入而无法再次推进。
func (e *Engine) LocateBatch(ctx context.Context, keys []string, batch int) ([]types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	if batch <= 0 {
		batch = types.DefaultReplica
	}
	out := make([]types.Placement, 0, len(keys))
	for i := 0; i < len(keys); i += batch {
		j := i + batch
		if j > len(keys) {
			j = len(keys)
		}
		chunk := keys[i:j]
		e.mu.Lock()
		ps, err := e.bucket.LocateMany(chunk)
		e.mu.Unlock()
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
