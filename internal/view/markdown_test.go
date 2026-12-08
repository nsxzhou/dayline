package view

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
)

func mkMarkdownState(t *testing.T, body string, actions *fakeActions) *State {
	t.Helper()
	return &State{
		Entries: []app.EntryView{ev(t, "m1", at(t), body, nil, 0)},
		Now:     at(t),
		Lang:    LangZh,
		Theme:   ThemeLight,
		Actions: actions,
	}
}

func checkBoxes(tt *ui.Tester) []ui.AccessInfo {
	var out []ui.AccessInfo
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleCheckBox {
			out = append(out, a)
		}
	}
	return out
}

func TestMarkdownRenders(t *testing.T) {
	body := "# 标题\n\n普通 **粗体** 与 `代码`。\n\n" +
		"- [ ] 牛奶\n- [x] 鸡蛋\n\n> 引用\n\n" +
		"```go\nfmt.Println(\"hi\")\n```\n\n" +
		"[示例](https://example.com)\n"
	s := mkMarkdownState(t, body, nil)
	tt := ui.NewTester(s.View, 760, 1600)
	defer assertCleanSignals(t, tt)

	for _, want := range []string{"标题", "粗体", "代码", "牛奶", "鸡蛋", "引用", "fmt.Println", "示例"} {
		if !tt.HasText(want) {
			t.Errorf("Markdown 没有渲染 %q；现有文本 %q", want, tt.Texts())
		}
	}
	boxes := checkBoxes(tt)
	if len(boxes) != 2 {
		t.Fatalf("任务复选框 = %d 个", len(boxes))
	}
	if !boxes[0].Focusable || boxes[0].Checked {
		t.Errorf("第一个复选框 = %+v，应当未完成且可聚焦", boxes[0])
	}
	if !boxes[1].Checked {
		t.Errorf("第二个复选框应当已完成: %+v", boxes[1])
	}
}

func toggleTestTask(body string, line int, checked bool) string {
	lines := strings.SplitAfter(body, "\n")
	text := lines[line-1]
	old, next := "[ ]", "[x]"
	if !checked {
		old, next = "[x]", "[ ]"
	}
	lines[line-1] = strings.Replace(text, old, next, 1)
	return strings.Join(lines, "")
}

func TestMarkdownTaskToggle(t *testing.T) {
	body := "第一行\n- [ ] 牛奶\n- [x] 鸡蛋\n"
	src := ev(t, "m1", at(t), body, nil, 0)
	fake := &fakeActions{t: t, at: at(t)}
	fake.onToggle = func(id string, line int, checked bool, done func(app.EntryView, error)) {
		updated := src
		next, err := src.Entry.WithBody(toggleTestTask(src.Entry.Body, line, checked), at(t).Add(time.Minute))
		if err != nil {
			done(app.EntryView{}, err)
			return
		}
		updated.Entry = next
		done(updated, nil)
	}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 1600)
	defer assertCleanSignals(t, tt)

	boxes := checkBoxes(tt)
	if len(boxes) != 2 {
		t.Fatalf("任务复选框 = %d 个", len(boxes))
	}
	a := boxes[0]
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})

	if len(fake.toggles) != 1 {
		t.Fatalf("任务回调 = %+v", fake.toggles)
	}
	if got := fake.toggles[0]; got.id != "m1" || got.line != 2 || !got.checked {
		t.Errorf("任务回调 = %+v，想要 m1 第 2 行勾选", got)
	}
	if want := "第一行\n- [x] 牛奶\n- [x] 鸡蛋\n"; s.Entries[0].Entry.Body != want {
		t.Errorf("勾选后正文 = %q，想要 %q", s.Entries[0].Entry.Body, want)
	}
	if !checkBoxes(tt)[0].Checked {
		t.Errorf("勾选后复选框仍是未完成")
	}
}

func TestMarkdownLinkOpens(t *testing.T) {
	s := mkMarkdownState(t, "看 [示例](https://example.com)", nil)
	tt := ui.NewTester(s.View, 760, 1600)
	defer assertCleanSignals(t, tt)
	link, ok := tt.AccessByRole(ui.RoleLink, "示例")
	if !ok {
		t.Fatalf("找不到链接 示例；现有文本 %q", tt.Texts())
	}
	tt.ClickAt(ui.Point{X: link.Bounds.X + link.Bounds.W/2, Y: link.Bounds.Y + link.Bounds.H/2})
	urls := tt.OpenedURLs()
	if len(urls) == 0 || urls[len(urls)-1] != "https://example.com" {
		t.Errorf("打开的链接 = %v", urls)
	}
}

func TestMarkdownCollapse(t *testing.T) {
	body := strings.Repeat("一段很长的正文，", 200)
	s := mkMarkdownState(t, body, nil)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	// 第一帧量高度，第二帧才知道要不要折叠。
	tt.Frame()
	if !tt.HasText("展开") {
		t.Fatalf("长正文没有展开按钮；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("展开"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("收起") {
		t.Errorf("展开后没有收起按钮；现有文本 %q", tt.Texts())
	}
	// 展开后末尾远在视口外；用键盘选中这一行后 Space 收起。
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeySpace)
	if !tt.HasText("展开") {
		t.Errorf("收起后没有展开按钮；现有文本 %q", tt.Texts())
	}
}
