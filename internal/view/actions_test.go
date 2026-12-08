package view

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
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
	tt.Key(0, ui.KeyDown)
}

func hoverFirst(t *testing.T, tt *ui.Tester) {
	t.Helper()
	r, ok := tt.Find("第一条记录")
	if !ok {
		t.Fatal("找不到第一条记录")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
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
	defer assertCleanSignals(t, tt)

	hoverFirst(t, tt)
	if err := tt.Click("更多操作"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("编辑"); err != nil {
		t.Fatal(err)
	}
	if s.sig().editingID.Peek() == "" {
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
	if s.sig().editingID.Peek() != "" {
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
	defer assertCleanSignals(t, tt)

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
	t.Logf("after delete texts=%q", tt.Texts())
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
	defer assertCleanSignals(t, tt)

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
	defer assertCleanSignals(t, tt)

	hoverFirst(t, tt)
	if err := tt.Click("更多操作"); err != nil {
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
	if id := s.sig().flashID.Peek(); id != "e9" {
		t.Errorf("复制后没有高亮: %q", id)
	}
	if !tt.HasText("复制出来的") {
		t.Errorf("复制出的条目没有出现；现有文本 %q", tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if id := s.sig().flashID.Peek(); id != "" {
		t.Errorf("高亮没有按时消失: %q", id)
	}
}

func TestEntryKeyboardSelection(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := actionState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	selectFirst(t, tt)
	if idx := s.testSelectedIdx(); idx != 2 { // 今天日期头 + 速记行之后
		t.Fatalf("点击后选中行 = %d", idx)
	}
	tt.Key(0, ui.KeyDown)
	if idx := s.testSelectedIdx(); idx != 3 {
		t.Fatalf("按 ↓ 后选中行 = %d", idx)
	}
	tt.Key(0, ui.KeyEnter)
	if id := s.sig().editingID.Peek(); id != "e2" {
		t.Fatalf("Enter 没有编辑选中的条目: %q", id)
	}
	tt.Key(0, ui.KeyEscape)
	if s.sig().editingID.Peek() != "" {
		t.Errorf("Esc 没有取消编辑")
	}
	tt.Key(0, ui.KeyEscape)
	if idx := s.testSelectedIdx(); idx != -1 {
		t.Errorf("再按 Esc 没有取消选中: %d", idx)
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
	defer assertCleanSignals(t, tt)

	selectFirst(t, tt)
	tt.Key(0, ui.KeyEnter)
	tt.Command("selectAll")
	tt.Type("丢掉这些")
	tt.Key(0, ui.KeyEscape)
	if s.sig().editingID.Peek() != "" {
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
	defer assertCleanSignals(t, tt)

	selectFirst(t, tt)
	tt.Key(0, ui.KeyEnter)
	tt.Command("selectAll")
	tt.Type("保存失败")
	tt.Key(ui.Cmd, ui.KeyEnter)

	if s.sig().editingID.Peek() == "" {
		t.Fatalf("保存失败后编辑态退出了")
	}
	if s.sig().editErr.Peek() == "" || !tt.HasText("无法保存修改") {
		t.Errorf("保存失败后没有内联错误；现有文本 %q", tt.Texts())
	}
}

func TestEntryClickOpensEditWithoutSelectionBox(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := actionState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("第一条记录"); err != nil {
		t.Fatal(err)
	}
	if id := s.sig().editingID.Peek(); id != "e1" {
		t.Fatalf("单击正文应直接进入编辑态: %q", id)
	}
	if idx, kb := s.testSelectedIdx(), s.sig().keyboardNav.Peek(); idx != -1 || kb {
		t.Errorf("鼠标单击不应留下选中蓝框: selected=%d keyboardNav=%v", idx, kb)
	}
}

func TestEntryHoverShowsActions(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := actionState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	r, ok := tt.Find("第一条记录")
	if !ok {
		t.Fatalf("找不到正文")
	}
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	if err := tt.Click("更多操作"); err != nil {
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
	defer assertCleanSignals(t, tt)
	tt.Key(0, ui.KeyDown)
	if idx := s.testSelectedIdx(); idx != 2 {
		t.Fatalf("按 ↓ 后选中行 = %d", idx)
	}
	tt.Key(0, ui.KeySpace)
	if !s.mdExpandedSig("e1").Peek() {
		t.Fatalf("Space 没有展开长正文")
	}
	tt.Key(0, ui.KeySpace)
	if s.mdExpandedSig("e1").Peek() {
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
	defer assertCleanSignals(t, tt)

	selectFirst(t, tt)
	tt.Key(0, ui.KeyBackspace)
	if s.sig().undo == nil {
		t.Fatalf("删除后没有可撤销状态")
	}
	tt.Advance(6 * time.Second)
	if s.sig().undo != nil {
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
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	for i := 0; i < 8 && s.testSelectedIdx() < 0; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyDown)
	}
	if idx := s.testSelectedIdx(); idx != 2 {
		t.Errorf("从速记行 Tab 出来后 ↓ 选中行 = %d", idx)
	}
}

func TestComposerClickKeepsSelectionEmpty(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := actionState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	// 顶栏 44 + 日期头 60 + 轻输入卡中心 28。
	tt.ClickAt(ui.Point{X: 200, Y: 44 + 60 + 28})
	if !s.sig().composerExpanded.Peek() {
		t.Fatalf("点击写作行没有展开")
	}
	if idx := s.testSelectedIdx(); idx != -1 {
		t.Errorf("点击写作行顺带选中了行 %d", idx)
	}
}

func TestTimelineLoadMore(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.onMore = func(after app.TimelineCursor, done func(app.TimelinePage, error)) {
		done(app.TimelinePage{
			Entries: []app.EntryView{ev(t, "e-more", at(t).Add(-20*time.Hour), "追加的一条记录", nil, 0)},
		}, nil)
	}
	many := make([]app.EntryView, 0, 24)
	for i := 0; i < 24; i++ {
		many = append(many, ev(t, "e"+string(rune('a'+i)), at(t).Add(-time.Duration(i)*time.Minute), "时间线记录", nil, 0))
	}
	last := many[len(many)-1]
	s := &State{
		Entries: many,
		Next:    &app.TimelineCursor{Day: last.Entry.Day, CreatedAt: last.Entry.CreatedAt, ID: last.Entry.ID},
		Now:     at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Scroll(ui.Point{X: 380, Y: 400}, 0, 2000)
	tt.Frame()
	if len(fake.mores) != 1 {
		t.Fatalf("加载更多调用 = %d", len(fake.mores))
	}
	if got := fake.mores[0]; got.ID != last.Entry.ID || !got.CreatedAt.Equal(last.Entry.CreatedAt) {
		t.Errorf("游标 = %+v", got)
	}
	if len(s.Entries) != 25 || s.Entries[24].Entry.ID != "e-more" {
		t.Errorf("追加后条目 = %d", len(s.Entries))
	}
	if s.Next != nil {
		t.Errorf("到底后 Next = %+v", s.Next)
	}
	if !tt.HasText("追加的一条记录") {
		t.Errorf("加载的记录没有显示；现有文本 %q", tt.Texts())
	}

	// 到底后再次触发不应请求。
	tt.Scroll(ui.Point{X: 380, Y: 400}, 0, 2000)
	tt.Frame()
	if len(fake.mores) != 1 {
		t.Errorf("到底后仍请求了下一页: %d", len(fake.mores))
	}
}

func TestTimelineLoadMoreFailure(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.onMore = func(after app.TimelineCursor, done func(app.TimelinePage, error)) {
		done(app.TimelinePage{}, errors.New("boom"))
	}
	many := make([]app.EntryView, 0, 24)
	for i := 0; i < 24; i++ {
		many = append(many, ev(t, "e"+string(rune('a'+i)), at(t).Add(-time.Duration(i)*time.Minute), "时间线记录", nil, 0))
	}
	last := many[len(many)-1]
	s := &State{
		Entries: many,
		Next:    &app.TimelineCursor{Day: last.Entry.Day, CreatedAt: last.Entry.CreatedAt, ID: last.Entry.ID},
		Now:     at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Scroll(ui.Point{X: 380, Y: 400}, 0, 2000)
	tt.Frame()
	if len(fake.mores) == 0 {
		t.Fatalf("滚动触底没有触发加载更多")
	}
	if s.sig().loadingMore {
		t.Errorf("失败后仍在加载")
	}
	if len(s.Entries) != 24 {
		t.Errorf("失败后条目 = %d", len(s.Entries))
	}
	if s.Next == nil {
		t.Errorf("失败后游标被清掉了")
	}
	if !tt.HasText("无法加载更多记录") {
		t.Errorf("没有加载错误提示；现有文本 %q", tt.Texts())
	}
}

func TestEntryEditFromFocusedComposer(t *testing.T) {
	src := ev(t, "e1", at(t), "第一条记录", nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onEdit = func(id, body string, tags []string, done func(app.EntryView, error)) {
		done(editUpdated(t, src, body), nil)
	}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	if !s.sig().composerFocused.Peek() {
		t.Fatalf("⌘N 后速记框应处于聚焦状态")
	}

	if err := tt.Click("第一条记录"); err != nil {
		t.Fatal(err)
	}
	if id := s.sig().editingID.Peek(); id != "e1" {
		t.Fatalf("点击记录应进入编辑态: %q", id)
	}
	if s.sig().composerFocused.Peek() || s.testSelectedIdx() != -1 {
		t.Errorf("进入编辑态应清理速记焦点与列表选中: focused=%v selected=%d", s.sig().composerFocused.Peek(), s.testSelectedIdx())
	}

	tt.Command("selectAll")
	tt.Type("从速记切换过来")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(fake.edits) != 1 || fake.edits[0].body != "从速记切换过来" {
		t.Errorf("编辑保存失败: %+v", fake.edits)
	}
}

func TestEntryEditSequentialSwitches(t *testing.T) {
	e1 := ev(t, "e1", at(t), "第一条记录", nil, 0)
	e2 := ev(t, "e2", at(t).Add(-time.Hour), "第二条记录", nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onEdit = func(id, body string, tags []string, done func(app.EntryView, error)) {
		done(editUpdated(t, e2, body), nil)
	}
	s := &State{Entries: []app.EntryView{e1, e2}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("第一条记录"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEscape)
	if s.sig().editingID.Peek() != "" {
		t.Fatalf("Esc 后应退出编辑")
	}

	if err := tt.Click("第二条记录"); err != nil {
		t.Fatal(err)
	}
	tt.Command("selectAll")
	tt.Type("连续编辑第二条")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(fake.edits) != 1 || fake.edits[0].id != "e2" || fake.edits[0].body != "连续编辑第二条" {
		t.Errorf("连续切换编辑失败: %+v", fake.edits)
	}
}
