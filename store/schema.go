package store

const schemaSQL = `
CREATE TABLE IF NOT EXISTS meta(
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS nodes(
	name   TEXT PRIMARY KEY,
	weight INTEGER NOT NULL,
	status TEXT NOT NULL,
	vnodes INTEGER NOT NULL,
	updated TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS placements(
	key    TEXT PRIMARY KEY,
	node   TEXT NOT NULL,
	slot   INTEGER NOT NULL,
	reason TEXT NOT NULL DEFAULT '',
	updated TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS journal(
	seq    INTEGER PRIMARY KEY,
	op     TEXT NOT NULL,
	body   TEXT NOT NULL,
	stamp  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_nodes_status ON nodes(status);
CREATE INDEX IF NOT EXISTS idx_journal_op ON journal(op);
CREATE INDEX IF NOT EXISTS idx_journal_seq ON journal(seq);
`
