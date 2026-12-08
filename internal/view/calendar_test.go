package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

func TestCalendarOpenAndJumpInMemory(t *testing.T) {
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, shanghai)
	fake := &fakeActions{
		t:    t,
		at:   now,
		days: []model.Day{"2026-11-27", "2026-11-25", "2026-10-12"},
	}
	s := &State{
		Entries: []app.EntryView{
			ev(t, "e1", now.Add(-time.Hour), "今天一条", nil, 0),
			ev(t, "e2", time.Date(2026, 11, 25, 14, 0, 0, 0, shanghai), "前天一条", nil, 0),
		},
		Now:     now,
		Lang:    LangZh,
		Theme:   ThemeLight,
		Actions: fake,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("跳转到日期"); err != nil {
		t.Fatal(err)
	}
	if !s.sig().calendarOpen.Peek() {
		t.Fatalf("点击顶栏按钮后月历未打开")
	}
	if !tt.HasText("共 3 天有记录") {
		t.Errorf("月历底部缺少历史天数提示；现有文本 %q", tt.Texts())
	}

	// 选中内存中已存在的 11月25日，不应发起 TimelineUpto 查询。
	if err := tt.Click("25"); err != nil {
		t.Fatal(err)
	}
	if s.sig().calendarOpen.Peek() {
		t.Errorf("选择日期后月历未关闭")
	}
	if len(fake.uptoCalls) != 0 {
		t.Errorf("已在内存中的日期不应调用 TimelineUpto: %v", fake.uptoCalls)
	}
	if s.sig().jumpFlashDay.Peek() != "2026-11-25" {
		t.Errorf("jumpFlashDay = %q, want 2026-11-25", s.sig().jumpFlashDay.Peek())
	}
}

func TestCalendarJumpCrossPageAndBackToToday(t *testing.T) {
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, shanghai)
	oldEntry := ev(t, "old-1", time.Date(2026, 10, 12, 9, 15, 0, 0, shanghai), "十月的旧记录", nil, 0)
	todayEntry := ev(t, "new-1", now.Add(-time.Hour), "今天的新记录", nil, 0)

	fake := &fakeActions{
		t:            t,
		at:           now,
		days:         []model.Day{"2026-11-27", "2026-10-12"},
		firstEntries: []app.EntryView{todayEntry},
		onUpto: func(upto model.Day, done func(app.TimelinePage, error)) {
			done(app.TimelinePage{Entries: []app.EntryView{oldEntry}}, nil)
		},
	}
	s := &State{
		Entries: []app.EntryView{todayEntry},
		Now:     now,
		Lang:    LangZh,
		Theme:   ThemeLight,
		Actions: fake,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyK)
	if !s.sig().calendarOpen.Peek() {
		t.Fatalf("⌘K 未打开月历")
	}
	if err := tt.Click("上个月"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("10月12日"); err != nil {
		t.Fatal(err)
	}
	if len(fake.uptoCalls) != 1 || fake.uptoCalls[0] != "2026-10-12" {
		t.Fatalf("uptoCalls = %v, want [2026-10-12]", fake.uptoCalls)
	}
	if s.sig().jumpedDay.Peek() != "2026-10-12" {
		t.Fatalf("jumpedDay = %q", s.sig().jumpedDay.Peek())
	}
	if !tt.HasText("十月的旧记录") || !tt.HasText("回到今天") {
		t.Errorf("跳转后缺少旧记录或回到今天条；现有文本 %q", tt.Texts())
	}

	if err := tt.Click("回到今天"); err != nil {
		t.Fatal(err)
	}
	if fake.firstCalls != 1 {
		t.Errorf("回到今天应调用 FirstPage；firstCalls=%d", fake.firstCalls)
	}
	if s.sig().jumpedDay.Peek() != "" {
		t.Errorf("回到今天后 jumpedDay 未清空: %q", s.sig().jumpedDay.Peek())
	}
	if !tt.HasText("今天的新记录") {
		t.Errorf("回到今天后未恢复今日记录；现有文本 %q", tt.Texts())
	}
}

func TestCalendarEscapeClosesWithoutCollapsing(t *testing.T) {
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, shanghai)
	s := &State{Now: now, Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyK)
	if !s.sig().calendarOpen.Peek() {
		t.Fatal("⌘K 未打开月历")
	}
	tt.Key(0, ui.KeyEscape)
	if s.sig().calendarOpen.Peek() {
		t.Fatal("Esc 未关闭月历")
	}
}

func TestPreviewHeightCompact(t *testing.T) {
	now := time.Date(2026, 11, 27, 10, 0, 0, 0, shanghai)
	empty := &State{Now: now, Lang: LangZh}
	one := &State{
		Now: now, Lang: LangZh,
		Entries: []app.EntryView{ev(t, "1", now.Add(-time.Minute), "短记录", nil, 0)},
	}
	two := &State{
		Now: now, Lang: LangZh,
		Entries: []app.EntryView{
			ev(t, "1", now.Add(-time.Minute), "短记录一", nil, 0),
			ev(t, "2", now.Add(-2*time.Minute), "短记录二", []string{"tag"}, 0),
		},
	}
	if h := empty.PreviewHeight(); h > 110 {
		t.Errorf("空态预览高度应紧凑，got %d", h)
	}
	if h := one.PreviewHeight(); h >= 120 {
		t.Errorf("单条短记录预览高度应紧凑，got %d", h)
	}
	if one.PreviewHeight() >= two.PreviewHeight() {
		t.Errorf("两条记录应高于一条: one=%d two=%d", one.PreviewHeight(), two.PreviewHeight())
	}
}
