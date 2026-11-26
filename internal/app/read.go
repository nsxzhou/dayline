package app

import (
	"context"

	"github.com/zhouzirui/dayline/internal/model"
)

// Timeline 返回不晚于 upto 的一页记录，附带标签与附件。
//
// 视图只通过这里取数据，不直接碰 store。
func (a *App) Timeline(ctx context.Context, upto model.Day, limit int) ([]EntryView, error) {
	entries, err := a.store.Timeline(ctx, upto, limit)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, nil
	}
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
