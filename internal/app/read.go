package app

import (
	"context"
	"time"

	"github.com/zhouzirui/dayline/internal/model"
	"github.com/zhouzirui/dayline/internal/store"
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
