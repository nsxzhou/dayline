package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"

	"github.com/nsxzhou/dayline/internal/model"
)

const entryCols = `id, created_at, day, tz_offset_min, body, updated_at, deleted_at`

// CreateEntry 在一个语句批里写入记录、标签关联与附件行。
//
// 附件文件必须已经落盘并 fsync；这里只写数据库引用，不碰文件。
func (s *Store) CreateEntry(ctx context.Context, e model.Entry, tags []model.TagKey, atts []model.Attachment) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if e.DeletedAt != nil {
		return fmt.Errorf("store: 新建的记录不能已在回收站: %w", model.ErrInvalid)
	}
	keys, err := cleanTags(tags)
	if err != nil {
		return err
	}
	for _, a := range atts {
		if a.EntryID != e.ID {
			return fmt.Errorf("store: 附件 %s 不属于记录 %s: %w", a.ID, e.ID, model.ErrInvalid)
		}
		if err := a.Validate(); err != nil {
			return err
		}
	}

	batch := make([]sqlite.Statement, 0, 1+2*len(keys)+len(atts))
	batch = append(batch, sqlite.Statement{
		SQL: `INSERT INTO entries (` + entryCols + `) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		Args: []any{
			e.ID, e.CreatedAt.UnixMilli(), string(e.Day), e.TZOffsetMin,
			e.Body, e.UpdatedAt.UnixMilli(), nil,
		},
	})
	batch = append(batch, tagStatements(e.ID, keys, e.CreatedAt)...)
	for _, a := range atts {
		batch = append(batch, sqlite.Statement{
			SQL: `INSERT INTO attachments
				(id, entry_id, kind, rel_path, original_name, mime, size_bytes, sha256, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			Args: []any{
				a.ID, a.EntryID, string(a.Kind), a.RelPath, a.OriginalName,
				a.MIME, a.SizeBytes, nullableString(a.SHA256), a.CreatedAt.UnixMilli(),
			},
		})
	}
	if _, err := s.db.Transaction(ctx, batch); err != nil {
		return fmt.Errorf("store: 写入记录 %s: %w", e.ID, err)
	}
	return nil
}

// UpdateEntry 修改正文与更新时间，重建标签关联，并增删附件行。
//
// 删除附件行不删磁盘文件：附件是用户数据，误删记录不该连带丢原图。
func (s *Store) UpdateEntry(ctx context.Context, e model.Entry, tags []model.TagKey, add []model.Attachment, remove []string) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if e.DeletedAt != nil {
		return fmt.Errorf("store: 回收站里的记录只能恢复，不能编辑: %w", model.ErrInvalid)
	}
	keys, err := cleanTags(tags)
	if err != nil {
		return err
	}
	for _, a := range add {
		if a.EntryID != e.ID {
			return fmt.Errorf("store: 附件 %s 不属于记录 %s: %w", a.ID, e.ID, model.ErrInvalid)
		}
		if err := a.Validate(); err != nil {
			return err
		}
	}

	batch := []sqlite.Statement{
		{
			SQL:  `UPDATE entries SET body = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
			Args: []any{e.Body, e.UpdatedAt.UnixMilli(), e.ID},
		},
		{
			SQL:  `DELETE FROM entry_tags WHERE entry_id = ?`,
			Args: []any{e.ID},
		},
	}
	batch = append(batch, tagStatements(e.ID, keys, e.UpdatedAt)...)
	for _, id := range remove {
		batch = append(batch, sqlite.Statement{
			SQL:  `DELETE FROM attachments WHERE id = ? AND entry_id = ?`,
			Args: []any{id, e.ID},
		})
	}
	for _, a := range add {
		batch = append(batch, sqlite.Statement{
			SQL: `INSERT INTO attachments
				(id, entry_id, kind, rel_path, original_name, mime, size_bytes, sha256, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			Args: []any{
				a.ID, a.EntryID, string(a.Kind), a.RelPath, a.OriginalName,
				a.MIME, a.SizeBytes, nullableString(a.SHA256), a.CreatedAt.UnixMilli(),
			},
		})
	}
	results, err := s.db.Transaction(ctx, batch)
	if err != nil {
		return fmt.Errorf("store: 更新记录 %s: %w", e.ID, err)
	}
	if results[0].Changes == 0 {
		return fmt.Errorf("store: 更新记录 %s: %w", e.ID, ErrNotFound)
	}
	return nil
}

// UpdateBody 只改正文与更新时间，标签与附件都不动。
//
// 任务勾选走这条路：它只改一行 Markdown，不应该重建标签关联。
func (s *Store) UpdateBody(ctx context.Context, e model.Entry) error {
	if err := e.Validate(); err != nil {
		return err
	}
	if e.DeletedAt != nil {
		return fmt.Errorf("store: 回收站里的记录只能恢复，不能编辑: %w", model.ErrInvalid)
	}
	results, err := s.db.Transaction(ctx, []sqlite.Statement{{
		SQL:  `UPDATE entries SET body = ?, updated_at = ? WHERE id = ? AND deleted_at IS NULL`,
		Args: []any{e.Body, e.UpdatedAt.UnixMilli(), e.ID},
	}})
	if err != nil {
		return fmt.Errorf("store: 更新正文 %s: %w", e.ID, err)
	}
	if results[0].Changes == 0 {
		return fmt.Errorf("store: 更新正文 %s: %w", e.ID, ErrNotFound)
	}
	return nil
}

// DeleteEntry 软删除：只写 deleted_at，不碰附件。
func (s *Store) DeleteEntry(ctx context.Context, id string, at time.Time) error {
	results, err := s.db.Transaction(ctx, []sqlite.Statement{{
		SQL:  `UPDATE entries SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`,
		Args: []any{at.UTC().UnixMilli(), id},
	}})
	if err != nil {
		return fmt.Errorf("store: 删除记录 %s: %w", id, err)
	}
	if results[0].Changes == 0 {
		return fmt.Errorf("store: 删除记录 %s: %w", id, ErrNotFound)
	}
	return nil
}

// RestoreEntry 把记录移出回收站。
func (s *Store) RestoreEntry(ctx context.Context, id string) error {
	results, err := s.db.Transaction(ctx, []sqlite.Statement{{
		SQL:  `UPDATE entries SET deleted_at = NULL WHERE id = ? AND deleted_at IS NOT NULL`,
		Args: []any{id},
	}})
	if err != nil {
		return fmt.Errorf("store: 恢复记录 %s: %w", id, err)
	}
	if results[0].Changes == 0 {
		return fmt.Errorf("store: 恢复记录 %s: %w", id, ErrNotFound)
	}
	return nil
}

// Entry 按主键取一条记录，**不论是否在回收站**。
// 调用方用 Entry.Alive() 判断状态。
func (s *Store) Entry(ctx context.Context, id string) (model.Entry, error) {
	rows, err := s.db.Query(ctx, `SELECT `+entryCols+` FROM entries WHERE id = ?`, id)
	if err != nil {
		return model.Entry{}, fmt.Errorf("store: 读取记录 %s: %w", id, err)
	}
	if len(rows.Values) == 0 {
		return model.Entry{}, fmt.Errorf("store: 记录 %s: %w", id, ErrNotFound)
	}
	return scanEntry(rows.Values[0])
}

// EntriesOnDay 返回某一天存活的记录，组内按时间倒序。
func (s *Store) EntriesOnDay(ctx context.Context, day model.Day) ([]model.Entry, error) {
	rows, err := s.db.Query(ctx, `SELECT `+entryCols+` FROM entries
		WHERE day = ? AND deleted_at IS NULL
		ORDER BY created_at DESC`, string(day))
	if err != nil {
		return nil, fmt.Errorf("store: 读取 %s: %w", day, err)
	}
	return scanEntries(rows.Values)
}

// EntriesOnDayAsc 返回某一天存活的记录，按时间正序；导出用。
func (s *Store) EntriesOnDayAsc(ctx context.Context, day model.Day) ([]model.Entry, error) {
	rows, err := s.db.Query(ctx, `SELECT `+entryCols+` FROM entries
		WHERE day = ? AND deleted_at IS NULL
		ORDER BY created_at ASC`, string(day))
	if err != nil {
		return nil, fmt.Errorf("store: 读取 %s: %w", day, err)
	}
	return scanEntries(rows.Values)
}

// Days 返回所有有存活记录的日期，正序；导出按天遍历用。
func (s *Store) Days(ctx context.Context) ([]model.Day, error) {
	rows, err := s.db.Query(ctx, `SELECT DISTINCT day FROM entries
		WHERE deleted_at IS NULL ORDER BY day ASC`)
	if err != nil {
		return nil, fmt.Errorf("store: 读取日期: %w", err)
	}
	out := make([]model.Day, 0, len(rows.Values))
	for _, v := range rows.Values {
		d, err := asString(v[0])
		if err != nil {
			return nil, err
		}
		out = append(out, model.Day(d))
	}
	return out, nil
}

// UnexportedDayCount 返回在 since 之后新建或修改的存活记录所涉及的去重天数。
func (s *Store) UnexportedDayCount(ctx context.Context, since time.Time) (int, error) {
	if since.IsZero() {
		return s.singleInt(ctx, `SELECT COUNT(DISTINCT day) FROM entries WHERE deleted_at IS NULL`)
	}
	ms := since.UTC().UnixMilli()
	return s.singleInt(ctx,
		`SELECT COUNT(DISTINCT day) FROM entries WHERE deleted_at IS NULL AND (created_at > ? OR updated_at > ?)`,
		ms, ms)
}

// TimelineCursor 是键集分页的位置：最后一条记录的 (day, created_at, id)。
//
// id 是 UUIDv7，作为同一毫秒内的时间次序，保证翻页不重不漏。
type TimelineCursor struct {
	Day       model.Day
	CreatedAt time.Time
	ID        string
}

// Timeline 返回不晚于 upto 的存活记录，按 day 倒序、组内时间倒序。
//
// after 为 nil 时取第一页；否则从游标之后继续。查询一次取完全部行，
// 所以必须分页：limit 是页大小。
func (s *Store) Timeline(ctx context.Context, upto model.Day, after *TimelineCursor, limit int) ([]model.Entry, error) {
	if limit <= 0 {
		limit = 100
	}

	query := `SELECT ` + entryCols + ` FROM entries WHERE deleted_at IS NULL`
	var args []any
	if after == nil {
		query += ` AND day <= ?`
		args = append(args, string(upto))
	} else {
		if after.Day == "" || after.CreatedAt.IsZero() || after.ID == "" {
			return nil, fmt.Errorf("store: 时间线游标不完整: %w", model.ErrInvalid)
		}
		at := after.CreatedAt.UTC().UnixMilli()
		query += ` AND (day < ? OR (day = ? AND (created_at < ? OR (created_at = ? AND id < ?))))`
		args = append(args, string(after.Day), string(after.Day), at, at, after.ID)
	}
	query += ` ORDER BY day DESC, created_at DESC, id DESC LIMIT ?`
	args = append(args, limit)

	rows, err := s.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("store: 读取时间线: %w", err)
	}
	return scanEntries(rows.Values)
}

// Trash 返回回收站里的记录，最近删除的在前。
func (s *Store) Trash(ctx context.Context) ([]model.Entry, error) {
	rows, err := s.db.Query(ctx, `SELECT `+entryCols+` FROM entries
		WHERE deleted_at IS NOT NULL
		ORDER BY deleted_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("store: 读取回收站: %w", err)
	}
	return scanEntries(rows.Values)
}

// TagsOf 批量取记录上的标签，避免 N+1。
func (s *Store) TagsOf(ctx context.Context, entryIDs []string) (map[string][]model.Tag, error) {
	out := make(map[string][]model.Tag, len(entryIDs))
	if len(entryIDs) == 0 {
		return out, nil
	}
	args := make([]any, len(entryIDs))
	for i, id := range entryIDs {
		args[i] = id
	}
	rows, err := s.db.Query(ctx, `SELECT et.entry_id, t.id, t.key, t.name, t.created_at
		FROM entry_tags et JOIN tags t ON t.id = et.tag_id
		WHERE et.entry_id IN (`+placeholders(len(args))+`)
		ORDER BY t.key`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: 读取标签: %w", err)
	}
	for _, v := range rows.Values {
		entryID, err := asString(v[0])
		if err != nil {
			return nil, err
		}
		t, err := scanTag(v[1:])
		if err != nil {
			return nil, err
		}
		out[entryID] = append(out[entryID], t)
	}
	return out, nil
}

// AttachmentsOf 批量取记录上的附件。
func (s *Store) AttachmentsOf(ctx context.Context, entryIDs []string) (map[string][]model.Attachment, error) {
	out := make(map[string][]model.Attachment, len(entryIDs))
	if len(entryIDs) == 0 {
		return out, nil
	}
	args := make([]any, len(entryIDs))
	for i, id := range entryIDs {
		args[i] = id
	}
	rows, err := s.db.Query(ctx, `SELECT entry_id, id, kind, rel_path, original_name,
			mime, size_bytes, sha256, created_at
		FROM attachments
		WHERE entry_id IN (`+placeholders(len(args))+`)
		ORDER BY created_at, id`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: 读取附件: %w", err)
	}
	for _, v := range rows.Values {
		a, err := scanAttachment(v)
		if err != nil {
			return nil, err
		}
		out[a.EntryID] = append(out[a.EntryID], a)
	}
	return out, nil
}

// cleanTags 校验并去重（按 Key）用户给的标签。
func cleanTags(tags []model.TagKey) ([]model.TagKey, error) {
	out := make([]model.TagKey, 0, len(tags))
	seen := make(map[string]bool, len(tags))
	for _, t := range tags {
		norm, err := model.NormalizeTag(t.Name)
		if err != nil {
			return nil, err
		}
		if seen[norm.Key] {
			continue
		}
		seen[norm.Key] = true
		out = append(out, norm)
	}
	return out, nil
}

// tagStatements 保证标签存在并建立关联。
//
// 事务内不能读，所以不先查 id：upsert 之后用 INSERT ... SELECT 关联。
func tagStatements(entryID string, keys []model.TagKey, at time.Time) []sqlite.Statement {
	out := make([]sqlite.Statement, 0, 2*len(keys))
	for _, k := range keys {
		out = append(out,
			sqlite.Statement{
				SQL: `INSERT INTO tags (key, name, created_at) VALUES (?, ?, ?)
					ON CONFLICT(key) DO NOTHING`,
				Args: []any{k.Key, k.Name, at.UnixMilli()},
			},
			sqlite.Statement{
				SQL:  `INSERT INTO entry_tags (entry_id, tag_id) SELECT ?, id FROM tags WHERE key = ?`,
				Args: []any{entryID, k.Key},
			},
		)
	}
	return out
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

func nullableString(s string) any {
	if s == "" {
		return nil
	}
	return s
}
