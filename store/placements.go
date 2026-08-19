package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/bucketmap/clock"
	"github.com/Bz-Lxt/bucketmap/types"
)

// PutPlacement 记录一个键的归属；冲突时覆盖。
func (db *DB) PutPlacement(ctx context.Context, p types.Placement) error {
	_, err := db.sql.ExecContext(ctx,
		`INSERT INTO placements(key,node,slot,reason,updated)
		VALUES(?,?,?,?,?)
		ON CONFLICT(key) DO UPDATE SET
			node=excluded.node, slot=excluded.slot,
			reason=excluded.reason, updated=excluded.updated`,
		p.Key, p.Node, p.Slot, p.Reason, clock.Format(db.clock.Now()))
	return err
}

// GetPlacement 按 key 读取归属；不存在返回 ErrNotFound。
func (db *DB) GetPlacement(ctx context.Context, key string) (types.Placement, error) {
	var p types.Placement
	err := db.sql.QueryRowContext(ctx,
		`SELECT key,node,slot,reason FROM placements WHERE key=?`, key).
		Scan(&p.Key, &p.Node, &p.Slot, &p.Reason)
	if err == sql.ErrNoRows {
		return p, types.ErrNotFound
	}
	return p, err
}

// ListPlacements 返回全部键的归属，按 key 升序。
func (db *DB) ListPlacements(ctx context.Context) ([]types.Placement, error) {
	rows, err := db.sql.QueryContext(ctx,
		`SELECT key,node,slot,reason FROM placements ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]types.Placement, 0, 8)
	for rows.Next() {
		var p types.Placement
		if err := rows.Scan(&p.Key, &p.Node, &p.Slot, &p.Reason); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// PlacementsOf 返回归属为 node 的全部键，按 key 升序。
func (db *DB) PlacementsOf(ctx context.Context, node string) ([]types.Placement, error) {
	rows, err := db.sql.QueryContext(ctx,
		`SELECT key,node,slot,reason FROM placements WHERE node=? ORDER BY key`, node)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]types.Placement, 0, 8)
	for rows.Next() {
		var p types.Placement
		if err := rows.Scan(&p.Key, &p.Node, &p.Slot, &p.Reason); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// DeletePlacement 按 key 删除归属。
func (db *DB) DeletePlacement(ctx context.Context, key string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM placements WHERE key=?`, key)
	return err
}

// ReassignPlacement 把一批键的归属从 from 改写到 to，事务内完成。
func (db *DB) ReassignPlacement(ctx context.Context, from, to string) (int, error) {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE placements SET node=?, updated=? WHERE node=?`,
		to, clock.Format(db.clock.Now()), from)
	if err != nil {
		_ = tx.Rollback()
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}
