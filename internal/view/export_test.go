package view

import (
	"context"
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
)

func TestMoreMenuOpensSettings(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("更多"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("设置…"); err != nil {
		t.Fatal(err)
	}
	if fake.settingsOpened != 1 {
		t.Errorf("设置没有打开: %d", fake.settingsOpened)
	}

	tt.Key(ui.Cmd, ui.KeyComma)
	if fake.settingsOpened != 2 {
		t.Errorf("⌘, 没有打开设置: %d", fake.settingsOpened)
	}
}

func TestExportFromMoreMenu(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.onPick = func(title, message string, done func(string, error)) {
		done("/tmp/exports", nil)
	}
	fake.onExport = func(parent string, progress func(done, total int), done func(app.ExportResult, error)) func() {
		progress(1, 2)
		done(app.ExportResult{Dir: "/tmp/exports/Dayline Export", Days: 2, Entries: 5}, nil)
		return func() {}
	}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("更多"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("导出…"); err != nil {
		t.Fatal(err)
	}
	if len(fake.exportCalls) != 1 || fake.exportCalls[0] != "/tmp/exports" {
		t.Errorf("导出调用 = %v", fake.exportCalls)
	}
	if !tt.HasText("已导出 2 天、5 条记录") {
		t.Errorf("没有导出成功提示；现有文本 %q", tt.Texts())
	}
}

func TestExportCancel(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.onPick = func(title, message string, done func(string, error)) {
		done("/tmp/exports", nil)
	}
	var finished func(app.ExportResult, error)
	cancels := 0
	fake.onExport = func(parent string, progress func(done, total int), done func(app.ExportResult, error)) func() {
		progress(0, 3)
		finished = done
		return func() { cancels++ }
	}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("更多"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("导出…"); err != nil {
		t.Fatal(err)
	}
	if !s.sig().exportActive.Peek() || !tt.HasText("正在导出…") {
		t.Fatalf("没有导出进度层；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if cancels != 1 {
		t.Errorf("取消函数调用 = %d", cancels)
	}
	if !tt.HasText("正在取消…") {
		t.Errorf("没有取消中状态；现有文本 %q", tt.Texts())
	}
	finished(app.ExportResult{}, context.Canceled)
	tt.Frame()
	if s.sig().exportActive.Peek() {
		t.Errorf("取消完成后进度层还在")
	}
	if tt.HasText("导出失败") {
		t.Errorf("用户取消被显示成失败")
	}
}

func TestExportFailureToast(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	fake.onPick = func(title, message string, done func(string, error)) {
		done("/tmp/exports", nil)
	}
	fake.onExport = func(parent string, progress func(done, total int), done func(app.ExportResult, error)) func() {
		done(app.ExportResult{}, errors.New("disk"))
		return func() {}
	}
	s := newSearchState(t, fake, searchEntries(t))
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("更多"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("导出…"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("导出失败：目标文件夹不可写。没有生成任何文件。") {
		t.Errorf("没有导出失败提示；现有文本 %q", tt.Texts())
	}
}
