// S0.2 门槛：确认 MyGo SQLite 插件够用，否则换 modernc.org/sqlite。
// 这个程序只在 S0 存在，验证完即删。
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/plugins/sqlite"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", err)
		os.Exit(1)
	}
	fmt.Println("S0.2 PASS")
}

func run() error {
	ctx := context.Background()
	dir, err := os.MkdirTemp("", "dayline-sqltest-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	db, err := sqlite.Open(ctx, filepath.Join(dir, "test.db"), sqlite.OpenOptions{})
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer db.Close()

	if _, err := db.Execute(ctx, "PRAGMA journal_mode=WAL"); err != nil {
		return fmt.Errorf("set WAL: %w", err)
	}
	var mode string
	if err := one(db, "PRAGMA journal_mode", &mode); err != nil {
		return err
	}
	if mode != "wal" {
		return fmt.Errorf("journal_mode = %q, want wal", mode)
	}
	if _, err := db.Execute(ctx, "PRAGMA foreign_keys=ON"); err != nil {
		return fmt.Errorf("set foreign_keys: %w", err)
	}
	var fk int
	if err := one(db, "PRAGMA foreign_keys", &fk); err != nil {
		return err
	}
	if fk != 1 {
		return fmt.Errorf("foreign_keys = %d, want 1", fk)
	}
	if _, err := db.Execute(ctx, "PRAGMA synchronous=NORMAL"); err != nil {
		return fmt.Errorf("set synchronous: %w", err)
	}
	var sync int
	if err := one(db, "PRAGMA synchronous", &sync); err != nil {
		return err
	}
	if sync != 1 {
		return fmt.Errorf("synchronous = %d, want 1 (NORMAL)", sync)
	}

	schema := []string{
		`CREATE TABLE entries (id TEXT PRIMARY KEY, body TEXT NOT NULL)`,
		`CREATE TABLE tags (id INTEGER PRIMARY KEY, key TEXT NOT NULL UNIQUE, name TEXT NOT NULL)`,
		`CREATE TABLE entry_tags (entry_id TEXT NOT NULL REFERENCES entries(id), tag_id INTEGER NOT NULL REFERENCES tags(id), PRIMARY KEY (entry_id, tag_id))`,
	}
	for _, s := range schema {
		if _, err := db.Execute(ctx, s); err != nil {
			return fmt.Errorf("schema: %w", err)
		}
	}

	// 回滚：第二条语句失败，第一条必须一同撤销。
	_, err = db.Transaction(ctx, []sqlite.Statement{
		{SQL: `INSERT INTO entries (id, body) VALUES (?, ?)`, Args: []any{"e1", "should roll back"}},
		{SQL: `INSERT INTO missing_table (x) VALUES (1)`},
	})
	if err == nil {
		return errors.New("transaction with a failing statement succeeded")
	}
	var n int
	if err := one(db, `SELECT count(*) FROM entries`, &n); err != nil {
		return err
	}
	if n != 0 {
		return fmt.Errorf("%d entries survived the rollback", n)
	}
	fmt.Println("ok  rollback on failure")

	// user_version 在事务内写入并提交。
	if _, err := db.Transaction(ctx, []sqlite.Statement{
		{SQL: `INSERT INTO entries (id, body) VALUES (?, ?)`, Args: []any{"e2", "kept"}},
		{SQL: `PRAGMA user_version = 7`},
	}); err != nil {
		return fmt.Errorf("transaction with user_version: %w", err)
	}
	var ver int
	if err := one(db, "PRAGMA user_version", &ver); err != nil {
		return err
	}
	if ver != 7 {
		return fmt.Errorf("user_version = %d, want 7", ver)
	}
	fmt.Println("ok  user_version in transaction")

	// 标签关联不先查 id：upsert + INSERT ... SELECT，同一个批。
	if _, err := db.Transaction(ctx, []sqlite.Statement{
		{SQL: `INSERT INTO entries (id, body) VALUES (?, ?)`, Args: []any{"e3", "tagged"}},
		{SQL: `INSERT INTO tags (key, name) VALUES (?, ?) ON CONFLICT(key) DO NOTHING`, Args: []any{"work/project-a", "Work/project-a"}},
		{SQL: `INSERT INTO tags (key, name) VALUES (?, ?) ON CONFLICT(key) DO NOTHING`, Args: []any{"work/project-a", "Work/project-a"}},
		{SQL: `INSERT INTO entry_tags (entry_id, tag_id) SELECT ?, id FROM tags WHERE key = ?`, Args: []any{"e3", "work/project-a"}},
	}); err != nil {
		return fmt.Errorf("tag batch: %w", err)
	}
	var tags int
	if err := one(db, `SELECT count(*) FROM entry_tags WHERE entry_id = 'e3'`, &tags); err != nil {
		return err
	}
	if tags != 1 {
		return fmt.Errorf("entry_tags rows = %d, want 1", tags)
	}
	fmt.Println("ok  upsert + INSERT ... SELECT in one batch")

	// 查询路径：Rows.Values 是 [][]any，按位置取值。
	rows, err := db.Query(ctx, `SELECT e.id, e.body, count(t.tag_id)
		FROM entries e LEFT JOIN entry_tags t ON t.entry_id = e.id
		WHERE e.id = ? GROUP BY e.id, e.body`, "e3")
	if err != nil {
		return fmt.Errorf("query: %w", err)
	}
	if len(rows.Values) != 1 || len(rows.Columns) != 3 {
		return fmt.Errorf("query returned %d rows of %d columns", len(rows.Values), len(rows.Columns))
	}
	if got := rows.Values[0][2]; got != int64(1) {
		return fmt.Errorf("joined tag count = %v (%T), want int64(1)", got, got)
	}
	fmt.Println("ok  query with join and aggregate")
	return nil
}

func one(db *sqlite.DB, sql string, dst any) error {
	rows, err := db.Query(context.Background(), sql)
	if err != nil {
		return fmt.Errorf("%s: %w", sql, err)
	}
	if len(rows.Values) != 1 || len(rows.Values[0]) != 1 {
		return fmt.Errorf("%s: %d rows", sql, len(rows.Values))
	}
	switch p := dst.(type) {
	case *string:
		s, ok := rows.Values[0][0].(string)
		if !ok {
			return fmt.Errorf("%s: value is %T, want string", sql, rows.Values[0][0])
		}
		*p = s
	case *int:
		v, ok := rows.Values[0][0].(int64)
		if !ok {
			return fmt.Errorf("%s: value is %T, want int64", sql, rows.Values[0][0])
		}
		*p = int(v)
	default:
		return fmt.Errorf("unsupported destination %T", dst)
	}
	return nil
}
