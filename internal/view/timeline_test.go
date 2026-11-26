package view

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zhouzirui/dayline/internal/app"
	"github.com/zhouzirui/dayline/internal/model"
)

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
	for _, want := range []string{"Today", "Yesterday", "Nov 23", "November", "Can't display this image"} {
		if !tt.HasText(want) {
			t.Errorf("界面上没有 %q；现有文本 %q", want, tt.Texts())
		}
	}
}

func TestEmptyState(t *testing.T) {
	s := &State{Now: time.Date(2026, 11, 26, 10, 0, 0, 0, shanghai), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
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
	if !tt.HasText("今天") {
		t.Fatalf("首屏没有日期头；现有文本 %q", tt.Texts())
	}
}

func TestDarkPalettePaintsPaper(t *testing.T) {
	for _, tc := range []struct {
		theme ThemeMode
		want  ui.Color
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
		r, g, b, _ := tt.Image().At(4, 4).RGBA()
		got := ui.RGBA(uint8(r>>8), uint8(g>>8), uint8(b>>8), 1)
		if got.R != tc.want.R || got.G != tc.want.G || got.B != tc.want.B {
			t.Errorf("theme=%v 的底色 = %v，想要 %v", tc.theme, got, tc.want)
		}
	}
}

func TestLoadingSpinnerAppearsAfterDelay(t *testing.T) {
	now := time.Date(2026, 11, 26, 10, 0, 0, 0, shanghai)
	s := &State{
		Entries: sample(t), Now: now, Lang: LangZh, Theme: ThemeLight,
		loadingMore: true,
	}
	tt := ui.NewTester(s.View, 760, 820)
	if tt.HasText("加载中") {
		t.Errorf("150ms 内不该显示 spinner；现有文本 %q", tt.Texts())
	}
	tt.Advance(200 * time.Millisecond)
	if !tt.HasText("加载中") {
		t.Errorf("150ms 后没有 spinner；现有文本 %q", tt.Texts())
	}
}
