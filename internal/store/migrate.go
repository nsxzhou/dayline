package store

import (
	"context"
	"fmt"

	"github.com/egoist/mygo/plugins/sqlite"
)

// Migration 是一次前向迁移。每个元素恰好一条语句；版本号永不复用、永不删除。
//
// 迁移里不读业务数据：语句批在调用前就算好，见 ADR-0008。
type Migration struct {
	Version    int
	Statements []string
}

// migrations 是所有迁移。新增时只追加，不改历史。
var migrations = []Migration{
	{
		Version: 1,
		Statements: []string{
			`CREATE TABLE entries (
				id            TEXT    PRIMARY KEY,
				created_at    INTEGER NOT NULL,
				day           TEXT    NOT NULL,
				tz_offset_min INTEGER NOT NULL,
				body          TEXT    NOT NULL DEFAULT '',
				updated_at    INTEGER NOT NULL,
				deleted_at    INTEGER
			)`,
			`CREATE INDEX idx_entries_day ON entries (day DESC, created_at DESC)`,
			`CREATE INDEX idx_entries_live ON entries (deleted_at) WHERE deleted_at IS NOT NULL`,
			`CREATE INDEX idx_entries_alive_id ON entries (id) WHERE deleted_at IS NULL`,

			`CREATE TABLE tags (
				id         INTEGER PRIMARY KEY,
				key        TEXT    NOT NULL UNIQUE,
				name       TEXT    NOT NULL,
				created_at INTEGER NOT NULL
			)`,

			`CREATE TABLE entry_tags (
				entry_id TEXT    NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
				tag_id   INTEGER NOT NULL REFERENCES tags(id)    ON DELETE CASCADE,
				PRIMARY KEY (entry_id, tag_id)
			)`,
			`CREATE INDEX idx_entry_tags_tag ON entry_tags (tag_id)`,

			`CREATE TABLE attachments (
				id            TEXT    PRIMARY KEY,
				entry_id      TEXT    NOT NULL REFERENCES entries(id) ON DELETE CASCADE,
				kind          TEXT    NOT NULL,
				rel_path      TEXT    NOT NULL,
				original_name TEXT    NOT NULL,
				mime          TEXT    NOT NULL,
				size_bytes    INTEGER NOT NULL,
				sha256        TEXT,
				created_at    INTEGER NOT NULL
			)`,
			`CREATE INDEX idx_attachments_entry ON attachments (entry_id)`,

			`CREATE TABLE drafts (
				id         INTEGER PRIMARY KEY CHECK (id = 1),
				body       TEXT    NOT NULL,
				updated_at INTEGER NOT NULL
			)`,
		},
	},
	{
		Version: 2,
		// 草稿也要保留尚未提交的标签。
		Statements: []string{
			`ALTER TABLE drafts ADD COLUMN tags TEXT NOT NULL DEFAULT ''`,
		},
	},
}

// latestVersion 是本程序能读到的最高版本。
func latestVersion() int {
	if len(migrations) == 0 {
		return 0
	}
	return migrations[len(migrations)-1].Version
}

func init() {
	// 版本必须从 1 起、严格递增、连续。写错了是程序员错误，启动就炸。
	for i, m := range migrations {
		if m.Version != i+1 {
			panic(fmt.Sprintf("store: 迁移版本不连续：第 %d 个是 %d", i+1, m.Version))
		}
	}
}

// Migrate 顺序执行尚未应用的迁移，每个迁移在独立事务内完成。
//
// 库的版本高于程序支持时返回 ErrSchemaTooNew，绝不带着半迁移的库继续。
func (s *Store) Migrate(ctx context.Context) error {
	cur, err := s.Version(ctx)
	if err != nil {
		return err
	}
	if cur > latestVersion() {
		return fmt.Errorf("%w：库 %d，程序 %d", ErrSchemaTooNew, cur, latestVersion())
	}
	for _, m := range migrations {
		if m.Version <= cur {
			continue
		}
		batch := make([]sqlite.Statement, 0, len(m.Statements)+1)
		for _, stmt := range m.Statements {
			batch = append(batch, sqlite.Statement{SQL: stmt})
		}
		batch = append(batch, sqlite.Statement{
			SQL: fmt.Sprintf(`PRAGMA user_version = %d`, m.Version),
		})
		if _, err := s.db.Transaction(ctx, batch); err != nil {
			return fmt.Errorf("%w（版本 %d）: %v", ErrMigration, m.Version, err)
		}
	}
	return nil
}

// Version 返回库当前的 schema 版本。
func (s *Store) Version(ctx context.Context) (int, error) {
	return s.singleInt(ctx, `PRAGMA user_version`)
}
