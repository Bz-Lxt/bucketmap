package engine

import (
	"context"
	"encoding/json"
	"path/filepath"
	"sync"

	"github.com/Bz-Lxt/bucketmap/bucket"
	"github.com/Bz-Lxt/bucketmap/clock"
	"github.com/Bz-Lxt/bucketmap/config"
	"github.com/Bz-Lxt/bucketmap/metric"
	"github.com/Bz-Lxt/bucketmap/ring"
	"github.com/Bz-Lxt/bucketmap/segment"
	"github.com/Bz-Lxt/bucketmap/store"
	"github.com/Bz-Lxt/bucketmap/types"
	"github.com/Bz-Lxt/bucketmap/wal"
)

// Engine 是一致性哈希桶的领域引擎，协调内存环、SQLite 与 WAL。
// 所有写路径都遵循 "WAL 先行"：先 append+fsync，再写 SQLite，最后更新内存。
// 重启时 Open 重放 WAL，使最后一次成功提交可见。
type Engine struct {
	mu      sync.Mutex
	cfg     config.Config
	db      *store.DB
	journal *wal.Journal
	seg     *segment.Dir
	clk     clock.Clock
	ring    *ring.Ring
	bucket  *bucket.Bucket
	metric  *metric.Counters
	seq     uint64
}

// Open 打开一个数据目录，重建内存状态。
// 顺序：先打开 SQLite 与 WAL，再重放 WAL 把节点灌进内存环。
func Open(cfg config.Config) (*Engine, error) {
	cfg, err := config.Normalize(cfg)
	if err != nil {
		return nil, err
	}
	clk := clock.Beijing{}
	db, err := store.Open(filepath.Join(cfg.Dir, "bucket.sqlite"), clk)
	if err != nil {
		return nil, err
	}
	j, err := wal.Open(filepath.Join(cfg.Dir, "journal.wal"))
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	seg, err := segment.New(filepath.Join(cfg.Dir, "segments"))
	if err != nil {
		_ = j.Close()
		_ = db.Close()
		return nil, err
	}
	r := ring.New()
	e := &Engine{
		cfg:     cfg,
		db:      db,
		journal: j,
		seg:     seg,
		clk:     clk,
		ring:    r,
		bucket:  bucket.New(r),
		metric:  metric.New(),
	}
	if err := e.replay(); err != nil {
		_ = e.Close()
		return nil, err
	}
	if err := e.loadSnapshot(); err != nil {
		_ = e.Close()
		return nil, err
	}
	return e, nil
}

// Close 释放底层资源，顺序与 Open 相反。
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	var err error
	if e.journal != nil {
		if cerr := e.journal.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}
	if e.db != nil {
		if derr := e.db.Close(); derr != nil && err == nil {
			err = derr
		}
	}
	return err
}

// Clock 返回引擎使用的时钟。
func (e *Engine) Clock() clock.Clock { return e.clk }

// Config 返回规范化后的配置。
func (e *Engine) Config() config.Config { return e.cfg }

// Counters 返回运维计数器快照。
func (e *Engine) Counters() map[string]int64 { return e.metric.Snapshot() }

// Bucket 暴露内部桶，供测试与运维层直接观察内存状态。
func (e *Engine) Bucket() *bucket.Bucket { return e.bucket }

// Ring 暴露内部环，供需要槽位级信息的调用方使用。
func (e *Engine) Ring() *ring.Ring { return e.ring }

// nextSeq 在锁内分配下一条 WAL 序号。
func (e *Engine) nextSeq() uint64 {
	e.seq++
	return e.seq
}

// replay 按 WAL 记录顺序把节点灌进内存，并把 journal 表对齐。
// 只处理 Op=="join"/"leave"；其他记录（snapshot）跳过，快照由 loadSnapshot 处理。
func (e *Engine) replay() error {
	recs, err := wal.ReplayFile(e.journal.Path())
	if err != nil {
		return err
	}
	if last := wal.LastSeq(recs); last > e.seq {
		e.seq = last
	}
	ctx := context.Background()
	for _, rec := range recs {
		switch rec.Op {
		case types.OpJoin:
			b, derr := wal.DecodeJoin(rec.Body)
			if derr != nil {
				return derr
			}
			if err := e.bucket.Join(b.Name, b.Weight); err != nil && err != types.ErrExist {
				return err
			}
		case types.OpLeave:
			b, derr := wal.DecodeLeave(rec.Body)
			if derr != nil {
				return derr
			}
			_ = e.bucket.Leave(b.Name)
		}
		// 对齐 journal 表水位
		_ = e.db.AppendJournal(ctx, rec)
	}
	return nil
}

// loadSnapshot 从最新的段文件恢复节点权重，作为 WAL 的补充。
// 若 WAL 与快照都存在，以 WAL 为准（WAL 是最近写）。
func (e *Engine) loadSnapshot() error {
	snap, _, err := e.seg.Latest()
	if err != nil {
		if err == types.ErrNotFound {
			return nil
		}
		return err
	}
	// 仅当内存环为空（全新启动无 WAL）时采纳快照
	if e.bucket.Count() == 0 {
		e.bucket.ApplySnapshot(snap)
	}
	return nil
}

// appendNow 是写路径的通用骨架：检查取消、append WAL、写 store、更新内存。
// 任一步失败都保证不会留下半提交：WAL 写成功但 store 失败时，下次重启会重放 WAL 补上。
func (e *Engine) appendNow(ctx context.Context, op string, body json.RawMessage) (wal.Record, error) {
	if err := ctx.Err(); err != nil {
		return wal.Record{}, types.ErrCanceled
	}
	rec := wal.Record{Op: op, Body: body, Stamp: clock.Format(e.clk.Now())}
	if err := e.journal.AppendCtx(ctx, rec); err != nil {
		return rec, err
	}
	// append 成功后再分配 seq，使 seq 与持久顺序一致
	rec.Seq = e.nextSeq()
	return rec, nil
}
