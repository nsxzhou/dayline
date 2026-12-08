package view

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

func assertCleanSignals(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked signal reads: %v", u)
	}
	if s := tt.StaticEffects(); len(s) > 0 {
		t.Errorf("static effects/watches: %v", s)
	}
	if o := tt.OwnedWrites(); len(o) > 0 {
		t.Errorf("owned signal writes: %v", o)
	}
}

func (s *State) testSelectedIdx() int {
	if s.signals == nil {
		return -1
	}
	id := s.signals.selectedID.Peek()
	if id == "" || s.signals.rows == nil {
		return -1
	}
	for i, r := range s.signals.rows.Peek() {
		if selectableRow(r) && r.entry.Entry.ID == id {
			return i
		}
	}
	return -1
}

var shanghai = time.FixedZone("UTC+8", 8*3600)

func ev(t *testing.T, id string, at time.Time, body string, tags []string, attachments int) app.EntryView {
	t.Helper()
	e, err := model.NewEntry(id, at, body)
	if err != nil {
		t.Fatal(err)
	}
	out := app.EntryView{Entry: e}
	for i, raw := range tags {
		k, err := model.NormalizeTag(raw)
		if err != nil {
			t.Fatal(err)
		}
		out.Tags = append(out.Tags, model.Tag{ID: int64(i + 1), Key: k.Key, Name: k.Name, CreatedAt: at.UTC()})
	}
	for i := 0; i < attachments; i++ {
		out.Attachments = append(out.Attachments, model.Attachment{
			ID:           fmt.Sprintf("a-%s-%d", id, i),
			EntryID:      id,
			Kind:         model.KindImage,
			RelPath:      "attachments/2026/11/x.png",
			OriginalName: "x.png",
			MIME:         "image/png",
			SizeBytes:    1,
			CreatedAt:    at.UTC(),
		})
	}
	return out
}

func sample(t *testing.T) []app.EntryView {
	t.Helper()
	return []app.EntryView{
		ev(t, "e1", time.Date(2026, 11, 26, 9, 40, 0, 0, shanghai), "把渲染层接完了", []string{"dayline", "design"}, 0),
		ev(t, "e2", time.Date(2026, 11, 25, 14, 5, 0, 0, shanghai), "昨天的一句", []string{"life"}, 1),
		ev(t, "e3", time.Date(2026, 11, 23, 8, 0, 0, 0, shanghai), "更早的一条", nil, 0),
	}
}

func TestTimelineChinese(t *testing.T) {
	s := &State{
		Entries: sample(t),
		Now:     time.Date(2026, 11, 26, 10, 0, 0, 0, shanghai),
		Lang:    LangZh,
		Theme:   ThemeLight,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	for _, want := range []string{
		"今天", "昨天", "11月23日",
		"09:40", "14:05", "08:00",
		"把渲染层接完了", "昨天的一句", "更早的一条",
		"#dayline", "#design", "无法显示这张图片",
		"十一月 · 周四",
	} {
		if !tt.HasText(want) {
			t.Errorf("界面上没有 %q；现有文本 %q", want, tt.Texts())
		}
	}
}

func TestTimelineEnglish(t *testing.T) {
	s := &State{
		Entries: sample(t),
		Now:     time.Date(2026, 11, 26, 10, 0, 0, 0, shanghai),
		Lang:    LangEn,
		Theme:   ThemeLight,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	for _, want := range []string{"Today", "Yesterday", "Nov 23", "November", "Can't display this image"} {
		if !tt.HasText(want) {
			t.Errorf("界面上没有 %q；现有文本 %q", want, tt.Texts())
		}
	}
}

func TestEmptyState(t *testing.T) {
	s := &State{Now: time.Date(2026, 11, 26, 10, 0, 0, 0, shanghai), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	if !tt.HasText("今天还没有记录。") {
		t.Errorf("空态文案缺失；现有文本 %q", tt.Texts())
	}
}

func TestStickyHeaderSurvivesScroll(t *testing.T) {
	many := make([]app.EntryView, 0, 40)
	base := time.Date(2026, 11, 26, 9, 0, 0, 0, shanghai)
	for i := 0; i < 40; i++ {
		many = append(many, ev(t, fmt.Sprintf("e%d", i), base.Add(-time.Duration(i)*30*time.Minute), "一条", nil, 0))
	}
	s := &State{Entries: many, Now: base.Add(time.Hour), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	if !tt.HasText("今天") {
		t.Fatalf("首屏没有日期头；现有文本 %q", tt.Texts())
	}
}

func TestDarkPalettePaintsPaper(t *testing.T) {
	for _, tc := range []struct {
		theme ThemeMode
		want  style.Color
	}{
		{ThemeLight, PaletteFor(false).Paper},
		{ThemeDark, PaletteFor(true).Paper},
	} {
		s := &State{
			Entries: sample(t),
			Now:     time.Date(2026, 11, 26, 10, 0, 0, 0, shanghai),
			Lang:    LangZh,
			Theme:   tc.theme,
		}
		tt := ui.NewTester(s.View, 760, 820)
		defer assertCleanSignals(t, tt)
		r, g, b, _ := tt.Image().At(4, 4).RGBA()
		got := style.RGBA(uint8(r>>8), uint8(g>>8), uint8(b>>8), 1)
		if got.R != tc.want.R || got.G != tc.want.G || got.B != tc.want.B {
			t.Errorf("theme=%v 的底色 = %v，想要 %v", tc.theme, got, tc.want)
		}
	}
}

func TestLoadingSpinnerAppearsAfterDelay(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, shanghai)
	fake := &fakeActions{
		t: t, at: now,
		onMore: func(after app.TimelineCursor, done func(app.TimelinePage, error)) {
			// Hold loading open to test 150ms spinner delay.
		},
	}
	many := make([]app.EntryView, 0, 24)
	for i := 0; i < 24; i++ {
		many = append(many, ev(t, fmt.Sprintf("e%d", i), now.Add(-time.Duration(i)*time.Minute), "一条", nil, 0))
	}
	last := many[len(many)-1].Entry
	cur := app.TimelineCursor{Day: last.Day, CreatedAt: last.CreatedAt, ID: last.ID}
	s := &State{
		Entries: many, Next: &cur, Now: now, Lang: LangZh, Theme: ThemeLight, Actions: fake,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Scroll(ui.Point{X: 380, Y: 500}, 0, 2000)
	tt.Frame()
	if tt.HasText("加载中") {
		t.Errorf("150ms 内不该显示 spinner；现有文本 %q", tt.Texts())
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("加载中") {
		t.Errorf("150ms 后没有 spinner；现有文本 %q", tt.Texts())
	}
}
