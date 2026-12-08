package view

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

func TestHighlightMarkdownBodySafety(t *testing.T) {
	src := "普通正文里的**评审**记录与 `评审代码` 以及 [评审链接](https://example.com/评审) 还有 a < b 评审。"
	out, hit, ok := highlightMarkdownBody(src, "评审")
	if !ok || hit < 0 {
		t.Fatalf("应当高亮普通正文命中: ok=%v hit=%d", ok, hit)
	}
	if !strings.Contains(out, "**<mark>评审</mark>**") {
		t.Errorf("加粗正文内应注入 mark，得到 %q", out)
	}
	if strings.Contains(out, "`<mark>评审</mark>") {
		t.Errorf("行内代码不应注入 mark: %q", out)
	}
	if strings.Contains(out, "https://example.com/<mark>") {
		t.Errorf("链接 URL 不应注入 mark: %q", out)
	}

	// 代码块内命中不应注入 mark，回退为 false 让顶部摘要兜底。
	codeOnly := "```\n评审代码\n```"
	if _, _, ok := highlightMarkdownBody(codeOnly, "评审"); ok {
		t.Errorf("代码块命中不应返回 inBody=true")
	}
}

func TestSearchCodeHitShowsSnippetFallbackAndNormalHidesDuplicate(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	entries := []app.EntryView{
		ev(t, "e1", at(t), "普通段落评审记录", []string{"评审标签"}, 0),
		ev(t, "e2", at(t), "```go\nfunc 评审() {}\n```", nil, 0),
	}
	s := newSearchState(t, fake, entries)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("评审")
	tt.Advance(200 * time.Millisecond)

	if !tt.HasText("普通段落评审记录") {
		t.Errorf("缺少第一条结果；现有文本 %q", tt.Texts())
	}
	if !tt.HasText("func 评审() {}") {
		t.Errorf("缺少代码块结果；现有文本 %q", tt.Texts())
	}
}

func TestLongBodyTruncatesBeforeMarkdownAndExpands(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 600; i++ {
		b.WriteString("长文第")
		b.WriteString(strings.Repeat("字", 10))
		b.WriteByte('\n')
	}
	b.WriteString("TAIL_SENTINEL_MARKER")
	full := b.String()
	if len([]rune(full)) <= longBodyRunes {
		t.Fatalf("测试数据长度不足: %d", len([]rune(full)))
	}

	prefix := truncateMarkdownPrefix(full, 20, longPrefixMax)
	if len([]rune(prefix)) > longPrefixMax || strings.Contains(prefix, "TAIL_SENTINEL_MARKER") {
		t.Fatalf("前缀截取无效: len=%d", len([]rune(prefix)))
	}

	fake := &fakeActions{t: t, at: at(t)}
	s := &State{
		Entries: []app.EntryView{ev(t, "long1", at(t), full, nil, 0)},
		Now:     at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "TAIL_SENTINEL_MARKER") {
			t.Errorf("收起态不应渲染 5000 字后的尾部内容: %q", txt)
		}
	}
	if err := tt.Click("展开"); err != nil {
		t.Fatal(err)
	}
	if !s.mdExpandedSig("long1").Peek() {
		t.Fatalf("点击展开后状态未更新")
	}
	foundTail := false
	for _, txt := range tt.Texts() {
		if strings.Contains(txt, "TAIL_SENTINEL_MARKER") {
			foundTail = true
			break
		}
	}
	if !foundTail {
		t.Errorf("展开后应渲染完整长文；现有文本 %q", tt.Texts())
	}
}

func TestTagManageRenameMergeDeleteAndCleanUnused(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.allTagUsages = []app.TagOverview{
		{Tag: model.Tag{ID: 1, Key: "work", Name: "Work"}, AliveEntries: 2},
		{Tag: model.Tag{ID: 2, Key: "todo", Name: "Todo"}, AliveEntries: 1},
		{Tag: model.Tag{ID: 3, Key: "old", Name: "Old"}, AliveEntries: 0, TrashedEntries: 0},
		{Tag: model.Tag{ID: 4, Key: "binonly", Name: "BinOnly"}, AliveEntries: 0, TrashedEntries: 1},
	}
	fake.onRenameTag = func(id int64, newName, confirmTitle, confirmFmt, confirmBtn, cancelBtn string, done func(app.TagRenameResult, bool, error)) {
		fake.allTagUsages[0].Tag.Key = "company"
		fake.allTagUsages[0].Tag.Name = newName
		done(app.TagRenameResult{
			Mappings: []app.TagMapping{{OldKey: "work", NewKey: "company", NewName: newName}},
		}, true, nil)
	}
	fake.onMergeTag = func(fromID, toID int64, title, message, confirmBtn, cancelBtn string, done func(model.Tag, bool, error)) {
		fake.allTagUsages = append(fake.allTagUsages[:1], fake.allTagUsages[2:]...)
		done(model.Tag{ID: toID, Key: "company", Name: "Company"}, true, nil)
	}
	fake.onDeleteTag = func(id int64, title, message, confirmBtn, cancelBtn string, done func(bool, error)) {
		done(true, nil)
	}
	fake.onCleanUnused = func(done func(int, error)) {
		done(1, nil)
	}

	e1 := ev(t, "e1", at(t), "内容", []string{"Work", "Todo"}, 0)
	s := &State{
		Entries:      []app.EntryView{e1},
		ComposerTags: []model.TagKey{{Key: "work", Name: "Work"}},
		Now:          at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake,
	}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("按标签筛选"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("未使用") || !tt.HasText("仅回收站") || !tt.HasText("清理 1 个未使用标签") {
		t.Fatalf("未使用标签区域不对；现有文本 %q", tt.Texts())
	}

	// 右键 #Work 重命名为 Company。
	aWork, ok := tt.AccessNamed("#Work")
	if !ok {
		t.Fatalf("找不到浮层里的 #Work 按钮")
	}
	tt.RightClickAt(ui.Point{X: aWork.Bounds.X + aWork.Bounds.W/2, Y: aWork.Bounds.Y + aWork.Bounds.H/2})
	if err := tt.ChooseMenuItem("重命名…"); err != nil {
		t.Fatal(err)
	}
	if s.sig().tagEdit.Peek() == nil {
		t.Fatalf("未进入重命名模式")
	}
	tt.Command("selectAll")
	tt.Type("Company")
	if err := tt.Click("保存"); err != nil {
		t.Fatal(err)
	}
	if s.Entries[0].Tags[0].Name != "Company" {
		t.Errorf("条目标签未同步重命名: %+v", s.Entries[0].Tags)
	}
	if s.ComposerTags[0].Key != "company" {
		t.Errorf("草稿标签未同步重命名: %+v", s.ComposerTags)
	}

	// 右键 #Todo 合并到 #Company。
	aTodo, ok := tt.AccessNamed("#Todo")
	if !ok {
		t.Fatalf("找不到浮层里的 #Todo 按钮")
	}
	tt.RightClickAt(ui.Point{X: aTodo.Bounds.X + aTodo.Bounds.W/2, Y: aTodo.Bounds.Y + aTodo.Bounds.H/2})
	if err := tt.ChooseMenuItem("合并到…"); err != nil {
		t.Fatal(err)
	}
	aCompany, ok := tt.AccessNamed("#Company")
	if !ok {
		t.Fatalf("找不到合并目标 #Company")
	}
	tt.ClickAt(ui.Point{X: aCompany.Bounds.X + aCompany.Bounds.W/2, Y: aCompany.Bounds.Y + aCompany.Bounds.H/2})
	if len(s.Entries[0].Tags) != 1 || s.Entries[0].Tags[0].Key != "company" {
		t.Errorf("合并后条目标签应去重为 #Company: %+v", s.Entries[0].Tags)
	}

	// 清理未使用标签。
	if err := tt.Click("清理 1 个未使用标签"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("已清理 1 个未使用标签") {
		t.Errorf("缺少清理完成提示；现有文本 %q", tt.Texts())
	}

	// 右键删除 #Company，确认记录保留而关联被清除。
	aCompany, ok = tt.AccessNamed("#Company")
	if !ok {
		t.Fatalf("找不到 #Company")
	}
	tt.RightClickAt(ui.Point{X: aCompany.Bounds.X + aCompany.Bounds.W/2, Y: aCompany.Bounds.Y + aCompany.Bounds.H/2})
	if err := tt.ChooseMenuItem("删除标签…"); err != nil {
		t.Fatal(err)
	}
	if len(s.Entries) != 1 || len(s.Entries[0].Tags) != 0 || len(s.ComposerTags) != 0 {
		t.Errorf("删除标签后记录应保留且标签关联应清除: entries=%+v draftTags=%+v", s.Entries, s.ComposerTags)
	}
}
