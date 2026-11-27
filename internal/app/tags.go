package app

import (
	"context"

	"github.com/nsxzhou/dayline/internal/model"
	"github.com/nsxzhou/dayline/internal/store"
)

// TagOverview 是标签及其存活/回收站条数。
type TagOverview struct {
	Tag            model.Tag
	AliveEntries   int
	TrashedEntries int
}

// TagImpact 是单个标签在存活记录与回收站中的引用条数。
type TagImpact struct {
	AliveEntries   int
	TrashedEntries int
}

// TagMapping 描述重命名/合并后的键值变化。
type TagMapping struct {
	OldKey  string
	NewKey  string
	NewName string
	Merged  bool
}

// TagRenamePreview 描述重命名是否合法及是否会碰撞合并。
type TagRenamePreview struct {
	TargetKey  string
	TargetName string
	WillMerge  bool
	Collisions []string
}

// TagRenameResult 是重命名或合并标签的结果。
type TagRenameResult struct {
	Merged   bool
	Mappings []TagMapping
}

// AllTagUsages 返回全部标签（含仅回收站与 0 引用）的统计。
func (a *App) AllTagUsages(ctx context.Context) ([]TagOverview, error) {
	rows, err := a.store.TagOverviews(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]TagOverview, len(rows))
	for i, r := range rows {
		out[i] = TagOverview{
			Tag:            r.Tag,
			AliveEntries:   r.AliveEntries,
			TrashedEntries: r.TrashedEntries,
		}
	}
	return out, nil
}

// AllTagUsagesAsync 在后台读取全部标签统计。
func (a *App) AllTagUsagesAsync(ctx context.Context, done func([]TagOverview, error)) {
	async(a, ctx, a.AllTagUsages, done)
}

// TagImpact 返回单个标签的影响条数。
func (a *App) TagImpact(ctx context.Context, id int64) (TagImpact, error) {
	im, err := a.store.TagImpact(ctx, id)
	if err != nil {
		return TagImpact{}, err
	}
	return TagImpact{AliveEntries: im.AliveEntries, TrashedEntries: im.TrashedEntries}, nil
}

// TagImpactAsync 在后台查询单个标签的影响条数。
func (a *App) TagImpactAsync(ctx context.Context, id int64, done func(TagImpact, error)) {
	async(a, ctx, func(ctx context.Context) (TagImpact, error) {
		return a.TagImpact(ctx, id)
	}, done)
}

// PreviewRenameTag 检查目标标签名是否合法、是否会触发碰撞合并。
func (a *App) PreviewRenameTag(ctx context.Context, id int64, newName string) (TagRenamePreview, error) {
	p, err := a.store.PreviewRenameTag(ctx, id, newName)
	if err != nil {
		return TagRenamePreview{}, err
	}
	return TagRenamePreview{
		TargetKey:  p.TargetKey,
		TargetName: p.TargetName,
		WillMerge:  p.WillMerge,
		Collisions: p.Collisions,
	}, nil
}

// RenameTag 重命名标签（含子标签级联与碰撞合并）。
func (a *App) RenameTag(ctx context.Context, id int64, newName string) (TagRenameResult, error) {
	res, err := a.store.RenameOrMergeTag(ctx, id, newName)
	if err != nil {
		return TagRenameResult{}, err
	}
	mappings := make([]TagMapping, len(res.Mappings))
	for i, m := range res.Mappings {
		mappings[i] = TagMapping{
			OldKey:  m.OldKey,
			NewKey:  m.NewKey,
			NewName: m.NewName,
			Merged:  m.Merged,
		}
	}
	return TagRenameResult{Merged: res.Merged, Mappings: mappings}, nil
}

// RenameTagAsync 在后台重命名标签。
func (a *App) RenameTagAsync(ctx context.Context, id int64, newName string, done func(TagRenameResult, error)) {
	async(a, ctx, func(ctx context.Context) (TagRenameResult, error) {
		return a.RenameTag(ctx, id, newName)
	}, done)
}

// MergeTag 把源标签合并进目标标签并删除源标签。
func (a *App) MergeTag(ctx context.Context, fromID, toID int64) (model.Tag, error) {
	return a.store.MergeTag(ctx, fromID, toID)
}

// MergeTagAsync 在后台合并两个标签。
func (a *App) MergeTagAsync(ctx context.Context, fromID, toID int64, done func(model.Tag, error)) {
	async(a, ctx, func(ctx context.Context) (model.Tag, error) {
		return a.MergeTag(ctx, fromID, toID)
	}, done)
}

// DeleteTag 删除标签（只解除记录关联，不删记录）。
func (a *App) DeleteTag(ctx context.Context, id int64) error {
	return a.store.DeleteTag(ctx, id)
}

// DeleteTagAsync 在后台删除标签。
func (a *App) DeleteTagAsync(ctx context.Context, id int64, done func(error)) {
	async(a, ctx, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, a.DeleteTag(ctx, id)
	}, func(_ struct{}, err error) {
		if done != nil {
			done(err)
		}
	})
}

// CleanUnusedTags 清理所有不被任何记录（含回收站）引用的标签。
func (a *App) CleanUnusedTags(ctx context.Context) (int, error) {
	return a.store.DeleteUnusedTags(ctx)
}

// CleanUnusedTagsAsync 在后台清理未使用的标签。
func (a *App) CleanUnusedTagsAsync(ctx context.Context, done func(int, error)) {
	async(a, ctx, a.CleanUnusedTags, done)
}

var _ = store.ErrNotFound
