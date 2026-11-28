package view

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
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

	ui.NewTester(s.RailView, EdgeRailW, EdgeRailH)
	ui.NewTester(s.PreviewView, EdgePreviewW, s.PreviewHeight())
	ui.NewTester(s.PanelView, EdgePanelW, 800)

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
	ui.NewTester(s.RailView, EdgeRailW, EdgeRailH)
	ui.NewTester(s.PreviewView, EdgePreviewW, s.PreviewHeight())
	ui.NewTester(s.PanelView, EdgePanelW, 800)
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
	var openedID string
	s.OnOpenPanel = func() { opens++ }
	s.OnPin = func() { pins++ }
	s.OnOpenMain = func() { mains++ }
	s.OnClosePanel = func() { closes++ }
	s.OnOpenEntry = func(_ model.Day, id string) { openedID = id }

	panel := ui.NewTester(s.PanelView, EdgePanelW, 800)
	if err := panel.Click("钉住面板"); err != nil {
		t.Fatal(err)
	}
	if err := panel.Click("在主窗口打开"); err != nil {
		t.Fatal(err)
	}
	if err := panel.Click("收起面板"); err != nil {
		t.Fatal(err)
	}
	rail := ui.NewTester(s.RailView, EdgeRailW, EdgeRailH)
	if err := rail.Click("Dayline 边缘书签"); err != nil {
		t.Fatal(err)
	}
	preview := ui.NewTester(s.PreviewView, EdgePreviewW, s.PreviewHeight())
	if err := preview.Click("共 2 条 · 点击展开"); err != nil {
		t.Fatal(err)
	}
	if err := preview.Click("边缘的一句"); err != nil {
		t.Fatal(err)
	}
	s.Entries = nil
	emptyPreview := ui.NewTester(s.PreviewView, EdgePreviewW, s.PreviewHeight())
	if err := emptyPreview.Click("Dayline 悬停预览"); err != nil {
		t.Fatal(err)
	}
	if opens != 3 || pins != 1 || mains != 1 || closes != 1 || openedID != "edge-1" {
		t.Errorf("回调 opens=%d pins=%d mains=%d closes=%d openedID=%q", opens, pins, mains, closes, openedID)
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

func TestPreviewShowsCompleteTodayEntriesAndActions(t *testing.T) {
	s, _ := edgeTestState(t)
	s.Entries = []app.EntryView{
		ev(t, "e1", at(t), "第一条第一行\n第一条第二行\n第一条第三行", []string{"dayline"}, 0),
		ev(t, "e2", at(t).Add(-time.Minute), "第二条记录", nil, 0),
		ev(t, "e3", at(t).Add(-2*time.Minute), "第三条记录", []string{"design"}, 0),
		ev(t, "e4", at(t).Add(-3*time.Minute), "第四条记录", nil, 1),
	}
	var measuredH int
	var openedPanel int
	var openedID string
	s.MaxPreviewHeight = 520
	s.OnPreviewHeight = func(h int) { measuredH = h }
	s.OnOpenPanel = func() { openedPanel++ }
	s.OnOpenEntry = func(_ model.Day, id string) { openedID = id }

	tt := ui.NewTester(s.PreviewView, EdgePreviewW, s.PreviewHeight())
	tt.Frame()
	for _, want := range []string{"第一条第一行", "第一条第二行", "第一条第三行", "第二条记录", "第三条记录", "第四条记录", "#dayline", "#design", "共 4 条 · 点击展开"} {
		if !tt.HasText(want) {
			t.Errorf("悬停预览应完整展示今日全部记录与多行内容，缺少 %q；现有文本 %q", want, tt.Texts())
		}
	}
	if tt.HasText("还有") {
		t.Errorf("完整展示不应再出现“还有 N 条”截断提示；现有文本 %q", tt.Texts())
	}
	if measuredH < int(previewEmptyH) || measuredH > 520 {
		t.Errorf("OnPreviewHeight 校准高度越界: %d", measuredH)
	}
	if err := tt.Click("第三条记录"); err != nil {
		t.Fatal(err)
	}
	if openedID != "e3" {
		t.Errorf("点击预览中的条目应打开对应主窗记录，got %q", openedID)
	}
	if err := tt.Click("共 4 条 · 点击展开"); err != nil {
		t.Fatal(err)
	}
	if openedPanel != 1 {
		t.Errorf("点击预览底栏应展开边缘面板，got %d", openedPanel)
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
