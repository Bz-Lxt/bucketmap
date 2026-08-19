package engine

import (
	"context"

	"github.com/Bz-Lxt/bucketmap/types"
)

// Place 显式记录一个键的归属，用于把外部已知的键集合登记进环。
// 不走 WAL（纯读视图），只写 placements 表与内存环定位结果。
func (e *Engine) Place(ctx context.Context, key string) (types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return types.Placement{}, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	p, err := e.bucket.Locate(key)
	if err != nil {
		return p, err
	}
	if err := e.db.PutPlacement(ctx, p); err != nil {
		return p, err
	}
	e.metric.Inc("place")
	return p, nil
}

// PlaceMany 批量登记键。
func (e *Engine) PlaceMany(ctx context.Context, keys []string) ([]types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]types.Placement, 0, len(keys))
	for _, k := range keys {
		p, err := e.bucket.Locate(k)
		if err != nil {
			return out, err
		}
		if err := e.db.PutPlacement(ctx, p); err != nil {
			return out, err
		}
		out = append(out, p)
	}
	return out, nil
}

// Placements 返回全部已登记的键的归属，只读。
func (e *Engine) Placements(ctx context.Context) ([]types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.db.ListPlacements(ctx)
}

// Forget 删除一个键的归属记录。
func (e *Engine) Forget(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.db.DeletePlacement(ctx, key)
}

// NodePlacements 返回归属为 node 的全部键。
func (e *Engine) NodePlacements(ctx context.Context, node string) ([]types.Placement, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.db.PlacementsOf(ctx, node)
}
