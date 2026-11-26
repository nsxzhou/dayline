// S0.4：附件先落盘并 fsync，再用一个语句批写库，读回后交给视图。
// 这段代码是能力验证，M0 会换成 internal/store 与 internal/library。
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
	"github.com/google/uuid"
)

type s0Entry struct {
	Body        string
	Tags        []string
	When        time.Time
	Attachments int
}

type s0Lib struct {
	db   *sqlite.DB
	root string
}

func openS0Lib(ctx context.Context, root string) (*s0Lib, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	db, err := sqlite.Open(ctx, filepath.Join(root, "dayline.db"), sqlite.OpenOptions{})
	if err != nil {
		return nil, fmt.Errorf("打开库: %w", err)
	}
	l := &s0Lib{db: db, root: root}
	if err := l.setup(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return l, nil
}

func (l *s0Lib) setup(ctx context.Context) error {
	for _, s := range []string{
		`PRAGMA journal_mode=WAL`,
		`PRAGMA synchronous=NORMAL`,
		`PRAGMA foreign_keys=ON`,
		`CREATE TABLE IF NOT EXISTS entries (
			id TEXT PRIMARY KEY, created_at INTEGER NOT NULL, day TEXT NOT NULL,
			tz_offset_min INTEGER NOT NULL, body TEXT NOT NULL DEFAULT '',
			updated_at INTEGER NOT NULL, deleted_at INTEGER)`,
		`CREATE TABLE IF NOT EXISTS tags (
			id INTEGER PRIMARY KEY, key TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL, created_at INTEGER NOT NULL)`,
		`CREATE TABLE IF NOT EXISTS entry_tags (
			entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
			tag_id INTEGER NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
			PRIMARY KEY (entry_id, tag_id))`,
		`CREATE TABLE IF NOT EXISTS attachments (
			id TEXT PRIMARY KEY, entry_id TEXT NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
			kind TEXT NOT NULL, rel_path TEXT NOT NULL, original_name TEXT NOT NULL,
			mime TEXT NOT NULL, size_bytes INTEGER NOT NULL, sha256 TEXT,
			created_at INTEGER NOT NULL)`,
		`PRAGMA user_version=1`,
	} {
		if _, err := l.db.Execute(ctx, s); err != nil {
			return fmt.Errorf("建库: %w", err)
		}
	}
	return nil
}

func (l *s0Lib) count(ctx context.Context) (int, error) {
	rows, err := l.db.Query(ctx, `SELECT count(*) FROM entries`)
	if err != nil {
		return 0, err
	}
	n, ok := rows.Values[0][0].(int64)
	if !ok {
		return 0, fmt.Errorf("计数类型 %T", rows.Values[0][0])
	}
	return int(n), nil
}

// seed 只在空库时写一条，保证重启后读到的是同一份数据。
func (l *s0Lib) seed(ctx context.Context, iconPath string) error {
	n, err := l.count(ctx)
	if err != nil || n > 0 {
		return err
	}
	now := time.Now()
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	attID, err := uuid.NewV7()
	if err != nil {
		return err
	}
	rel, size, err := stageS0File(l.root, iconPath, attID.String())
	if err != nil {
		return fmt.Errorf("附件落盘: %w", err)
	}
	_, off := now.Zone()
	day := now.Format("2006-01-02")
	batch := []sqlite.Statement{
		{SQL: `INSERT INTO entries (id, created_at, day, tz_offset_min, body, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, Args: []any{
			id.String(), now.UnixMilli(), day, off / 60,
			"把 S0 竖线打通了：窗口、SQLite、一条记录、一次自绘。这条正文来自数据库，不是写死的。",
			now.UnixMilli(),
		}},
		{SQL: `INSERT INTO tags (key, name, created_at) VALUES (?, ?, ?) ON CONFLICT(key) DO NOTHING`,
			Args: []any{"dayline", "Dayline", now.UnixMilli()}},
		{SQL: `INSERT INTO tags (key, name, created_at) VALUES (?, ?, ?) ON CONFLICT(key) DO NOTHING`,
			Args: []any{"s0", "S0", now.UnixMilli()}},
		{SQL: `INSERT INTO entry_tags (entry_id, tag_id) SELECT ?, id FROM tags WHERE key = ?`,
			Args: []any{id.String(), "dayline"}},
		{SQL: `INSERT INTO entry_tags (entry_id, tag_id) SELECT ?, id FROM tags WHERE key = ?`,
			Args: []any{id.String(), "s0"}},
		{SQL: `INSERT INTO attachments (id, entry_id, kind, rel_path, original_name, mime, size_bytes, created_at)
			VALUES (?, ?, 'image', ?, ?, 'image/png', ?, ?)`, Args: []any{
			attID.String(), id.String(), rel, "icon.png", size, now.UnixMilli(),
		}},
	}
	if _, err := l.db.Transaction(ctx, batch); err != nil {
		return fmt.Errorf("写记录: %w", err)
	}
	return nil
}

func stageS0File(root, src, id string) (rel string, size int64, err error) {
	rel = filepath.Join("attachments", time.Now().Format("2006"), time.Now().Format("01"), id+"_icon.png")
	dst := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return "", 0, err
	}
	in, err := os.Open(src)
	if err != nil {
		return "", 0, err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return "", 0, err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return "", 0, err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return "", 0, err
	}
	if err := out.Close(); err != nil {
		return "", 0, err
	}
	// 目录项也要落盘，否则崩溃后文件可能不在。
	if d, err := os.Open(filepath.Dir(dst)); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
	st, err := os.Stat(dst)
	if err != nil {
		return "", 0, err
	}
	return rel, st.Size(), nil
}

func (l *s0Lib) latest(ctx context.Context) (s0Entry, error) {
	rows, err := l.db.Query(ctx, `SELECT id, body, created_at FROM entries
		WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT 1`)
	if err != nil {
		return s0Entry{}, err
	}
	if len(rows.Values) == 0 {
		return s0Entry{}, nil
	}
	id, _ := rows.Values[0][0].(string)
	body, _ := rows.Values[0][1].(string)
	ms, _ := rows.Values[0][2].(int64)
	e := s0Entry{Body: body, When: time.UnixMilli(ms)}

	tagRows, err := l.db.Query(ctx, `SELECT t.name FROM tags t
		JOIN entry_tags et ON et.tag_id = t.id WHERE et.entry_id = ? ORDER BY t.key`, id)
	if err != nil {
		return s0Entry{}, err
	}
	for _, r := range tagRows.Values {
		if name, ok := r[0].(string); ok {
			e.Tags = append(e.Tags, name)
		}
	}
	attRows, err := l.db.Query(ctx, `SELECT count(*) FROM attachments WHERE entry_id = ?`, id)
	if err != nil {
		return s0Entry{}, err
	}
	if n, ok := attRows.Values[0][0].(int64); ok {
		e.Attachments = int(n)
	}
	return e, nil
}
