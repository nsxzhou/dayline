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

	previewH int

	railBounds       mygo.Rectangle
	railDown         bool
	railDragging     bool
	dragStartCursorX int
	dragStartCursorY int
	dragStartRailX   int
	dragStartRailY   int
	dragTicker       *time.Ticker

	pinned       bool
	panelOpen    bool
	suppressBlur bool
	railOver     bool
	previewOver  bool
	hoverTimer   *time.Timer
	hideTimer    *time.Timer

	closing     bool
	offDisplays func()
}

var edge *edgeShell

// startEdge 建立边缘外壳，并在启动时只显示书签。
func startEdge(sess *session) *edgeShell {
	e := &edgeShell{sess: sess}
	e.build()
	e.offDisplays = mygo.Screen.OnDisplaysChanged(func() {
		mygo.RunOnMain(e.place)
	})
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		quitting = true
		if e.offDisplays != nil {
			e.offDisplays()
			e.offDisplays = nil
		}
	})
	return e
}

// build 用当前 sess 建边缘状态与三个窗口。换库时重建。
func (e *edgeShell) build() {
	e.state = view.NewEdgeState(&e.sess.state)
	e.state.NativeChrome = true
	e.state.OnRailHover = e.setRailOver
	e.state.OnRailPress = e.setRailPressed
	e.state.OnPreviewHover = e.setPreviewOver
	e.state.OnOpenPanel = e.openPanel
	e.state.OnClosePanel = e.closePanel
	e.state.OnOpenMain = func() { e.closePanel(); e.showMain() }
	e.state.OnPin = e.togglePin
	e.state.OnOpenEntry = func(day model.Day, id string) {
		e.closePanel()
		e.showMainAt(day, id)
	}
	e.state.OnPreviewHeight = func(h int) {
		if h <= 0 || e.previewH == h {
			return
		}
		e.previewH = h
		e.place()
	}
	e.state.OnCaptured = func(ev app.EntryView) {
		e.previewH = 0
		e.syncMain(func() {
			e.sess.state.AcceptEntry(ev)
			e.sess.state.ConsumeDraft(ev.Entry.Body)
		})
		e.invalidateSurfaces()
	}
	e.sess.state.OnCaptured = func(ev app.EntryView) {
		e.previewH = 0
		e.syncEdge(func() {
			e.state.AcceptEntry(ev)
			e.state.ConsumeDraft(ev.Entry.Body)
		})
		e.invalidateSurfaces()
	}
	e.sess.state.OnEntryUpdated = func(ev app.EntryView) {
		e.previewH = 0
		e.syncEdge(func() {
			e.state.AcceptEntry(ev)
		})
		e.invalidateSurfaces()
	}
	e.sess.state.OnEntryDeleted = func(id string) {
		e.previewH = 0
		e.syncEdge(func() {
			e.state.RemoveEntry(id)
		})
		e.invalidateSurfaces()
	}
	e.sess.state.OnTagsChanged = func() {
		e.previewH = 0
		e.syncEdge(func() {
			e.state.SetTags(e.sess.state.Tags)
			e.state.SetDraftAndTags(e.sess.state.Draft, e.sess.state.ComposerTags)
		})
		e.reloadEdge()
		e.invalidateSurfaces()
	}

	// 书签关掉系统阴影：macOS 会给透明窗口的内容描一圈浅色 hairline，
	// 30×68 的小尺寸上它离底板约 2pt，读起来像另一层边框；圆角与细描边改由视图自绘。
	e.rail = mygo.NewWindow(mygo.WindowOptions{
		Panel: true, Hidden: true, Frameless: true, Transparent: true,
		Vibrancy:     mygo.VibrancyPopover,
		DisableResize: true, DisableMove: true, DisableMinimize: true,
		DisableMaximize: true, DisableFullScreen: true, DisableShadow: true,
		CornerRadius: view.EdgeRailRadius, Width: railW, Height: railH,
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
		Vibrancy:     mygo.VibrancyPopover,
		DisableResize: true, DisableMove: true, DisableMinimize: true,
		DisableMaximize: true, DisableFullScreen: true, DisableShadow: false,
		CornerRadius: 14, Width: previewW, Height: 178,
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
		Vibrancy:     mygo.VibrancySidebar,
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
	e.stopDrag()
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

// targetDisplay 返回边缘书签锚定的显示器；若上次停靠的外接屏已断开则回退主显示器。
func (e *edgeShell) targetDisplay() mygo.Display {
	if appCfg.EdgeDisplayID != 0 {
		for _, d := range mygo.Screen.Displays() {
			if d.ID == appCfg.EdgeDisplayID {
				return d
			}
		}
	}
	return mygo.Screen.PrimaryDisplay()
}

// workArea 返回边缘书签锚定显示器的工作区，不再随鼠标跨屏漂移。
func (e *edgeShell) workArea() mygo.Rectangle {
	return e.targetDisplay().WorkArea
}

const (
	edgeMargin  = 12
	railEdgeGap = 4
	railW       = view.EdgeRailW
	railH       = view.EdgeRailH
	previewW    = view.EdgePreviewW
	previewGap  = 10
	panelW      = view.EdgePanelW
	dragThresh  = 4
)

func (e *edgeShell) place() {
	if e.rail == nil {
		return
	}
	wa := e.workArea()
	side := appCfg.EdgeSide
	if side != "left" {
		side = "right"
	}
	if e.rail != nil {
		e.rail.Update(func() { e.state.SetRailSide(side) })
	} else {
		e.state.SetRailSide(side)
	}
	railX := wa.X + wa.Width - railW - railEdgeGap
	if side == "left" {
		railX = wa.X + railEdgeGap
	}
	minY := wa.Y + 24
	maxY := wa.Y + wa.Height - railH - 24
	if maxY < minY {
		maxY = minY
	}
	var railY int
	if appCfg.EdgeYRatio != nil {
		r := *appCfg.EdgeYRatio
		if r < 0 {
			r = 0
		} else if r > 1 {
			r = 1
		}
		railY = minY + int(r*float64(maxY-minY)+0.5)
	} else {
		railY = wa.Y + (wa.Height-railH)/3
		if railY < minY {
			railY = minY
		}
		if railY > maxY {
			railY = maxY
		}
	}
	e.railBounds = mygo.Rectangle{
		X: railX, Y: railY, Width: railW, Height: railH,
	}
	e.rail.SetBounds(e.railBounds)

	maxPreviewH := int(float64(wa.Height) * 0.65)
	if maxPreviewH > 560 {
		maxPreviewH = 560
	}
	if maxPreviewH < 260 {
		maxPreviewH = 260
	}
	e.state.MaxPreviewHeight = float32(maxPreviewH)
	previewH := e.previewH
	if previewH <= 0 {
		previewH = e.state.PreviewHeight()
	}
	if previewH > maxPreviewH {
		previewH = maxPreviewH
	}
	previewY := railY - (previewH-railH)/2
	if previewY < wa.Y+16 {
		previewY = wa.Y + 16
	}
	if previewY+previewH > wa.Y+wa.Height-16 {
		previewY = wa.Y + wa.Height - 16 - previewH
	}
	previewX := railX - previewGap - previewW
	if side == "left" {
		previewX = railX + railW + previewGap
	}
	e.preview.SetBounds(mygo.Rectangle{
		X: previewX, Y: previewY, Width: previewW, Height: previewH,
	})

	panelH := wa.Height - 32
	if panelH < 440 {
		panelH = 440
	}
	panelX := wa.X + wa.Width - panelW - edgeMargin
	if side == "left" {
		panelX = wa.X + edgeMargin
	}
	e.panel.SetBounds(mygo.Rectangle{
		X: panelX, Y: wa.Y + 16, Width: panelW, Height: panelH,
	})
}

func (e *edgeShell) syncEdge(fn func()) {
	if e.panel != nil {
		e.panel.Update(fn)
		return
	}
	fn()
}

func (e *edgeShell) syncMain(fn func()) {
	if mainWindow != nil {
		mainWindow.Update(fn)
		return
	}
	fn()
}

func (e *edgeShell) invalidateSurfaces() {
	for _, w := range []*mygo.Window{e.rail, e.preview, e.panel, mainWindow} {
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
	e.syncEdge(func() {
		e.state.SetPinned(e.pinned)
		e.state.FocusComposer()
	})
	e.place()
	e.panel.Show()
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
	e.syncEdge(func() {
		e.state.SetPinned(e.pinned)
	})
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
	}
}

func (e *edgeShell) setRailPressed(pressed bool) {
	if pressed {
		if e.railDown {
			return
		}
		e.railDown = true
		e.railDragging = false
		pt := mygo.Screen.CursorScreenPoint()
		e.dragStartCursorX = pt.X
		e.dragStartCursorY = pt.Y
		e.dragStartRailX = e.railBounds.X
		e.dragStartRailY = e.railBounds.Y
		e.stopDragTicker()
		ticker := time.NewTicker(16 * time.Millisecond)
		e.dragTicker = ticker
		go func() {
			for range ticker.C {
				mygo.RunOnMain(e.stepDrag)
			}
		}()
		return
	}
	if !e.railDown {
		return
	}
	e.railDown = false
	e.stopDragTicker()
	if !e.railDragging {
		return
	}
	e.railDragging = false
	if e.rail != nil {
		e.rail.Update(func() { e.state.SetRailDragging(false) })
	} else {
		e.state.SetRailDragging(false)
	}
	e.state.RailSuppressClick = true

	centerPt := mygo.Point{X: e.railBounds.X + railW/2, Y: e.railBounds.Y + railH/2}
	target := mygo.Screen.DisplayNearestPoint(centerPt)
	appCfg.EdgeDisplayID = target.ID
	wa := target.WorkArea
	centerX := centerPt.X
	if centerX-wa.X < (wa.X+wa.Width)-centerX {
		appCfg.EdgeSide = "left"
	} else {
		appCfg.EdgeSide = "right"
	}
	minY := wa.Y + 24
	maxY := wa.Y + wa.Height - railH - 24
	y := e.railBounds.Y
	if y < minY {
		y = minY
	}
	if y > maxY {
		y = maxY
	}
	ratio := 0.0
	if maxY > minY {
		ratio = float64(y-minY) / float64(maxY-minY)
	}
	appCfg.EdgeYRatio = &ratio
	_ = saveConfig()
	e.place()
	if e.rail != nil {
		e.rail.Update(func() {})
	}
}

func (e *edgeShell) stepDrag() {
	if !e.railDown || e.rail == nil {
		return
	}
	pt := mygo.Screen.CursorScreenPoint()
	dx := pt.X - e.dragStartCursorX
	dy := pt.Y - e.dragStartCursorY
	if !e.railDragging {
		if dx <= dragThresh && dx >= -dragThresh && dy <= dragThresh && dy >= -dragThresh {
			return
		}
		e.railDragging = true
		if e.rail != nil {
			e.rail.Update(func() { e.state.SetRailDragging(true) })
		} else {
			e.state.SetRailDragging(true)
		}
		if e.hoverTimer != nil {
			e.hoverTimer.Stop()
		}
		e.hidePreviewNow()
	}
	wa := e.workArea()
	nx := e.dragStartRailX + dx
	ny := e.dragStartRailY + dy
	if nx < wa.X {
		nx = wa.X
	}
	if nx > wa.X+wa.Width-railW {
		nx = wa.X + wa.Width - railW
	}
	if ny < wa.Y+16 {
		ny = wa.Y + 16
	}
	if ny > wa.Y+wa.Height-railH-16 {
		ny = wa.Y + wa.Height - railH - 16
	}
	e.railBounds = mygo.Rectangle{X: nx, Y: ny, Width: railW, Height: railH}
	e.rail.SetBounds(e.railBounds)
}

func (e *edgeShell) stopDragTicker() {
	if e.dragTicker != nil {
		e.dragTicker.Stop()
		e.dragTicker = nil
	}
}

func (e *edgeShell) stopDrag() {
	e.railDown = false
	e.railDragging = false
	e.stopDragTicker()
	if e.state != nil {
		if e.rail != nil {
			e.rail.Update(func() { e.state.SetRailDragging(false) })
		} else {
			e.state.SetRailDragging(false)
		}
	}
}

func (e *edgeShell) setRailOver(over bool) {
	if e.railDragging {
		return
	}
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
	if e.railDragging || e.railDown || e.preview.IsVisible() {
		return
	}
	e.hoverTimer = time.AfterFunc(150*time.Millisecond, func() {
		mygo.RunOnMain(func() {
			if e.railDragging || e.railDown || (!e.railOver && !e.previewOver) {
				return
			}
			if e.panelOpen {
				return
			}
			e.previewH = 0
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
			e.syncEdge(func() {
				e.state.SetDraftAndTags(draft.Body, view.TagsFromNames(draft.Tags))
			})
		})
	}()
	e.sess.app.FirstPageAsync(context.Background(), func(page app.TimelinePage, err error) {
		if err != nil {
			return
		}
		e.syncEdge(func() {
			e.state.Reload(page)
		})
		if e.preview != nil {
			e.preview.Update(func() {})
		}
	})
}

// reloadMain 在打开或切回主窗口时静默拉取最新一页；若主窗口正在编辑、搜索、看回收站或历史日期则跳过。
func (e *edgeShell) reloadMain() {
	if !e.sess.state.CanAutoReload() {
		return
	}
	e.sess.app.FirstPageAsync(context.Background(), func(page app.TimelinePage, err error) {
		if err != nil {
			return
		}
		e.syncMain(func() {
			e.sess.state.ReloadMain(page)
		})
	})
}

func (e *edgeShell) showMain() {
	if mainWindow == nil {
		mainWindow = newMainWindow(e.sess)
	}
	mainWindow.Show()
	mainWindow.Focus()
	e.reloadMain()
}

func (e *edgeShell) showMainAt(day model.Day, id string) {
	go func() {
		page, err := e.sess.app.Timeline(context.Background(), day, nil, app.TimelinePageSize)
		if err != nil {
			return
		}
		postToMain(func() {
			e.showMain()
			e.syncMain(func() {
				e.sess.state.ShowEntry(page, id)
			})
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
