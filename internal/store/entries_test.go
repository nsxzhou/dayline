package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zhouzirui/dayline/internal/model"
)

var shanghai = time.FixedZone("UTC+8", 8*3600)

func mustEntry(t *testing.T, id string, at time.Time, body string) model.Entry {
	t.Helper()
	e, err := model.NewEntry(id, at, body)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func mustTag(t *testing.T, raw string) model.TagKey {
	t.Helper()
	k, err := model.NormalizeTag(raw)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func mustAttachment(t *testing.T, id, entryID string) model.Attachment {
	t.Helper()
	a := model.Attachment{
		ID:           id,
		EntryID:      entryID,
		Kind:         model.KindImage,
		RelPath:      "attachments/2026/11/" + id + "_shot.png",
		OriginalName: "shot.png",
		MIME:         "image/png",
		SizeBytes:    123,
		CreatedAt:    time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC),
	}
	if err := a.Validate(); err != nil {
		t.Fatal(err)
	}
	return a
}

func count(t *testing.T, s *Store, sql string, args ...any) int {
	t.Helper()
	rows, err := s.db.Query(context.Background(), sql, args...)
	if err != nil {
		t.Fatal(err)
	}
	n, err := asInt64(rows.Values[0][0])
	if err != nil {
		t.Fatal(err)
	}
	return int(n)
}

func TestCreateAndRead(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 26, 9, 0, 0, 0, shanghai)
	e := mustEntry(t, "e1", at, "一条记录")
	atts := []model.Attachment{mustAttachment(t, "a1", e.ID)}

	if err := s.CreateEntry(ctx, e, []model.TagKey{mustTag(t, "Work"), mustTag(t, "life/health")}, atts); err != nil {
		t.Fatal(err)
	}

	got, err := s.Entry(ctx, e.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != e.Body || got.Day != e.Day || got.TZOffsetMin != 480 {
		t.Errorf("读回 %+v，与写入不符", got)
	}
	if !got.CreatedAt.Equal(e.CreatedAt) {
		t.Errorf("created_at = %s，想要 %s", got.CreatedAt, e.CreatedAt)
	}
	if !got.Alive() {
		t.Error("新记录在回收站里")
	}

	tags, err := s.TagsOf(ctx, []string{e.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(tags[e.ID]) != 2 || tags[e.ID][0].Key != "life/health" || tags[e.ID][1].Name != "Work" {
		t.Errorf("标签 = %+v", tags[e.ID])
	}

	attsGot, err := s.AttachmentsOf(ctx, []string{e.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(attsGot[e.ID]) != 1 || attsGot[e.ID][0].ID != "a1" || attsGot[e.ID][0].Kind != model.KindImage {
		t.Errorf("附件 = %+v", attsGot[e.ID])
	}
}

func TestTagReuseKeepsFirstSpelling(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	base := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	e1 := mustEntry(t, "e1", base, "一")
	e2 := mustEntry(t, "e2", base.Add(time.Hour), "二")
	if err := s.CreateEntry(ctx, e1, []model.TagKey{mustTag(t, "Work")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateEntry(ctx, e2, []model.TagKey{mustTag(t, "work")}, nil); err != nil {
		t.Fatal(err)
	}

	tags, err := s.TagsOf(ctx, []string{"e1", "e2"})
	if err != nil {
		t.Fatal(err)
	}
	if tags["e1"][0].ID != tags["e2"][0].ID {
		t.Errorf("Work 与 work 分裂成了两条标签")
	}
	if tags["e2"][0].Name != "Work" {
		t.Errorf("第二次输入改写了展示名: %q", tags["e2"][0].Name)
	}
	if n := count(t, s, `SELECT count(*) FROM tags`); n != 1 {
		t.Errorf("tags 行数 = %d，想要 1", n)
	}
}

func TestDuplicateTagsInOneCaptureCollapse(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	e := mustEntry(t, "e1", time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC), "")
	if err := s.CreateEntry(ctx, e, []model.TagKey{mustTag(t, "Work"), mustTag(t, "WORK")}, nil); err != nil {
		t.Fatal(err)
	}
	if n := count(t, s, `SELECT count(*) FROM entry_tags`); n != 1 {
		t.Errorf("关联行数 = %d，想要 1", n)
	}
}

func TestTimelineOrderingAndPaging(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	day26 := time.Date(2026, 11, 26, 0, 0, 0, 0, time.UTC)

	entries := []struct {
		id string
		at time.Time
	}{
		{"e1", day26.Add(9 * time.Hour)},
		{"e2", day26.Add(10 * time.Hour)},
		{"e3", time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC)},
		{"e4", time.Date(2026, 11, 27, 9, 0, 0, 0, time.UTC)},
	}
	for _, it := range entries {
		if err := s.CreateEntry(ctx, mustEntry(t, it.id, it.at, it.id), nil, nil); err != nil {
			t.Fatal(err)
		}
	}

	page, err := s.Timeline(ctx, model.Day("2026-11-27"), nil, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 4 || page[0].ID != "e4" || page[1].ID != "e2" || page[2].ID != "e1" || page[3].ID != "e3" {
		t.Errorf("时间线顺序 = %v", ids(page))
	}

	limited, err := s.Timeline(ctx, model.Day("2026-11-26"), nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(limited) != 2 || limited[0].ID != "e2" || limited[1].ID != "e1" {
		t.Errorf("分页 = %v", ids(limited))
	}

	onDay, err := s.EntriesOnDay(ctx, model.Day("2026-11-26"))
	if err != nil {
		t.Fatal(err)
	}
	if len(onDay) != 2 || onDay[0].ID != "e2" {
		t.Errorf("当天 = %v", ids(onDay))
	}

	if err := s.DeleteEntry(ctx, "e2", day26.Add(11*time.Hour)); err != nil {
		t.Fatal(err)
	}
	page, err = s.Timeline(ctx, model.Day("2026-11-27"), nil, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(page) != 3 {
		t.Errorf("删除后时间线 = %v", ids(page))
	}
}

func TestDeleteRestoreTrash(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	base := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	for _, id := range []string{"e1", "e2"} {
		if err := s.CreateEntry(ctx, mustEntry(t, id, base, id), nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteEntry(ctx, "e1", base.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteEntry(ctx, "e2", base.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteEntry(ctx, "e1", base.Add(3*time.Hour)); !errors.Is(err, ErrNotFound) {
		t.Errorf("重复删除应当返回 ErrNotFound，得到 %v", err)
	}

	trash, err := s.Trash(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(trash) != 2 || trash[0].ID != "e2" || trash[0].DeletedAt == nil {
		t.Errorf("回收站 = %v", ids(trash))
	}

	if err := s.RestoreEntry(ctx, "e1"); err != nil {
		t.Fatal(err)
	}
	got, err := s.Entry(ctx, "e1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Alive() || got.DeletedAt != nil {
		t.Error("恢复后仍在回收站")
	}
	if err := s.RestoreEntry(ctx, "e1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("重复恢复应当返回 ErrNotFound，得到 %v", err)
	}
}

func TestUpdateReplacesTagsAndAttachments(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	base := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	e := mustEntry(t, "e1", base, "初稿")
	old := mustAttachment(t, "a1", e.ID)
	if err := s.CreateEntry(ctx, e, []model.TagKey{mustTag(t, "old")}, []model.Attachment{old}); err != nil {
		t.Fatal(err)
	}

	edited, err := e.WithBody("改过的正文", base.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	fresh := mustAttachment(t, "a2", e.ID)
	if err := s.UpdateEntry(ctx, edited, []model.TagKey{mustTag(t, "new")}, []model.Attachment{fresh}, []string{"a1"}); err != nil {
		t.Fatal(err)
	}

	got, err := s.Entry(ctx, "e1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != "改过的正文" || !got.UpdatedAt.Equal(base.Add(time.Hour)) {
		t.Errorf("读回 %+v", got)
	}

	tags, _ := s.TagsOf(ctx, []string{"e1"})
	if len(tags["e1"]) != 1 || tags["e1"][0].Key != "new" {
		t.Errorf("标签 = %+v", tags["e1"])
	}
	atts, _ := s.AttachmentsOf(ctx, []string{"e1"})
	if len(atts["e1"]) != 1 || atts["e1"][0].ID != "a2" {
		t.Errorf("附件 = %+v", atts["e1"])
	}
	if n := count(t, s, `SELECT count(*) FROM tags`); n != 2 {
		t.Errorf("tags 行数 = %d，旧标签行应当保留（清理是独立的维护动作）", n)
	}
}

func TestUpdateDeletedEntry(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	base := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	e := mustEntry(t, "e1", base, "正文")
	if err := s.CreateEntry(ctx, e, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteEntry(ctx, "e1", base.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	edited, err := e.WithBody("x", base.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateEntry(ctx, edited, nil, nil, nil); !errors.Is(err, ErrNotFound) {
		t.Errorf("编辑回收站里的记录应当返回 ErrNotFound，得到 %v", err)
	}
}

func TestCreateRollsBackEverything(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	e := mustEntry(t, "e1", time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC), "正文")
	// 两条附件同 id：批内第二条会违反主键，整批必须回滚。
	a1 := mustAttachment(t, "same", e.ID)
	a2 := mustAttachment(t, "same", e.ID)

	err := s.CreateEntry(ctx, e, []model.TagKey{mustTag(t, "work")}, []model.Attachment{a1, a2})
	if err == nil {
		t.Fatal("重复附件 id 的写入成功了")
	}
	for _, table := range []string{"entries", "tags", "entry_tags", "attachments"} {
		if n := count(t, s, `SELECT count(*) FROM `+table); n != 0 {
			t.Errorf("%s 留下 %d 行，回滚不完整", table, n)
		}
	}
}

func TestCreateRejectsForeignAttachment(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	e := mustEntry(t, "e1", time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC), "")
	a := mustAttachment(t, "a1", "other")
	if err := s.CreateEntry(ctx, e, nil, []model.Attachment{a}); !errors.Is(err, model.ErrInvalid) {
		t.Errorf("不属于本记录的附件应当被拒绝，得到 %v", err)
	}
	if n := count(t, s, `SELECT count(*) FROM entries`); n != 0 {
		t.Errorf("校验失败仍写入了 %d 条记录", n)
	}
}

func TestCreateRejectsDeletedEntry(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	e := mustEntry(t, "e1", time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC), "")
	deleted := e.Deleted(e.CreatedAt.Add(time.Minute))
	if err := s.CreateEntry(ctx, deleted, nil, nil); !errors.Is(err, model.ErrInvalid) {
		t.Errorf("已在回收站的记录不该被新建，得到 %v", err)
	}
}

func TestEntryNotFound(t *testing.T) {
	s := openTemp(t)
	if _, err := s.Entry(context.Background(), "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("想要 ErrNotFound，得到 %v", err)
	}
}

func TestDraft(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	d, err := s.Draft(ctx)
	if err != nil || d.Body != "" {
		t.Fatalf("空库草稿 = %+v (%v)", d, err)
	}
	if err := s.SaveDraft(ctx, model.Draft{Body: "写到一半", Tags: []string{"work"}, UpdatedAt: now}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveDraft(ctx, model.Draft{Body: "改了一下", Tags: []string{"work", "life"}, UpdatedAt: now.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	d, err = s.Draft(ctx)
	if err != nil || d.Body != "改了一下" {
		t.Fatalf("读回草稿 = %+v (%v)", d, err)
	}
	if len(d.Tags) != 2 || d.Tags[0] != "work" || d.Tags[1] != "life" {
		t.Errorf("草稿标签 = %v", d.Tags)
	}
	if err := s.ClearDraft(ctx); err != nil {
		t.Fatal(err)
	}
	d, err = s.Draft(ctx)
	if err != nil || d.Body != "" {
		t.Fatalf("清空后草稿 = %+v (%v)", d, err)
	}
}

func ids(entries []model.Entry) []string {
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = e.ID
	}
	return out
}

func TestTimelineCursorSameDay(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	base := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	entries := []struct {
		id string
		at time.Time
	}{
		{"e1", base},
		{"e2", base}, // 同一毫秒：靠 id 稳定排序
		{"e3", base.Add(time.Hour)},
		{"e4", base.Add(2 * time.Hour)},
		{"e5", base.Add(3 * time.Hour)},
	}
	for _, it := range entries {
		if err := s.CreateEntry(ctx, mustEntry(t, it.id, it.at, it.id), nil, nil); err != nil {
			t.Fatal(err)
		}
	}

	var got []string
	var cursor *TimelineCursor
	for {
		page, err := s.Timeline(ctx, model.Day("2026-11-26"), cursor, 2)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, ids(page)...)
		if len(page) < 2 {
			break
		}
		last := page[len(page)-1]
		cursor = &TimelineCursor{Day: last.Day, CreatedAt: last.CreatedAt, ID: last.ID}
	}
	want := []string{"e5", "e4", "e3", "e2", "e1"}
	if len(got) != len(want) {
		t.Fatalf("翻页结果 = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("翻页结果 = %v，想要 %v", got, want)
		}
	}
}

func TestTagsList(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	for _, it := range []struct {
		id   string
		tags []string
	}{
		{"e1", []string{"Work/项目A", "life"}},
		{"e2", []string{"work"}},
	} {
		e := mustEntry(t, it.id, time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC), it.id)
		keys := make([]model.TagKey, 0, len(it.tags))
		for _, raw := range it.tags {
			keys = append(keys, mustTag(t, raw))
		}
		if err := s.CreateEntry(ctx, e, keys, nil); err != nil {
			t.Fatal(err)
		}
	}
	tags, err := s.Tags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 3 {
		t.Fatalf("标签 = %+v", tags)
	}
	if tags[0].Key != "life" || tags[1].Key != "work" || tags[2].Key != "work/项目a" {
		t.Errorf("标签顺序 = %+v", tags)
	}
}
