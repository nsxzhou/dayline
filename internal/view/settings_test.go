package view

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
)

type fakeSettings struct {
	localeCalls []string
	formatCalls []TimeFormat
	loginCalls  []bool
	loginErr    error
	pickPath    string
	pickErr     error
	exportErr   error
	exportRes   app.ExportResult
	changeRes   LibraryChange
	changeErr   error
	changeDefer bool
	changeDone  func(LibraryChange, error)
	cancelCalls int
	pickTitle   string
	pickMessage string
}

func (f *fakeSettings) SetLocale(tag string) error {
	f.localeCalls = append(f.localeCalls, tag)
	return nil
}

func (f *fakeSettings) SetTimeFormat(t TimeFormat) error {
	f.formatCalls = append(f.formatCalls, t)
	return nil
}

func (f *fakeSettings) SetOpenAtLogin(open bool) error {
	f.loginCalls = append(f.loginCalls, open)
	return f.loginErr
}

func (f *fakeSettings) PickFolder(title, message string, done func(string, error)) {
	f.pickTitle, f.pickMessage = title, message
	done(f.pickPath, f.pickErr)
}

func (f *fakeSettings) Export(parent string, progress func(done, total int), done func(app.ExportResult, error)) func() {
	progress(1, 2)
	done(f.exportRes, f.exportErr)
	return func() {}
}

func (f *fakeSettings) ChangeLibrary(target string, progress func(copied, total int64), done func(LibraryChange, error)) func() {
	progress(10, 10)
	if f.changeDefer {
		f.changeDone = done
		return func() { f.cancelCalls++ }
	}
	done(f.changeRes, f.changeErr)
	return func() {}
}

func settingsStateFor(fake *fakeSettings) *SettingsState {
	return &SettingsState{
		Clock:   &ClockPrefs{Format: TimeFormat24},
		Library: "/Users/me/Documents/Dayline",
		Version: "0.1.0",
		Actions: fake,
	}
}

func TestSettingsShowsSections(t *testing.T) {
	fake := &fakeSettings{}
	s := settingsStateFor(fake)
	tt := ui.NewTester(s.View, 520, 476)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	for _, want := range []string{"通用", "库", "导出", "关于", "语言", "时间格式",
		"/Users/me/Documents/Dayline", "从未导出", "版本", "0.1.0"} {
		if !tt.HasText(want) {
			t.Errorf("设置里缺少 %q；现有文本 %q", want, tt.Texts())
		}
	}
}

func TestSettingsLanguageAndTime(t *testing.T) {
	fake := &fakeSettings{}
	s := settingsStateFor(fake)
	tt := ui.NewTester(s.View, 520, 560)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	if err := tt.Click("English"); err != nil {
		t.Fatal(err)
	}
	if len(fake.localeCalls) != 1 || fake.localeCalls[0] != "en" {
		t.Errorf("语言调用 = %v", fake.localeCalls)
	}
	if err := tt.Click("12 小时"); err != nil {
		t.Fatal(err)
	}
	if len(fake.formatCalls) != 1 || fake.formatCalls[0] != TimeFormat12 {
		t.Errorf("时间格式调用 = %v", fake.formatCalls)
	}
	if s.Clock.Format != TimeFormat12 {
		t.Errorf("共享时钟没有更新: %v", s.Clock.Format)
	}
}

func TestSettingsExport(t *testing.T) {
	fake := &fakeSettings{
		pickPath:  "/tmp/exports",
		exportRes: app.ExportResult{Days: 2, Entries: 5},
	}
	s := settingsStateFor(fake)
	tt := ui.NewTester(s.View, 520, 560)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	if err := tt.Click("导出…"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("已导出 2 天、5 条记录") {
		t.Errorf("没有导出成功提示；现有文本 %q", tt.Texts())
	}
	if s.LastExport.IsZero() {
		t.Errorf("上次导出时间没有更新")
	}
	if fake.pickMessage == "" {
		t.Errorf("选择文件夹时没有说明会替换 Dayline Export/")
	}
}

func TestSettingsCopyLibrary(t *testing.T) {
	fake := &fakeSettings{
		pickPath:  "/tmp/newlib",
		changeRes: LibraryChange{OldRoot: "/old/lib"},
	}
	s := settingsStateFor(fake)
	tt := ui.NewTester(s.View, 520, 560)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	if err := tt.Click("更改…"); err != nil {
		t.Fatal(err)
	}
	if s.Library != "/tmp/newlib" {
		t.Errorf("库位置 = %q", s.Library)
	}
	if !tt.HasText("旧库保留在：/old/lib") {
		t.Errorf("没有旧库提示；现有文本 %q", tt.Texts())
	}
}

func TestSettingsLibraryErrors(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{app.ErrUnsafeLocation, "这个位置会损坏数据库，请选择本地磁盘上的文件夹。"},
		{app.ErrTargetNotEmpty, "这个文件夹里有 Dayline 不认识的文件。"},
		{errors.New("copy failed"), "无法复制库。当前库未改变。"},
	}
	for _, c := range cases {
		fake := &fakeSettings{pickPath: "/tmp/bad", changeErr: c.err}
		s := settingsStateFor(fake)
		tt := ui.NewTester(s.View, 520, 560)
		defer assertCleanSignals(t, tt)
		tt.Frame()
		if err := tt.Click("更改…"); err != nil {
			t.Fatal(err)
		}
		if !tt.HasText(c.want) {
			t.Errorf("%v：缺少 %q；现有文本 %q", c.err, c.want, tt.Texts())
		}
	}
}

func TestSettingsExportFailure(t *testing.T) {
	fake := &fakeSettings{pickPath: "/tmp/exports", exportErr: errors.New("disk")}
	s := settingsStateFor(fake)
	tt := ui.NewTester(s.View, 520, 560)
	defer assertCleanSignals(t, tt)
	tt.Frame()
	if err := tt.Click("导出…"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("导出失败：目标文件夹不可写。没有生成任何文件。") {
		t.Errorf("没有导出失败提示；现有文本 %q", tt.Texts())
	}
}

func TestSettingsEnglish(t *testing.T) {
	fake := &fakeSettings{}
	s := settingsStateFor(fake)
	tt := ui.NewTester(s.View, 520, 476)
	defer assertCleanSignals(t, tt)
	tt.SetLocale("en")
	tt.Frame()
	for _, want := range []string{"General", "Library", "Export", "About", "Language", "Time Format", "Version", "0.1.0"} {
		if !tt.HasText(want) {
			t.Errorf("英文设置缺少 %q；现有文本 %q", want, tt.Texts())
		}
	}
}

func TestSettingsLastExport(t *testing.T) {
	fake := &fakeSettings{}
	s := settingsStateFor(fake)
	s.LastExport = time.Date(2026, 11, 20, 14, 32, 0, 0, time.Local)
	tt := ui.NewTester(s.View, 520, 560)
	defer assertCleanSignals(t, tt)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if tt.HasText("从未导出") {
		t.Errorf("有导出时间却显示从未导出")
	}
	if !tt.HasText("2026") || !tt.HasText("11月") {
		t.Errorf("上次导出格式不对；现有文本 %q", tt.Texts())
	}
}

func TestSettingsCopyCancel(t *testing.T) {
	fake := &fakeSettings{pickPath: "/tmp/newlib", changeDefer: true}
	s := settingsStateFor(fake)
	tt := ui.NewTester(s.View, 520, 560)
	defer assertCleanSignals(t, tt)
	tt.Frame()
	if err := tt.Click("更改…"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	if fake.cancelCalls != 1 {
		t.Errorf("取消调用 = %d", fake.cancelCalls)
	}
	fake.changeDone(LibraryChange{}, context.Canceled)
	tt.Frame()
	if s.sig().busy.Peek() != "" || s.sig().err.Peek() != "" {
		t.Errorf("取消后 busy=%q err=%q", s.sig().busy.Peek(), s.sig().err.Peek())
	}
}

func TestSettingsOpenAtLoginAndUnexportedHint(t *testing.T) {
	fake := &fakeSettings{
		pickPath:  "/tmp/exports",
		exportRes: app.ExportResult{Days: 1, Entries: 2},
	}
	s := settingsStateFor(fake)
	s.UnexportedDays = 3
	tt := ui.NewTester(s.View, 520, 560)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	if !tt.HasText("已有 3 天的新增或修改未导出") {
		t.Fatalf("缺少未导出增量提示；现有文本 %q", tt.Texts())
	}
	sw, ok := tt.AccessByRole(ui.RoleSwitch, "登录时打开 Dayline")
	if !ok {
		t.Fatalf("找不到开机自启开关；AccessAll=%+v", tt.AccessAll())
	}
	tt.ClickAt(ui.Point{X: sw.Bounds.X + sw.Bounds.W/2, Y: sw.Bounds.Y + sw.Bounds.H/2})
	if len(fake.loginCalls) != 1 || !fake.loginCalls[0] || !s.OpenAtLogin {
		t.Fatalf("开机自启回调 = %v, state=%v", fake.loginCalls, s.OpenAtLogin)
	}
	if err := tt.Click("导出…"); err != nil {
		t.Fatal(err)
	}
	if s.UnexportedDays != 0 || tt.HasText("未导出") {
		t.Errorf("导出成功后应清零未导出提示；UnexportedDays=%d texts=%q", s.UnexportedDays, tt.Texts())
	}
}
