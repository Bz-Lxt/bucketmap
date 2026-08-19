package store

import (
	"context"
	"database/sql"

	"github.com/Bz-Lxt/bucketmap/clock"
	"github.com/Bz-Lxt/bucketmap/types"
)

// PutNode 插入或覆盖一个节点。
func (db *DB) PutNode(ctx context.Context, n types.Node) error {
	_, err := db.sql.ExecContext(ctx,
		`INSERT INTO nodes(name,weight,status,vnodes,updated)
		VALUES(?,?,?,?,?)
		ON CONFLICT(name) DO UPDATE SET
			weight=excluded.weight, status=excluded.status,
			vnodes=excluded.vnodes, updated=excluded.updated`,
		n.Name, n.Weight, n.Status, n.VNodes, clock.Format(db.clock.Now()))
	return err
}

// DeleteNode 按 name 删除节点。
func (db *DB) DeleteNode(ctx context.Context, name string) error {
	_, err := db.sql.ExecContext(ctx, `DELETE FROM nodes WHERE name=?`, name)
	return err
}

// GetNode 按 name 读取节点；不存在返回 ErrNotFound。
func (db *DB) GetNode(ctx context.Context, name string) (types.Node, error) {
	var n types.Node
	err := db.sql.QueryRowContext(ctx,
		`SELECT name,weight,status,vnodes FROM nodes WHERE name=?`, name).
		Scan(&n.Name, &n.Weight, &n.Status, &n.VNodes)
	if err == sql.ErrNoRows {
		return n, types.ErrNotFound
	}
	return n, err
}

// ListNodes 返回全部节点，按 name 升序。
func (db *DB) ListNodes(ctx context.Context) ([]types.Node, error) {
	rows, err := db.sql.QueryContext(ctx,
		`SELECT name,weight,status,vnodes FROM nodes ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]types.Node, 0, 8)
	for rows.Next() {
		var n types.Node
		if err := rows.Scan(&n.Name, &n.Weight, &n.Status, &n.VNodes); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// CountNodes 返回节点数。
func (db *DB) CountNodes(ctx context.Context) (int, error) {
	var n int
	err := db.sql.QueryRowContext(ctx, `SELECT COUNT(1) FROM nodes`).Scan(&n)
	return n, err
}
