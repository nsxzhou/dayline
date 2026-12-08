package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

func tagState(t *testing.T, fake *fakeActions) *State {
	t.Helper()
	return &State{
		Now:     at(t),
		Lang:    LangZh,
		Theme:   ThemeLight,
		Actions: fake,
		Tags: []model.Tag{
			{ID: 1, Key: "life", Name: "life", CreatedAt: at(t)},
			{ID: 2, Key: "work", Name: "work", CreatedAt: at(t)},
		},
	}
}

func focusTagInput(t *testing.T, tt *ui.Tester) {
	t.Helper()
	tt.Key(ui.Cmd, ui.KeyN)
	tt.Key(0, ui.KeyTab)
}

func TestComposerTagEnterAndComma(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := tagState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	focusTagInput(t, tt)
	tt.Type("工作")
	tt.Key(0, ui.KeyEnter)
	if len(s.ComposerTags) != 1 || s.ComposerTags[0].Name != "工作" {
		t.Fatalf("Enter 后标签 = %+v", s.ComposerTags)
	}
	tt.Type("生活,")
	if len(s.ComposerTags) != 2 || s.ComposerTags[1].Name != "生活" {
		t.Fatalf("逗号后标签 = %+v", s.ComposerTags)
	}
}

func TestComposerTagNormalizesAndDeduplicates(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := tagState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	focusTagInput(t, tt)
	tt.Type("Work,")
	tt.Type("work,")
	if len(s.ComposerTags) != 1 {
		t.Fatalf("大小写重复没有合并: %+v", s.ComposerTags)
	}
	if s.ComposerTags[0].Key != "work" || s.ComposerTags[0].Name != "work" {
		t.Errorf("保留的标签 = %+v", s.ComposerTags)
	}
}

func TestComposerTagSuggestions(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := tagState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	focusTagInput(t, tt)
	tt.Type("wo")
	if !tt.HasText("#work") {
		t.Fatalf("补全没有出现；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("#work"); err != nil {
		t.Fatal(err)
	}
	if len(s.ComposerTags) != 1 || s.ComposerTags[0].Name != "work" {
		t.Errorf("选补全后标签 = %+v", s.ComposerTags)
	}
}

func TestComposerTagNewSuggestion(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := tagState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	focusTagInput(t, tt)
	tt.Type("项目")
	if !tt.HasText("新建 #项目") {
		t.Fatalf("没有新建标签项；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("新建 #项目"); err != nil {
		t.Fatal(err)
	}
	if len(s.ComposerTags) != 1 || s.ComposerTags[0].Key != "项目" {
		t.Errorf("新建标签 = %+v", s.ComposerTags)
	}
}

func TestComposerTagBackspaceAndRemove(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := tagState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	focusTagInput(t, tt)
	tt.Type("one,")
	tt.Type("two,")
	if len(s.ComposerTags) != 2 {
		t.Fatalf("标签 = %+v", s.ComposerTags)
	}
	tt.Key(0, ui.KeyBackspace)
	if len(s.ComposerTags) != 1 || s.ComposerTags[0].Name != "one" {
		t.Fatalf("Backspace 后标签 = %+v", s.ComposerTags)
	}
	if err := tt.Click("移除标签 one"); err != nil {
		t.Fatal(err)
	}
	if len(s.ComposerTags) != 0 {
		t.Errorf("× 后标签 = %+v", s.ComposerTags)
	}
}

func TestComposerSubmitWithTags(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.onCapture = func(body string, tags []string, done func(app.EntryView, error)) {
		done(ev(t, "captured", at(t), body, tags, 0), nil)
	}
	s := tagState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	focusTagInput(t, tt)
	tt.Type("work,")
	tt.Key(ui.Cmd, ui.KeyN)
	tt.Type("正文")
	tt.Key(ui.Cmd, ui.KeyEnter)

	if len(fake.calls) != 1 {
		t.Fatalf("提交 = %v", fake.calls)
	}
	if len(fake.capturedTags) != 1 || len(fake.capturedTags[0]) != 1 || fake.capturedTags[0][0] != "work" {
		t.Errorf("提交标签 = %v", fake.capturedTags)
	}
	if len(s.ComposerTags) != 0 {
		t.Errorf("提交成功后标签没有清空: %+v", s.ComposerTags)
	}
	if !tt.HasText("#work") {
		t.Errorf("条目没有显示标签；现有文本 %q", tt.Texts())
	}
}

func TestEntryShowsHierarchicalTag(t *testing.T) {
	s := &State{
		Entries: []app.EntryView{ev(t, "e1", at(t), "正文", []string{"Work/项目A"}, 0)},
		Now:     at(t),
		Lang:    LangZh,
		Theme:   ThemeLight,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	if !tt.HasText("#Work/项目A") {
		t.Errorf("条目没有显示层级标签；现有文本 %q", tt.Texts())
	}
}

func TestComposerDraftSavesTags(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := tagState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	focusTagInput(t, tt)
	tt.Type("work,")
	tt.Advance(600 * time.Millisecond)
	if len(fake.savedTags) == 0 {
		t.Fatalf("没有保存草稿标签")
	}
	got := fake.savedTags[len(fake.savedTags)-1]
	if len(got) != 1 || got[0] != "work" {
		t.Errorf("保存的草稿标签 = %v", got)
	}
}

func TestComposerRestoresDraftTags(t *testing.T) {
	s := &State{
		Draft:        "写了一半",
		ComposerTags: TagsFromNames([]string{"work", "life"}),
		Now:          at(t),
		Lang:         LangZh,
		Theme:        ThemeLight,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	if !tt.HasText("草稿") {
		t.Errorf("没有草稿标记；现有文本 %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyN)
	for _, want := range []string{"#work", "#life"} {
		if !tt.HasText(want) {
			t.Errorf("恢复的标签缺少 %q；现有文本 %q", want, tt.Texts())
		}
	}
}

func TestEditorTagRow(t *testing.T) {
	src := ev(t, "e1", at(t), "正文", []string{"work"}, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onEdit = func(id, body string, tags []string, done func(app.EntryView, error)) {
		done(editUpdated(t, src, body), nil)
	}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("正文"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("#work") {
		t.Fatalf("编辑器没有标签行；现有文本 %q", tt.Texts())
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Type("new,")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(fake.edits) != 1 {
		t.Fatalf("编辑 = %+v", fake.edits)
	}
	got := fake.edits[0].tags
	if len(got) != 2 || got[0] != "work" || got[1] != "new" {
		t.Errorf("编辑标签 = %v", got)
	}
}
