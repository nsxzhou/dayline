package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
)

func edgeTestState(t *testing.T) (*State, *fakeActions) {
	t.Helper()
	fake := &fakeActions{t: t, at: at(t)}
	base := &State{
		Now:     at(t),
		Lang:    LangZh,
		Theme:   ThemeLight,
		Actions: fake,
		Entries: []app.EntryView{
			ev(t, "edge-1", at(t), "边缘的一句", []string{"dayline"}, 0),
			ev(t, "edge-2", at(t).Add(-2*time.Hour), "更早的一句", nil, 0),
		},
	}
	return NewEdgeState(base), fake
}

func TestEdgeHostsRender(t *testing.T) {
	s, _ := edgeTestState(t)
	var opened int
	s.OnOpenPanel = func() { opened++ }

	ui.NewTester(s.RailView, 30, 68)
	ui.NewTester(s.PreviewView, 300, s.PreviewHeight())
	ui.NewTester(s.PanelView, 340, 800)

	if s.Host != HostEdge {
		t.Errorf("Host = %v", s.Host)
	}
	if opened != 0 {
		t.Errorf("没有点击却打开了面板")
	}
	if len(s.Entries) != 2 {
		t.Errorf("边缘宿主不该丢数据: %d", len(s.Entries))
	}
}

func TestEdgePanelCapture(t *testing.T) {
	s, fake := edgeTestState(t)
	tt := ui.NewTester(s.PanelView, 340, 800)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Type("边缘记一句")
	tt.Key(ui.Cmd, ui.KeyEnter)

	if len(fake.calls) != 1 || fake.calls[0] != "边缘记一句" {
		t.Fatalf("面板速记 calls = %v", fake.calls)
	}
	if s.Draft != "" {
		t.Errorf("提交后草稿 = %q", s.Draft)
	}
}

func TestEdgeStateStartsClean(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	base := &State{
		Now:          at(t),
		Lang:         LangZh,
		Theme:        ThemeLight,
		Actions:      fake,
		Draft:        "共享草稿",
		Entries:      []app.EntryView{ev(t, "edge-1", at(t), "一句", nil, 0)},
		ComposerTags: TagsFromNames([]string{"dayline"}),
		selected:     3,
	}
	s := NewEdgeState(base)
	if s.Host != HostEdge || s.Draft != "共享草稿" || len(s.ComposerTags) != 1 {
		t.Fatalf("边缘状态 = host %v draft %q tags %v", s.Host, s.Draft, s.ComposerTags)
	}
	if s.selected != -1 {
		t.Errorf("边缘宿主不该继承选择: %d", s.selected)
	}
}

func TestEdgeNativeChromeRenders(t *testing.T) {
	s, _ := edgeTestState(t)
	s.NativeChrome = true
	s.RailSide = "right"
	ui.NewTester(s.RailView, 30, 68)
	s.RailSide = "left"
	ui.NewTester(s.RailView, 30, 68)
	ui.NewTester(s.PreviewView, 300, s.PreviewHeight())
	ui.NewTester(s.PanelView, 340, 800)
}

func TestEdgePanelCollapsedAttachExpandsComposer(t *testing.T) {
	s, fake := edgeTestState(t)
	fake.pick = []string{"/tmp/photo.png"}
	tt := ui.NewTester(s.PanelView, 340, 800)

	if err := tt.Click("添加附件"); err != nil {
		t.Fatal(err)
	}
	if !s.composer.expanded {
		t.Errorf("收起态点击添加附件后速记卡应自动展开")
	}
	if len(s.composer.pending) != 1 {
		t.Errorf("pending = %d, want 1", len(s.composer.pending))
	}
}

func TestEdgePanelClickDoesNotSelectRows(t *testing.T) {
	// 点不可选行（日期头、速记卡留白）不该因为归一而选中第一条记录。
	for _, pt := range []struct {
		name string
		x, y float32
	}{
		{"日期头", 60, 60},
		{"速记卡", 170, 95},
	} {
		t.Run(pt.name, func(t *testing.T) {
			s, _ := edgeTestState(t)
			tt := ui.NewTester(s.PanelView, 340, 800)
			tt.ClickAt(pt.x, pt.y)
			if s.selected != -1 {
				t.Errorf("点击%s后选中了第 %d 行", pt.name, s.selected)
			}
		})
	}
}

func TestEdgePanelCollapsesOnOutsidePressWhenEmpty(t *testing.T) {
	s, _ := edgeTestState(t)
	tt := ui.NewTester(s.PanelView, 340, 800)

	tt.Key(ui.Cmd, ui.KeyN)
	if !s.composer.expanded {
		t.Fatalf("⌘N 没有展开写作行")
	}

	// 面板顶栏在速记卡之外。
	tt.ClickAt(24, 20)
	if s.composer.expanded {
		t.Errorf("面板里空输入框点击卡片外部后没有自动收起")
	}
}

func TestEdgeCallbacks(t *testing.T) {
	s, _ := edgeTestState(t)
	var opens, pins, mains, closes int
	s.OnOpenPanel = func() { opens++ }
	s.OnPin = func() { pins++ }
	s.OnOpenMain = func() { mains++ }
	s.OnClosePanel = func() { closes++ }

	panel := ui.NewTester(s.PanelView, 340, 800)
	if err := panel.Click("钉住面板"); err != nil {
		t.Fatal(err)
	}
	if err := panel.Click("在主窗口打开"); err != nil {
		t.Fatal(err)
	}
	if err := panel.Click("收起面板"); err != nil {
		t.Fatal(err)
	}
	rail := ui.NewTester(s.RailView, 30, 68)
	if err := rail.Click("Dayline 边缘书签"); err != nil {
		t.Fatal(err)
	}
	preview := ui.NewTester(s.PreviewView, 300, s.PreviewHeight())
	if err := preview.Click("Dayline 悬停预览"); err != nil {
		t.Fatal(err)
	}
	if opens != 2 || pins != 1 || mains != 1 || closes != 1 {
		t.Errorf("回调 opens=%d pins=%d mains=%d closes=%d", opens, pins, mains, closes)
	}
}

func TestConsumeDraft(t *testing.T) {
	s, _ := edgeTestState(t)
	s.Draft = "同一段草稿"
	s.ComposerTags = TagsFromNames([]string{"dayline"})
	s.ConsumeDraft("别的草稿")
	if s.Draft == "" {
		t.Fatal("不同草稿不该被吞掉")
	}
	s.ConsumeDraft("同一段草稿")
	if s.Draft != "" || len(s.ComposerTags) != 0 {
		t.Fatalf("草稿未清空: %q %v", s.Draft, s.ComposerTags)
	}
	if !s.DraftTouched().IsZero() {
		t.Errorf("清空后时间戳 = %v", s.DraftTouched())
	}
}

func TestPreviewCompactAndOverflowHint(t *testing.T) {
	s, _ := edgeTestState(t)
	s.Entries = []app.EntryView{ev(t, "only-1", at(t), "测试", nil, 0)}
	if h := s.PreviewHeight(); h >= 120 {
		t.Errorf("单条短记录预览高度应紧凑，got %d", h)
	}

	s.Entries = []app.EntryView{
		ev(t, "e1", at(t), "第一条", nil, 0),
		ev(t, "e2", at(t).Add(-time.Minute), "第二条", nil, 0),
		ev(t, "e3", at(t).Add(-2*time.Minute), "第三条", nil, 0),
	}
	tt := ui.NewTester(s.PreviewView, 300, s.PreviewHeight())
	if !tt.HasText("还有 1 条 · 点击展开") {
		t.Errorf("超过 2 条时应提示剩余条数；现有文本 %q", tt.Texts())
	}
}

func TestEdgePanelPaginationAndSync(t *testing.T) {
	s, _ := edgeTestState(t)
	ui.NewTester(s.PanelView, 340, 800)
	if s.list.EndReached == nil {
		t.Fatalf("边缘面板应绑定 EndReached 以支持滚动分页")
	}

	updated := ev(t, "edge-1", at(t), "已同步修改", []string{"dayline"}, 0)
	s.AcceptEntry(updated)
	if s.Entries[0].Entry.Body != "已同步修改" {
		t.Errorf("AcceptEntry 未更新正文: %q", s.Entries[0].Entry.Body)
	}

	s.RemoveEntry("edge-1")
	if len(s.Entries) != 1 || s.Entries[0].Entry.ID != "edge-2" {
		t.Errorf("RemoveEntry 未移除目标条目: %+v", s.Entries)
	}
}

func TestReloadMainRespectsActiveModes(t *testing.T) {
	initial := ev(t, "e1", at(t), "旧内容", nil, 0)
	fresh := ev(t, "e2", at(t), "新内容", nil, 0)
	page := app.TimelinePage{Entries: []app.EntryView{fresh, initial}}

	s := &State{Entries: []app.EntryView{initial}}
	if !s.ReloadMain(page) {
		t.Fatalf("常规时间线态应允许自动刷新")
	}
	if len(s.Entries) != 2 || s.Entries[0].Entry.ID != "e2" {
		t.Errorf("ReloadMain 未更新列表: %+v", s.Entries)
	}

	blocked := []struct {
		name  string
		setup func(*State)
	}{
		{"编辑中", func(st *State) { st.edit = &editState{id: "e1"} }},
		{"搜索打开", func(st *State) { st.search.open = true }},
		{"搜索词生效", func(st *State) { st.search.input = "关键词" }},
		{"回收站", func(st *State) { st.trash = &trashState{} }},
		{"历史日期跳转", func(st *State) { st.jumpedDay = "2026-11-20" }},
	}
	for _, tc := range blocked {
		t.Run(tc.name, func(t *testing.T) {
			st := &State{Entries: []app.EntryView{initial}}
			tc.setup(st)
			if st.ReloadMain(page) {
				t.Errorf("%s 状态下不应自动覆盖 Entries", tc.name)
			}
			if len(st.Entries) != 1 || st.Entries[0].Entry.ID != "e1" {
				t.Errorf("%s 状态下 Entries 被意外修改: %+v", tc.name, st.Entries)
			}
		})
	}
}
