package store

import (
	"context"
	"fmt"
	"strings"

	"github.com/zhouzirui/dayline/internal/model"
)

// Search 在所有存活记录里找正文或标签显示名包含 query 的行；tagKey 非空时
// 再按标签过滤（父标签包含子标签）。分页与 Timeline 一样用 (day, created_at, id)。
func (s *Store) Search(ctx context.Context, query, tagKey string, after *TimelineCursor, limit int) ([]model.Entry, error) {
	if limit <= 0 {
		limit = 100
	}
	where, args := searchWhere(query, tagKey)
	if after != nil {
		if after.Day == "" || after.CreatedAt.IsZero() || after.ID == "" {
			return nil, fmt.Errorf("store: 搜索游标不完整: %w", model.ErrInvalid)
		}
		at := after.CreatedAt.UTC().UnixMilli()
		where += ` AND (e.day < ? OR (e.day = ? AND (e.created_at < ? OR (e.created_at = ? AND e.id < ?))))`
		args = append(args, string(after.Day), string(after.Day), at, at, after.ID)
	}
	args = append(args, limit)
	rows, err := s.db.Query(ctx, `SELECT `+entryCols+` FROM entries e WHERE `+where+
		` ORDER BY e.day DESC, e.created_at DESC, e.id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("store: 搜索记录: %w", err)
	}
	return scanEntries(rows.Values)
}

// SearchCount 返回同一组过滤条件下的存活记录总数。
func (s *Store) SearchCount(ctx context.Context, query, tagKey string) (int, error) {
	where, args := searchWhere(query, tagKey)
	rows, err := s.db.Query(ctx, `SELECT COUNT(*) FROM entries e WHERE `+where, args...)
	if err != nil {
		return 0, fmt.Errorf("store: 搜索结果计数: %w", err)
	}
	if len(rows.Values) == 0 {
		return 0, nil
	}
	n, err := asInt64(rows.Values[0][0])
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

func searchWhere(query, tagKey string) (string, []any) {
	where := `e.deleted_at IS NULL`
	var args []any
	if q := strings.TrimSpace(query); q != "" {
		where += ` AND (e.body LIKE '%' || ? || '%' ESCAPE '\' OR EXISTS (
			SELECT 1 FROM entry_tags et JOIN tags t ON t.id = et.tag_id
			WHERE et.entry_id = e.id AND t.name LIKE '%' || ? || '%' ESCAPE '\'))`
		pattern := escapeLike(q)
		args = append(args, pattern, pattern)
	}
	if tagKey != "" {
		where += ` AND EXISTS (
			SELECT 1 FROM entry_tags et JOIN tags t ON t.id = et.tag_id
			WHERE et.entry_id = e.id AND (t.key = ? OR t.key LIKE ? ESCAPE '\'))`
		args = append(args, tagKey, escapeLike(tagKey)+"/%")
	}
	return where, args
}

// escapeLike 让用户输入的 % 与 _ 按字面匹配。
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

// TagUsages 返回有存活记录的标签及其条数，按 key 排序；标签筛选树用它。
func (s *Store) TagUsages(ctx context.Context) ([]model.TagUsage, error) {
	rows, err := s.db.Query(ctx, `SELECT t.id, t.key, t.name, t.created_at, COUNT(*)
		FROM tags t
		JOIN entry_tags et ON et.tag_id = t.id
		JOIN entries e ON e.id = et.entry_id
		WHERE e.deleted_at IS NULL
		GROUP BY t.id
		ORDER BY t.key`)
	if err != nil {
		return nil, fmt.Errorf("store: 读取标签使用: %w", err)
	}
	out := make([]model.TagUsage, 0, len(rows.Values))
	for _, v := range rows.Values {
		if len(v) != 5 {
			return nil, fmt.Errorf("store: 标签使用有 %d 列，想要 5", len(v))
		}
		tag, err := scanTag(v[:4])
		if err != nil {
			return nil, err
		}
		n, err := asInt64(v[4])
		if err != nil {
			return nil, err
		}
		out = append(out, model.TagUsage{Tag: tag, Entries: int(n)})
	}
	return out, nil
}
