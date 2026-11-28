// Package view 是 MyGo 的视图函数：状态进、界面出。
//
// 视图不做 IO、不开 goroutine、不持有跨帧的可变引用；所有数据由用例层
// 预先取好。列表一律用 ui.List 虚拟化，按天分组的标题用 ListState.Header。
package view

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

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

// draftDelay 是草稿静默写入前的停顿。设计说明 §4.3。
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
	Search          (query, tagKey string, after *app.TimelineCursor, done func(app.SearchPage, error))
	TagUsages       (done func([]model.TagUsage, error))
	AllTagUsages    (done func([]app.TagOverview, error))
	RenameTag       (id int64, newName, confirmTitle, confirmFmt, confirmBtn, cancelBtn string, done func(app.TagRenameResult, bool, error))
	MergeTag        (fromID, toID int64, title, message, confirmBtn, cancelBtn string, done func(model.Tag, bool, error))
	DeleteTag       (id int64, title, message, confirmBtn, cancelBtn string, done func(bool, error))
	CleanUnusedTags (done func(int, error))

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

// State 是主窗口的全部界面状态。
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
	previewProbeSeq  int
	previewProbeSent int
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
	// draftTouched 是最近一次修改草稿的时间；退出时两个宿主取较新的。
	draftTouched time.Time

	// uiLang 是上一帧解析出的实际语言；回调没有 Context 时用它。
	uiLang Lang

	list        ui.ListState
	composer    composerState
	railPressed bool
	uiTheme  *ui.Theme
	// md 记住每条正文的测量结果与折叠状态；只在本次会话内有效。
	md map[string]*mdState

	loadingMore   bool
	loadingSince  time.Time
	loadingShown  bool
	backspaceDown bool
	selected      int
	selectionSet  bool
	keyboardNav   bool
	hoverRow      int
	hoverSet      bool
	visible       []row
	edit          *editState
	undo          *undoState
	flash         *flashState
	pendingToast  *toastRequest
	errBar        *errorBar

	// viewportH 是上一帧窗口高度，空结果占位用。
	viewportH float32

	// Clock 是主窗口与设置窗口共享的时间格式。
	Clock *ClockPrefs

	// export 非 nil 时显示导出进度层。
	export *exportState

	// trash 非 nil 时主窗口显示回收站；trashReturn 是返回时间线后的落点。
	trash       *trashState
	trashReturn *trashReturnState

	// 搜索与标签筛选；绘制与查询调度在 search.go / topbar.go。
	search       searchState
	filterTag     *model.Tag
	filterOpen    bool
	filterQuery   string
	filterFocused bool
	tagUsages     []model.TagUsage
	tagOverviews []app.TagOverview
	tagsLoaded   bool
	tagsLoading  bool
	tagEdit      *tagEditState
	tagMerge     *tagMergeState

	// 月历跳转与历史日期定位；绘制与交互在 calendar.go。
	calendarOpen   bool
	calendarYear   int
	calendarMonth  time.Month
	days           []model.Day
	daysLoaded     bool
	daysLoading    bool
	jumpedDay      model.Day
	pendingJumpDay model.Day
	jumpFlashDay   model.Day
	jumpFlashUntil time.Time

	// 图片缓存与预览层；附件相关的绘制在 attachments.go。
	images       map[string]*imageState
	imageTick    int64
	missingFiles map[string]bool
	probedFiles  map[string]bool
	preview      *previewState

	pendingMenu MenuAction
}

// MenuAction 表示由原生菜单栏排队到下一帧执行的动作。
type MenuAction uint8

const (
	MenuNone MenuAction = iota
	MenuSearch
	MenuCalendar
	MenuFilter
	MenuTrash
	MenuExport
)

// QueueMenuAction 排队一个原生菜单触发的动作，等下一帧拿到 Context 后执行。
func (s *State) QueueMenuAction(a MenuAction) {
	s.pendingMenu = a
}

func (s *State) applyPendingMenu(c *ui.Context) {
	a := s.pendingMenu
	if a == MenuNone {
		return
	}
	s.pendingMenu = MenuNone
	switch a {
	case MenuSearch:
		if s.trash != nil {
			s.exitTrash(c)
		}
		s.calendarOpen = false
		s.openSearch(c)
	case MenuCalendar:
		if s.trash != nil {
			s.exitTrash(c)
		}
		s.openCalendar(c, "")
	case MenuFilter:
		if s.trash != nil {
			s.exitTrash(c)
		}
		s.openFilter(c)
	case MenuTrash:
		s.enterTrash(c)
	case MenuExport:
		s.chooseExport(c)
	}
}

type mdState struct {
	updated  time.Time
	height   float32
	overflow bool
	expanded bool
}

type editState struct {
	id         string
	body       string
	tags       []model.TagKey
	tagInput   string
	existing   []model.Attachment
	pending    []attachmentDraft
	removed    map[string]bool
	busy       bool
	err        string
	focus      bool
	composing  bool
	tagFocused bool
	drag       bool
}

type undoState struct {
	ev app.EntryView
}

type flashState struct {
	id    string
	until time.Time
}

// toastRequest 由后台回调排队，等下一帧在视图里真正显示：
// Context.Toast 只能在构建视图时调用。
type toastRequest struct {
	id, title, action string
	timeout           time.Duration
	onAction          func()
	onClose           func()
}

// composerState 是速记行的界面状态。除展开/提交外，其余是内部调度。
type composerState struct {
	inited          bool
	expanded        bool
	collapsePending bool
	submitting      bool
	composing       bool
	focused         bool
	tagFocused      bool
	focusNow        bool
	ring            bool // ⌘N 等键盘路径要求显示焦点环
	focusVisible    bool
	err             string

	saved     string // 最近一次写进库的草稿正文
	savedTags []model.TagKey
	tagInput  string
	dirty     bool
	due       time.Time

	scrollTop bool
	submitted string

	pending []attachmentDraft
	drag    bool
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
func (s *State) rows(today model.Day) []row {
	if s.trash != nil {
		return annotateSpine(s.trashRows(today))
	}
	if s.searchActive() {
		return annotateSpine(s.searchRows())
	}
	return annotateSpine(s.timelineRows(today))
}

// timelineRows 把今天的日期头与速记行放在最前，再按天分组。
//
// 跳转到更早历史切片（jumpedDay != ""）时顶部显示「回到今天」横条；
// 否则今天没有记录时日期头仍然出现，下面是空态（设计说明 §5.1）。
func (s *State) timelineRows(today model.Day) []row {
	out := make([]row, 0, len(s.Entries)+6)
	if s.jumpedDay != "" {
		out = append(out, row{kind: rowJumpBanner, day: s.jumpedDay})
		last := model.Day("")
		for _, ev := range s.Entries {
			if ev.Entry.Day != last {
				out = append(out, row{kind: rowHeader, day: ev.Entry.Day})
				last = ev.Entry.Day
			}
			out = append(out, row{kind: rowEntry, entry: ev})
		}
		if s.loadingShown {
			out = append(out, row{kind: rowLoading})
		}
		out = append(out, row{kind: rowBottomSpacer})
		return out
	}

	out = append(out, row{kind: rowHeader, day: today}, row{kind: rowComposer})

	hasToday := false
	for _, ev := range s.Entries {
		if ev.Entry.Day == today {
			hasToday = true
			break
		}
	}
	if !hasToday {
		out = append(out, row{kind: rowEmptyToday, day: today})
	}

	last := today
	for _, ev := range s.Entries {
		if ev.Entry.Day != last {
			out = append(out, row{kind: rowHeader, day: ev.Entry.Day})
			last = ev.Entry.Day
		}
		out = append(out, row{kind: rowEntry, entry: ev})
	}
	if s.loadingShown {
		out = append(out, row{kind: rowLoading})
	}
	out = append(out, row{kind: rowBottomSpacer})
	return out
}

// View 画主窗口。
func (s *State) View(c *ui.Context) {
	w, h := c.Size()
	if w <= 0 {
		w = 760
	}
	if h <= 0 {
		h = 820
	}
	g := geometryFor(w, s.timeFormat())

	dark := s.Theme == ThemeDark || (s.Theme == ThemeAuto && c.Theme().Dark)
	pal := PaletteFor(dark)
	s.uiTheme = pal.Theme()
	c.SetTheme(s.uiTheme)
	lang := s.Lang
	if lang == LangAuto {
		lang = Lang(c.Locale())
	}
	s.uiLang = lang
	t := textFor(lang)

	now := s.nowAt(c)
	today := model.DayOf(now)
	s.viewportH = h
	s.initComposer()
	s.initSelection()
	s.applyPendingMenu(c)
	s.addPendingToast(c)
	s.handleTagBackspace(c)
	s.armDraft(c)
	s.armSearch(c)
	s.armLoading(c)
	s.bindKeys(c)
	if s.Live {
		// 让"现在"刻度在跨分钟时自己走。
		c.After(time.Minute)
	}
	s.expireFlash(c)
	s.expireJumpFlash(c)

	rows := s.rows(today)
	s.visible = rows
	s.list.Selected = &s.selected
	s.list.MoveAnimation = &ui.Animation{Duration: 180 * time.Millisecond}
	s.list.NearEnd = 8
	s.list.EndReached = func(int) {
		switch {
		case s.trash != nil:
			// 回收站一次取完，不分页。
		case s.searchActive():
			s.loadMoreSearch(c)
		default:
			s.loadMore(c)
		}
	}
	s.hoverSet = false
	s.list.Header = func(i int) bool {
		switch rows[i].kind {
		case rowSearchHeader, rowTrashHeader:
			return true
		}
		return false
	}
	s.list.Key = func(i int) any {
		switch r := rows[i]; r.kind {
		case rowHeader, rowSearchHeader:
			return "day:" + string(r.day)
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
			return "jump-banner"
		case rowBottomSpacer:
			return "bottom-spacer"
		default:
			return r.entry.Entry.ID
		}
	}
	s.list.Label = func(i int) string {
		switch r := rows[i]; r.kind {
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
			return t.noResults(s.search.appliedQuery)
		case rowTrashEmpty:
			return t.emptyTrash
		case rowLoading:
			return t.loadingImage
		case rowSearchStatus:
			return t.searchResults(s.search.total)
		case rowJumpBanner:
			return t.historyFromDay(t.dayLabel(r.day, today))
		case rowBottomSpacer:
			return ""
		default:
			if s.trash != nil {
				return s.trashClock(r.entry) + " " + r.entry.Entry.Body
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
	if s.PendingScroll != "" {
		for i, r := range rows {
			if r.kind == rowEntry && r.entry.Entry.ID == s.PendingScroll {
				s.selected = i
				s.selectionSet = true
				s.list.Choose(i)
				s.list.ScrollTo(i, ui.Center)
				break
			}
		}
		s.PendingScroll = ""
	}
	if s.pendingJumpDay != "" {
		for i, r := range rows {
			if r.kind == rowHeader && r.day == s.pendingJumpDay {
				s.list.ScrollTo(i, ui.Start)
				break
			}
		}
		s.pendingJumpDay = ""
	}
	if s.composer.scrollTop {
		s.list.ScrollTo(0, ui.Start)
		s.composer.scrollTop = false
	}
	if s.search.scrollTop {
		s.list.ScrollTo(0, ui.Start)
		s.search.scrollTop = false
	}
	if s.search.restoreID != "" {
		s.restoreScroll(rows)
	}
	s.applyTrashReturn(rows)

	headers := make(map[model.Day]ui.Element)
	var listEl ui.Element
	topH := s.topBarHeight(c)
	listH := h - topH
	if listH < 0 {
		listH = 0
	}
	ui.Column(c).Fill().Background(pal.Paper).ObserveInput(s.armComposerCollapse).Children(func() {
		s.topBar(c, t, pal, g, w)
		ui.Column(c).Width(w).Height(listH).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Fill().MaxWidth(g.contentW).Children(func() {
				listEl = ui.List(c, &s.list, len(rows), func(i int) {
					switch r := rows[i]; r.kind {
					case rowHeader:
						s.headerRow(c, r, today, t, pal, g, headers)
					case rowSearchHeader:
						s.searchHeaderRow(c, r, today, t, pal, g)
					case rowTrashHeader:
						s.trashHeaderRow(c, r, today, t, pal, g)
					case rowTrashEmpty:
						s.trashEmptyRow(c, t, pal, g)
					case rowLoading:
						s.loadingRow(c, t, pal, g)
					case rowSearchStatus:
						s.searchStatusRow(c, t, pal, g)
					case rowJumpBanner:
						s.jumpBannerRow(c, r, today, t, pal, g)
					case rowBottomSpacer:
						s.bottomSpacerRow(c, pal, g)
					case rowTrashEntry:
						s.trashEntryRow(c, r, today, t, pal, g, i)
					case rowComposer:
						s.composerBlock(c, t, pal, g)
					case rowEmptyToday:
						s.emptyTodayRow(c, t, pal, g)
					case rowNoResults:
						s.noResultsRow(c, t, pal, g)
					default:
						s.entryRow(c, r, today, t, pal, g, i)
					}
				}).Fill()
				// 日期头滚到顶部时换成 40px 紧凑条；头部还没滚过时保持整块。
				listEl = listEl.DrawOver(func(p *ui.Painter, box ui.Rect) {
					first, last := s.list.Visible()
					if last < 0 || first < 0 || first >= len(rows) {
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
							// 只有日期头滚过 (headerH-40) 之后才换成紧凑条；
							// 首屏的整块日期头必须保留。
							if r.Y > box.Y-(g.headerH-40) {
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
								p.Fill(ui.Rect{X: box.X, Y: top, W: box.W, H: bottom - top}, pal.Paper, 0)
							}
						}
					}
					p.Fill(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: 38}, pal.Paper, 0)
					p.Fill(ui.Rect{X: box.X + g.bandX(), Y: box.Y + 37, W: g.bandW(), H: 1}, pal.Border, 0)
					title := t.dayLabel(day, today)
					titleSpan := ui.Span{Text: title, Size: 13, Weight: 600, Color: pal.Ink}
					p.RichText(box.X+g.bandX(), box.Y+11, g.bandW(), titleSpan)
					if tw, _ := p.MeasureText(g.bandW(), titleSpan); tw > 0 {
						p.Text(box.X+g.bandX()+tw+8, box.Y+13, t.daySub(day, today), 11, pal.Muted)
					}
				})
			})
		})
	})
	s.finishList(c, listEl, rows)
	if !s.hoverSet && s.hoverRow != -1 {
		s.hoverRow = -1
		c.Invalidate()
	}
	s.trimImages()
	s.applyComposerCollapse(c)
	s.previewLayer(c, t, pal, w, h)
	s.exportLayer(c, t, pal)
	s.errorBarLayer(c, t, pal, g)
}

func (s *State) addPendingToast(c *ui.Context) {
	p := s.pendingToast
	if p == nil {
		return
	}
	s.pendingToast = nil
	c.AddToast(ui.Toast{
		ID: p.id, Title: p.title, Timeout: p.timeout,
		Action: p.action, OnAction: p.onAction, OnClose: p.onClose,
	})
}

func (s *State) queueToast(msg string) {
	s.pendingToast = &toastRequest{id: msg, title: msg}
}

// handleTagBackspace 用窗口的按键状态处理“输入框为空时退格删最后一个标签”。
// 聚焦的文本输入会先吃掉 Backspace，所以不在输入控件里监听。
func (s *State) handleTagBackspace(c *ui.Context) {
	down := c.KeyDown(ui.KeyBackspace)
	if down && !s.backspaceDown {
		switch {
		case s.composer.tagFocused && s.composer.tagInput == "" && len(s.ComposerTags) > 0:
			s.ComposerTags = s.ComposerTags[:len(s.ComposerTags)-1]
			s.composer.dirty = true
			c.Invalidate()
		case s.edit != nil && s.edit.tagFocused && s.edit.tagInput == "" && len(s.edit.tags) > 0:
			s.edit.tags = s.edit.tags[:len(s.edit.tags)-1]
			c.Invalidate()
		}
	}
	s.backspaceDown = down
}

func (s *State) initSelection() {
	if s.selectionSet {
		return
	}
	s.selectionSet = true
	s.selected = -1
	s.hoverRow = -1
}

// finishList 把选择限制在条目行，并处理 Enter 开始编辑。
func (s *State) finishList(c *ui.Context, listEl ui.Element, rows []row) {
	// 速记行拿到焦点时清掉列表选中：点击写作行不该顺带选中一条记录。
	if s.composer.focused {
		if s.selected >= 0 {
			s.keyboardNav = false
			s.list.Choose(-1)
		}
		return
	}
	// 鼠标点选不保留选中：主窗口用悬停与键盘导航，面板行只读。
	// 漏掉面板时，点日期头、速记卡这类不可选行会被下面归一成第一条记录。
	if s.trash == nil && !s.keyboardNav && s.selected >= 0 {
		s.list.Choose(-1)
	}
	if s.edit != nil {
		return
	}
	if s.selected >= 0 && (s.selected >= len(rows) || !selectableRow(rows[s.selected])) {
		s.list.Choose(firstEntryRow(rows))
	}
	if !listEl.Submitted() {
		return
	}
	if s.selected < 0 || s.selected >= len(rows) {
		return
	}
	r := rows[s.selected]
	if r.kind == rowTrashEntry && s.trash != nil {
		id := r.entry.Entry.ID
		s.trash.expanded[id] = !s.trash.expanded[id]
		c.Invalidate()
		return
	}
	if r.kind == rowEntry {
		s.startEdit(c, r.entry)
	}
}

// loadMore 滚到接近底部时取下一页；同一时间只允许一个请求。
func (s *State) loadMore(c *ui.Context) {
	if s.loadingMore || s.Next == nil || s.Actions == nil {
		return
	}
	s.loadingMore = true
	s.loadingSince = c.Now()
	s.loadingShown = false
	after := *s.Next
	s.Actions.More(after, func(page app.TimelinePage, err error) {
		s.loadingMore = false
		s.loadingSince = time.Time{}
		s.loadingShown = false
		if err != nil {
			s.showError(s.text().loadFailed, func() { s.errBar = nil; s.loadMore(c) })
			c.Invalidate()
			return
		}
		seen := make(map[string]struct{}, len(s.Entries))
		for _, e := range s.Entries {
			seen[e.Entry.ID] = struct{}{}
		}
		for _, e := range page.Entries {
			if _, ok := seen[e.Entry.ID]; ok {
				continue
			}
			seen[e.Entry.ID] = struct{}{}
			s.Entries = append(s.Entries, e)
		}
		s.Next = page.Next
		c.Invalidate()
	})
}

func selectableRow(r row) bool { return r.kind == rowEntry || r.kind == rowTrashEntry }

// armLoading 在分页超过 150ms 时显示一行小 spinner。
func (s *State) armLoading(c *ui.Context) {
	loading := s.loadingMore || s.search.loading
	if !loading {
		s.loadingSince = time.Time{}
		s.loadingShown = false
		return
	}
	if s.loadingSince.IsZero() {
		s.loadingSince = c.Now()
	}
	now := c.Now()
	due := s.loadingSince.Add(150 * time.Millisecond)
	if !s.loadingShown && now.Before(due) {
		c.After(due.Sub(now))
		return
	}
	s.loadingShown = true
}

func firstEntryRow(rows []row) int {
	for i, r := range rows {
		if selectableRow(r) {
			return i
		}
	}
	return -1
}

func (s *State) expireFlash(c *ui.Context) {
	if s.flash == nil {
		return
	}
	now := c.Now()
	if !now.Before(s.flash.until) {
		s.flash = nil
		return
	}
	c.After(s.flash.until.Sub(now))
}

// bindKeys 声明速记的键盘入口：⌘N 聚焦、⌘K 日历跳转、⌘↩ 提交、Esc 收起。
func (s *State) bindKeys(c *ui.Context) {
	c.OnWindowShortcut(ui.Cmd, ui.KeyN, func() {
		if s.trash != nil {
			return
		}
		if s.jumpedDay != "" {
			s.backToToday(c)
		}
		s.focusComposer(c)
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyK, func() {
		if s.trash != nil || s.edit != nil || s.preview != nil {
			return
		}
		if s.calendarOpen {
			s.calendarOpen = false
			c.Invalidate()
			return
		}
		s.openCalendar(c, "")
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyF, func() {
		if s.trash == nil {
			s.calendarOpen = false
			s.openSearch(c)
		}
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyComma, func() {
		if s.Actions != nil {
			s.Actions.OpenSettings()
		}
	})
	c.OnWindowShortcut(ui.Cmd|ui.Shift, ui.KeyE, func() { s.chooseExport(c) })
	c.OnWindowShortcut(ui.Cmd, ui.KeyEnter, func() {
		if s.trash != nil {
			return
		}
		if s.edit != nil {
			if !s.edit.composing {
				s.saveEdit(c)
			}
			return
		}
		if !s.composer.composing {
			s.submit(c)
		}
	})
	c.OnWindowShortcut(0, ui.KeyEscape, func() {
		switch {
		case s.preview != nil:
			s.preview = nil
			c.Invalidate()
		case s.calendarOpen:
			s.calendarOpen = false
			c.Invalidate()
		case s.tagEdit != nil:
			s.tagEdit = nil
			c.Invalidate()
		case s.tagMerge != nil:
			s.tagMerge = nil
			c.Invalidate()
		case s.filterOpen:
			s.filterOpen = false
			c.Invalidate()
		case s.trash != nil:
			s.exitTrash(c)
		case s.search.open || s.searchActive():
			s.clearSearch(c)
		case s.edit != nil:
			if !s.edit.composing {
				s.cancelEdit(c)
			}
		case s.composer.expanded:
			if !s.composer.composing {
				s.composer.expanded = false
				c.Invalidate()
			}
		case s.selected >= 0:
			s.keyboardNav = false
			s.list.Choose(-1)
			c.Invalidate()
		}
	})
	c.OnWindowShortcut(0, ui.KeyDown, func() { s.arrow(c, 1) })
	c.OnWindowShortcut(0, ui.KeyUp, func() { s.arrow(c, -1) })
	c.OnWindowShortcut(0, ui.KeySpace, func() { s.space(c) })
	c.OnWindowShortcut(0, ui.KeyBackspace, func() { s.deleteKey(c) })
	c.OnWindowShortcut(0, ui.KeyDelete, func() { s.deleteKey(c) })
	c.OnWindowShortcut(ui.Cmd, ui.KeyZ, func() { s.undoKey(c) })
}

func (s *State) arrow(c *ui.Context, dir int) {
	if s.edit != nil || s.preview != nil || c.FocusTakesText() {
		return
	}
	s.moveSelection(c, dir)
}

func (s *State) space(c *ui.Context) {
	if s.edit != nil || s.preview != nil || c.FocusTakesText() || s.selected < 0 || s.selected >= len(s.visible) {
		return
	}
	r := s.visible[s.selected]
	if s.trash != nil {
		if r.kind == rowTrashEntry && s.trash.expanded != nil {
			id := r.entry.Entry.ID
			s.trash.expanded[id] = !s.trash.expanded[id]
			c.Invalidate()
		}
		return
	}
	if r.kind != rowEntry {
		return
	}
	st := s.md[r.entry.Entry.ID]
	if st == nil || !st.overflow {
		return
	}
	st.expanded = !st.expanded
	c.Invalidate()
}

func (s *State) deleteKey(c *ui.Context) {
	if s.edit != nil || s.preview != nil || s.trash != nil || c.FocusTakesText() {
		return
	}
	s.deleteSelected(c)
}

func (s *State) undoKey(c *ui.Context) {
	if s.edit != nil || s.preview != nil || s.trash != nil || c.FocusTakesText() {
		return
	}
	s.restoreUndo(c)
}

func (s *State) initComposer() {
	if s.composer.inited {
		return
	}
	s.composer.inited = true
	s.composer.saved = s.Draft
	s.composer.savedTags = cloneTagKeys(s.ComposerTags)
}

// armDraft 在输入停顿 draftDelay 后把草稿交给用例层。
//
// 视图只排一次计时与一次后台调用；写入顺序由 app 保证。
func (s *State) armDraft(c *ui.Context) {
	now := c.Now()
	if s.composer.dirty {
		s.composer.dirty = false
		s.composer.due = now.Add(draftDelay)
	}
	if s.composer.due.IsZero() {
		return
	}
	if now.Before(s.composer.due) {
		c.After(s.composer.due.Sub(now))
		return
	}
	s.composer.due = time.Time{}
	if s.Actions == nil {
		return
	}
	if s.Draft == s.composer.saved && tagsEqual(s.ComposerTags, s.composer.savedTags) {
		return
	}
	body := s.Draft
	tags := TagNames(s.ComposerTags)
	s.Actions.SaveDraft(body, tags, func(err error) {
		if err == nil {
			s.composer.saved = body
			s.composer.savedTags = cloneTagKeys(s.ComposerTags)
		}
	})
}

func (s *State) nowAt(c *ui.Context) time.Time {
	if s.Live && c != nil {
		return c.Now()
	}
	if !s.Now.IsZero() {
		return s.Now
	}
	if c != nil {
		return c.Now()
	}
	return time.Now()
}

func (s *State) focusComposer(c *ui.Context) {
	s.composer.expanded = true
	s.composer.focusNow = true
	s.composer.ring = true
	s.composer.scrollTop = true
	c.Invalidate()
}

// composerCollapsible 报告空速记行能否在点击卡片外部时自动收起。
//
// 有草稿、标签或附件时保持展开，免得用户以为内容没了；提交或输入法
// 组合期间也不收，避免打断正在进行的事。
func (s *State) composerCollapsible() bool {
	return !s.composer.submitting && !s.composer.composing &&
		strings.TrimSpace(s.Draft) == "" &&
		len(s.ComposerTags) == 0 && len(s.composer.pending) == 0
}

// armComposerCollapse 在速记卡外松开指针时安排收起。
//
// 真正收起等这一帧的构建结束再做（applyComposerCollapse）：如果按下时就收，
// 卡片高度变化会把指针下的条目挪走，这一次点击就丢了（点条目本该进入编辑）。
func (s *State) armComposerCollapse(ev ui.InputEvent) {
	if ev.Kind != ui.InputPointerUp {
		return
	}
	if s.composer.expanded && s.composerCollapsible() {
		s.composer.collapsePending = true
	}
}

// disarmComposerCollapse 取消安排：松开在卡片内，这次点击属于速记卡。
func (s *State) disarmComposerCollapse(ev ui.InputEvent) {
	if ev.Kind == ui.InputPointerUp {
		s.composer.collapsePending = false
	}
}

// applyComposerCollapse 在视图构建结束后收起安排好的空速记卡。
func (s *State) applyComposerCollapse(c *ui.Context) {
	if !s.composer.collapsePending {
		return
	}
	s.composer.collapsePending = false
	if !s.composer.expanded || !s.composerCollapsible() {
		return
	}
	s.composer.expanded = false
	s.composer.ring = false
	c.Invalidate()
}

// submit 提交当前草稿。成功时清空（除非用户在提交期间又写了字）。
func (s *State) submit(c *ui.Context) {
	body := s.Draft
	staged := stagedAttachments(s.composer.pending)
	if s.Actions == nil || s.composer.submitting || s.pendingStaging(s.composer.pending) {
		return
	}
	if strings.TrimSpace(body) == "" && len(staged) == 0 {
		return
	}
	s.composer.submitting = true
	s.composer.err = ""
	s.composer.submitted = body
	submittedTags := cloneTagKeys(s.ComposerTags)
	c.Invalidate()

	s.Actions.Capture(body, TagNames(submittedTags), staged, func(ev app.EntryView, err error) {
		s.composer.submitting = false
		if err != nil {
			s.composer.expanded = true
			s.composer.err = s.text().submitError(err)
			c.Invalidate()
			return
		}
		if s.Draft == s.composer.submitted && tagsEqual(s.ComposerTags, submittedTags) {
			s.Draft = ""
			s.ComposerTags = nil
			s.composer.tagInput = ""
			s.composer.pending = nil
			s.composer.saved = ""
			s.composer.savedTags = nil
			s.composer.due = time.Time{}
			s.composer.dirty = false
			s.composer.expanded = false
			s.composer.ring = false
			s.composer.focusVisible = false
			s.draftTouched = time.Time{}
		}
		s.mergeTags(ev.Tags)
		s.tagsLoaded = false
		s.daysLoaded = false
		s.refreshUnexportedDays(c)
		if s.searchActive() {
			s.clearSearch(c)
			s.refreshFirst(c, ev.Entry.ID)
			return
		}
		s.Entries = append([]app.EntryView{ev}, s.Entries...)
		s.composer.scrollTop = true
		if s.OnCaptured != nil {
			s.OnCaptured(ev)
		}
		c.Invalidate()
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

func (s *State) startEdit(c *ui.Context, ev app.EntryView) {
	if s.edit != nil && s.edit.id == ev.Entry.ID {
		return
	}
	s.composer.focusNow = false
	s.composer.ring = false
	s.search.focusNow = false
	tags := make([]model.TagKey, 0, len(ev.Tags))
	for _, tag := range ev.Tags {
		tags = append(tags, model.TagKey{Key: tag.Key, Name: tag.Name})
	}
	removed := make(map[string]bool)
	s.edit = &editState{
		id: ev.Entry.ID, body: ev.Entry.Body, tags: tags,
		existing: ev.Attachments, removed: removed, focus: true,
	}
	if s.keyboardNav {
		s.chooseEntry(ev.Entry.ID)
	}
	c.Invalidate()
}

func (s *State) saveEdit(c *ui.Context) {
	e := s.edit
	if e == nil || e.busy || s.Actions == nil || s.pendingStaging(e.pending) {
		return
	}
	if strings.TrimSpace(e.body) == "" && editAttachmentCount(e) == 0 {
		return
	}
	e.busy = true
	e.err = ""
	c.Invalidate()

	remove := make([]string, 0, len(e.removed))
	for id, gone := range e.removed {
		if gone {
			remove = append(remove, id)
		}
	}
	s.Actions.Edit(e.id, e.body, TagNames(e.tags), stagedAttachments(e.pending), remove, func(ev app.EntryView, err error) {
		if err != nil {
			if s.edit == e {
				e.busy = false
				e.err = s.text().editError(err)
				c.Invalidate()
			}
			return
		}
		s.updateEntry(ev)
		s.tagsLoaded = false
		s.refreshUnexportedDays(c)
		if s.md != nil {
			delete(s.md, e.id)
		}
		if s.edit == e {
			s.edit = nil
		}
		if s.OnEntryUpdated != nil {
			s.OnEntryUpdated(ev)
		}
		c.Invalidate()
	})
}

func (s *State) cancelEdit(c *ui.Context) {
	s.edit = nil
	c.Invalidate()
}

func (s *State) chooseEntry(id string) {
	for i, r := range s.visible {
		if selectableRow(r) && r.entry.Entry.ID == id {
			s.list.Choose(i)
			return
		}
	}
}

func (s *State) copyEntry(c *ui.Context, ev app.EntryView) {
	if s.Actions == nil {
		return
	}
	s.Actions.Copy(ev.Entry.ID, func(res app.CopyResult, err error) {
		if err != nil {
			s.showError(s.text().copyFailed, func() { s.errBar = nil; s.copyEntry(c, ev) })
			c.Invalidate()
			return
		}
		s.mergeTags(res.EntryView.Tags)
		s.tagsLoaded = false
		s.refreshUnexportedDays(c)
		if s.searchActive() {
			s.clearSearch(c)
			s.refreshFirst(c, res.EntryView.Entry.ID)
			return
		}
		s.Entries = append([]app.EntryView{res.EntryView}, s.Entries...)
		s.flash = &flashState{id: res.EntryView.Entry.ID, until: c.Now().Add(1200 * time.Millisecond)}
		s.composer.scrollTop = true
		if s.OnEntryUpdated != nil {
			s.OnEntryUpdated(res.EntryView)
		}
		c.Invalidate()
	})
}

func (s *State) deleteEntry(c *ui.Context, ev app.EntryView) {
	if s.Actions == nil {
		return
	}
	s.Actions.Delete(ev.Entry.ID, func(err error) {
		t := s.text()
		if err != nil {
			s.showError(t.deleteFailed, func() { s.errBar = nil; s.deleteEntry(c, ev) })
			c.Invalidate()
			return
		}
		s.dropEntry(ev.Entry.ID)
		s.tagsLoaded = false
		s.daysLoaded = false
		s.refreshUnexportedDays(c)
		if s.OnEntryDeleted != nil {
			s.OnEntryDeleted(ev.Entry.ID)
		}
		if s.edit != nil && s.edit.id == ev.Entry.ID {
			s.edit = nil
		}
		if s.selected >= 0 && s.selected < len(s.visible) {
			r := s.visible[s.selected]
			if r.kind == rowEntry && r.entry.Entry.ID == ev.Entry.ID {
				s.selected = -1
			}
		}
		s.undo = &undoState{ev: ev}
		s.pendingToast = &toastRequest{
			id: "undo-delete", title: t.movedToTrash, action: t.undo,
			timeout:  5 * time.Second,
			onAction: func() { s.undo = nil; s.restore(c, ev) },
			onClose: func() {
				if s.undo != nil && s.undo.ev.Entry.ID == ev.Entry.ID {
					s.undo = nil
				}
			},
		}
		c.Invalidate()
	})
}

func (s *State) deleteSelected(c *ui.Context) {
	if s.selected < 0 || s.selected >= len(s.visible) {
		return
	}
	r := s.visible[s.selected]
	if r.kind == rowEntry {
		s.deleteEntry(c, r.entry)
	}
}

func (s *State) restoreUndo(c *ui.Context) {
	if s.undo == nil {
		return
	}
	ev := s.undo.ev
	s.undo = nil
	c.CloseToast("undo-delete")
	s.restore(c, ev)
}

func (s *State) restore(c *ui.Context, ev app.EntryView) {
	if s.Actions == nil {
		return
	}
	s.Actions.Restore(ev.Entry.ID, func(err error) {
		if err != nil {
			s.showError(s.text().restoreFailed, func() { s.errBar = nil; s.restore(c, ev) })
			c.Invalidate()
			return
		}
		s.mergeTags(ev.Tags)
		s.tagsLoaded = false
		s.daysLoaded = false
		s.refreshUnexportedDays(c)
		if s.searchActive() {
			s.issueSearch(c, s.search.appliedQuery, s.search.appliedTag, nil)
			if s.OnEntryUpdated != nil {
				s.OnEntryUpdated(ev)
			}
			c.Invalidate()
			return
		}
		s.Entries = insertEntry(s.Entries, ev)
		if s.OnEntryUpdated != nil {
			s.OnEntryUpdated(ev)
		}
		c.Invalidate()
	})
}

// ConsumeDraft 在另一个宿主提交了同一段草稿后，清掉本宿主的副本。
func (s *State) ConsumeDraft(body string) {
	if strings.TrimSpace(s.Draft) == "" || strings.TrimSpace(s.Draft) != strings.TrimSpace(body) {
		return
	}
	s.Draft = ""
	s.ComposerTags = nil
	s.composer.tagInput = ""
	s.composer.pending = nil
	s.composer.saved = ""
	s.composer.savedTags = nil
	s.composer.due = time.Time{}
	s.composer.dirty = false
	s.composer.expanded = false
	s.draftTouched = time.Time{}
}

// DraftTouched 返回最近一次修改草稿的时间。
func (s *State) DraftTouched() time.Time { return s.draftTouched }

// AcceptEntry 把另一个宿主刚创建或更新的条目并进来；同一 id 只保留一份。
func (s *State) AcceptEntry(ev app.EntryView) {
	if s.md != nil {
		delete(s.md, ev.Entry.ID)
	}
	for i := range s.Entries {
		if s.Entries[i].Entry.ID == ev.Entry.ID {
			s.Entries[i] = ev
			s.mergeTags(ev.Tags)
			return
		}
	}
	s.Entries = insertEntry(s.Entries, ev)
	s.mergeTags(ev.Tags)
	s.tagsLoaded = false
}

// RemoveEntry 把另一个宿主已删除的条目从本宿主列表移除。
func (s *State) RemoveEntry(id string) {
	s.dropEntry(id)
	if s.md != nil {
		delete(s.md, id)
	}
	s.tagsLoaded = false
}

func insertEntry(list []app.EntryView, ev app.EntryView) []app.EntryView {
	for i, other := range list {
		if ev.Entry.Day > other.Entry.Day ||
			(ev.Entry.Day == other.Entry.Day && ev.Entry.CreatedAt.After(other.Entry.CreatedAt)) {
			list = append(list, app.EntryView{})
			copy(list[i+1:], list[i:])
			list[i] = ev
			return list
		}
	}
	return append(list, ev)
}

func (s *State) moveSelection(c *ui.Context, dir int) {
	i := s.selected + dir
	for i >= 0 && i < len(s.visible) {
		if selectableRow(s.visible[i]) {
			s.keyboardNav = true
			s.list.Choose(i)
			s.list.Handle.Focus(c)
			c.Invalidate()
			return
		}
		i += dir
	}
}

// headerRow 是纯排版日期头：去掉方块印章与冒出的红线，靠字重、光学基线与留白建立地标。
// 主窗口里日期标题可点击打开月历跳转（⌘K）。
func (s *State) headerRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry, headers map[model.Day]ui.Element) {
	isToday := r.day == today
	h := g.pastHdrH
	titleSize := float32(15)
	subPadB := float32(1.5)
	if g.panel {
		titleSize = 14
	}
	if isToday {
		h = g.headerH
		titleSize = g.titleSize
		subPadB = 2.5
	}
	startX := g.bandX()
	topBanner := isToday || (s.jumpedDay != "" && r.day == s.jumpedDay)
	flashing := s.jumpFlashDay == r.day
	rowEl := ui.Row(c).Width(g.contentW).Height(h).Background(pal.Paper).AlignItems(ui.Center).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(box, pal.Paper, 0)
			if !topBanner {
				p.Fill(ui.Rect{X: box.X + startX, Y: box.Y + 4, W: g.bandW(), H: 1}, pal.Border, 0)
			}
			if flashing {
				p.Fill(ui.Rect{X: box.X + startX - 6, Y: box.Y + 8, W: g.bandW() + 12, H: h - 14}, pal.SurfaceHover, radiusControl)
			}
		}).
		Children(func() {
			titleRow := func() {
				ui.Row(c).AlignItems(ui.End).Gap(10).Children(func() {
					ui.Text(c, t.dayLabel(r.day, today)).FontSize(titleSize).FontWeight(600).TextColor(pal.Ink)
					ui.Box(c).Padding(0, 0, subPadB, 0).Children(func() {
						ui.Text(c, t.daySub(r.day, today)).FontSize(g.subSize).TextColor(pal.Muted)
					})
				})
			}
			if s.Host == HostMain {
				ui.Box(c).Width(startX - 6)
				b := ui.ButtonBase(c).Padding(4, 8, 4, 6).Radius(radiusControl).
					Label(t.dayLabel(r.day, today) + " " + t.daySub(r.day, today)).
					Tooltip(t.jumpToDate + " ⌘K")
				b = paperHover(b, pal, true)
				b = paperFocus(b, pal)
				b.Children(func() {
					ui.Box(c).Padding(2, 0, 0, 0).Children(titleRow)
				})
				if b.Clicked() {
					s.openCalendar(c, r.day)
				}
			} else {
				ui.Box(c).Width(startX)
				ui.Box(c).Padding(4, 0, 0, 0).Children(titleRow)
			}
		})
	if headers != nil {
		headers[r.day] = rowEl
	}
}

// entryRow 是一条记录：主窗口用单轴微脊线 + 顶部元信息行（单击直接编辑、无大蓝框）；
// 边缘面板沿用左侧窄时间槽布局。
func (s *State) entryRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry, idx int) {
	ev := r.entry
	search := s.searchActive()
	selected := s.selected == idx
	kbSelected := !g.panel && selected && s.keyboardNav
	if g.panel {
		kbSelected = selected
	}
	flash := s.flash != nil && s.flash.id == ev.Entry.ID
	editing := s.edit != nil && s.edit.id == ev.Entry.ID
	prevHover := s.hoverRow
	hovered := prevHover == idx

	var rowBg, dotColor ui.Color
	rowEl := ui.Row(c).Width(g.contentW).Padding(g.rowPadY, 0, g.rowPadY, 0).AlignItems(ui.Start).
		Draw(func(p *ui.Painter, box ui.Rect) {
			// 盖住列表默认绘制，再画平滑过渡的圆角高亮（仅悬停或键盘导航时显现，鼠标点击不画大蓝框）。
			p.Fill(box, pal.Paper, 0)
			if rowBg.A > 0 {
				p.Fill(rowHighlightRect(box, g), rowBg, 10)
			}

			if g.panel {
				x := box.X + g.spineX
				y := box.Y + g.rowPadY + g.bodyLineH()/2
				if r.spineTop {
					p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: y - box.Y}, pal.Border, 0)
				}
				if r.spineBottom {
					p.Fill(ui.Rect{X: x - 0.5, Y: y, W: 1, H: box.Y + box.H - y}, pal.Border, 0)
				}
				p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, dotColor, 2.5)
				return
			}

			// 主窗口单轴微脊线：节点对齐时间元信息行；同日 ≥2 条时才用 1px 脉络连接。
			x := box.X + g.spineX
			y := box.Y + g.rowPadY + 10
			if r.hasSpine {
				if r.spineTop {
					p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: y - box.Y}, pal.Border, 0)
				}
				if r.spineBottom {
					p.Fill(ui.Rect{X: x - 0.5, Y: y, W: 1, H: box.Y + box.H - y}, pal.Border, 0)
				}
			}
			p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, dotColor, 2.5)
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			if !editing && kbSelected && c.FocusWithin(s.list.Handle) {
				p.Stroke(rowHighlightRect(box, g), withAlpha(pal.Accent, 0.45), 10, 1.5)
			}
		})
	if !editing {
		rowEl = rowEl.Cursor(ui.CursorPointer)
	}
	targetBg := ui.Color{}
	if !editing && (hovered || flash) {
		targetBg = pal.RowHover
	} else if !editing && kbSelected {
		targetBg = pal.Surface2
	}
	targetDot := pal.BorderStrong
	if kbSelected || hovered || flash || editing {
		targetDot = pal.Accent
	}
	rowBg = rowEl.AnimateColor("row-bg", targetBg, rowHoverAnim)
	dotColor = rowEl.AnimateColor("row-dot", targetDot, hoverAnim)

	rowEl.Children(func() {
			if g.panel {
				if g.timePadL > 0 {
					ui.Box(c).Width(g.timePadL)
				}
				ui.Column(c).Width(g.timeSlot).Padding((g.bodyLineH()-sizeMeta)/2, 0, 0, 0).Children(func() {
					ui.Text(c, s.clock(ev.Entry)).Width(g.timeSlot).TextAlign(ui.End).NoWrap().
						Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
				})
				ui.Box(c).Width(g.bodyX - g.timePadL - g.timeSlot)
			} else {
				ui.Box(c).Width(g.bodyX)
			}

			ui.Column(c).Width(g.bodyW).Gap(5).Children(func() {
				if !g.panel && !editing {
					ui.Row(c).Width(g.bodyW).Height(20).AlignItems(ui.Center).Gap(4).Children(func() {
						ui.Text(c, s.clock(ev.Entry)).NoWrap().Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
						ui.Box(c).Grow(1)
						if hovered || kbSelected {
							eb := ui.ButtonBase(c).Height(20).Padding(0, 7).Radius(radiusSmall).Label(t.edit)
							eb = paperHover(eb, pal, true)
							ebFg := pal.Muted
							if eb.Hovered() {
								ebFg = pal.Ink
							}
							eb.Children(func() {
								ui.Text(c, t.edit).FontSize(sizeMeta).TextColor(eb.AnimateColor("eb-fg", ebFg, hoverAnim))
							})
							if eb.Clicked() {
								s.startEdit(c, ev)
							}
							s.rowMenuButton(c, ev, t, pal, g, true)
						}
					})
				}
				var (
					renderBody = ev.Entry.Body
					inBodyHit  bool
					hitVisible bool
				)
				if search && s.search.appliedQuery != "" && ev.Entry.Body != "" && s.Host == HostMain {
					var hitAt int
					renderBody, hitAt, inBodyHit = highlightMarkdownBody(ev.Entry.Body, s.search.appliedQuery)
					if inBodyHit {
						st := s.mdStateFor(ev.Entry)
						hitVisible = st.expanded || (!looksLong(ev.Entry.Body, g.bodyW) && !st.overflow) || matchVisibleInCollapsed(ev.Entry.Body, hitAt, collapsedLines)
					}
				}
				if search && s.search.appliedQuery != "" && (!inBodyHit || !hitVisible) {
					if spans := s.snippetSpans(ev, pal); len(spans) > 0 {
						ui.RichText(c, spans...).Width(g.bodyW).LineHeight(1.5)
					}
				}
				switch {
				case editing:
					s.editor(c, ev, t, pal, g)
				case ev.Entry.Body != "":
					s.markdownBody(c, ev, renderBody, t, pal, g)
				}
				if !editing && len(ev.Attachments) > 0 {
					s.entryAttachments(c, ev, t, pal, g)
				}
				if !editing && len(ev.Tags) > 0 {
					s.metaRow(c, ev, t, pal)
				}
			})
			if g.panel {
				ui.Box(c).Width(g.rightGutter())
			}
		})

	if !editing && s.Host == HostMain {
		rowEl.ContextMenu(s.entryMenu(c, ev, t))
		if rowEl.RowClicked() {
			s.keyboardNav = false
			s.list.Choose(-1)
			s.startEdit(c, ev)
		}
	}
	if s.Host == HostEdge && !editing && rowEl.RowClicked() && s.OnOpenEntry != nil {
		s.OnOpenEntry(ev.Entry.Day, ev.Entry.ID)
	}
	if rowEl.Hovered() {
		if s.hoverRow != idx {
			s.hoverRow = idx
			c.Invalidate()
		}
		s.hoverSet = true
	}
}

// rowMenuButton 是行元信息右侧的「···」；只在悬停或键盘选中时可见。
func (s *State) rowMenuButton(c *ui.Context, ev app.EntryView, t text, pal Palette, g geometry, active bool) {
	if !active {
		return
	}
	b := iconButtonSized(c, pal, iconMore, t.moreActions, t.moreActions, 20, 14)
	b.Menu(s.entryMenu(c, ev, t))
}

func (s *State) entryMenu(c *ui.Context, ev app.EntryView, t text) func(*ui.Menu) {
	return func(m *ui.Menu) {
		if m.Item(t.edit).Chosen() {
			s.startEdit(c, ev)
		}
		if m.Item(t.duplicate).Chosen() {
			s.copyEntry(c, ev)
		}
		m.Separator()
		if m.Item(t.delete).Chosen() {
			s.deleteEntry(c, ev)
		}
	}
}

// editor 是就地编辑：现代圆角轻卡片里放 Markdown 源、标签、保存/取消与错误行。
func (s *State) editor(c *ui.Context, ev app.EntryView, t text, pal Palette, g geometry) {
	e := s.edit
	if e == nil {
		return
	}
	ed := ui.Column(c).Width(g.bodyW).Padding(12).Radius(radiusCard).
		Background(pal.Surface2).Border(1, pal.BorderStrong).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			s.drawDropHint(p, box, e.drag, t, pal, 0)
		}).
		Children(func() {
			in := ui.TextAreaBase(c, &e.body).Width(g.bodyW-24).
				FontSize(g.bodySize).LineHeight(g.bodyLH).Lines(3, 10).TextColor(pal.Ink).
				Placeholder(t.placeholder).PlaceholderColor(withAlpha(pal.Muted, 0.65)).
				Label(t.edit)
			if e.busy {
				in = in.ReadOnly(true)
			}
			in.OnChange(func() {
				e.err = ""
			})
			if e.focus {
				in.Focus()
				e.focus = false
			}
			e.composing = in.Composing()

			s.tagRow(c, t, pal, g.bodyW-24, &e.tags, &e.tagInput, &e.tagFocused, func() {
				e.err = ""
			})
			s.editTray(c, t, pal, g)

			ui.Row(c).Width(g.bodyW-24).AlignItems(ui.Center).Gap(8).
				Padding(8, 0, 0, 0).Children(func() {
				s.attachButton(c, t, pal, t.addAttachmentEdit, func() {
					s.pickFiles(c, func(files []string) {
						s.addPendingFiles(c, files, &e.pending)
					})
				})
				ui.Box(c).Grow(1)
				ui.Text(c, "⌘↩").Font(fontMono).FontSize(sizeMicro).TextColor(pal.Muted)
				cancel := ui.ButtonBase(c).Height(controlHit).Padding(0, 6).Radius(radiusSmall).Label(t.cancelEdit)
				cancel = paperHover(cancel, pal, true)
				cancel.Children(func() {
					ui.Text(c, t.cancelEdit).FontSize(sizeSmall).TextColor(pal.Muted)
				})
				if cancel.Clicked() {
					s.cancelEdit(c)
				}
				s.saveButton(c, t, pal, e)
			})
			if e.err != "" {
				ui.Row(c).Width(g.bodyW-24).AlignItems(ui.Start).Gap(8).
					Padding(6, 0, 0, 0).Children(func() {
					ui.Box(c).Width(2).Height(16).Radius(1).Background(pal.Danger)
					ui.Text(c, e.err).Grow(1).FontSize(sizeSmall).LineHeight(1.4).TextColor(pal.Danger)
					r := ui.ButtonBase(c).Height(controlHit).Padding(0, 6).Radius(radiusSmall).Label(t.retry)
					r = paperHover(r, pal, true)
					r.Children(func() {
						ui.Text(c, t.retry).FontSize(sizeSmall).FontWeight(600).TextColor(pal.Danger)
					})
					if r.Clicked() && !e.busy {
						s.saveEdit(c)
					}
				})
			}
		})
	if e.drag {
		ed = ed.BorderStyle(ui.BorderDashed).BorderWidth(1).BorderColor(pal.Accent)
	}
	files := ed.DroppedFiles()
	e.drag = ed.FileDragOver()
	if len(files) > 0 {
		s.addPendingFiles(c, files, &e.pending)
	}
}

func (s *State) saveButton(c *ui.Context, t text, pal Palette, e *editState) {
	can := !e.busy && !s.pendingStaging(e.pending) &&
		(strings.TrimSpace(e.body) != "" || editAttachmentCount(e) > 0)
	b := ui.ButtonBase(c).Height(controlButton).Padding(0, 12).Radius(radiusControl).Label(t.saveEdit)
	fg := pal.Muted
	if can {
		fg = pal.SealText
		b = primaryHover(b, pal, true)
	} else {
		b = b.Disabled(true).Background(pal.Surface).Border(1, pal.Border)
	}
	b = paperFocus(b, pal)
	b.Children(func() {
		if e.busy {
			ui.Spinner(c).Size(12, 12).Label(t.saveEdit)
			return
		}
		ui.Text(c, t.saveEdit).FontSize(sizeSmall).FontWeight(500).TextColor(fg)
	})
	if b.Clicked() && can {
		s.saveEdit(c)
	}
}

// markdownBody 画一条记录的正文，并在超过 12 行时折到 6 行。
//
// 超过 longBodyRunes（5000 字）且未展开时先截取安全前缀再交给 markdown.View，
// 避免每帧全量排版超长文；折叠按上一帧量到的完整高度判断，状态只留在本次会话。
func (s *State) markdownBody(c *ui.Context, ev app.EntryView, renderBody string, t text, pal Palette, g geometry) {
	st := s.mdStateFor(ev.Entry)
	opts := s.markdownOptions(c, ev.Entry.ID, pal, g)

	longTruncated := false
	src := renderBody
	if !st.expanded && utf8.RuneCountInString(ev.Entry.Body) > longBodyRunes {
		src = truncateMarkdownPrefix(ev.Entry.Body, 20, longPrefixMax)
		longTruncated = true
	}

	// 用上一帧的结果决定这一帧怎么画；本帧量到的高度供下一帧用。
	// 第一次见到这条正文时先按字节估一下，避免长文在首帧整段撑开。
	overflow := st.overflow || longTruncated
	if st.height == 0 && !overflow && looksLong(ev.Entry.Body, g.bodyW) {
		overflow = true
	}
	maxH := float32(collapsedLines) * g.bodyLineH()
	if st.expanded || !overflow {
		maxH = 1e6
	}
	ui.Column(c).Width(g.bodyW).Gap(4).Children(func() {
		var md ui.Element
		ui.Column(c).Width(g.bodyW).MaxHeight(maxH).Clip().Children(func() {
			md = markdown.View(c, src, opts).Width(g.bodyW)
		})
		if longTruncated {
			st.overflow = true
		} else if h := md.Bounds().H; h > 0 {
			st.height = h
			st.overflow = h > float32(overflowLines)*g.bodyLineH()
		}
		if overflow {
			s.collapseButton(c, st, t, pal)
		}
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
// 只用于第一次测量之前，之后以真实高度为准。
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

func (s *State) mdStateFor(e model.Entry) *mdState {
	if s.md == nil {
		s.md = make(map[string]*mdState)
	}
	st := s.md[e.ID]
	if st == nil || !st.updated.Equal(e.UpdatedAt) {
		st = &mdState{updated: e.UpdatedAt}
		s.md[e.ID] = st
	}
	return st
}

// markdownOptions 把 v2 的字体与颜色交给 markdown 视图。
func (s *State) markdownOptions(c *ui.Context, id string, pal Palette, g geometry) *markdown.Options {
	base := s.uiTheme
	if base == nil {
		base = pal.Theme()
	}
	th := markdown.DefaultTheme(base)
	th.FontSize = g.bodySize
	th.LineHeight = g.bodyLH
	th.Text = pal.Ink
	th.Muted = pal.Muted
	th.Link = pal.Accent
	th.LinkWeight = 500
	th.Strong = pal.Ink
	th.Code = pal.Ink
	th.CodeFont = "SF Mono"
	th.CodeSize = 0.75
	th.CodeBackground = withAlpha(pal.Ink, 0.06)
	th.CodeBlockBackground = pal.Surface2
	th.CodeBlockBorder = pal.Border
	th.CodeBlockRadius = 4
	th.CodeBlockPadding = 0.75
	th.QuoteBar = pal.BorderStrong
	th.QuoteText = pal.Ink
	th.QuoteBarWidth = 1
	th.Rule = pal.Border
	th.Mark = pal.Selection
	th.Checkbox = pal.Checkbox
	opts := &markdown.Options{
		Theme: th,
		// 没有外层 Selectable，正文就不提供文本选择，与设计 §5.3 一致。
		ShareSelection: true,
	}
	if s.Host == HostMain {
		opts.OnTask = func(line int, checked bool) {
			s.toggleTask(c, id, line, checked)
		}
	} else if g.preview {
		// 悬停预览保持纯只读，点击整条交由父行跳转到主窗口。
		opts.OnLink = func(string) {}
	}
	return opts
}

func (s *State) toggleTask(c *ui.Context, id string, line int, checked bool) {
	if s.Actions == nil {
		return
	}
	s.Actions.ToggleTask(id, line, checked, func(ev app.EntryView, err error) {
		if err != nil {
			return
		}
		s.updateEntry(ev)
		if st := s.md[id]; st != nil {
			st.updated = ev.Entry.UpdatedAt
			st.height = 0
		}
		s.refreshUnexportedDays(c)
		if s.OnEntryUpdated != nil {
			s.OnEntryUpdated(ev)
		}
		c.Invalidate()
	})
}

func (s *State) collapseButton(c *ui.Context, st *mdState, t text, pal Palette) {
	label := t.expand
	if st.expanded {
		label = t.collapse
	}
	b := ui.ButtonBase(c).Height(controlHit).Padding(4, 6).Radius(radiusSmall).AlignSelf(ui.Start).Shrink(0).
		Cursor(ui.CursorPointer).Label(label)
	hover := b.Hovered()
	b = paperHover(b, pal, true)
	b.Children(func() {
		target := pal.Muted
		if hover {
			target = pal.Ink
		}
		color := b.AnimateColor("cb-fg", target, hoverAnim)
		txt := ui.Text(c, label).FontSize(sizeMeta).TextColor(color)
		if hover {
			txt.Underline()
		}
	})
	if b.Clicked() {
		st.expanded = !st.expanded
		c.Invalidate()
	}
}

// emptyTodayRow 是今天没有记录时的静谧空态提示；无红线干扰。
func (s *State) emptyTodayRow(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.contentW).Padding(18, 0, 18, g.bandX()).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(box, pal.Paper, 0)
		}).
		Children(func() {
			ui.Text(c, t.emptyToday).Width(g.bandW()).FontSize(13.5).LineHeight(1.6).TextColor(pal.Muted)
		})
}

// composerBlock 是静谧轻输入卡 + 内联「现在」状态点；始终属于今天。
//
// 整块也是文件拖入的目标：拖到收起态会自动展开并把文件放进托盘。
func (s *State) composerBlock(c *ui.Context, t text, pal Palette, g geometry) {
	block := ui.Column(c).Width(g.contentW).Padding(4, 0, 10, 0).
		Draw(func(p *ui.Painter, box ui.Rect) {
			// 主动铺满 Paper，避免 ui.List 渲染默认选中/悬停灰底。
			p.Fill(box, pal.Paper, 0)
			if s.composer.drag {
				p.Fill(ui.Rect{X: box.X + g.bandX(), Y: box.Y + 4, W: g.bandW(), H: box.H - 14}, pal.SurfaceHover, radiusCard)
			}
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			s.drawDropHint(p, box, s.composer.drag, t, pal, g.bandX())
		}).
		Children(func() {
			if s.composer.expanded {
				s.composerExpanded(c, t, pal, g)
			} else {
				s.composerCollapsed(c, t, pal, g)
			}
		})
	if s.composer.drag {
		block = block.BorderStyle(ui.BorderDashed).BorderWidth(1).BorderColor(pal.Accent)
	}
	files := block.DroppedFiles()
	s.composer.drag = block.FileDragOver()
	if len(files) > 0 {
		s.composer.expanded = true
		s.addPendingFiles(c, files, &s.composer.pending)
	}
}

// composerCollapsed 是柔和圆角轻输入卡（收起态）：单轴同宽对齐，内联 6px 状态点与当前时刻。
func (s *State) composerCollapsed(c *ui.Context, t text, pal Palette, g geometry) {
	now := s.nowAt(c)
	hasDraft := s.Draft != "" || len(s.ComposerTags) > 0
	fontSize := g.bodySize
	cardW := g.bandW()
	padL := float32(14)
	gap := float32(10)
	if g.narrow {
		padL = 12
		gap = 8
	}

	ui.Row(c).Width(g.contentW).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Width(g.bandX())

		card := ui.Row(c).Width(cardW).Height(g.composerH).Padding(0, 12, 0, padL).
			Radius(radiusCard).AlignItems(ui.Center).Gap(gap).Cursor(ui.CursorPointer)
		cardHover := card.Hovered()
		targetBg := pal.Surface
		targetBorder := pal.Border
		if cardHover {
			targetBg = pal.Surface2
			targetBorder = pal.BorderStrong
		}
		card = card.Background(card.AnimateColor("comp-bg", targetBg, hoverAnim)).
			Border(1, card.AnimateColor("comp-bd", targetBorder, hoverAnim))
		if s.composer.focusVisible {
			card = card.DrawOver(func(p *ui.Painter, box ui.Rect) {
				p.Stroke(inset(box, 1), pal.Focus, radiusCard, 2)
			})
		}
		card.Children(func() {
			ui.Box(c).Width(6).Height(6).Radius(3).Background(pal.Accent).Shrink(0)
			rightW := float32(126)
			if g.panel {
				rightW = 48
			} else if g.narrow {
				rightW = 78
			}
			if hasDraft {
				rightW += 28
			}
			inputW := cardW - padL - 12 - 6 - gap*2 - rightW
			if inputW < 100 {
				inputW = 100
			}
			ui.Box(c).Padding(0, 0, 1, 0).Children(func() {
				s.input(c, t, pal, g, inputW, fontSize, 1, 1, 1.25)
			})
			ui.Row(c).Grow(1).Justify(ui.End).AlignItems(ui.Center).Gap(6).Children(func() {
				if hasDraft {
					ui.Text(c, t.draftLabel).FontSize(sizeMicro).TextColor(pal.Muted)
				}
				if !g.panel {
					if !g.narrow {
						ui.Text(c, t.nowLabel).FontSize(sizeMicro).TextColor(pal.Muted)
					}
					ui.Text(c, s.clockNow(now)).NoWrap().Font(fontMono).FontSize(11).TextColor(pal.Accent)
				}
				s.attachButton(c, t, pal, t.addAttachment, func() {
					s.pickFiles(c, func(files []string) {
						s.composer.expanded = true
						s.composer.focusNow = true
						s.addPendingFiles(c, files, &s.composer.pending)
					})
				})
				// 窄窗收起态隐藏 ⌘↩，保持紧凑。
				if !g.narrow {
					ui.Text(c, "⌘↩").Font(fontMono).FontSize(sizeMicro).TextColor(pal.Muted)
				}
			})
		})
	})
}

// composerExpanded 是展开后的轻输入卡：单轴同宽对齐、柔和微抬边框、多行正文、标签与底部操作栏。
func (s *State) composerExpanded(c *ui.Context, t text, pal Palette, g geometry) {
	now := s.nowAt(c)
	cardW := g.bandW()
	innerW := cardW - 24
	borderColor := pal.BorderStrong
	if s.composer.focused {
		borderColor = pal.Focus
	}

	ui.Row(c).Width(g.contentW).AlignItems(ui.Start).Children(func() {
		ui.Box(c).Width(g.bandX())

		card := ui.Column(c).Width(cardW).Padding(12).Radius(radiusCard).
			Background(pal.Surface2).Border(1, borderColor).Gap(6).
			ObserveInput(s.disarmComposerCollapse)
		if s.composer.focusVisible {
			card = card.DrawOver(func(p *ui.Painter, box ui.Rect) {
				p.Stroke(inset(box, 1), pal.Focus, radiusCard, 2)
			})
		}
		card.Children(func() {
			s.input(c, t, pal, g, innerW, g.bodySize, 3, 6, g.bodyLH)
			s.tagRow(c, t, pal, innerW, &s.ComposerTags, &s.composer.tagInput, &s.composer.tagFocused, func() {
				s.composer.dirty = true
				s.draftTouched = c.Now()
			})
			s.composerTray(c, t, pal, g)
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(8).
				Padding(6, 0, 0, 0).Children(func() {
				ui.Row(c).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Box(c).Width(6).Height(6).Radius(3).Background(pal.Accent)
					if !g.panel {
						ui.Text(c, t.nowLabel).FontSize(sizeMicro).TextColor(pal.Muted)
					}
					ui.Text(c, s.clockNow(now)).Font(fontMono).FontSize(11).TextColor(pal.Accent)
				})
				ui.Box(c).Grow(1)
				s.attachButton(c, t, pal, t.addAttachment, func() {
					s.pickFiles(c, func(files []string) {
						s.composer.expanded = true
						s.composer.focusNow = true
						s.addPendingFiles(c, files, &s.composer.pending)
					})
				})
				if !g.panel {
					cb := ui.ButtonBase(c).Height(controlButton).Padding(0, 8).Radius(radiusSmall).Label(t.collapse)
					cb = paperHover(cb, pal, true)
					cb.Children(func() {
						ui.Text(c, t.collapse).FontSize(sizeSmall).TextColor(pal.Muted)
					})
					if cb.Clicked() {
						s.composer.expanded = false
						c.Invalidate()
					}
				}
				if !g.narrow {
					ui.Text(c, "⌘↩").Font(fontMono).FontSize(sizeMicro).TextColor(pal.Muted)
				}
				s.recordButton(c, t, pal)
			})
			if s.composer.err != "" {
				s.errorLine(c, t, pal, g)
			}
		})
	})
}

// input 是两种状态共用的正文输入。
func (s *State) input(c *ui.Context, t text, pal Palette, g geometry, width, size float32, minLines, maxLines int, lineHeight float32) {
	in := ui.TextAreaBase(c, &s.Draft).Width(width).TextColor(pal.Ink).
		FontSize(size).LineHeight(lineHeight).Lines(minLines, maxLines).
		Placeholder(t.placeholder).PlaceholderColor(withAlpha(pal.Muted, 0.65)).
		Label(t.composerName)
	in.OnClick(func() {
		// 鼠标聚焦只显示光标，不画焦点环。
		s.composer.ring = false
		if !s.composer.expanded {
			s.composer.expanded = true
			// 收起与展开是两棵不同的输入控件，展开后重新要一次焦点。
			s.composer.focusNow = true
			c.Invalidate()
		}
	})
	in.OnChange(func() {
		s.composer.dirty = true
		s.draftTouched = c.Now()
		s.composer.err = ""
		s.composer.expanded = true
	})
	if s.composer.focusNow {
		in.Focus()
		s.composer.focusNow = false
	}
	if !in.Focused() {
		s.composer.ring = false
	}
	s.composer.focused = in.Focused()
	s.composer.focusVisible = s.composer.ring || in.FocusVisible()
	s.composer.composing = in.Composing()
}

func (s *State) recordButton(c *ui.Context, t text, pal Palette) {
	hasContent := strings.TrimSpace(s.Draft) != "" || pendingStaged(s.composer.pending) > 0
	can := s.Actions != nil && hasContent && !s.composer.submitting && !s.pendingStaging(s.composer.pending)
	b := ui.ButtonBase(c).Height(controlButton).Padding(0, 12).Radius(radiusControl).Label(t.record)
	fg := pal.Muted
	if can {
		fg = pal.SealText
		b = primaryHover(b, pal, true)
	} else {
		b = b.Disabled(true).Background(pal.Surface).Border(1, pal.Border)
	}
	b = paperFocus(b, pal)
	b.Children(func() {
		if s.composer.submitting {
			ui.Spinner(c).Size(12, 12).Label(t.record)
			return
		}
		ui.Text(c, t.record).FontSize(sizeSmall).FontWeight(500).TextColor(fg)
	})
	if b.Clicked() && can {
		s.submit(c)
	}
}

func (s *State) errorLine(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.bandW()-24).AlignItems(ui.Start).Gap(8).Padding(6, 0, 0, 0).Children(func() {
		ui.Box(c).Width(2).Height(16).Radius(1).Background(pal.Danger)
		ui.Text(c, s.composer.err).Grow(1).FontSize(sizeSmall).LineHeight(1.4).TextColor(pal.Danger)
		r := ui.ButtonBase(c).Height(controlHit).Padding(0, 6).Radius(radiusSmall).Label(t.retry)
		r = paperHover(r, pal, true)
		r.Children(func() {
			ui.Text(c, t.retry).FontSize(sizeSmall).FontWeight(600).TextColor(pal.Danger)
		})
		if r.Clicked() {
			s.submit(c)
		}
	})
}

// metaRow 是记录下方的一行微胶囊标签；点击标签按它筛选。
func (s *State) metaRow(c *ui.Context, ev app.EntryView, t text, pal Palette) {
	highlightQuery := ""
	if s.Host == HostMain && s.searchActive() {
		highlightQuery = s.search.appliedQuery
	}
	ui.Row(c).Wrap().GapX(6).GapY(4).Children(func() {
		for i := range ev.Tags {
			tag := ev.Tags[i]
			if s.Host == HostEdge {
				ui.Box(c).Padding(1, 6).Radius(radiusPill).Background(pal.Surface).Children(func() {
					ui.Text(c, "#"+tag.Name).FontSize(11).TextColor(pal.Muted)
				})
				continue
			}
			hitTag := tagMatchesQuery(tag, highlightQuery)
			b := ui.ButtonBase(c).Height(20).Padding(0, 7).Radius(radiusPill).Shrink(0).
				Cursor(ui.CursorPointer).Label(t.filterByTagName(tag.Name))
			hover := b.Hovered()
			pressed := b.Pressed()
			targetBg := pal.Surface
			targetFg := pal.Muted
			targetBd := ui.Color{}
			if hitTag {
				targetBg = pal.Selection
				targetFg = pal.Ink
			}
			switch {
			case pressed:
				targetBg = pal.SurfacePressed
				targetFg = pal.Ink
				targetBd = pal.Border
			case hover:
				targetBg = pal.SurfaceHover
				targetFg = pal.Ink
				targetBd = pal.Border
			}
			b = pressFeedback(b.Background(b.AnimateColor("tag-bg", targetBg, hoverAnim)))
			if bd := b.AnimateColor("tag-bd", targetBd, hoverAnim); bd.A > 0 {
				b = b.Border(1, bd)
			}
			fg := b.AnimateColor("tag-fg", targetFg, hoverAnim)
			b.Children(func() {
				ui.Text(c, "#"+tag.Name).FontSize(11).TextColor(fg)
			})
			if b.Clicked() {
				s.setFilter(c, &tag)
			}
		}
	})
}

// clock 按记录发生时的时区偏移显示时间。
func (s *State) clock(e model.Entry) string {
	return formatClock(e.CreatedAt.In(time.FixedZone("", e.TZOffsetMin*60)), s.timeFormat(), s.localeTag())
}

func (s *State) clockNow(t time.Time) string { return formatClock(t, s.timeFormat(), s.localeTag()) }

// todaySpineW 是今天脊线的宽度：浅色 2px，深色 1px。
func todaySpineW(pal Palette) float32 {
	if pal.Dark {
		return 1
	}
	return 2
}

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
func (s *State) loadingRow(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.bodyEnd()).Height(32).PaddingStart(g.bodyX).AlignItems(ui.Center).Gap(8).
		Children(func() {
			ui.Spinner(c).Size(12, 12).Label(t.loadingImage)
			ui.Text(c, t.loadingImage).FontSize(sizeMeta).TextColor(pal.Muted).Role(ui.RoleStatus)
		})
}

// bottomSpacerRow 给列表末尾留出呼吸空间，避免最后一条记录的标签贴边裁切。
func (s *State) bottomSpacerRow(c *ui.Context, pal Palette, g geometry) {
	ui.Box(c).Width(g.contentW).Height(24).Draw(func(p *ui.Painter, box ui.Rect) {
		p.Fill(box, pal.Paper, 0)
	})
}
