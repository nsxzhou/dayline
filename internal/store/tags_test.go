package store

import (
	"context"
	"testing"
	"time"

	"github.com/nsxzhou/dayline/internal/model"
)

func TestRenameTagCaseAndCascadeAndMerge(t *testing.T) {
	st := openTemp(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	e1 := mustEntry(t, "e1", at, "一")
	e2 := mustEntry(t, "e2", at.Add(time.Minute), "二")
	e3 := mustEntry(t, "e3", at.Add(2*time.Minute), "三")
	e4 := mustEntry(t, "e4", at.Add(3*time.Minute), "四")
	if err := st.CreateEntry(ctx, e1, []model.TagKey{mustTag(t, "work")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateEntry(ctx, e2, []model.TagKey{mustTag(t, "Work/Alpha")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateEntry(ctx, e3, []model.TagKey{mustTag(t, "company/alpha"), mustTag(t, "work/alpha")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateEntry(ctx, e4, []model.TagKey{mustTag(t, "work/beta")}, nil); err != nil {
		t.Fatal(err)
	}

	tags, err := st.Tags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	byKey := make(map[string]model.Tag, len(tags))
	for _, tg := range tags {
		byKey[tg.Key] = tg
	}

	// 1. 仅改大小写展示名。
	res, err := st.RenameOrMergeTag(ctx, byKey["work"].ID, "Work")
	if err != nil {
		t.Fatal(err)
	}
	if res.Merged || len(res.Mappings) != 1 || res.Mappings[0].NewName != "Work" {
		t.Fatalf("仅改大小写结果 = %+v", res)
	}

	// 2. 预演父标签重命名：work -> company 会与 company/alpha 碰撞，但 work/beta 是纯改名。
	prev, err := st.PreviewRenameTag(ctx, byKey["work"].ID, "Company")
	if err != nil {
		t.Fatal(err)
	}
	if !prev.WillMerge || len(prev.Collisions) != 1 {
		t.Fatalf("重命名预演 = %+v", prev)
	}

	// 3. 执行父标签级联重命名与子标签合并（e3 同时有 work/alpha 与 company/alpha，不能重复主键报错）。
	res, err = st.RenameOrMergeTag(ctx, byKey["work"].ID, "Company")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Merged {
		t.Fatalf("应当标记发生合并: %+v", res)
	}

	after, err := st.Tags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	gotKeys := make(map[string]string, len(after))
	for _, tg := range after {
		gotKeys[tg.Key] = tg.Name
	}
	if gotKeys["company"] != "Company" || gotKeys["company/alpha"] == "" || gotKeys["company/beta"] != "Company/beta" {
		t.Fatalf("级联重命名后标签 = %+v", gotKeys)
	}
	if _, ok := gotKeys["work"]; ok {
		t.Fatalf("旧标签 work 仍存在: %+v", gotKeys)
	}
	if _, ok := gotKeys["work/alpha"]; ok {
		t.Fatalf("旧子标签 work/alpha 仍存在: %+v", gotKeys)
	}

	// e3 原先同时拥有 work/alpha 和 company/alpha，合并后只剩 1 条 company/alpha。
	e3Tags, err := st.TagsOf(ctx, []string{"e3"})
	if err != nil {
		t.Fatal(err)
	}
	if len(e3Tags["e3"]) != 1 || e3Tags["e3"][0].Key != "company/alpha" {
		t.Fatalf("e3 合并后标签 = %+v", e3Tags["e3"])
	}
}

func TestRenameTagDownwardNoConflict(t *testing.T) {
	st := openTemp(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	e1 := mustEntry(t, "e1", at, "a")
	e2 := mustEntry(t, "e2", at.Add(time.Minute), "b")
	if err := st.CreateEntry(ctx, e1, []model.TagKey{mustTag(t, "work")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateEntry(ctx, e2, []model.TagKey{mustTag(t, "work/sub")}, nil); err != nil {
		t.Fatal(err)
	}
	tags, _ := st.Tags(ctx)
	var workID int64
	for _, tg := range tags {
		if tg.Key == "work" {
			workID = tg.ID
		}
	}
	if _, err := st.RenameOrMergeTag(ctx, workID, "work/archive"); err != nil {
		t.Fatalf("向下级联重命名失败: %v", err)
	}
	after, _ := st.Tags(ctx)
	got := map[string]bool{}
	for _, tg := range after {
		got[tg.Key] = true
	}
	if !got["work/archive"] || !got["work/archive/sub"] {
		t.Fatalf("向下重命名后键不正确: %+v", got)
	}
}

func TestDeleteTagAndUnusedRespectsTrash(t *testing.T) {
	st := openTemp(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

	e1 := mustEntry(t, "e1", at, "存活")
	e2 := mustEntry(t, "e2", at.Add(time.Minute), "回收站")
	e3 := mustEntry(t, "e3", at.Add(2*time.Minute), "待删标签")
	if err := st.CreateEntry(ctx, e1, []model.TagKey{mustTag(t, "keep")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateEntry(ctx, e2, []model.TagKey{mustTag(t, "trashed-only")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.CreateEntry(ctx, e3, []model.TagKey{mustTag(t, "unused")}, nil); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteEntry(ctx, "e2", at.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	// 清空 e3 的标签使其变为真正的 0 引用未使用标签。
	edited, _ := e3.WithBody("待删标签", at.Add(4*time.Minute))
	if err := st.UpdateEntry(ctx, edited, nil, nil, nil); err != nil {
		t.Fatal(err)
	}

	overviews, err := st.TagOverviews(ctx)
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]TagOverview{}
	for _, o := range overviews {
		byKey[o.Tag.Key] = o
	}
	if byKey["trashed-only"].AliveEntries != 0 || byKey["trashed-only"].TrashedEntries != 1 {
		t.Fatalf("仅回收站标签计数错误: %+v", byKey["trashed-only"])
	}
	if byKey["unused"].AliveEntries != 0 || byKey["unused"].TrashedEntries != 0 {
		t.Fatalf("未使用标签计数错误: %+v", byKey["unused"])
	}

	// 清理未使用标签不能把 trashed-only 删掉。
	removed, err := st.DeleteUnusedTags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("清理未使用数量 = %d，想要 1", removed)
	}
	after, _ := st.Tags(ctx)
	if len(after) != 2 {
		t.Fatalf("剩余标签 = %+v", after)
	}

	// 删除 keep 标签：记录 e1 必须保留，只删关联。
	if err := st.DeleteTag(ctx, byKey["keep"].Tag.ID); err != nil {
		t.Fatal(err)
	}
	gotE1, err := st.Entry(ctx, "e1")
	if err != nil || !gotE1.Alive() {
		t.Fatalf("删除标签后记录被误删: %+v, err=%v", gotE1, err)
	}
}

func TestUnexportedDayCount(t *testing.T) {
	st := openTemp(t)
	ctx := context.Background()
	d1 := time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC)
	d2 := time.Date(2026, 11, 21, 10, 0, 0, 0, time.UTC)
	d3 := time.Date(2026, 11, 22, 10, 0, 0, 0, time.UTC)

	e1 := mustEntry(t, "e1", d1, "旧")
	e2 := mustEntry(t, "e2", d2, "新")
	e3 := mustEntry(t, "e3", d3, "已删")
	_ = st.CreateEntry(ctx, e1, nil, nil)
	_ = st.CreateEntry(ctx, e2, nil, nil)
	_ = st.CreateEntry(ctx, e3, nil, nil)
	_ = st.DeleteEntry(ctx, "e3", d3.Add(time.Hour))

	exportAt := d1.Add(time.Hour)
	n, err := st.UnexportedDayCount(ctx, exportAt)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("仅 d2 新增且未删，计数 = %d，想要 1", n)
	}

	// 修改 d1 的旧记录后，d1 也算作未导出变更。
	edited, _ := e1.WithBody("旧改新", d2.Add(2*time.Hour))
	if err := st.UpdateBody(ctx, edited); err != nil {
		t.Fatal(err)
	}
	n, err = st.UnexportedDayCount(ctx, exportAt)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("修改旧记录后未导出天数 = %d，想要 2", n)
	}
}
