package app

import (
	"context"
	"time"
)

// Trash 返回回收站里的记录及其标签与附件，最近删除的在前。
func (a *App) Trash(ctx context.Context) ([]EntryView, error) {
	entries, err := a.store.Trash(ctx)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, nil
	}
	return a.views(ctx, entries)
}

// TrashAsync 在后台读取回收站。
func (a *App) TrashAsync(ctx context.Context, done func([]EntryView, error)) {
	async(a, ctx, func(ctx context.Context) ([]EntryView, error) {
		return a.Trash(ctx)
	}, done)
}

// Purge 彻底删除一条回收站里的记录；附件文件不删。
func (a *App) Purge(ctx context.Context, id string) error {
	return a.store.PurgeEntry(ctx, id)
}

// PurgeAsync 在后台彻底删除一条记录。
func (a *App) PurgeAsync(ctx context.Context, id string, done func(error)) {
	async(a, ctx, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, a.Purge(ctx, id)
	}, func(_ struct{}, err error) {
		if done != nil {
			done(err)
		}
	})
}

// PurgeOld 清理 before 之前删除的记录，返回条数。
func (a *App) PurgeOld(ctx context.Context, before time.Time) (int, error) {
	return a.store.PurgeTrashBefore(ctx, before)
}

// PurgeOldAsync 在后台清理回收站里的旧记录。
func (a *App) PurgeOldAsync(ctx context.Context, before time.Time, done func(int, error)) {
	async(a, ctx, func(ctx context.Context) (int, error) {
		return a.PurgeOld(ctx, before)
	}, done)
}
