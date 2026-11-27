package store

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/plugins/sqlite"

	"github.com/nsxzhou/dayline/internal/model"
)

// TagOverview 汇总一个标签的存活与回收站使用情况，供标签管理使用。
type TagOverview struct {
	Tag            model.Tag
	AliveEntries   int
	TrashedEntries int
}

// TagImpact 是某个标签在存活记录与回收站中的影响条数。
type TagImpact struct {
	AliveEntries   int
	TrashedEntries int
}

// TagMapping 描述一次重命名或合并中旧键到新键的映射。
type TagMapping struct {
	OldKey  string
	NewKey  string
	NewName string
	Merged  bool
}

// TagRenamePreview 预演重命名是否合法，以及是否会与已有标签碰撞合并。
type TagRenamePreview struct {
	TargetKey  string
	TargetName string
	WillMerge  bool
	Collisions []string
}

// TagRenameResult 是一次重命名或合并后的结果。
type TagRenameResult struct {
	Merged   bool
	Mappings []TagMapping
}

// Tags 返回库里全部标签，按 key 排序；标签补全用它。
func (s *Store) Tags(ctx context.Context) ([]model.Tag, error) {
	rows, err := s.db.Query(ctx, `SELECT id, key, name, created_at FROM tags ORDER BY key`)
	if err != nil {
		return nil, fmt.Errorf("store: 读取标签: %w", err)
	}
	out := make([]model.Tag, 0, len(rows.Values))
	for _, v := range rows.Values {
		t, err := scanTag(v)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// TagOverviews 返回全部标签及其存活、回收站计数，按 key 排序。
func (s *Store) TagOverviews(ctx context.Context) ([]TagOverview, error) {
	rows, err := s.db.Query(ctx, `SELECT t.id, t.key, t.name, t.created_at,
		COALESCE(SUM(CASE WHEN e.id IS NOT NULL AND e.deleted_at IS NULL THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN e.id IS NOT NULL AND e.deleted_at IS NOT NULL THEN 1 ELSE 0 END), 0)
		FROM tags t
		LEFT JOIN entry_tags et ON et.tag_id = t.id
		LEFT JOIN entries e ON e.id = et.entry_id
		GROUP BY t.id
		ORDER BY t.key`)
	if err != nil {
		return nil, fmt.Errorf("store: 读取标签总览: %w", err)
	}
	out := make([]TagOverview, 0, len(rows.Values))
	for _, v := range rows.Values {
		if len(v) != 6 {
			return nil, fmt.Errorf("store: 标签总览有 %d 列，想要 6", len(v))
		}
		tag, err := scanTag(v[:4])
		if err != nil {
			return nil, err
		}
		alive, err := asInt64(v[4])
		if err != nil {
			return nil, err
		}
		trashed, err := asInt64(v[5])
		if err != nil {
			return nil, err
		}
		out = append(out, TagOverview{
			Tag:            tag,
			AliveEntries:   int(alive),
			TrashedEntries: int(trashed),
		})
	}
	return out, nil
}

// TagImpact 返回单个标签在存活记录与回收站中的引用条数。
func (s *Store) TagImpact(ctx context.Context, id int64) (TagImpact, error) {
	rows, err := s.db.Query(ctx, `SELECT
		COALESCE(SUM(CASE WHEN e.id IS NOT NULL AND e.deleted_at IS NULL THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN e.id IS NOT NULL AND e.deleted_at IS NOT NULL THEN 1 ELSE 0 END), 0)
		FROM tags t
		LEFT JOIN entry_tags et ON et.tag_id = t.id
		LEFT JOIN entries e ON e.id = et.entry_id
		WHERE t.id = ?
		GROUP BY t.id`, id)
	if err != nil {
		return TagImpact{}, fmt.Errorf("store: 读取标签影响: %w", err)
	}
	if len(rows.Values) == 0 {
		return TagImpact{}, fmt.Errorf("store: 标签 %d: %w", id, ErrNotFound)
	}
	alive, err := asInt64(rows.Values[0][0])
	if err != nil {
		return TagImpact{}, err
	}
	trashed, err := asInt64(rows.Values[0][1])
	if err != nil {
		return TagImpact{}, err
	}
	return TagImpact{AliveEntries: int(alive), TrashedEntries: int(trashed)}, nil
}

type tagRenamePlan struct {
	src       model.Tag
	target    model.TagKey
	items     []tagRenameItem
	destByKey map[string]model.Tag
	movingIDs map[int64]bool
}

type tagRenameItem struct {
	oldTag  model.Tag
	newKey  string
	newName string
}

// PreviewRenameTag 检查重命名是否合法，并报告是否会与已有标签碰撞。
func (s *Store) PreviewRenameTag(ctx context.Context, id int64, newRaw string) (TagRenamePreview, error) {
	plan, err := s.planTagRename(ctx, id, newRaw)
	if err != nil {
		return TagRenamePreview{}, err
	}
	var collisions []string
	if plan.target.Key != plan.src.Key {
		for _, it := range plan.items {
			if dst, ok := plan.destByKey[it.newKey]; ok && !plan.movingIDs[dst.ID] {
				collisions = append(collisions, dst.Name)
			}
		}
	}
	return TagRenamePreview{
		TargetKey:  plan.target.Key,
		TargetName: plan.target.Name,
		WillMerge:  len(collisions) > 0,
		Collisions: collisions,
	}, nil
}

// RenameOrMergeTag 重命名标签并级联更新其子标签；若目标键已存在则自动合并关联。
func (s *Store) RenameOrMergeTag(ctx context.Context, id int64, newRaw string) (TagRenameResult, error) {
	plan, err := s.planTagRename(ctx, id, newRaw)
	if err != nil {
		return TagRenameResult{}, err
	}

	if plan.target.Key == plan.src.Key {
		if _, err := s.db.Transaction(ctx, []sqlite.Statement{{
			SQL:  `UPDATE tags SET name = ? WHERE id = ?`,
			Args: []any{plan.target.Name, plan.src.ID},
		}}); err != nil {
			return TagRenameResult{}, fmt.Errorf("store: 更新标签名称 %d: %w", id, err)
		}
		return TagRenameResult{
			Mappings: []TagMapping{{OldKey: plan.src.Key, NewKey: plan.src.Key, NewName: plan.target.Name}},
		}, nil
	}

	ordered := append([]tagRenameItem(nil), plan.items...)
	if len(plan.target.Key) > len(plan.src.Key) {
		sort.SliceStable(ordered, func(i, j int) bool {
			return strings.Count(ordered[i].oldTag.Key, "/") > strings.Count(ordered[j].oldTag.Key, "/")
		})
	} else {
		sort.SliceStable(ordered, func(i, j int) bool {
			return strings.Count(ordered[i].oldTag.Key, "/") < strings.Count(ordered[j].oldTag.Key, "/")
		})
	}

	var (
		batch    []sqlite.Statement
		mappings []TagMapping
		merged   bool
	)
	for _, it := range ordered {
		if dst, ok := plan.destByKey[it.newKey]; ok && !plan.movingIDs[dst.ID] {
			merged = true
			batch = append(batch,
				sqlite.Statement{
					SQL:  `INSERT OR IGNORE INTO entry_tags (entry_id, tag_id) SELECT entry_id, ? FROM entry_tags WHERE tag_id = ?`,
					Args: []any{dst.ID, it.oldTag.ID},
				},
				sqlite.Statement{
					SQL:  `DELETE FROM tags WHERE id = ?`,
					Args: []any{it.oldTag.ID},
				},
			)
			mappings = append(mappings, TagMapping{
				OldKey: it.oldTag.Key, NewKey: dst.Key, NewName: dst.Name, Merged: true,
			})
			continue
		}
		batch = append(batch, sqlite.Statement{
			SQL:  `UPDATE tags SET key = ?, name = ? WHERE id = ?`,
			Args: []any{it.newKey, it.newName, it.oldTag.ID},
		})
		mappings = append(mappings, TagMapping{
			OldKey: it.oldTag.Key, NewKey: it.newKey, NewName: it.newName,
		})
	}

	if _, err := s.db.Transaction(ctx, batch); err != nil {
		return TagRenameResult{}, fmt.Errorf("store: 重命名标签 %d: %w", id, err)
	}
	return TagRenameResult{Merged: merged, Mappings: mappings}, nil
}

func (s *Store) planTagRename(ctx context.Context, id int64, newRaw string) (tagRenamePlan, error) {
	target, err := model.NormalizeTag(newRaw)
	if err != nil {
		return tagRenamePlan{}, err
	}
	src, err := s.tagByID(ctx, id)
	if err != nil {
		return tagRenamePlan{}, err
	}
	if target.Key == src.Key {
		return tagRenamePlan{src: src, target: target}, nil
	}

	rows, err := s.db.Query(ctx, `SELECT id, key, name, created_at FROM tags
		WHERE key = ? OR key LIKE ? ESCAPE '\'
		ORDER BY key`, src.Key, escapeLike(src.Key)+"/%")
	if err != nil {
		return tagRenamePlan{}, fmt.Errorf("store: 读取标签子树 %s: %w", src.Key, err)
	}

	items := make([]tagRenameItem, 0, len(rows.Values))
	movingIDs := make(map[int64]bool, len(rows.Values))
	newKeys := make([]string, 0, len(rows.Values))
	srcDepth := strings.Count(src.Key, "/") + 1

	for _, v := range rows.Values {
		t, err := scanTag(v)
		if err != nil {
			return tagRenamePlan{}, err
		}
		var newName string
		if t.ID == src.ID {
			newName = target.Name
		} else {
			parts := strings.Split(t.Name, "/")
			if len(parts) <= srcDepth {
				newName = target.Name + strings.TrimPrefix(t.Key, src.Key)
			} else {
				newName = target.Name + "/" + strings.Join(parts[srcDepth:], "/")
			}
		}
		norm, err := model.NormalizeTag(newName)
		if err != nil {
			return tagRenamePlan{}, err
		}
		items = append(items, tagRenameItem{oldTag: t, newKey: norm.Key, newName: norm.Name})
		movingIDs[t.ID] = true
		newKeys = append(newKeys, norm.Key)
	}

	destByKey := make(map[string]model.Tag, len(newKeys))
	if len(newKeys) > 0 {
		args := make([]any, len(newKeys))
		for i, k := range newKeys {
			args[i] = k
		}
		existing, err := s.db.Query(ctx, `SELECT id, key, name, created_at FROM tags
			WHERE key IN (`+placeholders(len(args))+`)`, args...)
		if err != nil {
			return tagRenamePlan{}, fmt.Errorf("store: 检查重命名冲突: %w", err)
		}
		for _, v := range existing.Values {
			t, err := scanTag(v)
			if err != nil {
				return tagRenamePlan{}, err
			}
			destByKey[t.Key] = t
		}
	}

	return tagRenamePlan{
		src:       src,
		target:    target,
		items:     items,
		destByKey: destByKey,
		movingIDs: movingIDs,
	}, nil
}

// MergeTag 把一个标签及其记录关联并入另一个已有标签，随后删除源标签。
func (s *Store) MergeTag(ctx context.Context, fromID, toID int64) (model.Tag, error) {
	if fromID == toID {
		return model.Tag{}, fmt.Errorf("store: 不能把标签合并到自身: %w", model.ErrInvalid)
	}
	if _, err := s.tagByID(ctx, fromID); err != nil {
		return model.Tag{}, err
	}
	dst, err := s.tagByID(ctx, toID)
	if err != nil {
		return model.Tag{}, err
	}
	batch := []sqlite.Statement{
		{
			SQL:  `INSERT OR IGNORE INTO entry_tags (entry_id, tag_id) SELECT entry_id, ? FROM entry_tags WHERE tag_id = ?`,
			Args: []any{dst.ID, fromID},
		},
		{
			SQL:  `DELETE FROM tags WHERE id = ?`,
			Args: []any{fromID},
		},
	}
	if _, err := s.db.Transaction(ctx, batch); err != nil {
		return model.Tag{}, fmt.Errorf("store: 合并标签 %d -> %d: %w", fromID, toID, err)
	}
	return dst, nil
}

// DeleteTag 删除标签定义并级联解除所有记录（含回收站）上的关联；不删除任何记录。
func (s *Store) DeleteTag(ctx context.Context, id int64) error {
	results, err := s.db.Transaction(ctx, []sqlite.Statement{{
		SQL:  `DELETE FROM tags WHERE id = ?`,
		Args: []any{id},
	}})
	if err != nil {
		return fmt.Errorf("store: 删除标签 %d: %w", id, err)
	}
	if results[0].Changes == 0 {
		return fmt.Errorf("store: 删除标签 %d: %w", id, ErrNotFound)
	}
	return nil
}

// DeleteUnusedTags 清理不被任何记录（含回收站）引用的标签，返回清理数量。
func (s *Store) DeleteUnusedTags(ctx context.Context) (int, error) {
	results, err := s.db.Transaction(ctx, []sqlite.Statement{{
		SQL: `DELETE FROM tags WHERE NOT EXISTS (SELECT 1 FROM entry_tags et WHERE et.tag_id = tags.id)`,
	}})
	if err != nil {
		return 0, fmt.Errorf("store: 清理未使用标签: %w", err)
	}
	return int(results[0].Changes), nil
}

func (s *Store) tagByID(ctx context.Context, id int64) (model.Tag, error) {
	rows, err := s.db.Query(ctx, `SELECT id, key, name, created_at FROM tags WHERE id = ?`, id)
	if err != nil {
		return model.Tag{}, fmt.Errorf("store: 读取标签 %d: %w", id, err)
	}
	if len(rows.Values) == 0 {
		return model.Tag{}, fmt.Errorf("store: 标签 %d: %w", id, ErrNotFound)
	}
	return scanTag(rows.Values[0])
}
