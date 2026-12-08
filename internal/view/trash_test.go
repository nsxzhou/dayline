package view

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
)

func trashed(t *testing.T, id string, deletedAt time.Time, body string, tags []string, attachments int) app.EntryView {
	t.Helper()
	ev := ev(t, id, deletedAt.Add(-48*time.Hour), body, tags, attachments)
	d := deletedAt
	ev.Entry.DeletedAt = &d
	return ev
}

func trashStateFor(t *testing.T, fake *fakeActions) *State {
	t.Helper()
	return &State{
		Entries: []app.EntryView{ev(t, "t1", at(t), "今天还在这里", nil, 0)},
		Now:     at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake,
	}
}

func openTrash(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("更多"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("回收站"); err != nil {
		t.Fatal(err)
	}
}

func TestTrashViewGroupsByDeletionDay(t *testing.T) {
	now := at(t)
	fake := &fakeActions{t: t, at: now}
	fake.trashEntries = []app.EntryView{
		trashed(t, "d1", now.Add(-10*time.Minute), "刚删掉的一条", []string{"work"}, 1),
		trashed(t, "d2", time.Date(2026, 11, 25, 14, 5, 0, 0, shanghai), "昨天删掉的", nil, 0),
		trashed(t, "d3", time.Date(2026, 11, 25, 9, 0, 0, 0, shanghai), "昨天更早删的", nil, 0),
	}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	openTrash(t, tt)
	if !s.sig().trashActive.Peek() {
		t.Fatalf("没有进入回收站")
	}
	if !tt.HasText("回收站") || !tt.HasText("刚删掉的一条") || !tt.HasText("昨天删掉的") {
		t.Errorf("回收站内容不对；现有文本 %q", tt.Texts())
	}
	if !tt.HasText("今天") || !tt.HasText("昨天") {
		t.Errorf("没有删除日分组；现有文本 %q", tt.Texts())
	}
	if !tt.HasText("1 个附件") || !tt.HasText("#work") {
		t.Errorf("附件计数或标签缺失；现有文本 %q", tt.Texts())
	}
	if _, ok := tt.Find("速记"); ok {
		t.Errorf("回收站里不该出现写作行")
	}
	if _, ok := tt.Find("搜索"); ok {
		t.Errorf("回收站里不该出现搜索")
	}
}

func TestTrashRestoreAndView(t *testing.T) {
	now := at(t)
	deleted := trashed(t, "d1", now.Add(-10*time.Minute), "恢复我", nil, 0)
	fake := &fakeActions{t: t, at: now}
	fake.trashEntries = []app.EntryView{deleted}
	fake.onRestore = func(id string, done func(error)) { done(nil) }
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	openTrash(t, tt)
	if err := tt.Click("恢复我"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("恢复"); err != nil {
		t.Fatal(err)
	}
	if len(fake.restore) != 1 || fake.restore[0] != "d1" {
		t.Fatalf("恢复调用 = %v", fake.restore)
	}
	if entries := s.sig().trashEntries.Peek(); len(entries) != 0 {
		t.Errorf("恢复后仍在回收站: %+v", entries)
	}
	if !tt.HasText("已恢复到") || !tt.HasText("查看") {
		t.Errorf("没有恢复提示；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("查看"); err != nil {
		t.Fatal(err)
	}
	if s.sig().trashActive.Peek() {
		t.Errorf("查看后仍在回收站")
	}
	if !s.hasTimelineEntry("d1") {
		t.Errorf("恢复的记录没有回到时间线")
	}
	if !tt.HasText("恢复我") {
		t.Errorf("时间线没有显示恢复的记录；现有文本 %q", tt.Texts())
	}
}

func TestTrashPurgeConfirms(t *testing.T) {
	now := at(t)
	fake := &fakeActions{t: t, at: now}
	fake.trashEntries = []app.EntryView{trashed(t, "d1", now.Add(-time.Hour), "彻底删掉", nil, 0)}
	var gotTitle, gotMessage string
	fake.onPurge = func(id, title, message, confirm, cancel string, done func(bool, error)) {
		gotTitle, gotMessage = title, message
		done(true, nil)
	}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	openTrash(t, tt)
	if err := tt.Click("彻底删掉"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("彻底删除"); err != nil {
		t.Fatal(err)
	}
	if len(fake.purges) != 1 || fake.purges[0] != "d1" {
		t.Fatalf("彻底删除调用 = %v", fake.purges)
	}
	if gotTitle != "彻底删除这条记录？" || !strings.Contains(gotMessage, "附件文件仍会保留") {
		t.Errorf("确认文案 = %q / %q", gotTitle, gotMessage)
	}
	if entries := s.sig().trashEntries.Peek(); len(entries) != 0 {
		t.Errorf("彻底删除后仍在列表: %+v", entries)
	}
}

func TestTrashPurgeCancelKeeps(t *testing.T) {
	now := at(t)
	fake := &fakeActions{t: t, at: now}
	fake.trashEntries = []app.EntryView{
		trashed(t, "d1", now.Add(-40*24*time.Hour), "不要删", nil, 0),
	}
	fake.onPurge = func(id, title, message, confirm, cancel string, done func(bool, error)) {
		done(false, nil)
	}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	openTrash(t, tt)

	if err := tt.Click("不要删"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("彻底删除"); err != nil {
		t.Fatal(err)
	}
	if entries := s.sig().trashEntries.Peek(); len(entries) != 1 {
		t.Errorf("取消后条目消失: %+v", entries)
	}
}

func TestTrashCleanUpOldEntries(t *testing.T) {
	now := at(t)
	fake := &fakeActions{t: t, at: now}
	fake.trashEntries = []app.EntryView{
		trashed(t, "old", now.Add(-40*24*time.Hour), "四十天前删的", nil, 0),
		trashed(t, "new", now.Add(-10*24*time.Hour), "十天前删的", nil, 0),
	}
	var gotMessage string
	fake.onPurgeOld = func(before time.Time, title, message, confirm, cancel string, done func(int, error)) {
		gotMessage = message
		done(1, nil)
	}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	openTrash(t, tt)

	if !tt.HasText("1 条可清理") || !tt.HasText("可清理") {
		t.Errorf("没有可清理标记；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("清理可删除项…"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(gotMessage, "1 条") {
		t.Errorf("清理确认 = %q", gotMessage)
	}
	if entries := s.sig().trashEntries.Peek(); len(entries) != 1 || entries[0].Entry.ID != "new" {
		t.Errorf("清理后列表 = %+v", entries)
	}
	if !tt.HasText("十天前删的") || tt.HasText("四十天前删的") {
		t.Errorf("清理结果不对；现有文本 %q", tt.Texts())
	}
}

func TestTrashRowExpandsFullBody(t *testing.T) {
	now := at(t)
	body := strings.Repeat("回收站里的长正文。", 20)
	fake := &fakeActions{t: t, at: now}
	fake.trashEntries = []app.EntryView{trashed(t, "d1", now.Add(-time.Hour), body, nil, 0)}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	openTrash(t, tt)

	if s.trashExpandedSig("d1").Peek() {
		t.Fatalf("一开始不该展开")
	}
	tt.ClickAt(ui.Point{X: 200, Y: 112})
	if !s.trashExpandedSig("d1").Peek() {
		t.Errorf("点击行没有展开")
	}
	tt.ClickAt(ui.Point{X: 200, Y: 112})
	if s.trashExpandedSig("d1").Peek() {
		t.Errorf("再次点击没有收起")
	}
}

func TestTrashBackReturnsTimeline(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.trashEntries = []app.EntryView{trashed(t, "d1", at(t).Add(-time.Hour), "回收站里", nil, 0)}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	openTrash(t, tt)

	if err := tt.Click("返回时间线"); err != nil {
		t.Fatal(err)
	}
	if s.sig().trashActive.Peek() {
		t.Errorf("没有回到时间线")
	}
	if !tt.HasText("今天还在这里") {
		t.Errorf("时间线没有恢复；现有文本 %q", tt.Texts())
	}
}

func TestTrashLoadFailureShowsToast(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.onTrash = func(done func([]app.EntryView, error)) {
		done(nil, errors.New("db"))
	}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	openTrash(t, tt)
	if !tt.HasText("无法加载回收站。请重试。") {
		t.Errorf("没有加载失败提示；现有文本 %q", tt.Texts())
	}
}

func TestTrashRestoreFailureShowsToast(t *testing.T) {
	now := at(t)
	fake := &fakeActions{t: t, at: now}
	fake.trashEntries = []app.EntryView{trashed(t, "d1", now.Add(-time.Hour), "恢复失败", nil, 0)}
	fake.onRestore = func(id string, done func(error)) { done(errors.New("db")) }
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	openTrash(t, tt)
	if err := tt.Click("恢复失败"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("恢复"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("无法恢复。请重试。") {
		t.Errorf("没有恢复失败提示；现有文本 %q", tt.Texts())
	}
}

func TestTrashPurgeFailureShowsToast(t *testing.T) {
	now := at(t)
	fake := &fakeActions{t: t, at: now}
	fake.trashEntries = []app.EntryView{trashed(t, "d1", now.Add(-time.Hour), "删不掉", nil, 0)}
	fake.onPurge = func(id, title, message, confirm, cancel string, done func(bool, error)) {
		done(false, errors.New("db"))
	}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	openTrash(t, tt)
	if err := tt.Click("删不掉"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("彻底删除"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("无法彻底删除。请重试。") {
		t.Errorf("没有彻底删除失败提示；现有文本 %q", tt.Texts())
	}
}

func TestTrashEmptyState(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := trashStateFor(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	openTrash(t, tt)
	if !tt.HasText("回收站是空的。删除的记录会在这里保留，附件文件不会被删除。") {
		t.Errorf("没有空态；现有文本 %q", tt.Texts())
	}
}
