package main

import (
	"context"
	"log"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
	"github.com/nsxzhou/dayline/internal/view"
)

// edgeShell 管理右缘书签、悬停预览与 340px 面板三个 Panel 窗口。
//
// rail/preview 用 ShowInactive，不拿键盘；panel 用 Show 拿键盘，但不激活 app。
// 能力与取舍见 docs/adr/0009-edge-panel-second-host.md。
type edgeShell struct {
	sess  *session
	state *view.State

	rail    *mygo.Window
	preview *mygo.Window
	panel   *mygo.Window

	pinned       bool
	panelOpen    bool
	suppressBlur bool
	railOver     bool
	previewOver bool
	hoverTimer  *time.Timer
	hideTimer   *time.Timer

	closing   bool
	startedAt time.Time
}

var edge *edgeShell

// startEdge 建立边缘外壳，并在启动时只显示书签。
func startEdge(sess *session) *edgeShell {
	e := &edgeShell{sess: sess, startedAt: time.Now()}
	e.build()
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { quitting = true })
	mygo.App.OnActivate(func(visible bool) {
		// 启动时 app 自己会被激活一次；别把这当成「点 Dock」。
		if time.Since(e.startedAt) < 1500*time.Millisecond {
			return
		}
		if mainWindow == nil || !mainWindow.IsVisible() {
			e.showMain()
		}
	})
	return e
}

// build 用当前 sess 建边缘状态与三个窗口。换库时重建。
func (e *edgeShell) build() {
	e.state = view.NewEdgeState(&e.sess.state)
	e.state.NativeChrome = true
	e.state.OnRailHover = e.setRailOver
	e.state.OnPreviewHover = e.setPreviewOver
	e.state.OnOpenPanel = e.openPanel
	e.state.OnClosePanel = e.closePanel
	e.state.OnOpenMain = func() { e.closePanel(); e.showMain() }
	e.state.OnPin = e.togglePin
	e.state.OnOpenEntry = func(day model.Day, id string) {
		e.closePanel()
		e.showMainAt(day, id)
	}
	e.state.OnCaptured = func(ev app.EntryView) {
		e.sess.state.AcceptEntry(ev)
		e.sess.state.ConsumeDraft(ev.Entry.Body)
		e.invalidateSurfaces()
	}
	e.sess.state.OnCaptured = func(ev app.EntryView) {
		e.state.AcceptEntry(ev)
		e.state.ConsumeDraft(ev.Entry.Body)
		e.invalidateSurfaces()
	}

	e.rail = mygo.NewWindow(mygo.WindowOptions{
		Panel: true, Hidden: true, Frameless: true, Transparent: true,
		DisableResize: true, DisableMove: true, DisableMinimize: true,
		DisableMaximize: true, DisableFullScreen: true, DisableShadow: false,
		CornerRadius: 18, Width: 36, Height: 124,
		Content: ui.View(e.state.RailView),
	})
	e.rail.OnClose(func(ev *mygo.CloseEvent) {
		if e.closing || quitting {
			return
		}
		ev.PreventDefault()
		e.rail.Hide()
	})

	e.preview = mygo.NewWindow(mygo.WindowOptions{
		Panel: true, Hidden: true, Frameless: true, Transparent: true,
		DisableResize: true, DisableMove: true, DisableMinimize: true,
		DisableMaximize: true, DisableFullScreen: true, DisableShadow: false,
		CornerRadius: 14, Width: 300, Height: 178,
		Content: ui.View(e.state.PreviewView),
	})
	e.preview.OnClose(func(ev *mygo.CloseEvent) {
		if e.closing || quitting {
			return
		}
		ev.PreventDefault()
		e.preview.Hide()
	})

	e.panel = mygo.NewWindow(mygo.WindowOptions{
		Panel: true, Hidden: true, Frameless: true, Transparent: true,
		DisableResize: true, DisableMove: true, DisableMinimize: true,
		DisableMaximize: true, DisableFullScreen: true, DisableShadow: false,
		CornerRadius: 16, Width: 340, Height: 800,
		Content: ui.View(e.state.PanelView),
	})
	e.panel.OnClose(func(ev *mygo.CloseEvent) {
		if e.closing || quitting {
			return
		}
		ev.PreventDefault()
		e.closePanel()
	})
	e.panel.OnBlur(func() {
		if e.pinned || e.suppressBlur {
			return
		}
		e.closePanel()
	})

	e.place()
	e.rail.ShowInactive()
	// 启动时 app 会被激活；书签不该留住键盘。
	e.rail.Blur()
}

// rebuild 换库后重生边缘窗口；托盘与快捷键不动。
func (e *edgeShell) rebuild(sess *session) {
	e.closePanel()
	e.closeWindows()
	e.sess = sess
	e.build()
	e.invalidateSurfaces()
}

func (e *edgeShell) closeWindows() {
	e.closing = true
	if e.rail != nil {
		e.rail.Close()
	}
	if e.preview != nil {
		e.preview.Close()
	}
	if e.panel != nil {
		e.panel.Close()
	}
	e.rail, e.preview, e.panel = nil, nil, nil
	e.closing = false
}

// workArea 返回指针所在屏幕的工作区；手册与多屏走查见 ADR-0009。
func (e *edgeShell) workArea() mygo.Rectangle {
	d := mygo.Screen.DisplayNearestPoint(mygo.Screen.CursorScreenPoint())
	return d.WorkArea
}

func (e *edgeShell) place() {
	if e.rail == nil {
		return
	}
	wa := e.workArea()
	const (
		edgeMargin = 12
		railW      = 36
		railH      = 124
		previewW   = 300
		previewGap = 10
		panelW     = 340
	)
	railX := wa.X + wa.Width - railW - edgeMargin
	railY := wa.Y + (wa.Height-railH)/3
	if railY < wa.Y+24 {
		railY = wa.Y + 24
	}
	e.rail.SetBounds(mygo.Rectangle{
		X: railX, Y: railY, Width: railW, Height: railH,
	})

	previewH := e.state.PreviewHeight()
	previewY := railY - (previewH-railH)/2
	if previewY < wa.Y+16 {
		previewY = wa.Y + 16
	}
	if previewY+previewH > wa.Y+wa.Height-16 {
		previewY = wa.Y + wa.Height - 16 - previewH
	}
	e.preview.SetBounds(mygo.Rectangle{
		X: railX - previewGap - previewW, Y: previewY, Width: previewW, Height: previewH,
	})

	panelH := wa.Height - 32
	if panelH < 440 {
		panelH = 440
	}
	e.panel.SetBounds(mygo.Rectangle{
		X: wa.X + wa.Width - panelW - edgeMargin, Y: wa.Y + 16, Width: panelW, Height: panelH,
	})
}

func (e *edgeShell) invalidateSurfaces() {
	for _, w := range []*mygo.Window{e.rail, e.preview, e.panel} {
		if w != nil {
			w.Update(func() {})
		}
	}
}

func (e *edgeShell) openPanel() {
	if e.panelOpen {
		e.panel.Show()
		e.panel.Focus()
		return
	}
	e.hidePreviewNow()
	e.rail.Hide()
	e.reloadEdge()
	e.state.Pinned = e.pinned
	e.state.FocusComposer()
	e.place()
	e.panel.Show()
	e.panel.Update(func() {})
	e.panelOpen = true
}

func (e *edgeShell) closePanel() {
	if !e.panelOpen {
		return
	}
	e.panel.Hide()
	e.panelOpen = false
	e.hidePreviewNow()
	e.invalidateSurfaces()
	e.place()
	e.rail.ShowInactive()
	// 启动时 app 会被激活；书签不该留住键盘。
	e.rail.Blur()
}

func (e *edgeShell) togglePanel() {
	if e.panelOpen {
		e.closePanel()
		return
	}
	e.openPanel()
}

func (e *edgeShell) togglePin() {
	e.pinned = !e.pinned
	e.state.Pinned = e.pinned
	if e.panel != nil {
		e.panel.Update(func() {})
	}
}

// beginModal 在边缘面板唤起系统文件选择器前暂停失焦自动收起，避免面板随系统弹窗抢焦点而消失。
func (e *edgeShell) beginModal() {
	e.suppressBlur = true
}

func (e *edgeShell) endModal(refocus bool) {
	e.suppressBlur = false
	if refocus && e.panelOpen && e.panel != nil {
		e.panel.Show()
		e.panel.Focus()
		e.panel.Update(func() {})
	}
}

func (e *edgeShell) setRailOver(over bool) {
	if e.railOver == over {
		return
	}
	e.railOver = over
	if over {
		e.schedulePreview()
		return
	}
	e.scheduleHidePreview()
}

func (e *edgeShell) setPreviewOver(over bool) {
	if e.previewOver == over {
		return
	}
	e.previewOver = over
	if over {
		e.cancelHide()
		return
	}
	e.scheduleHidePreview()
}

func (e *edgeShell) schedulePreview() {
	if e.hoverTimer != nil {
		e.hoverTimer.Stop()
	}
	if e.preview.IsVisible() {
		return
	}
	e.hoverTimer = time.AfterFunc(150*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			if !e.railOver && !e.previewOver {
				return
			}
			if e.panelOpen {
				return
			}
			e.place()
			e.preview.ShowInactive()
			e.preview.Blur()
		})
	})
}

func (e *edgeShell) scheduleHidePreview() {
	if e.railOver || e.previewOver {
		return
	}
	if e.hideTimer != nil {
		e.hideTimer.Stop()
	}
	e.hideTimer = time.AfterFunc(220*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			if e.railOver || e.previewOver || e.panelOpen {
				return
			}
			e.preview.Hide()
		})
	})
}

func (e *edgeShell) cancelHide() {
	if e.hideTimer != nil {
		e.hideTimer.Stop()
	}
}

func (e *edgeShell) hidePreviewNow() {
	e.cancelHide()
	e.railOver = false
	e.previewOver = false
	if e.preview != nil {
		e.preview.Hide()
	}
}

// reloadEdge 在面板打开时取最新一页；主窗口里的编辑/删除不必实时同步。
func (e *edgeShell) reloadEdge() {
	go func() {
		draft, err := e.sess.app.DraftState(context.Background())
		if err != nil {
			return
		}
		postToMain(func() {
			e.state.Draft = draft.Body
			e.state.ComposerTags = view.TagsFromNames(draft.Tags)
			if e.panel != nil {
				e.panel.Update(func() {})
			}
		})
	}()
	e.sess.app.FirstPageAsync(context.Background(), func(page app.TimelinePage, err error) {
		if err != nil {
			return
		}
		e.state.Reload(page)
		if e.panel != nil {
			e.panel.Update(func() {})
		}
	})
}

func (e *edgeShell) showMain() {
	if mainWindow == nil {
		mainWindow = newMainWindow(e.sess)
	}
	mainWindow.Show()
	mainWindow.Focus()
}

func (e *edgeShell) showMainAt(day model.Day, id string) {
	go func() {
		page, err := e.sess.app.Timeline(context.Background(), day, nil, app.TimelinePageSize)
		if err != nil {
			return
		}
		postToMain(func() {
			e.sess.state.Entries = page.Entries
			e.sess.state.Next = page.Next
			e.sess.state.PendingScroll = id
			e.showMain()
			if mainWindow != nil {
				mainWindow.Update(func() {})
			}
		})
	}()
}

// StartEdgeTray 建立托盘菜单与 ⌥D；在 WhenReady 里调用一次。
func (e *edgeShell) startTray() {
	hotkeyOK := true
	if err := mygo.GlobalShortcut.Register("Alt+D", e.togglePanel); err != nil {
		hotkeyOK = false
		log.Printf("dayline: ⌥D 被占用: %v", err)
	}
	openLabel := "打开面板"
	if hotkeyOK {
		openLabel += "　⌥D"
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: openLabel, Click: func(*mygo.MenuItem, *mygo.Window) { e.togglePanel() }},
		{Label: "打开主窗口", Click: func(*mygo.MenuItem, *mygo.Window) { e.showMain() }},
		mygo.Separator(),
		{Label: "设置…", Click: func(*mygo.MenuItem, *mygo.Window) { openSettingsWindow() }},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	if _, err := mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(), IconIsTemplate: true, ToolTip: "Dayline", Menu: menu}); err != nil {
		log.Printf("dayline: 托盘: %v", err)
	}
}
