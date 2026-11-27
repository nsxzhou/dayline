package app

import (
	"context"
	"time"

	"github.com/nsxzhou/dayline/internal/model"
	"github.com/nsxzhou/dayline/internal/store"
)

// TimelinePageSize 是时间线一页的条数。
const TimelinePageSize = 100

// TimelineCursor 是时间线分页的位置。
type TimelineCursor struct {
	Day       model.Day
	CreatedAt time.Time
	ID        string
}

// TimelinePage 是一页记录与下一页的位置；Next 为 nil 表示已经到底。
type TimelinePage struct {
	Entries []EntryView
	Next    *TimelineCursor
}

// Timeline 返回不晚于 upto 的一页记录，附带标签与附件。
//
// after 为 nil 时取第一页；否则从游标之后继续。视图只通过这里取数据，
// 不直接碰 store。
func (a *App) Timeline(ctx context.Context, upto model.Day, after *TimelineCursor, limit int) (TimelinePage, error) {
	if limit <= 0 {
		limit = TimelinePageSize
	}
	var cursor *store.TimelineCursor
	if after != nil {
		cursor = &store.TimelineCursor{Day: after.Day, CreatedAt: after.CreatedAt, ID: after.ID}
	}
	entries, err := a.store.Timeline(ctx, upto, cursor, limit)
	if err != nil {
		return TimelinePage{}, err
	}
	if len(entries) == 0 {
		return TimelinePage{}, nil
	}
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}
	tags, err := a.store.TagsOf(ctx, ids)
	if err != nil {
		return TimelinePage{}, err
	}
	atts, err := a.store.AttachmentsOf(ctx, ids)
	if err != nil {
		return TimelinePage{}, err
	}
	page := TimelinePage{Entries: make([]EntryView, len(entries))}
	for i, e := range entries {
		page.Entries[i] = EntryView{Entry: e, Tags: tags[e.ID], Attachments: atts[e.ID]}
	}
	if len(entries) == limit {
		last := entries[len(entries)-1]
		page.Next = &TimelineCursor{Day: last.Day, CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return page, nil
}

// TimelineAfter 从游标之后取下一页。
func (a *App) TimelineAfter(ctx context.Context, after TimelineCursor, limit int) (TimelinePage, error) {
	return a.Timeline(ctx, after.Day, &after, limit)
}

// TimelineAfterAsync 在后台取下一页。
func (a *App) TimelineAfterAsync(ctx context.Context, after TimelineCursor, done func(TimelinePage, error)) {
	async(a, ctx, func(ctx context.Context) (TimelinePage, error) {
		return a.TimelineAfter(ctx, after, TimelinePageSize)
	}, done)
}

// SearchPage 是一页搜索结果与总数；总数只在第一页查询时计算。
type SearchPage struct {
	Entries []EntryView
	Next    *TimelineCursor
	Total   int
}

// Search 搜索全部存活记录；tagKey 为空表示不按标签过滤。
func (a *App) Search(ctx context.Context, query, tagKey string, after *TimelineCursor, limit int) (SearchPage, error) {
	if limit <= 0 {
		limit = TimelinePageSize
	}
	var cursor *store.TimelineCursor
	if after != nil {
		cursor = &store.TimelineCursor{Day: after.Day, CreatedAt: after.CreatedAt, ID: after.ID}
	}
	entries, err := a.store.Search(ctx, query, tagKey, cursor, limit)
	if err != nil {
		return SearchPage{}, err
	}
	page := SearchPage{}
	if after == nil {
		total, err := a.store.SearchCount(ctx, query, tagKey)
		if err != nil {
			return SearchPage{}, err
		}
		page.Total = total
	}
	if len(entries) == 0 {
		return page, nil
	}
	views, err := a.views(ctx, entries)
	if err != nil {
		return SearchPage{}, err
	}
	page.Entries = views
	if len(entries) == limit {
		last := entries[len(entries)-1]
		page.Next = &TimelineCursor{Day: last.Day, CreatedAt: last.CreatedAt, ID: last.ID}
	}
	return page, nil
}

// SearchAsync 在后台执行 Search。
func (a *App) SearchAsync(ctx context.Context, query, tagKey string, after *TimelineCursor, done func(SearchPage, error)) {
	async(a, ctx, func(ctx context.Context) (SearchPage, error) {
		return a.Search(ctx, query, tagKey, after, TimelinePageSize)
	}, done)
}

// TagUsages 返回有存活记录的标签及条数，供标签筛选树使用。
func (a *App) TagUsages(ctx context.Context) ([]model.TagUsage, error) {
	return a.store.TagUsages(ctx)
}

// TagUsagesAsync 在后台读取标签筛选树。
func (a *App) TagUsagesAsync(ctx context.Context, done func([]model.TagUsage, error)) {
	async(a, ctx, func(ctx context.Context) ([]model.TagUsage, error) {
		return a.store.TagUsages(ctx)
	}, done)
}

// FirstPageAsync 重新取未筛选的时间线首屏；提交后清除搜索时用。
func (a *App) FirstPageAsync(ctx context.Context, done func(TimelinePage, error)) {
	async(a, ctx, func(ctx context.Context) (TimelinePage, error) {
		return a.Timeline(ctx, model.DayOf(a.now()), nil, TimelinePageSize)
	}, done)
}

// TimelineFromAsync 在后台从指定日期开始取一页时间线。
func (a *App) TimelineFromAsync(ctx context.Context, upto model.Day, done func(TimelinePage, error)) {
	async(a, ctx, func(ctx context.Context) (TimelinePage, error) {
		return a.Timeline(ctx, upto, nil, TimelinePageSize)
	}, done)
}

// Days 返回所有有存活记录的日历日（正序）。
func (a *App) Days(ctx context.Context) ([]model.Day, error) {
	return a.store.Days(ctx)
}

// DaysAsync 在后台读取所有有存活记录的日历日。
func (a *App) DaysAsync(ctx context.Context, done func([]model.Day, error)) {
	async(a, ctx, func(ctx context.Context) ([]model.Day, error) {
		return a.store.Days(ctx)
	}, done)
}

// UnexportedDays 返回自上次导出后有新增或修改记录的天数；从未导出过时返回 0。
func (a *App) UnexportedDays(ctx context.Context, lastExport time.Time) (int, error) {
	if lastExport.IsZero() {
		return 0, nil
	}
	return a.store.UnexportedDayCount(ctx, lastExport)
}

// UnexportedDaysAsync 在后台统计未导出天数。
func (a *App) UnexportedDaysAsync(ctx context.Context, lastExport time.Time, done func(int, error)) {
	async(a, ctx, func(ctx context.Context) (int, error) {
		return a.UnexportedDays(ctx, lastExport)
	}, done)
}

// views 给一批记录补上标签与附件。
func (a *App) views(ctx context.Context, entries []model.Entry) ([]EntryView, error) {
	ids := make([]string, len(entries))
	for i, e := range entries {
		ids[i] = e.ID
	}
	tags, err := a.store.TagsOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	atts, err := a.store.AttachmentsOf(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]EntryView, len(entries))
	for i, e := range entries {
		out[i] = EntryView{Entry: e, Tags: tags[e.ID], Attachments: atts[e.ID]}
	}
	return out, nil
}
