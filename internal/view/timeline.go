// Package view 是 MyGo 的视图函数：状态进、界面出。
//
// 视图不做 IO、不开 goroutine、不持有跨帧的可变引用；所有数据由用例层
// 预先取好。列表一律用 ui.List 虚拟化，按天分组的标题用 ui.List.Header。
package view

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

// ThemeMode 选择浅色、深色，或跟随系统。
type ThemeMode int

const (
	ThemeAuto ThemeMode = iota
	ThemeLight
	ThemeDark
)

// draftDelay 是草稿静默写入前的防抖停顿。
const draftDelay = 500 * time.Millisecond

// 正文的行高、折叠阈值与长正文预渲染截取上限。
const (
	bodyFontSize   = sizeBody
	bodyLineHeight = lineBody
	bodyLineH      = bodyFontSize * bodyLineHeight
	overflowLines  = 12
	collapsedLines = 6
	longBodyRunes  = 5000
	longPrefixMax  = 1200
)

// Actions 是视图发起用例的入口，由 cmd/dayline 接到 app。
//
// 回调由 app 保证回到 UI 线程；视图只在回调里改状态。
type Actions interface {
	Capture(body string, tags []string, staged []app.Staged, done func(app.EntryView, error))
	SaveDraft(body string, tags []string, done func(error))
	ToggleTask(id string, line int, checked bool, done func(app.EntryView, error))
	Edit(id, body string, tags []string, add []app.Staged, remove []string, done func(app.EntryView, error))
	Copy(id string, done func(app.CopyResult, error))
	Delete(id string, done func(error))
	Restore(id string, done func(error))
	More(after app.TimelineCursor, done func(app.TimelinePage, error))
	FirstPage(done func(app.TimelinePage, error))
	TimelineUpto(upto model.Day, done func(app.TimelinePage, error))
	Days(done func([]model.Day, error))

	// 搜索与标签管理。
	Search(query, tagKey string, after *app.TimelineCursor, done func(app.SearchPage, error))
	TagUsages(done func([]model.TagUsage, error))
	AllTagUsages(done func([]app.TagOverview, error))
	RenameTag(id int64, newName, confirmTitle, confirmFmt, confirmBtn, cancelBtn string, done func(app.TagRenameResult, bool, error))
	MergeTag(fromID, toID int64, title, message, confirmBtn, cancelBtn string, done func(model.Tag, bool, error))
	DeleteTag(id int64, title, message, confirmBtn, cancelBtn string, done func(bool, error))
	CleanUnusedTags(done func(int, error))

	// 回收站：读列表、彻底删除单条与清理旧条目（对话框在装配层）。
	Trash(done func([]app.EntryView, error))
	Purge(id, title, message, confirm, cancel string, done func(bool, error))
	PurgeOld(before time.Time, title, message, confirm, cancel string, done func(int, error))

	// 设置与导出。
	OpenSettings()
	PickFolder(title, message string, done func(string, error))
	Export(parent string, progress func(done, total int), done func(app.ExportResult, error)) func()
	UnexportedDays(done func(int, error))

	// 附件：先落盘（Stage），再解码缩略图，最后按路径交给系统打开。
	Stage(files []string, done func([]app.Staged, error))
	PickFiles(done func([]string))
	Thumb(att model.Attachment, maxEdge int, done func(ImageResult))
	Exists(att model.Attachment, done func(bool))
	AttachmentPath(att model.Attachment) (string, error)
}

// State 是主窗口或边缘宿主的全部界面状态。
type State struct {
	Entries []app.EntryView // 已按 day 倒序、组内时间倒序排好
	Next    *app.TimelineCursor
	Draft   string
	// ComposerTags 是尚未提交的标签；Tags 是补全用的已有标签。
	ComposerTags []model.TagKey
	Tags         []model.Tag
	Now          time.Time
	Theme        ThemeMode
	Lang         Lang
	// Live 让主窗口跟随真实时间；测试里保持 false，用 Now 固定"今天"。
	Live    bool
	Actions Actions

	// Host 说明这棵视图画在主窗口还是边缘面板；面板只读 + 速记。
	Host             Host
	NativeChrome     bool // 真实 macOS Panel 已带系统圆角边框与阴影时，视图不再叠加第二层圆角描边
	MaxPreviewHeight float32
	OnPreviewHeight  func(int)

	// 面板的钉住状态与外壳回调；由 cmd/dayline 的 edgeShell 接上。
	Pinned            bool
	RailSide          string // "left" 或 "right"（默认 "right"），决定贴边书签耳的平边与圆角方向
	RailDragging      bool
	RailSuppressClick bool
	OnRailHover       func(bool)
	OnRailPress       func(bool)
	OnOpenPanel       func()
	OnOpenMain        func()
	OnPin             func()
	OnClosePanel      func()
	OnOpenEntry       func(day model.Day, id string)
	OnPreviewHover    func(bool)
	OnCaptured        func(app.EntryView)
	OnEntryUpdated    func(app.EntryView)
	OnEntryDeleted    func(id string)
	OnTagsChanged     func()
	OnExported        func(time.Time)

	// UnexportedDays 记录自上次导出后有新增或修改的未导出天数。
	UnexportedDays int

	// PendingScroll 是下一次渲染要定位并选中的条目 id。
	PendingScroll string
	draftTouched  time.Time
	uiLang        Lang

	// Clock 是主窗口与设置窗口共享的时间格式。
	Clock *ClockPrefs

	pendingMenu MenuAction
	signals     *stateSignals
	listEl      *ui.ListElement[row, string]
}

// MenuAction 表示由原生菜单栏排队或直接触发的动作。
type MenuAction uint8

const (
	MenuNone MenuAction = iota
	MenuSearch
	MenuCalendar
	MenuFilter
	MenuTrash
	MenuExport
)

func (s *State) runMenuAction(a MenuAction) {
	sig := s.sig()
	switch a {
	case MenuSearch:
		if sig.trashActive.Peek() {
			s.exitTrash()
		}
		sig.calendarOpen.Set(false)
		s.openSearch()
	case MenuCalendar:
		if sig.trashActive.Peek() {
			s.exitTrash()
		}
		s.openCalendar("")
	case MenuFilter:
		if sig.trashActive.Peek() {
			s.exitTrash()
		}
		s.openFilter()
	case MenuTrash:
		s.enterTrash()
	case MenuExport:
		s.chooseExport()
	}
}

type undoState struct {
	ev app.EntryView
}

type rowKind uint8

const (
	rowHeader rowKind = iota
	rowSearchHeader
	rowTrashHeader
	rowComposer
	rowEmptyToday
	rowNoResults
	rowTrashEmpty
	rowEntry
	rowTrashEntry
	rowLoading
	rowSearchStatus
	rowJumpBanner
	rowBottomSpacer
)

type row struct {
	kind        rowKind
	day         model.Day
	entry       app.EntryView
	hasSpine    bool
	spineTop    bool
	spineBottom bool
}

func (r row) key() string {
	switch r.kind {
	case rowHeader:
		return "day:" + string(r.day)
	case rowSearchHeader:
		return "sday:" + string(r.day)
	case rowTrashHeader:
		return "tday:" + string(r.day)
	case rowComposer:
		return "composer"
	case rowEmptyToday:
		return "empty:" + string(r.day)
	case rowNoResults:
		return "search-empty"
	case rowTrashEmpty:
		return "trash-empty"
	case rowLoading:
		return "loading-more"
	case rowSearchStatus:
		return "search-status"
	case rowJumpBanner:
		return "jump:" + string(r.day)
	case rowBottomSpacer:
		return "bottom-spacer"
	case rowTrashEntry:
		return "trash:" + r.entry.Entry.ID
	default:
		return "entry:" + r.entry.Entry.ID
	}
}

// annotateSpine 为同一天有 2 条及以上记录的条目打上动态微脊线标记；
// 单条或空态不画竖线，保持完全留白。
func annotateSpine(rows []row) []row {
	for i := 0; i < len(rows); {
		if rows[i].kind != rowEntry && rows[i].kind != rowTrashEntry {
			i++
			continue
		}
		j := i
		for j < len(rows) && rows[j].kind == rows[i].kind {
			j++
		}
		if j-i >= 2 {
			for k := i; k < j; k++ {
				rows[k].hasSpine = true
				rows[k].spineTop = k > i
				rows[k].spineBottom = k < j-1
			}
		}
		i = j
	}
	return rows
}

// rows 在搜索时给出结果行，否则给普通时间线。
func (s *State) computeRows() []row {
	sig := s.sig()
	if sig.trashActive.Get() {
		return annotateSpine(s.trashRows())
	}
	if s.isSearchActive() {
		return annotateSpine(s.searchRows())
	}
	return annotateSpine(s.timelineRows(s.todayModelSig()))
}

// timelineRows 把今天的日期头与速记行放在最前，再按天分组。
func (s *State) timelineRows(today model.Day) []row {
	sig := s.sig()
	entries := sig.entries.Get()
	jumped := sig.jumpedDay.Get()
	loadingShown := sig.loadingShown.Get()

	out := make([]row, 0, len(entries)+6)
	if jumped != "" {
		out = append(out, row{kind: rowJumpBanner, day: jumped})
		last := model.Day("")
		for _, ev := range entries {
			if ev.Entry.Day != last {
				out = append(out, row{kind: rowHeader, day: ev.Entry.Day})
				last = ev.Entry.Day
			}
			out = append(out, row{kind: rowEntry, entry: ev})
		}
		if loadingShown {
			out = append(out, row{kind: rowLoading})
		}
		out = append(out, row{kind: rowBottomSpacer})
		return out
	}

	out = append(out, row{kind: rowHeader, day: today}, row{kind: rowComposer})

	hasToday := false
	for _, ev := range entries {
		if ev.Entry.Day == today {
			hasToday = true
			break
		}
	}
	if !hasToday {
		out = append(out, row{kind: rowEmptyToday, day: today})
	}

	last := today
	for _, ev := range entries {
		if ev.Entry.Day != last {
			out = append(out, row{kind: rowHeader, day: ev.Entry.Day})
			last = ev.Entry.Day
		}
		out = append(out, row{kind: rowEntry, entry: ev})
	}
	if loadingShown {
		out = append(out, row{kind: rowLoading})
	}
	out = append(out, row{kind: rowBottomSpacer})
	return out
}

// View 画主窗口。
func (s *State) View() {
	c := ui.Current()
	sig := s.sig()
	applyWindowTheme(c, sig.theme)
	texts := s.textsMemo(c)
	s.startLiveClock(c)
	installChromePolish(c, texts)

	g := ui.NewMemo(func() geometry {
		w := c.Size().Get().Width
		if w <= 0 {
			w = 760
		}
		f := TimeFormat("")
		if s.Clock != nil {
			f = s.Clock.Get()
		}
		return geometryFor(w, f)
	})

	sig.rows = ui.NewMemoFunc(s.computeRows, nil)
	sel := ui.NewSelector(sig.selectedID)
	headers := make(map[model.Day]ui.Element)

	s.bindKeys(c)

	var listEl *ui.ListElement[row, string]

	ui.Column().
		Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).
		ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				sig.composerCollapseArm = false
			} else if ev.Kind == ui.InputPointerUp {
				if sig.composerExpanded.Peek() && s.composerCollapsible() {
					sig.composerCollapseArm = true
					c.Post(func() {
						if sig.composerCollapseArm && sig.composerExpanded.Peek() && s.composerCollapsible() {
							sig.composerCollapseArm = false
							sig.composerExpanded.Set(false)
							sig.composerRing.Set(false)
						}
					})
				}
			}
		}).
		Children(func() {
			s.topBar(texts, g)

			listH := func() float32 {
				h := c.Size().Get().Height
				if h <= 0 {
					h = 820
				}
				lh := h - s.topBarHeight(c)
				if lh < 0 {
					return 0
				}
				return lh
			}

			ui.Column().Style(
				style.Width(func() float32 {
					w := c.Size().Get().Width
					if w <= 0 {
						return 760
					}
					return w
				}),
				style.Height(listH),
				style.Align(style.Center),
			).Children(func() {
				ui.Column().Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.MaxWidth(func() float32 { return g.Get().contentW }),
				).Children(func() {
					listEl = ui.List(sig.rows, (row).key, func(r row, lr ui.ListRow) {
						lr.Element().Label(func() string { return s.rowAccessLabel(r, texts.Get()) })
						switch r.kind {
						case rowHeader:
							s.headerRow(c, r, texts, g, headers, lr)
						case rowSearchHeader:
							s.compactDayHeaderRow(r.day, 38, texts, g)
						case rowTrashHeader:
							s.compactDayHeaderRow(r.day, 40, texts, g)
						case rowTrashEmpty:
							s.trashEmptyRow(c, texts, g)
						case rowLoading:
							s.loadingRow(texts, g)
						case rowSearchStatus:
							s.searchStatusRow(texts, g)
						case rowJumpBanner:
							s.jumpBannerRow(r, texts, g)
						case rowBottomSpacer:
							s.bottomSpacerRow(g)
						case rowTrashEntry:
							s.trashEntryRow(r, texts, g, sel, listEl)
						case rowComposer:
							s.composerBlock(c, texts, g)
						case rowEmptyToday:
							s.emptyTodayRow(texts, g)
						case rowNoResults:
							s.noResultsRow(c, texts, g)
						default:
							s.entryRow(c, r, texts, g, sel, listEl)
						}
					}).
						MoveAnimation(ui.Animation{Duration: 180 * time.Millisecond}).
						NearEnd(8).
						EndReached(func(int) {
							switch {
							case sig.trashActive.Peek():
								// 回收站一次取完，不分页。
							case s.searchActive():
								s.loadMoreSearch()
							default:
								s.loadMore()
							}
						}).
						Header(func(r row) bool {
							return r.kind == rowSearchHeader || r.kind == rowTrashHeader
						}).
						RowLabel(func(r row) string {
							return s.rowAccessLabel(r, texts.Peek())
						}).
						Style(style.Width(style.Fill), style.Height(style.Fill))

					listEl.Element.Focusable().FocusRing(false)
					listEl.DrawOver(func(p *ui.Painter, box ui.Rect) {
						if sig.rows == nil {
							return
						}
						rows := sig.rows.Peek()
						first, last := listEl.Visible()
						if last < 0 || first < 0 || first >= len(rows) {
							return
						}
						curG := g.Peek()
						if sig.trashActive.Peek() || s.searchActive() {
							// 搜索与回收站使用列表原生 Header 吸顶：若已向上滚过条目，在吸顶头下方补 14px 柔和淡出裙边。
							if first > 0 {
								hdrH := float32(38)
								if sig.trashActive.Peek() {
									hdrH = 40
								}
								p.FillGradient(ui.Rect{X: box.X, Y: box.Y + hdrH, W: box.W, H: 14}, stickyFadeGradient(p.Theme().Dark), 0)
							}
							return
						}
						var day model.Day
						var hdr ui.Element
						hasHdr := false
						switch rows[first].kind {
						case rowHeader:
							day = rows[first].day
							hdr, hasHdr = headers[day]
						case rowEntry:
							for i := first; i >= 0; i-- {
								if rows[i].kind == rowHeader {
									day = rows[i].day
									break
								}
							}
						default:
							return
						}
						if day == "" {
							return
						}
						if hasHdr {
							r := hdr.Bounds()
							if r.H > 0 {
								if r.Y > box.Y-(curG.headerH-40) {
									return
								}
								top, bottom := r.Y, r.Y+r.H
								if top < box.Y {
									top = box.Y
								}
								if bottom > box.Y+box.H {
									bottom = box.Y + box.H
								}
								if bottom > top {
									p.Fill(ui.Rect{X: box.X, Y: top, W: box.W, H: bottom - top}, style.Palette.Background, 0)
								}
							}
						}
						hx := curG.headerX()
						p.Fill(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: 38}, style.Palette.Background, 0)
						p.FillGradient(ui.Rect{X: box.X, Y: box.Y + 38, W: box.W, H: 14}, stickyFadeGradient(p.Theme().Dark), 0)
						t := texts.Peek()
						today := s.todayModel()
						title := t.dayLabel(day, today)
						titleLayout := p.ShapeText(title, style.Of(styleTabularNum, style.FontSize(13.5), style.FontWeight(style.Semibold)), curG.bodyW)
						p.Text(titleLayout, box.X+hx, box.Y+10, style.Palette.Text)
						if titleLayout.Width > 0 {
							subLayout := p.ShapeText(t.daySub(day, today), style.Of(style.FontSize(11.5)), curG.bodyW-titleLayout.Width-8)
							p.Text(subLayout, box.X+hx+titleLayout.Width+8, box.Y+12, style.Palette.TextMuted)
						}
					})
					ui.Effect(func() {
						texts.Get()
						g.Get()
						sig.rows.Get()
						listEl.Repaint()
					})
				})
			})
		})

	s.listEl = listEl

	ui.Watch(sig.pendingScroll.Get, func(id, _ string) {
		if id == "" || s.listEl == nil || sig.rows == nil {
			return
		}
		ui.Flush()
		for i, r := range sig.rows.Peek() {
			if r.kind == rowEntry && r.entry.Entry.ID == id {
				sig.selectedID.Set(id)
				sig.keyboardNav.Set(true)
				s.listEl.ScrollTo(i, style.Center)
				break
			}
		}
		s.PendingScroll = ""
		sig.pendingScroll.Set("")
	})

	ui.Watch(sig.pendingJump.Get, func(day, _ model.Day) {
		if day == "" || s.listEl == nil || sig.rows == nil {
			return
		}
		ui.Flush()
		for i, r := range sig.rows.Peek() {
			if r.kind == rowHeader && r.day == day {
				s.listEl.ScrollTo(i, style.Start)
				break
			}
		}
		sig.pendingJump.Set("")
	})

	ui.Watch(sig.scrollToTop.Get, func(seq, prev uint64) {
		if seq > 0 && seq != prev && s.listEl != nil {
			ui.Flush()
			s.listEl.ScrollTo(0, style.Start)
		}
	})

	ui.Watch(sig.menuSeq.Get, func(seq, prev uint64) {
		if seq > 0 && seq != prev {
			a := sig.menuAction.Peek()
			if a != MenuNone {
				sig.menuAction.Set(MenuNone)
				s.runMenuAction(a)
			}
		}
	})

	s.previewLayer(texts)
	s.exportLayer(texts)
	s.errorBarLayer(texts, g)
}

func (s *State) rowAccessLabel(r row, t text) string {
	today := s.todayModel()
	sig := s.sig()
	switch r.kind {
	case rowHeader:
		return t.dayLabel(r.day, today) + " " + t.daySub(r.day, today)
	case rowSearchHeader:
		return t.dayLabel(r.day, today)
	case rowComposer:
		return t.composerName
	case rowEmptyToday:
		return t.emptyToday
	case rowTrashHeader:
		return t.dayLabel(r.day, today) + " " + t.daySub(r.day, today)
	case rowNoResults:
		return t.noResults(sig.searchAppliedQuery.Peek())
	case rowTrashEmpty:
		return t.emptyTrash
	case rowLoading:
		return t.loading
	case rowSearchStatus:
		return t.searchResults(sig.searchTotal.Peek())
	case rowJumpBanner:
		return t.historyFromDay(t.dayLabel(r.day, today))
	case rowBottomSpacer:
		return ""
	default:
		if sig.trashActive.Peek() {
			return s.trashClock(r.entry, s.peekTimeFormat(), t.lang) + " " + r.entry.Entry.Body
		}
		if s.searchActive() {
			return t.openResult(s.clock(r.entry.Entry))
		}
		body := r.entry.Entry.Body
		if utf8.RuneCountInString(body) > longBodyRunes {
			body = truncateMarkdownPrefix(body, 20, longPrefixMax)
		}
		return s.clock(r.entry.Entry) + " " + body
	}
}

func (s *State) focusList() {
	if s.listEl != nil {
		s.listEl.Focus()
	}
}

// loadMore 滚到接近底部时取下一页；同一时间只允许一个请求。
func (s *State) loadMore() {
	c := ui.Current()
	sig := s.sig()
	if sig.loadingMore || sig.next.Peek() == nil || s.Actions == nil {
		return
	}
	s.beginLoading(c)
	after := *sig.next.Peek()
	s.Actions.More(after, func(page app.TimelinePage, err error) {
		s.endLoading()
		if err != nil {
			s.showError(s.text().loadFailed, func() {
				sig.errBar.Set(nil)
				s.loadMore()
			})
			return
		}
		cur := sig.entries.Peek()
		seen := make(map[string]struct{}, len(cur)+len(page.Entries))
		nextEntries := make([]app.EntryView, 0, len(cur)+len(page.Entries))
		for _, e := range cur {
			seen[e.Entry.ID] = struct{}{}
			nextEntries = append(nextEntries, e)
		}
		for _, e := range page.Entries {
			if _, ok := seen[e.Entry.ID]; ok {
				continue
			}
			seen[e.Entry.ID] = struct{}{}
			nextEntries = append(nextEntries, e)
		}
		s.setEntries(nextEntries, page.Next)
	})
}

func selectableRow(r row) bool { return r.kind == rowEntry || r.kind == rowTrashEntry }

// bindKeys 声明主窗口快捷键与列表导航按键。
func (s *State) bindKeys(c *ui.Context) {
	sig := s.sig()
	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		if sig.trashActive.Peek() {
			return
		}
		if sig.jumpedDay.Peek() != "" {
			s.backToToday()
		}
		s.focusComposer()
	})
	ui.Shortcut(ui.Cmd, ui.KeyK, func() {
		if sig.trashActive.Peek() || sig.editingID.Peek() != "" || sig.previewOpen.Peek() {
			return
		}
		if sig.calendarOpen.Peek() {
			sig.calendarOpen.Set(false)
			return
		}
		s.openCalendar("")
	})
	ui.Shortcut(ui.Cmd, ui.KeyF, func() {
		if !sig.trashActive.Peek() {
			sig.calendarOpen.Set(false)
			s.openSearch()
		}
	})
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() {
		if s.Actions != nil {
			s.Actions.OpenSettings()
		}
	})
	ui.Shortcut(ui.Cmd|ui.Shift, ui.KeyE, func() { s.chooseExport() })
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		if sig.trashActive.Peek() {
			return
		}
		if sig.editingID.Peek() != "" {
			if !sig.editComposing {
				s.saveEdit()
			}
			return
		}
		if !sig.composerComposing {
			s.submit()
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		switch {
		case sig.previewOpen.Peek():
			sig.previewOpen.Set(false)
		case sig.calendarOpen.Peek():
			sig.calendarOpen.Set(false)
		case sig.tagEdit.Peek() != nil:
			sig.tagEdit.Set(nil)
		case sig.tagMerge.Peek() != nil:
			sig.tagMerge.Set(nil)
		case sig.filterOpen.Peek():
			sig.filterOpen.Set(false)
		case sig.trashActive.Peek():
			s.exitTrash()
		case sig.searchOpen.Peek() || s.searchActive():
			s.clearSearch()
		case sig.editingID.Peek() != "":
			if !sig.editComposing {
				s.cancelEdit()
			}
		case sig.composerExpanded.Peek():
			if !sig.composerComposing {
				sig.composerExpanded.Set(false)
				sig.composerRing.Set(false)
			}
		case sig.selectedID.Peek() != "":
			sig.keyboardNav.Set(false)
			sig.selectedID.Set("")
		}
	})
	ui.Shortcut(0, ui.KeyDown, func() { s.arrow(c, 1) })
	ui.Shortcut(0, ui.KeyUp, func() { s.arrow(c, -1) })
	ui.Shortcut(0, ui.KeyEnter, func() { s.enterKey(c) })
	ui.Shortcut(0, ui.KeySpace, func() { s.space(c) })
	ui.Shortcut(0, ui.KeyBackspace, func() { s.deleteKey(c) })
	ui.Shortcut(0, ui.KeyDelete, func() { s.deleteKey(c) })
	ui.Shortcut(ui.Cmd, ui.KeyZ, func() { s.undoKey(c) })
}

func (s *State) arrow(c *ui.Context, dir int) {
	sig := s.sig()
	if sig.editingID.Peek() != "" || sig.previewOpen.Peek() || (c != nil && c.FocusTakesText()) {
		return
	}
	s.moveSelection(dir)
}

func (s *State) enterKey(c *ui.Context) {
	sig := s.sig()
	if sig.editingID.Peek() != "" || sig.previewOpen.Peek() || (c != nil && c.FocusTakesText()) {
		return
	}
	id := sig.selectedID.Peek()
	if id == "" || sig.rows == nil {
		return
	}
	for _, r := range sig.rows.Peek() {
		if r.kind == rowTrashEntry && r.entry.Entry.ID == id && sig.trashActive.Peek() {
			s.trashExpandedSig(id).Update(func(v bool) bool { return !v })
			return
		}
		if r.kind == rowEntry && r.entry.Entry.ID == id {
			s.startEdit(r.entry)
			return
		}
	}
}

func (s *State) space(c *ui.Context) {
	sig := s.sig()
	if sig.editingID.Peek() != "" || sig.previewOpen.Peek() || (c != nil && c.FocusTakesText()) {
		return
	}
	id := sig.selectedID.Peek()
	if id == "" || sig.rows == nil {
		return
	}
	if sig.trashActive.Peek() {
		for _, r := range sig.rows.Peek() {
			if r.kind == rowTrashEntry && r.entry.Entry.ID == id {
				s.trashExpandedSig(id).Update(func(v bool) bool { return !v })
				return
			}
		}
		return
	}
	os, ok := sig.mdOverflow[id]
	if !ok || !os.Peek() {
		return
	}
	s.mdExpandedSig(id).Update(func(v bool) bool { return !v })
}

func (s *State) deleteKey(c *ui.Context) {
	sig := s.sig()
	if sig.editingID.Peek() != "" || sig.previewOpen.Peek() || sig.trashActive.Peek() || (c != nil && c.FocusTakesText()) {
		return
	}
	s.deleteSelected()
}

func (s *State) undoKey(c *ui.Context) {
	sig := s.sig()
	if sig.editingID.Peek() != "" || sig.previewOpen.Peek() || sig.trashActive.Peek() || (c != nil && c.FocusTakesText()) {
		return
	}
	s.restoreUndo(c)
}

func (s *State) markDraftDirty(c *ui.Context) {
	sig := s.sig()
	if c != nil {
		s.draftTouched = c.Now()
	} else {
		s.draftTouched = time.Now()
	}
	sig.composerDirty = true
	stopTimer(&sig.composerDraftTimer)
	if c == nil {
		return
	}
	sig.composerDraftTimer = c.After(draftDelay, func() {
		sig.composerDraftTimer = nil
		s.flushDraft()
	})
}

func (s *State) flushDraft() {
	sig := s.sig()
	sig.composerDirty = false
	if s.Actions == nil {
		return
	}
	body := sig.draft.Peek()
	tags := sig.composerTags.Peek()
	if body == sig.composerSaved && tagsEqual(tags, sig.composerSavedTags) {
		return
	}
	s.Actions.SaveDraft(body, TagNames(tags), func(err error) {
		if err == nil {
			sig.composerSaved = body
			sig.composerSavedTags = cloneTagKeys(tags)
		}
	})
}

func (s *State) focusComposer() {
	sig := s.sig()
	wasExpanded := sig.composerExpanded.Peek()
	sig.composerExpanded.Set(true)
	sig.composerRing.Set(true)
	sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
	if !wasExpanded {
		sig.composerPendingFocus = true
		ui.Flush()
	}
	sig.composerFocusSeq.Update(func(n uint64) uint64 { return n + 1 })
}

// composerCollapsible 报告空速记行能否在点击卡片外部时自动收起。
func (s *State) composerCollapsible() bool {
	sig := s.sig()
	return !sig.composerSubmitting.Peek() && !sig.composerComposing &&
		strings.TrimSpace(sig.draft.Peek()) == "" &&
		len(sig.composerTags.Peek()) == 0 && len(sig.composerPending.Peek()) == 0
}

// submit 提交当前草稿。成功时清空（除非用户在提交期间又写了字）。
func (s *State) submit() {
	c := ui.Current()
	sig := s.sig()
	body := sig.draft.Peek()
	pending := sig.composerPending.Peek()
	staged := stagedAttachments(pending)
	if s.Actions == nil || sig.composerSubmitting.Peek() || pendingStaging(pending) {
		return
	}
	if strings.TrimSpace(body) == "" && len(staged) == 0 {
		return
	}
	sig.composerSubmitting.Set(true)
	sig.composerErr.Set("")
	sig.composerSubmitted = body
	submittedTags := cloneTagKeys(sig.composerTags.Peek())

	s.Actions.Capture(body, TagNames(submittedTags), staged, func(ev app.EntryView, err error) {
		sig.composerSubmitting.Set(false)
		if err != nil {
			sig.composerExpanded.Set(true)
			sig.composerErr.Set(s.text().submitError(err))
			return
		}
		if sig.draft.Peek() == sig.composerSubmitted && tagsEqual(sig.composerTags.Peek(), submittedTags) {
			stopTimer(&sig.composerDraftTimer)
			s.setDraft("")
			s.setComposerTags(nil)
			sig.composerTagInput.Set("")
			sig.composerPending.Set(nil)
			sig.composerSaved = ""
			sig.composerSavedTags = nil
			sig.composerDirty = false
			sig.composerExpanded.Set(false)
			sig.composerRing.Set(false)
			s.draftTouched = time.Time{}
		}
		s.mergeTags(ev.Tags)
		sig.tagsLoaded.Set(false)
		sig.daysLoaded.Set(false)
		s.refreshUnexportedDays()
		if s.searchActive() {
			s.clearSearch()
			s.refreshFirst(ev.Entry.ID)
			return
		}
		entries := sig.entries.Peek()
		next := make([]app.EntryView, len(entries)+1)
		next[0] = ev
		copy(next[1:], entries)
		s.setEntries(next, sig.next.Peek())
		sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
		s.triggerEntryFlash(c, ev.Entry.ID)
		if s.OnCaptured != nil {
			s.OnCaptured(ev)
		}
	})
}

func (t text) submitError(err error) string {
	switch {
	case errors.Is(err, syscall.ENOSPC):
		return t.saveDiskFull
	case errors.Is(err, fs.ErrPermission):
		return t.saveReadOnly
	}
	return t.saveOther
}

func (t text) editError(err error) string {
	switch {
	case errors.Is(err, syscall.ENOSPC):
		return t.editDiskFull
	case errors.Is(err, fs.ErrPermission):
		return t.editReadOnly
	}
	return t.editOther
}

func (s *State) startEdit(ev app.EntryView) {
	sig := s.sig()
	if sig.editingID.Peek() == ev.Entry.ID {
		return
	}
	sig.composerPendingFocus = false
	sig.composerRing.Set(false)
	tags := make([]model.TagKey, 0, len(ev.Tags))
	for _, tag := range ev.Tags {
		tags = append(tags, model.TagKey{Key: tag.Key, Name: tag.Name})
	}
	sig.editExisting = append([]model.Attachment(nil), ev.Attachments...)
	sig.editRemoved = make(map[string]bool)
	sig.editRemovedVer.Update(func(v int) int { return v + 1 })
	sig.editBody.Set(ev.Entry.Body)
	sig.editTags.Set(tags)
	sig.editTagInput.Set("")
	sig.editTagFocused.Set(false)
	sig.editPending.Set(nil)
	sig.editBusy.Set(false)
	sig.editErr.Set("")
	sig.editComposing = false
	sig.editDrag.Set(false)
	sig.editingID.Set(ev.Entry.ID)
	if sig.keyboardNav.Peek() {
		sig.selectedID.Set(ev.Entry.ID)
	}
}

func (s *State) saveEdit() {
	sig := s.sig()
	id := sig.editingID.Peek()
	if id == "" || sig.editBusy.Peek() || s.Actions == nil || pendingStaging(sig.editPending.Peek()) {
		return
	}
	body := sig.editBody.Peek()
	if strings.TrimSpace(body) == "" && s.editAttachmentCount() == 0 {
		return
	}
	sig.editBusy.Set(true)
	sig.editErr.Set("")

	remove := make([]string, 0, len(sig.editRemoved))
	for attID, gone := range sig.editRemoved {
		if gone {
			remove = append(remove, attID)
		}
	}
	tags := sig.editTags.Peek()
	pending := sig.editPending.Peek()
	s.Actions.Edit(id, body, TagNames(tags), stagedAttachments(pending), remove, func(ev app.EntryView, err error) {
		if err != nil {
			if sig.editingID.Peek() == id {
				sig.editBusy.Set(false)
				sig.editErr.Set(s.text().editError(err))
			}
			return
		}
		s.updateEntry(ev)
		sig.tagsLoaded.Set(false)
		s.refreshUnexportedDays()
		if sig.editingID.Peek() == id {
			sig.editingID.Set("")
		}
		if s.OnEntryUpdated != nil {
			s.OnEntryUpdated(ev)
		}
	})
}

func (s *State) cancelEdit() {
	s.sig().editingID.Set("")
}

func (s *State) copyEntry(ev app.EntryView) {
	c := ui.Current()
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	s.Actions.Copy(ev.Entry.ID, func(res app.CopyResult, err error) {
		if err != nil {
			s.showError(s.text().copyFailed, func() {
				sig.errBar.Set(nil)
				s.copyEntry(ev)
			})
			return
		}
		s.mergeTags(res.EntryView.Tags)
		sig.tagsLoaded.Set(false)
		s.refreshUnexportedDays()
		if s.searchActive() {
			s.clearSearch()
			s.refreshFirst(res.EntryView.Entry.ID)
			return
		}
		entries := sig.entries.Peek()
		next := make([]app.EntryView, len(entries)+1)
		next[0] = res.EntryView
		copy(next[1:], entries)
		s.setEntries(next, sig.next.Peek())
		s.triggerEntryFlash(c, res.EntryView.Entry.ID)
		sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
		if s.OnEntryUpdated != nil {
			s.OnEntryUpdated(res.EntryView)
		}
	})
}

func (s *State) deleteEntry(ev app.EntryView) {
	c := ui.Current()
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	s.Actions.Delete(ev.Entry.ID, func(err error) {
		t := s.text()
		if err != nil {
			s.showError(t.deleteFailed, func() {
				sig.errBar.Set(nil)
				s.deleteEntry(ev)
			})
			return
		}
		s.dropEntry(ev.Entry.ID)
		sig.tagsLoaded.Set(false)
		sig.daysLoaded.Set(false)
		s.refreshUnexportedDays()
		if s.OnEntryDeleted != nil {
			s.OnEntryDeleted(ev.Entry.ID)
		}
		if sig.editingID.Peek() == ev.Entry.ID {
			sig.editingID.Set("")
		}
		if sig.selectedID.Peek() == ev.Entry.ID {
			sig.selectedID.Set("")
		}
		sig.undo = &undoState{ev: ev}
		addToast(c, ui.Toast{
			ID:      "undo-delete",
			Title:   t.movedToTrash,
			Action:  t.undo,
			Timeout: 5 * time.Second,
			OnAction: func() {
				sig.undo = nil
				s.restore(ev)
			},
			OnClose: func() {
				if sig.undo != nil && sig.undo.ev.Entry.ID == ev.Entry.ID {
					sig.undo = nil
				}
			},
		})
	})
}

func (s *State) deleteSelected() {
	sig := s.sig()
	id := sig.selectedID.Peek()
	if id == "" || sig.rows == nil {
		return
	}
	for _, r := range sig.rows.Peek() {
		if r.kind == rowEntry && r.entry.Entry.ID == id {
			s.deleteEntry(r.entry)
			return
		}
	}
}

func (s *State) restoreUndo(c *ui.Context) {
	sig := s.sig()
	if sig.undo == nil {
		return
	}
	ev := sig.undo.ev
	sig.undo = nil
	if c != nil {
		c.CloseToast("undo-delete")
	}
	s.restore(ev)
}

func (s *State) restore(ev app.EntryView) {
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	s.Actions.Restore(ev.Entry.ID, func(err error) {
		if err != nil {
			s.showError(s.text().restoreFailed, func() {
				sig.errBar.Set(nil)
				s.restore(ev)
			})
			return
		}
		s.mergeTags(ev.Tags)
		sig.tagsLoaded.Set(false)
		sig.daysLoaded.Set(false)
		s.refreshUnexportedDays()
		if s.searchActive() {
			s.issueSearch(sig.searchAppliedQuery.Peek(), sig.searchAppliedTag.Peek(), nil)
			if s.OnEntryUpdated != nil {
				s.OnEntryUpdated(ev)
			}
			return
		}
		s.setEntries(insertEntry(sig.entries.Peek(), ev), sig.next.Peek())
		if s.OnEntryUpdated != nil {
			s.OnEntryUpdated(ev)
		}
	})
}

// ConsumeDraft 在另一个宿主提交了同一段草稿后，清掉本宿主的副本。
func (s *State) ConsumeDraft(body string) {
	curDraft := s.Draft
	if s.signals != nil {
		curDraft = s.signals.draft.Peek()
	}
	if strings.TrimSpace(curDraft) == "" || strings.TrimSpace(curDraft) != strings.TrimSpace(body) {
		return
	}
	s.setDraft("")
	s.setComposerTags(nil)
	s.draftTouched = time.Time{}
	if s.signals != nil {
		sig := s.signals
		stopTimer(&sig.composerDraftTimer)
		sig.composerTagInput.Set("")
		sig.composerPending.Set(nil)
		sig.composerSaved = ""
		sig.composerSavedTags = nil
		sig.composerDirty = false
		sig.composerExpanded.Set(false)
		sig.composerRing.Set(false)
	}
}

// DraftTouched 返回最近一次修改草稿的时间。
func (s *State) DraftTouched() time.Time { return s.draftTouched }

// AcceptEntry 把另一个宿主刚创建或更新的条目并进来；同一 id 只保留一份。
func (s *State) AcceptEntry(ev app.EntryView) {
	cur := s.Entries
	var next *app.TimelineCursor = s.Next
	if s.signals != nil {
		cur = s.signals.entries.Peek()
		next = s.signals.next.Peek()
		s.signals.tagsLoaded.Set(false)
	}
	cp := append([]app.EntryView(nil), cur...)
	replaced := false
	for i := range cp {
		if cp[i].Entry.ID == ev.Entry.ID {
			cp[i] = ev
			replaced = true
			break
		}
	}
	if !replaced {
		cp = insertEntry(cp, ev)
	}
	s.setEntries(cp, next)
	s.mergeTags(ev.Tags)
}

// RemoveEntry 把另一个宿主已删除的条目从本宿主列表移除。
func (s *State) RemoveEntry(id string) {
	s.dropEntry(id)
	if s.signals != nil {
		s.signals.tagsLoaded.Set(false)
	}
}

func insertEntry(list []app.EntryView, ev app.EntryView) []app.EntryView {
	out := make([]app.EntryView, len(list)+1)
	pos := len(list)
	for i, other := range list {
		if ev.Entry.Day > other.Entry.Day ||
			(ev.Entry.Day == other.Entry.Day && ev.Entry.CreatedAt.After(other.Entry.CreatedAt)) {
			pos = i
			break
		}
	}
	copy(out[:pos], list[:pos])
	out[pos] = ev
	copy(out[pos+1:], list[pos:])
	return out
}

func (s *State) moveSelection(dir int) {
	sig := s.sig()
	if sig.rows == nil {
		return
	}
	rows := sig.rows.Peek()
	curID := sig.selectedID.Peek()
	curIdx := -1
	if curID != "" {
		for i, r := range rows {
			if selectableRow(r) && r.entry.Entry.ID == curID {
				curIdx = i
				break
			}
		}
	}
	i := curIdx + dir
	for i >= 0 && i < len(rows) && !selectableRow(rows[i]) {
		i += dir
	}
	if i >= 0 && i < len(rows) {
		nextID := rows[i].entry.Entry.ID
		sig.selectedID.Set(nextID)
		sig.keyboardNav.Set(true)
		s.focusList()
		if s.listEl != nil {
			s.listEl.ScrollTo(i, 0)
		}
	}
}

func (s *State) headerRow(c *ui.Context, r row, texts *ui.Memo[text], g *ui.Memo[geometry], headers map[model.Day]ui.Element, lr ui.ListRow) {
	sig := s.sig()
	day := r.day
	isToday := func() bool { return day == s.todayModelSig() }
	hdrH := func() float32 {
		curG := g.Get()
		if isToday() {
			return curG.headerH
		}
		return curG.pastHdrH
	}
	titleSize := func() float32 {
		curG := g.Get()
		if isToday() {
			return curG.titleSize
		}
		if curG.panel {
			return 14
		}
		return 15
	}
	subPadB := func() float32 {
		if isToday() {
			return 2.5
		}
		return 1.5
	}

	var rowEl ui.Element
	rowEl = ui.Row().
		Style(
			style.Width(func() float32 { return g.Get().contentW }),
			style.Height(hdrH),
			style.When(func() bool { return s.Host == HostMain }, style.Background(style.Palette.Background)),
			style.Align(style.Center),
		).
		Draw(func(p *ui.Painter, box ui.Rect) {
			curG := g.Peek()
			hx := curG.headerX()
			jumped := sig.jumpedDay.Peek()
			today := s.todayModel()
			topBanner := day == today || (jumped != "" && day == jumped)
			if !topBanner {
				p.Fill(ui.Rect{X: box.X + hx, Y: box.Y + 4, W: curG.bodyEnd() - hx, H: 1}, style.Palette.Border, 0)
			}
			if sig.jumpFlashDay.Peek() == day {
				p.Fill(ui.Rect{X: box.X + hx - 8, Y: box.Y + 8, W: curG.bodyEnd() - hx + 14, H: box.H - 14}, style.Palette.SurfaceHover, radiusControl)
			}
		}).
		Children(func() {
			titleRow := func() {
				ui.Row().Style(style.Align(style.End), style.Gap(10)).Children(func() {
					ui.Text(func() string {
						return texts.Get().dayLabel(day, s.todayModelSig())
					}).Style(styleTabularNum, style.FontSize(titleSize), style.FontWeight(style.Semibold), style.TextColor(style.Palette.Text))
					ui.Box().Style(style.Padding(func() style.Edges { return style.Pad(0, 0, subPadB(), 0) })).Children(func() {
						ui.Text(func() string {
							return texts.Get().daySub(day, s.todayModelSig())
						}).Style(style.FontSize(func() float32 { return g.Get().subSize }), style.TextColor(style.Palette.TextMuted))
					})
				})
			}

			if s.Host == HostMain {
				ui.Box().Style(style.Width(func() float32 { return g.Get().headerX() - 8 }))
				ui.ButtonBase().
					Style(style.Padding(4, 10, 4, 8), style.Radius(radiusControl), stylePaperHover).
					FocusRingOffset(-1).
					Label(func() string {
						t := texts.Get()
						today := s.todayModelSig()
						return t.dayLabel(day, today) + " " + t.daySub(day, today)
					}).
					Tooltip(func() string { return texts.Get().jumpToDate + " ⌘K" }).
					OnClick(func() { s.openCalendar(day) }).
					Children(func() {
						ui.Box().Style(style.Padding(2, 0, 0, 0)).Children(titleRow)
					})
			} else {
				ui.Box().Style(style.Width(func() float32 { return g.Get().headerX() }))
				ui.Box().Style(style.Padding(4, 0, 0, 0)).Children(titleRow)
			}
		})

	ui.Effect(func() {
		g.Get()
		sig.jumpedDay.Get()
		sig.jumpFlashDay.Get()
		rowEl.Repaint()
	})

	if headers != nil {
		headers[day] = rowEl
		ui.OnCleanup(func() {
			if headers[day] == rowEl {
				delete(headers, day)
			}
		})
	}
	_ = c
	_ = lr
}

// entryRow 是全宿主统一单轴记录行：左侧等宽时间槽 + 动态微脊线 + 右侧正文与悬浮操作胶囊。
func (s *State) entryRow(c *ui.Context, r row, texts *ui.Memo[text], g *ui.Memo[geometry], sel *ui.Selector[string], listEl *ui.ListElement[row, string]) {
	sig := s.sig()
	ev := r.entry
	id := ev.Entry.ID
	hovered := ui.NewSignal(false)

	editingHere := func() bool { return sig.editingID.Get() == id }
	kbSelected := func() bool {
		if !sel.Is(id) {
			return false
		}
		if g.Get().panel {
			return true
		}
		return sig.keyboardNav.Get()
	}

	rowBg := ui.AnimateColorTo(func() style.Color {
		if editingHere() {
			return style.Transparent
		}
		if hovered.Get() || sig.flashID.Get() == id {
			return colRowHover
		}
		if kbSelected() {
			return colKeyboardBg
		}
		return style.Transparent
	}, rowHoverAnim)

	dotColor := ui.AnimateColorTo(func() style.Color {
		if kbSelected() || hovered.Get() || sig.flashID.Get() == id || editingHere() {
			return style.Palette.Accent
		}
		return style.Palette.BorderStrong
	}, hoverAnim)

	var rowEl ui.Element
	rowEl = ui.Row().
		Style(
			style.Width(func() float32 { return g.Get().contentW }),
			style.Padding(func() style.Edges { return style.Pad(g.Get().rowPadY, 0) }),
			style.Align(style.Start),
			style.When(func() bool { return !editingHere() }, style.Cursor(style.CursorPointer)),
		).
		Draw(func(p *ui.Painter, box ui.Rect) {
			curG := g.Peek()
			if s.Host == HostMain {
				p.Fill(box, style.Palette.Background, 0)
			}
			hl := rowHighlightRect(box, curG)
			if bg := rowBg.Peek(); bg.A > 0 {
				p.Fill(hl, bg, radiusCard)
			}
			selectedNow := sig.selectedID.Peek() == id && (curG.panel || sig.keyboardNav.Peek())
			if sig.editingID.Peek() != id && selectedNow && listEl != nil && listEl.FocusWithin() {
				barH := hl.H - 16
				if barH < 14 {
					barH = hl.H - 8
				}
				p.Fill(ui.Rect{X: hl.X + 2, Y: hl.Y + (hl.H-barH)/2, W: 2.5, H: barH}, style.Palette.Accent, 1.25)
			}
			x := box.X + curG.spineX
			y := box.Y + curG.rowPadY + curG.bodyLineH()/2
			if r.hasSpine || curG.panel {
				if r.spineTop {
					p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: y - box.Y}, style.Palette.Border, 0)
				}
				if r.spineBottom {
					p.Fill(ui.Rect{X: x - 0.5, Y: y, W: 1, H: box.Y + box.H - y}, style.Palette.Border, 0)
				}
			}
			p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, dotColor.Peek(), 2.5)
		}).
		OnHover(hovered.Set)

	ui.Effect(func() {
		rowBg.Get()
		dotColor.Get()
		g.Get()
		_ = !editingHere() && kbSelected() && listEl != nil && listEl.FocusWithin()
		rowEl.Repaint()
	})

	if s.Host == HostMain {
		rowEl.ContextMenu(func(m *ui.Menu) {
			if sig.editingID.Peek() == id {
				return
			}
			s.entryMenu(ev, texts.Peek())(m)
		})
		rowEl.OnClick(func() {
			if sig.editingID.Peek() == id {
				return
			}
			sig.keyboardNav.Set(false)
			sig.selectedID.Set("")
			s.startEdit(ev)
		})
	} else if s.Host == HostEdge {
		rowEl.OnClick(func() {
			if sig.editingID.Peek() != id && s.OnOpenEntry != nil {
				s.OnOpenEntry(ev.Entry.Day, ev.Entry.ID)
			}
		})
	}

	rowEl.Children(func() {
		ui.Show(func() bool { return g.Get().timePadL > 0 }, func() {
			ui.Box().Style(style.Width(func() float32 { return g.Get().timePadL }))
		})
		ui.Column().Style(
			style.Width(func() float32 { return g.Get().timeSlot }),
			style.Padding(func() style.Edges {
				return style.Pad((g.Get().bodyLineH()-sizeMeta)/2, 0, 0, 0)
			}),
		).Children(func() {
			ui.Text(func() string {
				if s.Clock != nil {
					_ = s.Clock.Get()
				}
				_ = texts.Get()
				return s.clock(ev.Entry)
			}).Style(
				styleMonoNum,
				style.Width(func() float32 { return g.Get().timeSlot }),
				style.TextAlign(style.End), style.NoWrap(true),
				style.FontSize(sizeMeta),
				style.TextColor(func() style.Color {
					if hovered.Get() || kbSelected() {
						return style.Palette.Text
					}
					return style.Palette.TextMuted
				}),
			)
		})
		ui.Box().Style(style.Width(func() float32 {
			curG := g.Get()
			return curG.bodyX - curG.timePadL - curG.timeSlot
		}))

		entryTextW := func() float32 {
			curG := g.Get()
			if s.Host != HostMain {
				return curG.bodyW
			}
			if curG.narrow {
				return curG.bodyW - 60
			}
			return curG.bodyW - 84
		}

		ui.Column().Style(style.Width(func() float32 { return g.Get().bodyW }), style.Gap(6)).Children(func() {
			type bodyHighlight struct {
				renderBody string
				inBodyHit  bool
				hitAt      int
				appliedQ   string
			}
			hlMemo := ui.NewMemo(func() bodyHighlight {
				if s.Host != HostMain || !s.isSearchActive() {
					return bodyHighlight{renderBody: ev.Entry.Body}
				}
				aq := sig.searchAppliedQuery.Get()
				if aq == "" || ev.Entry.Body == "" {
					return bodyHighlight{renderBody: ev.Entry.Body, appliedQ: aq}
				}
				rb, hitAt, hit := highlightMarkdownBody(ev.Entry.Body, aq)
				return bodyHighlight{renderBody: rb, inBodyHit: hit, hitAt: hitAt, appliedQ: aq}
			})

			ui.Show(editingHere, func() {
				s.editor(c, texts, g)
			}, func() {
				if s.Host == HostMain {
					expandedSig := s.mdExpandedSig(id)
					overflowSig := s.mdOverflowSig(id, looksLong(ev.Entry.Body, g.Peek().bodyW))
					ui.Show(func() bool {
						if !s.isSearchActive() {
							return false
						}
						hl := hlMemo.Get()
						if hl.appliedQ == "" {
							return false
						}
						if !hl.inBodyHit {
							return true
						}
						return !(expandedSig.Get() || (!looksLong(ev.Entry.Body, g.Get().bodyW) && !overflowSig.Get()) || matchVisibleInCollapsed(ev.Entry.Body, hl.hitAt, collapsedLines))
					}, func() {
						spans := snippetSpans(ev, sig.searchAppliedQuery.Peek())
						if len(spans) > 0 {
							ui.Spans(spans).Style(style.Width(entryTextW), style.LineHeight(1.5))
						}
					})
				}

				if ev.Entry.Body != "" {
					s.markdownBody(c, ev, func() string { return hlMemo.Get().renderBody }, texts, g, entryTextW)
				}
				if len(ev.Attachments) > 0 {
					s.entryAttachments(ev, texts, g)
				}
				if len(ev.Tags) > 0 {
					s.metaRow(ev, texts)
				}
			})
		})

		ui.Box().Style(style.Width(func() float32 { return g.Get().rightGutter() }))

		if s.Host == HostMain {
			ui.Show(func() bool { return !editingHere() && (hovered.Get() || kbSelected()) }, func() {
				ui.Row().Style(
					style.Position(style.Absolute),
					style.Top(func() float32 { return g.Get().rowPadY - 3 }),
					style.Right(func() float32 { return g.Get().rightGutter() + 8 }),
					style.Padding(2, 4),
					style.Gap(2),
					style.Radius(radiusControl),
					style.Background(colSurface2),
					style.BorderWidth(1),
					style.BorderColor(style.Palette.Border),
					style.Shadow(
						style.BoxShadow{Y: 2, Blur: 8, Color: colCardShadow},
						style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
					),
					style.Align(style.Center),
					style.Enter(style.Opacity(0)),
					ui.Animate(&ui.Transition{Opacity: true, Animation: hoverAnim}),
				).Children(func() {
					ui.ButtonBase().Group().
						Style(
							style.Height(21),
							style.Padding(func() style.Edges {
								if g.Get().narrow {
									return style.Pad(0, 5)
								}
								return style.Pad(0, 7)
							}),
							style.Radius(radiusSmall), style.Align(style.Center), style.Justify(style.Center),
							stylePaperHover,
						).
						FocusRingOffset(-1).
						Label(func() string { return texts.Get().edit }).
						Tooltip(func() string { return texts.Get().edit }).
						OnClick(func() { s.startEdit(ev) }).
						Children(func() {
							ui.Show(func() bool { return g.Get().narrow }, func() {
								ui.Icon(iconEdit).Style(style.Width(12.5), style.Height(12.5), style.TextColor(style.Palette.TextMuted), styleIconGlyph)
							}, func() {
								ui.Text(func() string { return texts.Get().edit }).
									Style(
										style.NoWrap(true),
										style.FontSize(sizeMeta),
										style.FontWeight(style.Medium),
										style.TextColor(style.Palette.TextMuted),
										style.GroupHover(style.TextColor(style.Palette.Text)),
										ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
									)
							})
						})
					s.rowMenuButton(ev, texts)
				})
			})
		}
	})
}

// rowMenuButton 是行元信息右侧的「···」。
func (s *State) rowMenuButton(ev app.EntryView, texts *ui.Memo[text]) {
	b := iconButtonSized(
		iconMore,
		func() string { return texts.Get().moreActions },
		func() string { return texts.Get().moreActions },
		21, 13,
	)
	b.Menu(func(m *ui.Menu) {
		s.entryMenu(ev, texts.Peek())(m)
	})
}

func (s *State) entryMenu(ev app.EntryView, t text) func(*ui.Menu) {
	return func(m *ui.Menu) {
		m.Item(t.edit).OnClick(func() { s.startEdit(ev) })
		m.Item(t.duplicate).OnClick(func() { s.copyEntry(ev) })
		m.Separator()
		m.Item(t.delete).OnClick(func() { s.deleteEntry(ev) })
	}
}

// editor 是就地编辑：抬升轻质感面块 + 顶部微高光，放 Markdown 源、标签、附件托盘与操作栏。
func (s *State) editor(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	innerW := func() float32 { return g.Get().bodyW - 26 }

	var ed ui.Element
	ed = ui.Column().
		Style(
			style.Width(func() float32 { return g.Get().bodyW }),
			style.Padding(12, 13),
			style.Radius(radiusCard),
			style.Background(colSurface2),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.BorderStrong),
			style.Shadow(
				style.BoxShadow{Y: 3, Blur: 12, Color: colCardShadow},
				style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
			),
			style.When(sig.editDrag.Get, style.Of(
				style.Background(style.Palette.SurfaceHover),
				style.BorderStyle(style.Dashed),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Accent),
			)),
		).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			s.drawDropHint(p, box, sig.editDrag.Peek(), texts.Peek(), 0)
		}).
		OnFileDragOver(sig.editDrag.Set).
		OnFileDrop(func(files []string) {
			if len(files) > 0 {
				s.addPendingFiles(files, sig.editPending)
			}
		})

	ui.Effect(func() {
		sig.editDrag.Get()
		texts.Get()
		ed.Repaint()
	})

	ed.Children(func() {
		var in *ui.TextAreaElement
		in = ui.TextAreaBase(sig.editBody).
			Lines(3, 10).
			Placeholder(func() string { return texts.Get().placeholder }).
			ReadOnly(sig.editBusy).
			OnChange(func() {
				sig.editErr.Set("")
				sig.editComposing = in.Composing()
			})
		in.Style(
			style.Width(innerW),
			style.FontSize(func() float32 { return g.Get().bodySize }),
			style.LineHeight(func() float32 { return g.Get().bodyLH }),
			style.TextColor(style.Palette.Text),
			style.PlaceholderColor(colPlaceholder),
		).
			Label(func() string { return texts.Get().edit }).
			AutoFocus()

		s.tagRow(texts, innerW, sig.editTags, sig.editTagInput, sig.editTagFocused, func() {
			sig.editErr.Set("")
		})
		s.editTray(texts, g)

		ui.Row().Style(style.Width(innerW), style.Align(style.Center), style.Gap(8), style.Padding(8, 0, 0, 0)).Children(func() {
			s.attachButton(func() string { return texts.Get().addAttachmentEdit }, func() {
				s.pickFiles(func(files []string) {
					s.addPendingFiles(files, sig.editPending)
				})
			})
			ui.Box().Style(style.Grow(1))
			ui.Box().Style(style.Padding(2, 5), style.Radius(radiusSmall), style.Background(colKeycapBg)).Children(func() {
				ui.Text("⌘↩").Style(styleMonoNum, style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
			})

			ui.ButtonBase().
				Style(style.Height(controlButton), style.Padding(0, 10), style.Radius(radiusControl), stylePaperHover).
				FocusRingOffset(-1).
				Label(func() string { return texts.Get().cancelEdit }).
				OnClick(s.cancelEdit).
				Children(func() {
					ui.Text(func() string { return texts.Get().cancelEdit }).
						Style(style.FontSize(sizeSmall), style.TextColor(style.Palette.TextMuted))
				})

			s.saveButton(texts)
		})

		ui.Show(func() bool { return sig.editErr.Get() != "" }, func() {
			ui.Row().Style(
				style.Width(innerW),
				style.Align(style.Center),
				style.Gap(8),
				style.Padding(8, 10),
				style.Margin(8, 0, 0, 0),
				style.Radius(radiusControl),
				style.Background(colDangerHoverBg),
			).Children(func() {
				ui.Box().Style(style.Width(2.5), style.Height(14), style.Radius(1.25), style.Background(style.Palette.Danger))
				ui.Text(sig.editErr).Style(style.Grow(1), style.FontSize(sizeSmall), style.LineHeight(1.4), style.TextColor(style.Palette.Danger))
				ui.ButtonBase().
					Style(style.Height(controlHit), style.Padding(0, 8), style.Radius(radiusSmall), styleFilledButtonHover).
					FocusRingOffset(-1).
					Label(func() string { return texts.Get().retry }).
					OnClick(func() {
						if !sig.editBusy.Peek() {
							s.saveEdit()
						}
					}).
					Children(func() {
						ui.Text(func() string { return texts.Get().retry }).
							Style(style.FontSize(sizeSmall), style.FontWeight(style.Semibold), style.TextColor(style.Palette.Danger))
					})
			})
		})
	})
	_ = c
}

func (s *State) saveButton(texts *ui.Memo[text]) {
	sig := s.sig()
	canSave := func() bool {
		if sig.editBusy.Get() || pendingStaging(sig.editPending.Get()) {
			return false
		}
		if strings.TrimSpace(sig.editBody.Get()) != "" {
			return true
		}
		_ = sig.editRemovedVer.Get()
		if pendingStaged(sig.editPending.Get()) > 0 {
			return true
		}
		for _, a := range sig.editExisting {
			if !sig.editRemoved[a.ID] {
				return true
			}
		}
		return false
	}

	ui.ButtonBase().
		Style(
			style.Height(controlButton), style.Padding(0, 12), style.Radius(radiusControl),
			style.When(canSave, stylePrimaryHover),
			style.When(func() bool { return !canSave() }, style.Of(
				style.Background(colDisabledBtnBg),
			)),
		).
		FocusRingOffset(-1).
		Label(func() string { return texts.Get().saveEdit }).
		Disabled(func() bool { return !canSave() }).
		OnClick(func() {
			if canSave() {
				s.saveEdit()
			}
		}).
		Children(func() {
			ui.Show(sig.editBusy, func() {
				ui.Spinner().Style(style.Width(12), style.Height(12)).Label(func() string { return texts.Get().saveEdit })
			}, func() {
				ui.Text(func() string { return texts.Get().saveEdit }).
					Style(
						style.FontSize(sizeSmall), style.FontWeight(500),
						style.TextColor(func() style.Color {
							if canSave() {
								return style.Palette.AccentText
							}
							return style.Palette.TextMuted
						}),
					)
			})
		})
}

// markdownBody 画一条记录的正文，并在超过 12 行时折到 6 行。
func (s *State) markdownBody(c *ui.Context, ev app.EntryView, renderBody func() string, texts *ui.Memo[text], g *ui.Memo[geometry], textW func() float32) {
	id := ev.Entry.ID
	expandedSig := s.mdExpandedSig(id)
	overflowSig := s.mdOverflowSig(id, utf8.RuneCountInString(ev.Entry.Body) > longBodyRunes || looksLong(ev.Entry.Body, g.Peek().bodyW))
	opts := s.markdownOptions(id, c, g.Peek())

	longTruncated := ui.NewMemo(func() bool {
		return !expandedSig.Get() && utf8.RuneCountInString(ev.Entry.Body) > longBodyRunes
	})
	srcFn := func() string {
		if longTruncated.Get() {
			return truncateMarkdownPrefix(ev.Entry.Body, 20, longPrefixMax)
		}
		return renderBody()
	}
	maxH := func() float32 {
		if expandedSig.Get() || !overflowSig.Get() {
			return 1e6
		}
		return float32(collapsedLines) * g.Get().bodyLineH()
	}

	ui.Column().Style(style.Width(textW), style.Gap(4)).Children(func() {
		var md ui.Element
		ui.Column().Style(
			style.Width(textW),
			style.MaxHeight(maxH),
			style.Overflow(style.Clip),
		).Children(func() {
			md = markdown.View(srcFn, opts).Style(style.Width(textW))
		})

		mdSize := md.Size()
		ui.Watch(func() float32 {
			_ = longTruncated.Get()
			_ = g.Get().bodyLineH()
			return mdSize.Get().Height
		}, func(h, _ float32) {
			if longTruncated.Peek() {
				overflowSig.Set(true)
				return
			}
			if h > 0 {
				overflowSig.Set(h > float32(overflowLines)*g.Peek().bodyLineH())
			}
		})

		ui.Show(overflowSig, func() {
			s.collapseButton(expandedSig, texts)
		})
	})
}

// truncateMarkdownPrefix 在长正文未展开时截取前 maxLines 行或 maxRunes 个字符的安全换行边界。
func truncateMarkdownPrefix(body string, maxLines, maxRunes int) string {
	lines := 0
	runes := 0
	lastNewline := -1
	for idx, r := range body {
		if r == '\n' {
			lines++
			lastNewline = idx
			if lines >= maxLines {
				return body[:idx]
			}
		}
		runes++
		if runes >= maxRunes {
			if lastNewline > 0 {
				return body[:lastNewline]
			}
			return body[:idx]
		}
	}
	return body
}

// looksLong 估算正文是否超过 12 行：CJK 按 16px、ASCII 按 8px 计宽。
func looksLong(body string, width float32) bool {
	if width <= 0 {
		width = 520
	}
	var w float32
	lines := 1
	for _, r := range body {
		switch {
		case r == '\n':
			lines++
			w = 0
		case r == '\r':
		case r < 0x80:
			w += 8
		default:
			w += 16
		}
		if lines > overflowLines || w > overflowLines*width {
			return true
		}
	}
	return false
}

// markdownOptions 把 v2 的字体与颜色交给 markdown 视图。
func (s *State) markdownOptions(id string, c *ui.Context, g geometry) *markdown.Options {
	th := markdown.DefaultTheme(c.Theme())
	th.FontSize = g.bodySize
	th.LineHeight = g.bodyLH
	th.Text = style.Palette.Text
	th.Muted = style.Palette.TextMuted
	th.Link = style.Palette.Accent
	th.LinkWeight = 500
	th.Strong = style.Palette.Text
	th.Code = style.Palette.Text
	th.CodeFont = "SF Mono"
	th.CodeSize = 0.75
	th.CodeBackground = colInlineCodeBg
	th.CodeBlockBackground = colLightChipBg
	th.CodeBlockBorder = style.Palette.Border
	th.CodeBlockRadius = 6
	th.CodeBlockPadding = 0.85
	th.QuoteBar = style.Palette.BorderStrong
	th.QuoteText = style.Palette.TextMuted
	th.QuoteBarWidth = 2
	th.Rule = style.Palette.Border
	th.Mark = style.Palette.Selection
	th.Checkbox = colCheckbox
	opts := &markdown.Options{
		Theme:          th,
		ShareSelection: true,
	}
	if s.Host == HostMain {
		opts.OnTask = func(line int, checked bool) {
			s.toggleTask(id, line, checked)
		}
	} else if g.preview {
		opts.OnLink = func(string) {}
	}
	return opts
}

func (s *State) toggleTask(id string, line int, checked bool) {
	if s.Actions == nil {
		return
	}
	s.Actions.ToggleTask(id, line, checked, func(ev app.EntryView, err error) {
		if err != nil {
			return
		}
		s.updateEntry(ev)
		s.refreshUnexportedDays()
		if s.OnEntryUpdated != nil {
			s.OnEntryUpdated(ev)
		}
	})
}

func (s *State) collapseButton(expandedSig *ui.Signal[bool], texts *ui.Memo[text]) {
	label := func() string {
		t := texts.Get()
		if expandedSig.Get() {
			return t.collapse
		}
		return t.expand
	}
	ui.ButtonBase().Group().
		Style(
			style.Height(controlHit), style.Padding(4, 6), style.Radius(radiusSmall),
			style.AlignSelf(style.Start), style.NoShrink(true), stylePaperHover,
		).
		FocusRingOffset(-1).
		Label(label).
		OnClick(func() {
			expandedSig.Update(func(v bool) bool { return !v })
		}).
		Children(func() {
			ui.Text(label).Style(
				style.FontSize(sizeMeta),
				style.TextColor(style.Palette.TextMuted),
				style.GroupHover(style.TextColor(style.Palette.Text), style.Underline(true)),
				ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
			)
		})
}

// emptyTodayRow 是今天没有记录时的静谧空态提示；与正文左缘对齐。
func (s *State) emptyTodayRow(texts *ui.Memo[text], g *ui.Memo[geometry]) {
	ui.Row().Style(
		style.Width(func() float32 { return g.Get().contentW }),
		style.Padding(func() style.Edges { return style.Pad(28, 0, 28, g.Get().bodyX) }),
		style.When(func() bool { return s.Host == HostMain }, style.Background(style.Palette.Background)),
	).Children(func() {
		ui.Row().Style(
			style.Width(func() float32 { return g.Get().bodyW }),
			style.Align(style.Center),
			style.Gap(10),
		).Children(func() {
			ui.Box().Style(
				style.Width(28), style.Height(28), style.Radius(14),
				style.Background(colLightChipBg),
				style.NoShrink(true),
				style.Align(style.Center), style.Justify(style.Center),
			).Children(func() {
				ui.Icon(iconEntryDoc).Style(style.Width(13), style.Height(13), style.TextColor(colFilterMutedIcon))
			})
			ui.Text(func() string { return texts.Get().emptyToday }).
				Style(
					style.Grow(1),
					style.FontSize(13.5), style.LineHeight(1.6),
					style.TextColor(style.Palette.TextMuted),
				)
		})
	})
}

// composerBlock 是静谧轻输入卡 + 时间轴对齐；始终属于今天。
func (s *State) composerBlock(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	var block ui.Element
	block = ui.Column().
		Style(
			style.Width(func() float32 { return g.Get().contentW }),
			style.Padding(4, 0, 12, 0),
			style.When(func() bool { return s.Host == HostMain }, style.Background(style.Palette.Background)),
		).
		OnFileDragOver(sig.composerDrag.Set).
		OnFileDrop(func(files []string) {
			if len(files) > 0 {
				sig.composerExpanded.Set(true)
				s.addPendingFiles(files, sig.composerPending)
			}
		})

	ui.Effect(func() {
		sig.composerDrag.Get()
		texts.Get()
		g.Get()
		block.Repaint()
	})

	block.Children(func() {
		ui.Show(sig.composerExpanded, func() {
			s.composerExpanded(c, texts, g)
		}, func() {
			s.composerCollapsed(c, texts, g)
		})
	})
}

// composerCollapsed 是无硬边柔和面块输入卡（收起态）：主窗口左槽显示等宽时间，呼吸圆点与文本分别对齐脊线和正文轴。
func (s *State) composerCollapsed(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	hasDraft := ui.NewMemo(func() bool {
		return sig.draft.Get() != "" || len(sig.composerTags.Get()) > 0 || len(sig.composerPending.Get()) > 0
	})
	inputW := func() float32 {
		curG := g.Get()
		padL := float32(7)
		gap := float32(9)
		rightW := float32(106)
		if curG.panel {
			padL = 12
			gap = 8
			rightW = 34
		} else if curG.narrow {
			rightW = 68
		}
		if hasDraft.Get() {
			rightW += 42
		}
		w := curG.bandW() - padL - 10 - 6 - gap - rightW
		if w < 100 {
			return 100
		}
		return w
	}

	ui.Row().Style(style.Width(func() float32 { return g.Get().contentW }), style.Align(style.Center)).Children(func() {
		if !g.Peek().panel {
			ui.Box().Style(style.Width(func() float32 { return g.Get().timePadL }))
			ui.Text(func() string {
				if s.Clock != nil {
					_ = s.Clock.Get()
				}
				_ = texts.Get()
				return s.clockNow(s.nowAtSig())
			}).Style(
				styleMonoNum,
				style.Width(func() float32 { return g.Get().timeSlot }),
				style.TextAlign(style.End), style.NoWrap(true),
				style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted),
			)
			ui.Box().Style(style.Width(func() float32 {
				curG := g.Get()
				return curG.bandX() - curG.timePadL - curG.timeSlot
			}))
		} else {
			ui.Box().Style(style.Width(func() float32 { return g.Get().bandX() }))
		}

		var card ui.Element
		card = ui.Row().Style(
			style.Width(func() float32 { return g.Get().bandW() }),
			style.Height(func() float32 { return g.Get().composerH }),
			style.Padding(func() style.Edges {
				if g.Get().panel {
					return style.Pad(0, 10, 0, 12)
				}
				return style.Pad(0, 10, 0, 7)
			}),
			style.Gap(func() float32 {
				if g.Get().panel {
					return 8
				}
				return 9
			}),
			style.Radius(radiusCard),
			style.Align(style.Center),
			style.Cursor(style.CursorPointer),
			style.Background(style.Palette.Surface),
			style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: colInsetTrack, Inset: true}),
			style.BorderWidth(1),
			style.BorderColor(style.Transparent),
			style.Hover(style.Background(colSurface2), style.BorderColor(style.Palette.BorderStrong), style.Shadow(style.BoxShadow{Y: 2, Blur: 8, Color: colCardShadow})),
			style.When(sig.composerDrag.Get, style.Of(
				style.Background(style.Palette.SurfaceHover),
				style.BorderStyle(style.Dashed),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Accent),
			)),
			ui.Animate(&ui.Transition{Colors: true, Shadow: true, Animation: hoverAnim}),
		).OnClick(func() {
			if !sig.composerExpanded.Peek() {
				sig.composerRing.Set(false)
				sig.composerPendingFocus = true
				sig.composerExpanded.Set(true)
			}
		})
		card.DrawOver(func(p *ui.Painter, box ui.Rect) {
			if sig.composerDrag.Peek() {
				s.drawDropHint(p, box, true, texts.Peek(), 0)
			}
			if sig.composerRing.Peek() || card.FocusVisible() {
				p.Border(inset(box, 1), style.Palette.Focus, 2, radiusCard)
			}
		})
		ui.Effect(func() {
			_ = sig.composerRing.Get() || card.FocusVisible() || sig.composerDrag.Get()
			card.Repaint()
		})

		card.Children(func() {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(style.Palette.Accent), style.NoShrink(true))
			ui.Box().Style(style.Padding(0, 0, 1, 0)).Children(func() {
				s.input(c, texts, g, inputW, 1, 1, 1.25, false)
			})
			ui.Row().Style(style.Grow(1), style.Justify(style.End), style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Show(hasDraft, func() {
					ui.Box().Style(style.NoShrink(true), style.Padding(2, 6), style.Radius(radiusSmall), style.Background(style.Palette.Selection)).Children(func() {
						ui.Text(func() string { return texts.Get().draftLabel }).
							Style(style.NoWrap(true), style.FontSize(sizeMicro), style.FontWeight(style.Medium), style.TextColor(style.Palette.Accent))
					})
				})
				if s.Host != HostEdge {
					ui.Show(func() bool { return !g.Get().panel && !g.Get().narrow }, func() {
						ui.Box().Style(style.NoShrink(true), style.Padding(2, 6), style.Radius(radiusSmall), style.Background(colLightChipBg)).Children(func() {
							ui.Text(func() string { return texts.Get().nowLabel }).
								Style(style.NoWrap(true), style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
						})
					})
				}
				s.attachButton(func() string { return texts.Get().addAttachment }, func() {
					s.pickFiles(func(files []string) {
						sig.composerPendingFocus = true
						sig.composerExpanded.Set(true)
						ui.Flush()
						sig.composerFocusSeq.Update(func(n uint64) uint64 { return n + 1 })
						s.addPendingFiles(files, sig.composerPending)
					})
				})
				ui.Show(func() bool { return !g.Get().narrow }, func() {
					ui.Box().Style(style.NoShrink(true), style.Padding(2, 5), style.Radius(radiusSmall), style.Background(colKeycapBg)).Children(func() {
						ui.Text("⌘↩").Style(styleMonoNum, style.NoWrap(true), style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
					})
				})
			})
		})
	})
}

// composerExpanded 是展开后的轻输入卡：主窗口对齐正文轴线，柔和抬升投影与顶部内高光。
func (s *State) composerExpanded(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	innerW := func() float32 {
		curG := g.Get()
		if curG.panel {
			return curG.bandW() - 24
		}
		return curG.bandW() - 36
	}

	ui.Row().Style(style.Width(func() float32 { return g.Get().contentW }), style.Align(style.Start)).Children(func() {
		if !g.Peek().panel {
			ui.Box().Style(style.Width(func() float32 { return g.Get().timePadL }))
			ui.Box().Style(style.Padding(14, 0, 0, 0)).Children(func() {
				ui.Text(func() string {
					if s.Clock != nil {
						_ = s.Clock.Get()
					}
					_ = texts.Get()
					return s.clockNow(s.nowAtSig())
				}).Style(
					styleMonoNum,
					style.Width(func() float32 { return g.Get().timeSlot }),
					style.TextAlign(style.End), style.NoWrap(true),
					style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted),
				)
			})
			ui.Box().Style(style.Width(func() float32 {
				curG := g.Get()
				return curG.bandX() - curG.timePadL - curG.timeSlot
			}))
		} else {
			ui.Box().Style(style.Width(func() float32 { return g.Get().bandX() }))
		}

		var card ui.Element
		card = ui.Column().Style(
			style.Width(func() float32 { return g.Get().bandW() }),
			style.Padding(func() style.Edges {
				if g.Get().panel {
					return style.Pad(12)
				}
				return style.Pad(12, 14, 12, 22)
			}),
			style.Radius(radiusCard),
			style.Background(colSurface2),
			style.BorderWidth(1),
			style.BorderColor(func() style.Color {
				if sig.composerFocused.Get() {
					return style.Palette.Focus
				}
				return style.Palette.BorderStrong
			}),
			style.Shadow(
				style.BoxShadow{Y: 3, Blur: 12, Color: colCardShadow},
				style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
			),
			style.When(sig.composerDrag.Get, style.Of(
				style.Background(style.Palette.SurfaceHover),
				style.BorderStyle(style.Dashed),
				style.BorderWidth(1),
				style.BorderColor(style.Palette.Accent),
			)),
			style.Gap(6),
			ui.Animate(&ui.Transition{Colors: true, Shadow: true, Animation: hoverAnim}),
		).ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerUp {
				sig.composerCollapseArm = false
			}
		})

		card.DrawOver(func(p *ui.Painter, box ui.Rect) {
			if sig.composerDrag.Peek() {
				s.drawDropHint(p, box, true, texts.Peek(), 0)
			}
			if sig.composerRing.Peek() {
				p.Border(inset(box, 1), style.Palette.Focus, 2, radiusCard)
			}
		})
		ui.Effect(func() {
			_ = sig.composerRing.Get() || sig.composerDrag.Get()
			card.Repaint()
		})

		card.Children(func() {
			s.input(c, texts, g, innerW, 3, 6, 0, true)
			s.tagRow(texts, innerW, sig.composerTags, sig.composerTagInput, sig.composerTagFocused, func() {
				s.setComposerTags(sig.composerTags.Peek())
				s.markDraftDirty(c)
			})
			s.composerTray(texts, g)

			ui.Row().Style(style.Width(innerW), style.Align(style.Center), style.Gap(8), style.Padding(6, 0, 0, 0)).Children(func() {
				ui.Row().Style(style.Align(style.Center), style.Gap(6)).Children(func() {
					ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(style.Palette.Accent))
					ui.Show(func() bool { return !g.Get().panel }, func() {
						ui.Text(func() string { return texts.Get().nowLabel }).
							Style(style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
					})
					ui.Show(func() bool { return g.Get().panel }, func() {
						ui.Text(func() string {
							if s.Clock != nil {
								_ = s.Clock.Get()
							}
							_ = texts.Get()
							return s.clockNow(s.nowAtSig())
						}).Style(styleMonoNum, style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
					})
				})
				ui.Box().Style(style.Grow(1))

				s.attachButton(func() string { return texts.Get().addAttachment }, func() {
					s.pickFiles(func(files []string) {
						sig.composerFocusSeq.Update(func(n uint64) uint64 { return n + 1 })
						s.addPendingFiles(files, sig.composerPending)
					})
				})

				ui.Show(func() bool { return !g.Get().panel }, func() {
					ui.ButtonBase().
						Style(style.Height(controlButton), style.Padding(0, 8), style.Radius(radiusSmall), stylePaperHover).
						FocusRingOffset(-1).
						Label(func() string { return texts.Get().collapse }).
						OnClick(func() {
							sig.composerExpanded.Set(false)
							sig.composerRing.Set(false)
						}).
						Children(func() {
							ui.Text(func() string { return texts.Get().collapse }).
								Style(style.FontSize(sizeSmall), style.TextColor(style.Palette.TextMuted))
						})
				})

				ui.Show(func() bool { return !g.Get().narrow }, func() {
					ui.Box().Style(style.Padding(2, 5), style.Radius(radiusSmall), style.Background(colKeycapBg)).Children(func() {
						ui.Text("⌘↩").Style(styleMonoNum, style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
					})
				})
				s.recordButton(texts)
			})

			ui.Show(func() bool { return sig.composerErr.Get() != "" }, func() {
				s.errorLine(texts, g)
			})
		})
	})
}

// input 是收起/展开两态的正文输入。
func (s *State) input(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry], width func() float32, minLines, maxLines int, lineHeight float32, expanded bool) {
	sig := s.sig()
	lhFn := func() float32 {
		if lineHeight > 0 {
			return lineHeight
		}
		return g.Get().bodyLH
	}

	var in *ui.TextAreaElement
	in = ui.TextAreaBase(sig.draft).
		Lines(minLines, maxLines).
		Placeholder(func() string { return texts.Get().placeholder }).
		OnChange(func() {
			s.Draft = sig.draft.Peek()
			sig.composerComposing = in.Composing()
			sig.composerErr.Set("")
			s.markDraftDirty(c)
			if !expanded && !sig.composerExpanded.Peek() {
				sig.composerPendingFocus = true
				sig.composerExpanded.Set(true)
			}
		})

	in.Style(
		style.Width(width),
		style.TextColor(style.Palette.Text),
		style.FontSize(func() float32 { return g.Get().bodySize }),
		style.LineHeight(lhFn),
		style.PlaceholderColor(colPlaceholder),
	).
		Label(func() string { return texts.Get().composerName }).
		OnClick(func() {
			sig.composerRing.Set(false)
			if !expanded && !sig.composerExpanded.Peek() {
				sig.composerPendingFocus = true
				sig.composerExpanded.Set(true)
			}
		}).
		OnFocus(func(focused bool) {
			sig.composerFocused.Set(focused)
			if focused {
				sig.composerPendingFocus = false
				if sig.selectedID.Peek() != "" {
					sig.keyboardNav.Set(false)
					sig.selectedID.Set("")
				}
			} else {
				sig.composerRing.Set(false)
			}
		})

	if expanded {
		if sig.composerPendingFocus {
			sig.composerPendingFocus = false
			in.AutoFocus()
		}
		ui.Watch(sig.composerFocusSeq.Get, func(seq, prev uint64) {
			if prev > 0 && seq > prev {
				in.Focus()
			}
		})
	}
}

func (s *State) recordButton(texts *ui.Memo[text]) {
	sig := s.sig()
	canRecord := func() bool {
		if s.Actions == nil || sig.composerSubmitting.Get() {
			return false
		}
		pending := sig.composerPending.Get()
		if pendingStaging(pending) {
			return false
		}
		return strings.TrimSpace(sig.draft.Get()) != "" || pendingStaged(pending) > 0
	}

	ui.ButtonBase().
		Style(
			style.Height(controlButton), style.Padding(0, 14), style.Radius(radiusControl),
			style.When(canRecord, stylePrimaryHover),
			style.When(func() bool { return !canRecord() }, style.Of(
				style.Background(colDisabledBtnBg),
			)),
		).
		FocusRingOffset(-1).
		Label(func() string { return texts.Get().record }).
		Disabled(func() bool { return !canRecord() }).
		OnClick(func() {
			if canRecord() {
				s.submit()
			}
		}).
		Children(func() {
			ui.Show(sig.composerSubmitting, func() {
				ui.Spinner().Style(style.Width(12), style.Height(12)).Label(func() string { return texts.Get().record })
			}, func() {
				ui.Text(func() string { return texts.Get().record }).
					Style(
						style.FontSize(sizeSmall), style.FontWeight(500),
						style.TextColor(func() style.Color {
							if canRecord() {
								return style.Palette.AccentText
							}
							return style.Palette.TextMuted
						}),
					)
			})
		})
}

func (s *State) errorLine(texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	errW := func() float32 {
		curG := g.Get()
		if curG.panel {
			return curG.bandW() - 24
		}
		return curG.bandW() - 36
	}
	ui.Row().Style(
		style.Width(errW),
		style.Align(style.Center),
		style.Gap(8),
		style.Padding(8, 10),
		style.Margin(4, 0, 0, 0),
		style.Radius(radiusControl),
		style.Background(colDangerHoverBg),
	).Children(func() {
		ui.Box().Style(style.Width(2.5), style.Height(14), style.Radius(1.25), style.Background(style.Palette.Danger))
		ui.Text(sig.composerErr).Style(style.Grow(1), style.FontSize(sizeSmall), style.LineHeight(1.4), style.TextColor(style.Palette.Danger))
		ui.ButtonBase().
			Style(style.Height(controlHit), style.Padding(0, 8), style.Radius(radiusSmall), styleFilledButtonHover).
			FocusRingOffset(-1).
			Label(func() string { return texts.Get().retry }).
			OnClick(s.submit).
			Children(func() {
				ui.Text(func() string { return texts.Get().retry }).
					Style(style.FontSize(sizeSmall), style.FontWeight(style.Semibold), style.TextColor(style.Palette.Danger))
			})
	})
}

// metaRow 是记录下方的一行无硬边微胶囊标签；点击标签按它筛选。
func (s *State) metaRow(ev app.EntryView, texts *ui.Memo[text]) {
	sig := s.sig()
	ui.Row().Style(style.Wrap(true), style.GapX(6), style.GapY(4)).Children(func() {
		for i := range ev.Tags {
			tag := ev.Tags[i]
			if s.Host == HostEdge {
				ui.Box().Style(style.Padding(2, 7), style.Radius(radiusPill), style.Background(colLightChipBg)).Children(func() {
					ui.Text("#"+tag.Name).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
				})
				continue
			}
			hitTag := func() bool {
				return s.isSearchActive() && tagMatchesQuery(tag, sig.searchAppliedQuery.Get())
			}
			ui.ButtonBase().Group().
				Style(
					style.Height(21), style.Padding(0, 8), style.Radius(radiusPill),
					style.NoShrink(true), style.Cursor(style.CursorPointer),
					style.Background(colLightChipBg),
					style.When(hitTag, style.Background(style.Palette.Selection)),
					style.Hover(style.Background(colLightChipHover)),
					style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.97)),
					ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
				).
				FocusRingOffset(-1).
				Label(func() string { return texts.Get().filterByTagName(tag.Name) }).
				OnClick(func() { s.setFilter(&tag) }).
				Children(func() {
					ui.Text("#"+tag.Name).Style(
						style.FontSize(11),
						style.TextColor(style.Palette.TextMuted),
						style.When(hitTag, style.TextColor(style.Palette.Accent), style.FontWeight(style.Medium)),
						style.GroupHover(style.TextColor(style.Palette.Text)),
						style.GroupPressed(style.TextColor(style.Palette.Text)),
						ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
					)
				})
		}
	})
}

// clock 按记录发生时的时区偏移显示时间。
func (s *State) clock(e model.Entry) string {
	return formatClock(e.CreatedAt.In(time.FixedZone("", e.TZOffsetMin*60)), s.timeFormat(), s.localeTag())
}

func (s *State) clockNow(t time.Time) string { return formatClock(t, s.timeFormat(), s.localeTag()) }

// dayNumber 返回印章上的日：26。
func dayNumber(d model.Day) string {
	tm := d.Time(time.Local)
	if tm.IsZero() {
		return "?"
	}
	return fmt.Sprintf("%02d", tm.Day())
}

func inset(r ui.Rect, by float32) ui.Rect {
	return ui.Rect{X: r.X + by, Y: r.Y + by, W: r.W - 2*by, H: r.H - 2*by}
}

// loadingRow 是分页加载超过 150ms 后的小 spinner 行。
func (s *State) loadingRow(texts *ui.Memo[text], g *ui.Memo[geometry]) {
	ui.Row().Style(
		style.Width(func() float32 { return g.Get().bodyEnd() }),
		style.Height(36),
		style.PaddingStart(func() float32 { return g.Get().bodyX }),
		style.Align(style.Center), style.Gap(8),
	).Children(func() {
		ui.Spinner().Style(style.Width(12), style.Height(12)).Label(func() string { return texts.Get().loading })
		ui.Text(func() string { return texts.Get().loading }).
			Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)
	})
}

// bottomSpacerRow 给列表末尾留出呼吸空间，避免最后一条记录的标签贴边裁切。
func (s *State) bottomSpacerRow(g *ui.Memo[geometry]) {
	ui.Box().Style(
		style.Width(func() float32 { return g.Get().contentW }),
		style.Height(28),
		style.When(func() bool { return s.Host == HostMain }, style.Background(style.Palette.Background)),
	)
}
