package view

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

func searchEntries(t *testing.T) []app.EntryView {
	t.Helper()
	return []app.EntryView{
		ev(t, "e1", at(t), "把评审意见整理成三条", []string{"work"}, 0),
		ev(t, "e2", at(t).Add(-time.Hour), "周末去买咖啡", []string{"life"}, 0),
		ev(t, "e3", at(t).Add(-2*time.Hour), "下午的评审会", []string{"Work/项目A"}, 0),
	}
}

func newSearchState(t *testing.T, fake *fakeActions, entries []app.EntryView) *State {
	t.Helper()
	fake.searchEntries = entries
	return &State{
		Entries: entries, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake,
	}
}

func TestSearchDebounceAndCount(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyF)
	if !s.sig().searchOpen.Peek() {
		t.Fatalf("⌘F 没有打开搜索")
	}
	tt.Type("评审")
	if len(fake.searches) != 0 {
		t.Fatalf("防抖前就发起了搜索: %+v", fake.searches)
	}
	tt.Advance(200 * time.Millisecond)
	if len(fake.searches) == 0 || fake.searches[0].query != "评审" {
		t.Fatalf("搜索结果调用 = %+v", fake.searches)
	}
	if entries := s.sig().searchEntries.Peek(); len(entries) != 2 {
		t.Errorf("结果 = %+v", entries)
	}
	if !tt.HasText("2 条结果") {
		t.Errorf("没有结果计数；现有文本 %q", tt.Texts())
	}
	if _, ok := tt.Find("跳转到日期"); !ok {
		t.Errorf("搜索期间顶栏日历按钮不应消失")
	}
	if _, ok := tt.Find("更多"); !ok {
		t.Errorf("搜索期间顶栏更多按钮不应消失")
	}
	if !tt.HasText("把评审意见整理成三条") || tt.HasText("周末去买咖啡") {
		t.Errorf("结果行不对；现有文本 %q", tt.Texts())
	}
}

func TestSearchNoResultsAndEscape(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("不存在")
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("没有找到包含“不存在”的记录") {
		t.Errorf("没有空结果提示；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("清除搜索"); err != nil {
		t.Fatalf("仅关键词搜索无结果时应提供清除搜索按钮: %v", err)
	}
	if s.sig().searchOpen.Peek() || s.searchActive() {
		t.Errorf("点击清除搜索后搜索仍然打开")
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("不存在")
	tt.Advance(200 * time.Millisecond)
	tt.Key(0, ui.KeyEscape)
	if s.sig().searchOpen.Peek() || s.searchActive() {
		t.Errorf("Esc 后搜索仍然打开")
	}
	if !tt.HasText("把评审意见整理成三条") {
		t.Errorf("清除搜索后没有回到时间线；现有文本 %q", tt.Texts())
	}
}

func TestTagFilterIncludesChildren(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.tagUsages = []model.TagUsage{
		{Tag: model.Tag{ID: 1, Key: "work", Name: "Work"}, Entries: 1},
		{Tag: model.Tag{ID: 2, Key: "work/项目a", Name: "Work/项目A"}, Entries: 1},
	}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyF)
	if err := tt.Click("按标签筛选"); err != nil {
		t.Fatal(err)
	}
	if !s.sig().filterOpen.Peek() {
		t.Fatalf("筛选浮层没有打开")
	}
	if _, ok := tt.Find("#Work/项目A"); !ok {
		t.Fatalf("标签树没有子标签；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("#Work"); err != nil {
		t.Fatal(err)
	}
	if ft := s.sig().filterTag.Peek(); ft == nil || ft.Key != "work" {
		t.Fatalf("选中的标签 = %+v", ft)
	}
	if entries := s.sig().searchEntries.Peek(); len(entries) != 2 {
		t.Errorf("父标签结果 = %+v", entries)
	}
	if !tt.HasText("2 条结果") {
		t.Errorf("标签筛选没有计数；现有文本 %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if s.sig().filterTag.Peek() != nil || s.sig().searchOpen.Peek() {
		t.Errorf("Esc 没有清除筛选")
	}
}

func TestMoreMenuHasNoDuplicateTagFilter(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("更多"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	for _, item := range menu {
		if item == "按标签筛选" {
			t.Errorf("更多菜单不应重复出现按标签筛选: %v", menu)
		}
	}
	for _, want := range []string{"回收站", "导出…", "设置…"} {
		found := false
		for _, item := range menu {
			if item == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("更多菜单缺少 %q: %v", want, menu)
		}
	}
}

func TestTagPopoverEmptyHintAndFilterClear(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("按标签筛选"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("还没有带标签的记录") || !tt.HasText("在速记或编辑记录时添加 #标签") {
		t.Errorf("无标签空态指引缺失；现有文本 %q", tt.Texts())
	}
}

func TestSubmitClearsSearch(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := newSearchState(t, fake, searchEntries(t))
	s.Draft = "搜索时也能记录"
	fake.firstEntries = []app.EntryView{ev(t, "new", at(t).Add(time.Minute), "搜索时也能记录", nil, 0)}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("评审")
	tt.Advance(200 * time.Millisecond)
	tt.Key(ui.Cmd, ui.KeyEnter)

	if len(fake.calls) != 1 {
		t.Fatalf("提交调用 = %v", fake.calls)
	}
	if s.sig().searchOpen.Peek() || s.sig().filterTag.Peek() != nil {
		t.Errorf("提交后搜索/筛选没有清除")
	}
	if fake.firstCalls != 1 {
		t.Errorf("没有重新取未筛选的首屏")
	}
	if !tt.HasText("搜索时也能记录") {
		t.Errorf("提交后没有回到时间线；现有文本 %q", tt.Texts())
	}
}

func TestLocaleFollowsSystem(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Entries: searchEntries(t), Now: at(t), Lang: LangAuto, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.SetLocale("en")
	tt.Frame()
	if info, ok := tt.AccessNamed("Search"); !ok || !info.Search {
		t.Errorf("英文界面缺少 Search 搜索框: ok=%v info=%+v texts=%q", ok, info, tt.Texts())
	}
	for _, want := range []string{"Today", "Now", "Capture", "More"} {
		if !tt.HasText(want) {
			t.Errorf("英文界面缺少 %q；现有文本 %q", want, tt.Texts())
		}
	}
	if !tt.HasText("November · Thu") {
		t.Errorf("英文日期副行不对；现有文本 %q", tt.Texts())
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	if info, ok := tt.AccessNamed("搜索"); !ok || !info.Search {
		t.Errorf("切回中文缺少搜索框: ok=%v info=%+v", ok, info)
	}
	if !tt.HasText("今天") || !tt.HasText("十一月 · 周四") {
		t.Errorf("切回中文失败；现有文本 %q", tt.Texts())
	}
}

func TestEntryTagClickFilters(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.tagUsages = []model.TagUsage{
		{Tag: model.Tag{ID: 1, Key: "life", Name: "life"}, Entries: 1},
	}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("#life"); err != nil {
		t.Fatal(err)
	}
	if !s.sig().searchOpen.Peek() || s.sig().filterTag.Peek() == nil || s.sig().filterTag.Peek().Key != "life" {
		t.Fatalf("点击标签没有进入筛选: open=%v tag=%+v", s.sig().searchOpen.Peek(), s.sig().filterTag.Peek())
	}
	if entries := s.sig().searchEntries.Peek(); len(entries) != 1 {
		t.Errorf("筛选结果 = %+v", entries)
	}
}

func TestClockFormat(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{
		Entries: searchEntries(t), Now: at(t), Lang: LangZh, Theme: ThemeLight,
		Actions: fake, Clock: &ClockPrefs{Format: TimeFormat12},
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	for _, want := range []string{"上午10:00", "上午9:00", "上午8:00"} {
		if !tt.HasText(want) {
			t.Errorf("12 小时制缺少 %q；现有文本 %q", want, tt.Texts())
		}
	}
}

func TestClockFormatEnglish(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{
		Entries: searchEntries(t), Now: at(t), Lang: LangAuto, Theme: ThemeLight,
		Actions: fake, Clock: &ClockPrefs{Format: TimeFormat12},
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.SetLocale("en")
	tt.Frame()
	for _, want := range []string{"10:00 AM", "9:00 AM", "8:00 AM"} {
		if !tt.HasText(want) {
			t.Errorf("英文 12 小时制缺少 %q；现有文本 %q", want, tt.Texts())
		}
	}
}

func TestSearchFailureShowsToast(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.onSearch = func(query, tag string, after *app.TimelineCursor, done func(app.SearchPage, error)) {
		done(app.SearchPage{}, errors.New("db"))
	}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("评审")
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("无法搜索。请重试。") {
		t.Errorf("没有搜索失败提示；现有文本 %q", tt.Texts())
	}
}

func TestErrorBarRetryAndDismiss(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	calls := 0
	fake.onSearch = func(query, tag string, after *app.TimelineCursor, done func(app.SearchPage, error)) {
		calls++
		if calls == 1 {
			done(app.SearchPage{}, errors.New("db"))
			return
		}
		done(app.SearchPage{Entries: searchEntries(t), Total: 3}, nil)
	}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("评审")
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("无法搜索。请重试。") {
		t.Fatalf("没有错误条；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	if s.sig().errBar.Peek() != nil {
		t.Errorf("重试后错误条还在")
	}
	if !tt.HasText("3 条结果") {
		t.Errorf("重试后没有结果；现有文本 %q", tt.Texts())
	}

	// 再失败一次，用关闭按钮收起。
	calls = 0
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("又")
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("无法搜索。请重试。") {
		t.Fatalf("第二次失败没有错误条")
	}
	if err := tt.Click("关闭"); err != nil {
		t.Fatal(err)
	}
	if s.sig().errBar.Peek() != nil {
		t.Errorf("关闭后错误条还在")
	}
}

func TestSearchIMEDoesNotTrigger(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Compose("shen", 4)
	tt.Advance(250 * time.Millisecond)
	if len(fake.searches) != 0 {
		t.Fatalf("组合期间发起了搜索: %+v", fake.searches)
	}
	tt.Type("评审")
	tt.Advance(250 * time.Millisecond)
	if len(fake.searches) == 0 || fake.searches[0].query != "评审" {
		t.Fatalf("组合结束后没有搜索: %+v", fake.searches)
	}
}
