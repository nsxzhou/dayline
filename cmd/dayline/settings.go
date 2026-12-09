package main

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/library"
	"github.com/nsxzhou/dayline/internal/view"
	"github.com/nsxzhou/dayline/locales"
)

// OpenSettings 让主窗口打开（或聚焦）设置窗口。
func (v viewActions) OpenSettings() { openSettingsWindow() }

func (v viewActions) PickFolder(title, message string, done func(string, error)) {
	pickFolder(title, message, done)
}

func (v viewActions) Export(parent string, progress func(done, total int), done func(app.ExportResult, error)) func() {
	return exportLibrary(parent, progress, done)
}

// settingsActions 把设置窗口接到配置、导出与换库。
type settingsActions struct{}

func (settingsActions) SetLocale(tag string) error {
	mygo.App.SetLocale(tag)
	appCfg.Language = tag
	installMenu()
	if settingsWindow != nil {
		settingsWindow.SetTitle(locales.Settings())
	}
	return saveConfig()
}

func (settingsActions) SetTimeFormat(f view.TimeFormat) error {
	clockPrefs.Set(f)
	appCfg.TimeFormat = string(f)
	return saveConfig()
}

func (settingsActions) SetOpenAtLogin(open bool) error {
	return mygo.App.SetOpenAtLogin(open)
}

func (settingsActions) PickFolder(title, message string, done func(string, error)) {
	pickFolder(title, message, done)
}

func (settingsActions) Export(parent string, progress func(done, total int), done func(app.ExportResult, error)) func() {
	return exportLibrary(parent, progress, done)
}

func (settingsActions) ChangeLibrary(target string, progress func(copied, total int64), done func(view.LibraryChange, error)) func() {
	return changeLibrary(target, progress, done)
}

func pickFolder(title, message string, done func(string, error)) {
	go func() {
		var parent *mygo.Window
		if settingsWindow != nil {
			parent = settingsWindow
		} else {
			parent = mainWindow
		}
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: parent, Title: title, Message: message,
			Directory: true, Multiple: false,
		})
		path := ""
		if err == nil && len(paths) > 0 {
			path = paths[0]
		}
		postToMain(func() { done(path, err) })
	}()
}

func exportLibrary(parent string, progress func(done, total int), done func(app.ExportResult, error)) func() {
	if sess == nil {
		done(app.ExportResult{}, fmt.Errorf("dayline: 还没有打开库"))
		return func() {}
	}
	ctx, cancel := context.WithCancel(context.Background())
	report := progress
	if report != nil {
		report = func(done, total int) {
			postToMain(func() { progress(done, total) })
		}
	}
	sess.app.ExportAsyncWith(ctx, parent, report, func(res app.ExportResult, err error) {
		if err == nil {
			now := time.Now()
			appCfg.LastExportUnix = now.UnixMilli()
			_ = saveConfig()
			if sess != nil {
				if mainWindow != nil {
					mainWindow.Update(func() { sess.state.SetUnexportedDays(0) })
				} else {
					sess.state.SetUnexportedDays(0)
				}
			}
			if settingsState != nil {
				if settingsWindow != nil {
					settingsWindow.Update(func() { settingsState.SetExportDone(now, 0) })
				} else {
					settingsState.SetExportDone(now, 0)
				}
			}
		}
		done(res, err)
	})
	return cancel
}

func saveConfig() error {
	if cfgFile == "" {
		return nil
	}
	return appCfg.Save(cfgFile)
}

// openSettingsWindow 打开独立的设置窗口；再按 ⌘, 只聚焦已有窗口。
func openSettingsWindow() {
	if settingsWindow != nil {
		settingsWindow.Show()
		settingsWindow.Focus()
		return
	}
	lib := ""
	unexported := 0
	if sess != nil {
		lib = sess.app.Library().Root()
		unexported = sess.state.UnexportedDays
	}
	last := time.Time{}
	if appCfg.LastExportUnix > 0 {
		last = time.UnixMilli(appCfg.LastExportUnix)
	}
	settingsState = &view.SettingsState{
		Clock: clockPrefs, Library: lib, LastExport: last,
		UnexportedDays: unexported,
		OpenAtLogin:    mygo.App.OpenAtLogin(),
		Version:        mygo.App.Version(), Locale: appCfg.Language,
		Actions: settingsActions{},
	}
	settingsWindow = mygo.NewWindow(mygo.WindowOptions{
		Title: locales.Settings(), Width: 520, Height: 484,
		MinWidth: 520, MaxWidth: 520, MinHeight: 484, MaxHeight: 484,
		BackgroundColor: "light-dark(#F5F6F8, #121214)",
		DisableResize:   true,
		Content:         ui.View(settingsState.View),
	})
	settingsWindow.OnClosed(func() {
		settingsWindow = nil
		settingsState = nil
	})
}

// changeLibrary 实现空文件夹复制、已有库切换与其他文件拒绝三种结果。
func changeLibrary(target string, progress func(copied, total int64), done func(view.LibraryChange, error)) func() {
	if sess == nil {
		done(view.LibraryChange{}, fmt.Errorf("dayline: 还没有打开库"))
		return func() {}
	}
	if library.UnsafeLocation(target) {
		done(view.LibraryChange{}, app.ErrUnsafeLocation)
		return func() {}
	}
	state, err := library.InspectDir(target)
	if err != nil {
		done(view.LibraryChange{}, err)
		return func() {}
	}
	if state == library.DirUnknown {
		done(view.LibraryChange{}, app.ErrTargetNotEmpty)
		return func() {}
	}
	if state == library.DirLibrary {
		go func() {
			res, err := mygo.Dialog.Message(mygo.MessageOptions{
				Parent: settingsWindow, Type: mygo.MessageQuestion,
				Title: locales.OpenExistingLibrary(), Message: target,
				Buttons:       []string{locales.OpenLibrary(), locales.Cancel()},
				DefaultButton: 0, CancelButton: 1,
			})
			if err != nil || res.Button != 0 {
				postToMain(func() { done(view.LibraryChange{}, context.Canceled) })
				return
			}
			if err := app.ValidateLibrary(context.Background(), target); err != nil {
				postToMain(func() { done(view.LibraryChange{}, err) })
				return
			}
			postToMain(func() { switchLibrary(target, true, "", done) })
		}()
		return nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	oldRoot := sess.app.Library().Root()
	appRef := sess.app
	body := sess.state.Draft
	tags := sess.state.DraftTags()
	report := progress
	if report != nil {
		report = func(copied, total int64) {
			postToMain(func() { progress(copied, total) })
		}
	}
	go func() {
		_ = appRef.SaveDraftWithTags(ctx, body, tags)
		if err := appRef.CopyLibraryTo(ctx, target, report); err != nil {
			postToMain(func() { done(view.LibraryChange{}, err) })
			return
		}
		postToMain(func() { switchLibrary(target, false, oldRoot, done) })
	}()
	return cancel
}

// switchLibrary 打开目标库、换主窗口；失败时当前库保持不动。
func switchLibrary(target string, openedExisting bool, oldRoot string, done func(view.LibraryChange, error)) {
	if sess == nil {
		done(view.LibraryChange{}, fmt.Errorf("dayline: 还没有打开库"))
		return
	}
	oldCfg := appCfg
	oldSess := sess
	oldWin := mainWindow

	_ = oldSess.app.SaveDraftWithTags(context.Background(), oldSess.state.Draft, oldSess.state.DraftTags())

	next := appCfg
	next.Library = target
	appCfg = next
	if err := saveConfig(); err != nil {
		appCfg = oldCfg
		done(view.LibraryChange{}, err)
		return
	}
	newSess, err := openSession(context.Background(), next)
	if err != nil {
		appCfg = oldCfg
		_ = saveConfig()
		done(view.LibraryChange{}, err)
		return
	}
	newSess.state.Clock = clockPrefs
	wasVisible := oldWin != nil && oldWin.IsVisible()
	sess = newSess
	if wasVisible {
		mainWindow = newMainWindow(newSess)
	} else {
		mainWindow = nil
	}
	if settingsState != nil {
		lib := newSess.app.Library().Root()
		unexp := newSess.state.UnexportedDays
		var last time.Time
		if appCfg.LastExportUnix > 0 {
			last = time.UnixMilli(appCfg.LastExportUnix)
		}
		if settingsWindow != nil {
			settingsWindow.Update(func() {
				settingsState.SetLibraryInfo(lib, unexp, last)
			})
		} else {
			settingsState.SetLibraryInfo(lib, unexp, last)
		}
	}
	if edge != nil {
		edge.rebuild(newSess)
	}
	if oldWin != nil {
		oldWin.Close()
	}
	oldSess.app.Wait()
	_ = oldSess.store.Close()
	done(view.LibraryChange{OpenedExisting: openedExisting, OldRoot: oldRoot}, nil)
}

var _ view.SettingsActions = settingsActions{}
