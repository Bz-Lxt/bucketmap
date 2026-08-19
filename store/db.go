package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"

	"github.com/Bz-Lxt/bucketmap/clock"

	_ "modernc.org/sqlite"
)

// DB 是 SQLite 持久层。SetMaxOpenConns(1) 把并发写串行化，
// 既规避 SQLite 的写锁竞争，也让 WAL 重放顺序确定。
type DB struct {
	sql   *sql.DB
	clock clock.Clock
	path  string
}

// Open 打开或创建 path 处的 sqlite 文件并执行 schema。
// clk 为 nil 时回退到北京时钟。
func Open(path string, clk clock.Clock) (*DB, error) {
	if clk == nil {
		clk = clock.Beijing{}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(1)
	// 打开 WAL 模式，崩溃后下次启动能自动重放 sqlite-wal。
	if _, err := sqlDB.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(`PRAGMA synchronous=NORMAL;`); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	if _, err := sqlDB.Exec(schemaSQL); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &DB{sql: sqlDB, clock: clk, path: path}, nil
}

// Close 关闭数据库。
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// SQL 返回底层 *sql.DB，供需要自定义查询的调用方使用。
func (db *DB) SQL() *sql.DB { return db.sql }

// Clock 返回注入的时钟。
func (db *DB) Clock() clock.Clock { return db.clock }

// Path 返回数据库文件路径。
func (db *DB) Path() string { return db.path }

// SetMeta 写一条 meta 键值；冲突时覆盖。
func (db *DB) SetMeta(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx,
		`INSERT INTO meta(key,value) VALUES(?,?)
		ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	return err
}

// Meta 读一条 meta 键值；不存在返回空串。
func (db *DB) Meta(ctx context.Context, key string) (string, error) {
	var v string
	err := db.sql.QueryRowContext(ctx, `SELECT value FROM meta WHERE key=?`, key).Scan(&v)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return v, err
}
