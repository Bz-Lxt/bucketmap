package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/bucketmap/types"
	"github.com/Bz-Lxt/bucketmap/wal"
)

// AppendJournal 把一条 WAL 记录写入 sqlite 的 journal 表，作为业务层预写日志的副本。
// 真正的 fsync 级别预写由 wal 包负责；这里只是让 journal 表与 sqlite 数据保持同步，
// 便于重启后审计。
func (db *DB) AppendJournal(ctx context.Context, rec wal.Record) error {
	_, err := db.sql.ExecContext(ctx,
		`INSERT INTO journal(seq,op,body,stamp) VALUES(?,?,?,?)
		ON CONFLICT(seq) DO UPDATE SET op=excluded.op, body=excluded.body, stamp=excluded.stamp`,
		int64(rec.Seq), rec.Op, string(rec.Body), rec.Stamp)
	return err
}

// JournalSince 返回 seq 大于 since 的 journal 记录，按 seq 升序。
func (db *DB) JournalSince(ctx context.Context, since uint64) ([]wal.Record, error) {
	rows, err := db.sql.QueryContext(ctx,
		`SELECT seq,op,body,stamp FROM journal WHERE seq > ? ORDER BY seq`, int64(since))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]wal.Record, 0, 8)
	for rows.Next() {
		var (
			seq   int64
			op    string
			body  string
			stamp string
		)
		if err := rows.Scan(&seq, &op, &body, &stamp); err != nil {
			return nil, err
		}
		out = append(out, wal.Record{Op: op, Seq: uint64(seq), Body: []byte(body), Stamp: stamp})
	}
	return out, rows.Err()
}

// AllJournal 返回全部 journal 记录，按 seq 升序。重放时用。
func (db *DB) AllJournal(ctx context.Context) ([]wal.Record, error) {
	return db.JournalSince(ctx, 0)
}

// LastJournalSeq 返回 journal 表里最大的 seq；空表返回 0。
func (db *DB) LastJournalSeq(ctx context.Context) (uint64, error) {
	var seq sql.NullInt64
	err := db.sql.QueryRowContext(ctx, `SELECT MAX(seq) FROM journal`).Scan(&seq)
	if err != nil {
		return 0, err
	}
	if !seq.Valid {
		return 0, nil
	}
	return uint64(seq.Int64), nil
}

// TruncateJournalBefore 删除 seq 小于 keepFrom 的 journal 记录。
func (db *DB) TruncateJournalBefore(ctx context.Context, keepFrom uint64) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM journal WHERE seq < ?`, int64(keepFrom))
	return err
}

// NodeFromRecord 是给 engine 重放用的便捷构造。
func NodeFromRecord(rec wal.Record) types.Node {
	return types.Node{Name: string(rec.Body)}
}
