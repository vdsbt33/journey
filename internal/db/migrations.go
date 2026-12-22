package db

import (
	"database/sql"
	"fmt"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS entries (
	date         TEXT PRIMARY KEY,
	title        TEXT NOT NULL DEFAULT '',
	content_json TEXT NOT NULL DEFAULT '{}',
	content_html TEXT NOT NULL DEFAULT '',
	plain_text   TEXT NOT NULL DEFAULT '',
	mood         TEXT NOT NULL DEFAULT '',
	word_count   INTEGER NOT NULL DEFAULT 0,
	created_at   TEXT NOT NULL,
	updated_at   TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tags (
	id   INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL UNIQUE COLLATE NOCASE
);

CREATE TABLE IF NOT EXISTS entry_tags (
	entry_date TEXT NOT NULL REFERENCES entries(date) ON DELETE CASCADE,
	tag_id     INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
	PRIMARY KEY (entry_date, tag_id)
);

CREATE INDEX IF NOT EXISTS idx_entry_tags_tag_id ON entry_tags(tag_id);

CREATE VIRTUAL TABLE IF NOT EXISTS entries_fts USING fts5(
	date UNINDEXED,
	title,
	plain_text,
	tags_text,
	tokenize='unicode61 remove_diacritics 2'
);

CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);
`

func migrate(conn *sql.DB) error {
	pragmas := []string{
		`PRAGMA journal_mode=WAL;`,
		`PRAGMA synchronous=NORMAL;`,
		`PRAGMA temp_store=MEMORY;`,
		`PRAGMA foreign_keys=ON;`,
		`PRAGMA busy_timeout=5000;`,
	}
	for _, p := range pragmas {
		if _, err := conn.Exec(p); err != nil {
			return fmt.Errorf("exec pragma %q: %w", p, err)
		}
	}
	if _, err := conn.Exec(schemaSQL); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}
	return migrateFTSRowIDs(conn)
}

func migrateFTSRowIDs(conn *sql.DB) error {
	var userVersion int
	if err := conn.QueryRow(`PRAGMA user_version;`).Scan(&userVersion); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}
	if userVersion >= 1 {
		return nil
	}

	tx, err := conn.Begin()
	if err != nil {
		return fmt.Errorf("begin fts migration tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`DELETE FROM entries_fts;`); err != nil {
		return fmt.Errorf("clear entries_fts: %w", err)
	}
	if _, err := tx.Exec(`
		INSERT INTO entries_fts (rowid, date, title, plain_text, tags_text)
		SELECT e.rowid, e.date, e.title, e.plain_text,
		       COALESCE((
		         SELECT GROUP_CONCAT(t.name, ' ')
		         FROM entry_tags et
		         JOIN tags t ON t.id = et.tag_id
		         WHERE et.entry_date = e.date
		       ), '')
		FROM entries e
	`); err != nil {
		return fmt.Errorf("rebuild entries_fts with rowids: %w", err)
	}
	if _, err := tx.Exec(`PRAGMA user_version = 1;`); err != nil {
		return fmt.Errorf("set user_version: %w", err)
	}
	return tx.Commit()
}
