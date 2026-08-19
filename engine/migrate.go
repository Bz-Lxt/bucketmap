package engine

import (
	"context"

	"github.com/Bz-Lxt/bucketmap/types"
	"github.com/Bz-Lxt/bucketmap/wal"
)

// Migrate 列出从 from 节点摘除后应迁移的键。
// to 为空时目标由顺时针下一节点决定；非空时只保留目标为 to 的键。
// 同时把对应的 placements 落盘改写（Reassign），使持久层与内存一致。
func (e *Engine) Migrate(ctx context.Context, from, to string) (types.Migration, error) {
	if err := ctx.Err(); err != nil {
		return types.Migration{}, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.bucket.Has(from) {
		return types.Migration{}, types.ErrNotFound
	}
	// 显式迁移目标必须真实存在于环上：取目标节点详情用于核对容量，
	// 缺失则拒绝迁移，避免向一个无人承担的节点改写归属。
	var targetWeight int
	if to != "" {
		target := types.FindNode(e.bucket.Nodes(), to)
		if target == nil {
			return types.Migration{}, types.ErrNotFound
		}
		targetWeight = target.Weight
	}
	plist, err := e.db.PlacementsOf(ctx, from)
	if err != nil {
		return types.Migration{}, err
	}
	keys := make([]string, 0, len(plist))
	for _, p := range plist {
		keys = append(keys, p.Key)
	}
	var mig types.Migration
	if to == "" {
		mig, err = e.bucket.Migrate(from, keys)
	} else {
		mig, err = e.bucket.MigrateTo(from, to, keys)
	}
	if err != nil {
		return types.Migration{}, err
	}
	mig.TargetWeight = targetWeight
	// 落盘：把 from 的 placements 改写到 to（to 为空时不改写，留给 Leave 处理）。
	if to != "" && mig.Count > 0 {
		if _, err := e.db.ReassignPlacement(ctx, from, to); err != nil {
			return mig, err
		}
	}
	// 写一条 Migrate 记录到 WAL，便于审计。
	body, _ := wal.EncodeJSON(wal.MigrateBody{From: from, To: to, Keys: mig.Keys, TargetWeight: targetWeight})
	rec, werr := e.appendNow(ctx, types.OpMigrate, body)
	if werr == nil {
		_ = e.db.AppendJournal(ctx, rec)
	}
	e.metric.Inc("migrate")
	return mig, nil
}

// MigrateKeys 显式给定键集合做迁移计算，不改写持久层，仅返回计划。
// 供 Rebalance 与运维页预览使用。
func (e *Engine) MigrateKeys(ctx context.Context, from, to string, keys []string) (types.Migration, error) {
	if err := ctx.Err(); err != nil {
		return types.Migration{}, types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if to == "" {
		return e.bucket.Migrate(from, keys)
	}
	return e.bucket.MigrateTo(from, to, keys)
}
