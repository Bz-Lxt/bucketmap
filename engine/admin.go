package engine

import (
	"context"

	"github.com/Bz-Lxt/bucketmap/types"
	"github.com/Bz-Lxt/bucketmap/wal"
)

// Journal 返回引擎的 WAL journal，供运维层读取最近动作。
func (e *Engine) Journal() *wal.Journal { return e.journal }

// JournalSince 返回 seq 大于 since 的 WAL 记录（先查 SQLite journal 表）。
func (e *Engine) JournalSince(ctx context.Context, since uint64) ([]wal.Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	return e.db.JournalSince(ctx, since)
}

// LatestJournal 从 SQLite journal 表读取最近 n 条。
func (e *Engine) LatestJournal(ctx context.Context, n int) ([]wal.Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, types.ErrCanceled
	}
	all, err := e.db.AllJournal(ctx)
	if err != nil {
		return nil, err
	}
	if n <= 0 || n >= len(all) {
		return all, nil
	}
	return all[len(all)-n:], nil
}

// TruncateJournal 截断 seq 小于 keepFrom 的 journal 与 WAL。
func (e *Engine) TruncateJournal(ctx context.Context, keepFrom uint64) error {
	if err := ctx.Err(); err != nil {
		return types.ErrCanceled
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.db.TruncateJournalBefore(ctx, keepFrom); err != nil {
		return err
	}
	return e.journal.TruncatePrefix(keepFrom)
}

// Segments 返回全部段文件清单。
func (e *Engine) Segments() ([]types.Snapshot, error) {
	files, err := e.seg.List()
	if err != nil {
		return nil, err
	}
	out := make([]types.Snapshot, 0, len(files))
	for _, f := range files {
		out = append(out, f.Snap)
	}
	return out, nil
}
