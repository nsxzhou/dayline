package view

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zhouzirui/dayline/internal/app"
)

func actionState(t *testing.T, fake *fakeActions) *State {
	t.Helper()
	return &State{
		Entries: []app.EntryView{
			ev(t, "e1", at(t), "第一条记录", nil, 0),
			ev(t, "e2", at(t).Add(-time.Hour), "第二条记录", nil, 0),
		},
		Now:     at(t),
		Lang:    LangZh,
		Theme:   ThemeLight,
		Actions: fake,
	}
}

func selectFirst(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click("第一条记录"); err != nil {
		t.Fatal(err)
	}
}

func editUpdated(t *testing.T, src app.EntryView, body string) app.EntryView {
	t.Helper()
	e, err := src.Entry.WithBody(body, src.Entry.UpdatedAt.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	out := src
	out.Entry = e
	return out
}

func TestEntryMenuEditAndSave(t *testing.T) {
	src := ev(t, "e1", at(t), "第一条记录", []string{"work"}, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onEdit = func(id, body string, tags []string, done func(app.EntryView, error)) {
		done(editUpdated(t, src, body), nil)
	}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)

	selectFirst(t, tt)
	if err := tt.Click("···"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("编辑"); err != nil {
		t.Fatal(err)
	}
	if s.edit == nil {
		t.Fatalf("没有进入编辑态；菜单 %v", tt.Menu())
	}
	if !tt.HasText("保存") {
		t.Errorf("编辑态没有保存按钮；现有文本 %q", tt.Texts())
	}

	tt.Command("selectAll")
	tt.Type("改过的正文")
	tt.Key(ui.Cmd, ui.KeyEnter)

	if len(fake.edits) != 1 {
		t.Fatalf("编辑调用 = %+v", fake.edits)
	}
	if got := fake.edits[0]; got.id != "e1" || got.body != "改过的正文" || len(got.tags) != 1 || got.tags[0] != "work" {
		t.Errorf("编辑调用 = %+v", got)
	}
	if s.edit != nil {
		t.Errorf("保存后仍在编辑")
	}
	if s.Entries[0].Entry.Body != "改过的正文" {
		t.Errorf("保存后正文 = %q", s.Entries[0].Entry.Body)
	}
	if !tt.HasText("改过的正文") {
		t.Errorf("时间线没有显示新正文；现有文本 %q", tt.Texts())
	}
}

func TestEntryContextMenuDeleteUndo(t *testing.T) {
	src := ev(t, "e1", at(t), "第一条记录", nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onDelete = func(id string, done func(error)) { done(nil) }
	fake.onRestore = func(id string, done func(error)) { done(nil) }
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)

	if err := tt.RightClick("第一条记录"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("删除"); err != nil {
		t.Fatal(err)
	}
	if len(fake.deletes) != 1 || fake.deletes[0] != "e1" {
		t.Fatalf("删除调用 = %v", fake.deletes)
	}
	if len(s.Entries) != 0 {
		t.Errorf("删除后仍有条目: %+v", s.Entries)
	}
	if !tt.HasText("已移到回收站") || !tt.HasText("撤销") {
		t.Errorf("没有撤销条；现有文本 %q", tt.Texts())
	}

	if err := tt.Click("撤销"); err != nil {
		t.Fatal(err)
	}
	if len(fake.restore) != 1 || fake.restore[0] != "e1" {
		t.Fatalf("恢复调用 = %v", fake.restore)
	}
	if len(s.Entries) != 1 || !tt.HasText("第一条记录") {
		t.Errorf("恢复后条目 = %+v", s.Entries)
	}
}

func TestEntryDeleteUndoKey(t *testing.T) {
	src := ev(t, "e1", at(t), "第一条记录", nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onDelete = func(id string, done func(error)) { done(nil) }
	fake.onRestore = func(id string, done func(error)) { done(nil) }
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)

	selectFirst(t, tt)
	tt.Key(0, ui.KeyBackspace)
	if len(fake.deletes) != 1 {
		t.Fatalf("删除键没有删除: %v", fake.deletes)
	}
	if len(s.Entries) != 0 {
		t.Fatalf("删除后仍有条目")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if len(fake.restore) != 1 {
		t.Fatalf("⌘Z 没有恢复: %v", fake.restore)
	}
	if len(s.Entries) != 1 {
		t.Errorf("恢复后条目 = %+v", s.Entries)
	}
}

func TestEntryDuplicate(t *testing.T) {
	src := ev(t, "e1", at(t), "第一条记录", nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onCopy = func(id string, done func(app.CopyResult, error)) {
		done(app.CopyResult{EntryView: ev(t, "e9", at(t), "复制出来的", nil, 0)}, nil)
	}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)

	selectFirst(t, tt)
	if err := tt.Click("···"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("复制"); err != nil {
		t.Fatal(err)
	}
	if len(fake.copies) != 1 || fake.copies[0] != "e1" {
		t.Fatalf("复制调用 = %v", fake.copies)
	}
	if len(s.Entries) != 2 || s.Entries[0].Entry.ID != "e9" {
		t.Errorf("复制后条目 = %+v", s.Entries)
	}
	if s.flash == nil || s.flash.id != "e9" {
		t.Errorf("复制后没有高亮: %+v", s.flash)
	}
	if !tt.HasText("复制出来的") {
		t.Errorf("复制出的条目没有出现；现有文本 %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if s.flash != nil {
		t.Errorf("高亮没有按时消失")
	}
}

func TestEntryKeyboardSelection(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := actionState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)

	selectFirst(t, tt)
	if s.selected != 2 { // 今天日期头 + 速记行之后
		t.Fatalf("点击后选中行 = %d", s.selected)
	}
	tt.Key(0, ui.KeyDown)
	if s.selected != 3 {
		t.Fatalf("按 ↓ 后选中行 = %d", s.selected)
	}
	tt.Key(0, ui.KeyEnter)
	if s.edit == nil || s.edit.id != "e2" {
		t.Fatalf("Enter 没有编辑选中的条目: %+v", s.edit)
	}
	tt.Key(0, ui.KeyEscape)
	if s.edit != nil {
		t.Errorf("Esc 没有取消编辑")
	}
	tt.Key(0, ui.KeyEscape)
	if s.selected != -1 {
		t.Errorf("再按 Esc 没有取消选中: %d", s.selected)
	}
}

func TestEditCancelKeepsBody(t *testing.T) {
	src := ev(t, "e1", at(t), "第一条记录", nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onEdit = func(id, body string, tags []string, done func(app.EntryView, error)) {
		t.Errorf("取消时不应保存")
	}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)

	selectFirst(t, tt)
	tt.Key(0, ui.KeyEnter)
	tt.Command("selectAll")
	tt.Type("丢掉这些")
	tt.Key(0, ui.KeyEscape)
	if s.edit != nil {
		t.Errorf("Esc 后仍在编辑")
	}
	if s.Entries[0].Entry.Body != "第一条记录" {
		t.Errorf("取消后正文 = %q", s.Entries[0].Entry.Body)
	}
}

func TestEditErrorStays(t *testing.T) {
	src := ev(t, "e1", at(t), "第一条记录", nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onEdit = func(id, body string, tags []string, done func(app.EntryView, error)) {
		done(app.EntryView{}, errors.New("boom"))
	}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)

	selectFirst(t, tt)
	tt.Key(0, ui.KeyEnter)
	tt.Command("selectAll")
	tt.Type("保存失败")
	tt.Key(ui.Cmd, ui.KeyEnter)

	if s.edit == nil {
		t.Fatalf("保存失败后编辑态退出了")
	}
	if s.edit.err == "" || !tt.HasText("无法保存修改") {
		t.Errorf("保存失败后没有内联错误；现有文本 %q", tt.Texts())
	}
}

func TestEntryHoverShowsActions(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := actionState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)

	r, ok := tt.Find("第一条记录")
	if !ok {
		t.Fatalf("找不到正文")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	if err := tt.Click("···"); err != nil {
		t.Fatalf("悬停后没有出现可点的 ···: %v", err)
	}
	if len(tt.Menu()) == 0 {
		t.Errorf("··· 没有打开菜单")
	}
}

func TestEntrySpaceTogglesLongBody(t *testing.T) {
	body := strings.Repeat("很长的正文，", 200)
	s := &State{
		Entries: []app.EntryView{ev(t, "e1", at(t), body, nil, 0)},
		Now:     at(t),
		Lang:    LangZh,
		Theme:   ThemeLight,
	}
	tt := ui.NewTester(s.View, 760, 820)
	tt.ClickAt(200, 200)
	if s.selected != 2 {
		t.Fatalf("点击后选中行 = %d", s.selected)
	}
	tt.Key(0, ui.KeySpace)
	if st := s.md["e1"]; st == nil || !st.expanded {
		t.Fatalf("Space 没有展开长正文")
	}
	tt.Key(0, ui.KeySpace)
	if st := s.md["e1"]; st != nil && st.expanded {
		t.Errorf("Space 没有收起长正文")
	}
}

func TestUndoExpires(t *testing.T) {
	src := ev(t, "e1", at(t), "第一条记录", nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onDelete = func(id string, done func(error)) { done(nil) }
	fake.onRestore = func(id string, done func(error)) { done(nil) }
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)

	selectFirst(t, tt)
	tt.Key(0, ui.KeyBackspace)
	if s.undo == nil {
		t.Fatalf("删除后没有可撤销状态")
	}
	tt.Advance(6 * time.Second)
	if s.undo != nil {
		t.Fatalf("5 秒后仍可撤销")
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if len(fake.restore) != 0 {
		t.Errorf("过期后 ⌘Z 仍恢复了: %v", fake.restore)
	}
}

func TestComposerTabReachesTimeline(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := actionState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyDown)
	if s.selected != 2 {
		t.Errorf("从速记行 Tab 出来后 ↓ 选中行 = %d", s.selected)
	}
}

func TestComposerClickKeepsSelectionEmpty(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := actionState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)

	tt.ClickAt(200, 84+44+28)
	if !s.composer.expanded {
		t.Fatalf("点击写作行没有展开")
	}
	if s.selected != -1 {
		t.Errorf("点击写作行顺带选中了行 %d", s.selected)
	}
}
