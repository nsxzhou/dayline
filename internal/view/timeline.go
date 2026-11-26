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

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/zhouzirui/dayline/internal/app"
	"github.com/zhouzirui/dayline/internal/model"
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

// 正文的行高与折叠阈值。设计说明 §5.2：超过 12 个渲染行折到 6 行。
const (
	bodyFontSize   = 16
	bodyLineHeight = 1.7
	bodyLineH      = bodyFontSize * bodyLineHeight
	overflowLines  = 12
	collapsedLines = 6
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

	// 搜索与标签筛选。
	Search(query, tagKey string, after *app.TimelineCursor, done func(app.SearchPage, error))
	TagUsages(done func([]model.TagUsage, error))

	// 回收站：读列表、彻底删除单条与清理旧条目（对话框在装配层）。
	Trash(done func([]app.EntryView, error))
	Purge(id, title, message, confirm, cancel string, done func(bool, error))
	PurgeOld(before time.Time, title, message, confirm, cancel string, done func(int, error))

	// 设置与导出。
	OpenSettings()
	PickFolder(title, message string, done func(string, error))
	Export(parent string, progress func(done, total int), done func(app.ExportResult, error)) func()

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

	// uiLang 是上一帧解析出的实际语言；回调没有 Context 时用它。
	uiLang Lang

	list     ui.ListState
	composer composerState
	uiTheme  *ui.Theme
	// md 记住每条正文的测量结果与折叠状态；只在本次会话内有效。
	md map[string]*mdState

	loadingMore   bool
	loadingSince  time.Time
	loadingShown  bool
	backspaceDown bool
	selected      int
	selectionSet  bool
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
	search      searchState
	filterTag   *model.Tag
	filterOpen  bool
	filterQuery string
	tagUsages   []model.TagUsage
	tagsLoaded  bool
	tagsLoading bool

	// 图片缓存与预览层；附件相关的绘制在 attachments.go。
	images       map[string]*imageState
	imageTick    int64
	missingFiles map[string]bool
	probedFiles  map[string]bool
	preview      *previewState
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
	inited       bool
	expanded     bool
	submitting   bool
	composing    bool
	focused      bool
	tagFocused   bool
	focusNow     bool
	ring         bool // ⌘N 等键盘路径要求显示焦点环
	focusVisible bool
	err          string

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
)

type row struct {
	kind  rowKind
	day   model.Day
	entry app.EntryView
}

// rows 在搜索时给出结果行，否则给普通时间线。
func (s *State) rows(today model.Day) []row {
	if s.trash != nil {
		return s.trashRows(today)
	}
	if s.searchActive() {
		return s.searchRows()
	}
	return s.timelineRows(today)
}

// timelineRows 把今天的日期头与速记行放在最前，再按天分组。
//
// 今天没有记录时日期头仍然出现，下面是空态；这与设计说明 §5.1 一致。
func (s *State) timelineRows(today model.Day) []row {
	out := make([]row, 0, len(s.Entries)+4)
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

	rows := s.rows(today)
	s.visible = rows
	s.list.Selected = &s.selected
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
		case rowHeader, rowSearchHeader, rowTrashHeader:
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
		default:
			return r.entry.Entry.ID
		}
	}
	s.list.Label = func(i int) string {
		switch r := rows[i]; r.kind {
		case rowHeader:
			return t.dayLabel(r.day, today) + " " + t.daySub(r.day)
		case rowSearchHeader:
			return t.dayLabel(r.day, today)
		case rowComposer:
			return t.composerName
		case rowEmptyToday:
			return t.emptyToday
		case rowTrashHeader:
			return t.dayLabel(r.day, today) + " " + t.daySub(r.day)
		case rowNoResults:
			return t.noResults(s.search.appliedQuery)
		case rowTrashEmpty:
			return t.emptyTrash
		case rowLoading:
			return t.loadingImage
		default:
			if s.trash != nil {
				return s.trashClock(r.entry) + " " + r.entry.Entry.Body
			}
			if s.searchActive() {
				return t.openResult(s.clock(r.entry.Entry))
			}
			return s.clock(r.entry.Entry) + " " + r.entry.Entry.Body
		}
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

	var listEl ui.Element
	ui.Column(c).Fill().Background(pal.Paper).Children(func() {
		s.topBar(c, t, pal, g, w)
		ui.Column(c).Fill().AlignItems(ui.Center).Children(func() {
			ui.Column(c).Fill().MaxWidth(g.contentW).Children(func() {
				listEl = ui.List(c, &s.list, len(rows), func(i int) {
					switch r := rows[i]; r.kind {
					case rowHeader:
						s.headerRow(c, r, today, t, pal, g)
					case rowSearchHeader:
						s.searchHeaderRow(c, r, today, t, pal, g)
					case rowTrashHeader:
						s.trashHeaderRow(c, r, today, t, pal, g)
					case rowTrashEmpty:
						s.trashEmptyRow(c, t, pal, g)
					case rowLoading:
						s.loadingRow(c, t, pal, g)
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
			})
		})
	})
	s.finishList(c, listEl, rows)
	if !s.hoverSet {
		s.hoverRow = -1
	}
	s.trimImages()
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

// finishList 把选择限制在条目行，并处理 Enter / 双击开始编辑。
func (s *State) finishList(c *ui.Context, listEl ui.Element, rows []row) {
	// 速记行拿到焦点时清掉列表选中：点击写作行不该顺带选中一条记录。
	if s.composer.focused {
		if s.selected >= 0 {
			s.list.Choose(-1)
		}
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

// bindKeys 声明速记的键盘入口：⌘N 聚焦、⌘↩ 提交、Esc 收起。
func (s *State) bindKeys(c *ui.Context) {
	c.OnWindowShortcut(ui.Cmd, ui.KeyN, func() {
		if s.trash == nil {
			s.focusComposer(c)
		}
	})
	c.OnWindowShortcut(ui.Cmd, ui.KeyF, func() {
		if s.trash == nil {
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
		}
		s.mergeTags(ev.Tags)
		s.tagsLoaded = false
		if s.searchActive() {
			s.clearSearch(c)
			s.refreshFirst(c, ev.Entry.ID)
			return
		}
		s.Entries = append([]app.EntryView{ev}, s.Entries...)
		s.composer.scrollTop = true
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
	tags := make([]model.TagKey, 0, len(ev.Tags))
	for _, tag := range ev.Tags {
		tags = append(tags, model.TagKey{Key: tag.Key, Name: tag.Name})
	}
	removed := make(map[string]bool)
	s.edit = &editState{
		id: ev.Entry.ID, body: ev.Entry.Body, tags: tags,
		existing: ev.Attachments, removed: removed, focus: true,
	}
	s.chooseEntry(ev.Entry.ID)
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
		if s.md != nil {
			delete(s.md, e.id)
		}
		if s.edit == e {
			s.edit = nil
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
		if s.searchActive() {
			s.clearSearch(c)
			s.refreshFirst(c, res.EntryView.Entry.ID)
			return
		}
		s.Entries = append([]app.EntryView{res.EntryView}, s.Entries...)
		s.flash = &flashState{id: res.EntryView.Entry.ID, until: c.Now().Add(1200 * time.Millisecond)}
		s.composer.scrollTop = true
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
		if s.searchActive() {
			s.issueSearch(c, s.search.appliedQuery, s.search.appliedTag, nil)
			c.Invalidate()
			return
		}
		s.Entries = insertEntry(s.Entries, ev)
		c.Invalidate()
	})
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
			s.list.Choose(i)
			s.list.Handle.Focus(c)
			c.Invalidate()
			return
		}
		i += dir
	}
}

// headerRow 是日期头：印章压在脊线上，右侧是日期两行字。
func (s *State) headerRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry) {
	isToday := r.day == today
	size := g.pastSeal
	if isToday {
		size = g.sealSize
	}
	ui.Row(c).Width(g.contentW).Height(g.headerH).Background(pal.Paper).AlignItems(ui.Start).
		Draw(func(p *ui.Painter, box ui.Rect) {
			x := box.X + g.spineX
			lineColor, lineW := pal.BorderStrong, float32(1)
			if isToday {
				lineColor, lineW = pal.Accent, todaySpineW(pal)
			}
			sealY := float32(g.headerH-size) / 2
			p.Fill(ui.Rect{X: x - lineW/2, Y: box.Y, W: lineW, H: sealY}, lineColor, 0)
			p.Fill(ui.Rect{X: x - lineW/2, Y: box.Y + sealY + size, W: lineW,
				H: g.headerH - sealY - size}, lineColor, 0)

			seal := ui.Rect{X: x - size/2, Y: box.Y + sealY, W: size, H: size}
			numColor := pal.Muted
			if isToday {
				p.Fill(seal, pal.Seal, 4)
				p.Stroke(inset(seal, 3), pal.Paper, 3, 1)
				numColor = pal.Paper
			} else {
				p.Stroke(seal, pal.BorderStrong, 4, 1)
			}
			span := ui.Span{Text: dayNumber(r.day), Font: "New York", Size: size * 0.545, Color: numColor}
			if w, h := p.MeasureText(seal.W, span); w > 0 {
				p.RichText(seal.X+(seal.W-w)/2, seal.Y+(seal.H-h)/2, seal.W, span)
			}
		}).
		Children(func() {
			ui.Box(c).Width(g.bodyX)
			ui.Column(c).Padding((g.headerH-size)/2+4, 0, 0, 0).Children(func() {
				ui.Text(c, t.dayLabel(r.day, today)).FontSize(g.titleSize).FontWeight(600).TextColor(pal.Ink)
				ui.Text(c, t.daySub(r.day)).Padding(3, 0, 0, 0).FontSize(g.subSize).TextColor(pal.Muted)
			})
		})
}

// entryRow 是一条记录：时间槽、脊线、正文与元信息。
func (s *State) entryRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry, idx int) {
	ev := r.entry
	search := s.searchActive()
	isToday := ev.Entry.Day == today && !search
	selected := s.selected == idx
	flash := s.flash != nil && s.flash.id == ev.Entry.ID
	editing := s.edit != nil && s.edit.id == ev.Entry.ID
	prevHover := s.hoverRow
	var hovered bool

	rowEl := ui.Row(c).Width(g.contentW).Padding(g.rowPadY, 0, g.rowPadY, 0).AlignItems(ui.Start).
		Draw(func(p *ui.Painter, box ui.Rect) {
			// 盖住列表自己画的悬停/选中底，再按 v2 从正文 x 起画。
			p.Fill(box, pal.Paper, 0)
			switch {
			case selected:
				p.Fill(box, pal.Selection, 4)
			case hovered || flash:
				p.Fill(ui.Rect{X: box.X + g.bodyX, Y: box.Y, W: box.W - g.bodyX, H: box.H},
					pal.SurfaceHover, 4)
			}

			x := box.X + g.spineX
			if isToday {
				p.Fill(ui.Rect{X: x - todaySpineW(pal)/2, Y: box.Y, W: todaySpineW(pal), H: box.H}, pal.Accent, 0)
			} else {
				p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: box.H}, pal.BorderStrong, 0)
			}
			// 正文首行的视觉中心：一条 10px 刻度；悬停/选中时变朱红。
			if ev.Entry.Body != "" {
				tick := pal.BorderStrong
				if selected || hovered || flash {
					tick = pal.Accent
				}
				y := box.Y + g.rowPadY + bodyLineH/2
				p.Fill(ui.Rect{X: x - 5, Y: y - 0.5, W: 10, H: 1}, tick, 0)
			}
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			if selected && c.FocusWithin(s.list.Handle) {
				p.Stroke(inset(box, 2), pal.Focus, 4, 2)
			}
		}).
		Children(func() {
			ui.Column(c).Width(g.timeSlot).Padding(2, 0, 0, 0).Children(func() {
				ui.Text(c, s.clock(ev.Entry)).Width(g.timeSlot).TextAlign(ui.End).NoWrap().
					Font("SF Mono").FontSize(11).TextColor(pal.Muted)
			})
			ui.Box(c).Width(g.bodyX - g.timeSlot)
			ui.Column(c).Width(g.bodyW).Gap(8).Children(func() {
				if search && s.search.appliedQuery != "" {
					if spans := s.snippetSpans(ev, pal); len(spans) > 0 {
						ui.RichText(c, spans...).Width(g.bodyW).LineHeight(1.5)
					}
				}
				switch {
				case editing:
					s.editor(c, ev, t, pal, g)
				case ev.Entry.Body != "":
					s.markdownBody(c, ev, t, pal, g)
				}
				if !editing && len(ev.Attachments) > 0 {
					s.entryAttachments(c, ev, t, pal, g)
				}
				if !editing && len(ev.Tags) > 0 {
					s.metaRow(c, ev, t, pal)
				}
			})
			ui.Row(c).Width(g.contentW - g.bodyX - g.bodyW).
				AlignItems(ui.Start).Justify(ui.End).Children(func() {
				if !editing {
					s.rowMenuButton(c, ev, t, pal, g, prevHover == idx || selected)
				}
			})
		})

	if !editing {
		rowEl.ContextMenu(s.entryMenu(c, ev, t))
	}
	if rowEl.Hovered() {
		s.hoverRow = idx
		s.hoverSet = true
	}
}

// rowMenuButton 是行右侧的「···」；只在悬停或选中时可见。
func (s *State) rowMenuButton(c *ui.Context, ev app.EntryView, t text, pal Palette, g geometry, active bool) {
	if !active {
		return
	}
	size := float32(24)
	if g.narrow {
		size = 20
	}
	b := ui.ButtonBase(c).Width(size).Height(size).Radius(4).
		AlignItems(ui.Center).Justify(ui.Center).Label(t.moreActions)
	b.Children(func() {
		ui.Text(c, "···").FontSize(12).TextColor(pal.Muted)
	})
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

// editor 是就地编辑：纸面带里放 Markdown 源、保存/取消与错误行。
func (s *State) editor(c *ui.Context, ev app.EntryView, t text, pal Palette, g geometry) {
	e := s.edit
	if e == nil {
		return
	}
	ed := ui.Column(c).Width(g.bodyW).Padding(10).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(box, pal.Surface2, 0)
			p.Fill(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: 1}, pal.Border, 0)
			p.Fill(ui.Rect{X: box.X, Y: box.Y + box.H - 1, W: box.W, H: 1}, pal.Border, 0)
			if e.drag {
				p.Fill(ui.Rect{X: box.X, Y: box.Y, W: box.W, H: box.H}, pal.Surface, 0)
			}
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			s.drawDropHint(p, box, e.drag, t, pal, 0)
		}).
		Children(func() {
			in := ui.TextAreaBase(c, &e.body).Width(g.bodyW-20).
				FontSize(16).LineHeight(1.7).Lines(3, 10).TextColor(pal.Ink).
				Placeholder(t.placeholder).PlaceholderColor(withAlpha(pal.Muted, 0.62)).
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

			s.tagRow(c, t, pal, g.bodyW-20, &e.tags, &e.tagInput, &e.tagFocused, func() {
				e.err = ""
			})
			s.editTray(c, t, pal, g)

			ui.Row(c).Width(g.bodyW-20).AlignItems(ui.Center).Gap(8).
				Padding(8, 0, 0, 0).Children(func() {
				s.attachButton(c, t, pal, func() {
					s.pickFiles(c, func(files []string) {
						s.addPendingFiles(c, files, &e.pending)
					})
				})
				ui.Box(c).Grow(1)
				ui.Text(c, "⌘↩").Font("SF Mono").FontSize(10).TextColor(pal.Muted)
				cancel := ui.ButtonBase(c).Padding(0, 4).Label(t.cancelEdit)
				cancel.Children(func() {
					ui.Text(c, t.cancelEdit).FontSize(11).TextColor(pal.Muted)
				})
				if cancel.Clicked() {
					s.cancelEdit(c)
				}
				s.saveButton(c, t, pal, e)
			})
			if e.err != "" {
				ui.Row(c).Width(g.bodyW-20).AlignItems(ui.Start).Gap(8).
					Padding(6, 0, 0, 0).Children(func() {
					ui.Box(c).Width(1).Height(16).Background(pal.Danger)
					ui.Text(c, e.err).Grow(1).FontSize(12).LineHeight(1.4).TextColor(pal.Danger)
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
	color := pal.Ink
	if !can {
		color = pal.Muted
	}
	b := ui.ButtonBase(c).Height(28).Padding(0, 10).Radius(4).
		Border(1, color).Label(t.saveEdit)
	if !can {
		b = b.Disabled(true)
	}
	b.Children(func() {
		ui.Text(c, t.saveEdit).FontSize(12).FontWeight(600).TextColor(color)
	})
	if b.Clicked() && can {
		s.saveEdit(c)
	}
}

// markdownBody 画一条记录的正文，并在超过 12 行时折到 6 行。
//
// 折叠按上一帧量到的完整高度判断：markdown 视图即使被 MaxHeight 裁掉，
// 仍然报告完整高度。状态只留在本次会话。
func (s *State) markdownBody(c *ui.Context, ev app.EntryView, t text, pal Palette, g geometry) {
	st := s.mdStateFor(ev.Entry)
	opts := s.markdownOptions(c, ev.Entry.ID, pal)

	// 用上一帧的结果决定这一帧怎么画；本帧量到的高度供下一帧用。
	// 第一次见到这条正文时先按字节估一下，避免长文在首帧整段撑开。
	overflow := st.overflow
	if st.height == 0 && !overflow && looksLong(ev.Entry.Body, g.bodyW) {
		overflow = true
	}
	maxH := float32(collapsedLines * bodyLineH)
	if st.expanded || !overflow {
		maxH = 1e6
	}
	ui.Column(c).Width(g.bodyW).Gap(4).Children(func() {
		var md ui.Element
		ui.Column(c).Width(g.bodyW).MaxHeight(maxH).Clip().Children(func() {
			md = markdown.View(c, ev.Entry.Body, opts).Width(g.bodyW)
		})
		if h := md.Bounds().H; h > 0 {
			st.height = h
			st.overflow = h > overflowLines*bodyLineH
		}
		if overflow {
			s.collapseButton(c, st, t, pal)
		}
	})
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
func (s *State) markdownOptions(c *ui.Context, id string, pal Palette) *markdown.Options {
	base := s.uiTheme
	if base == nil {
		base = pal.Theme()
	}
	th := markdown.DefaultTheme(base)
	th.FontSize = bodyFontSize
	th.LineHeight = bodyLineHeight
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
	th.Checkbox = pal.Checkbox
	return &markdown.Options{
		Theme: th,
		// 没有外层 Selectable，正文就不提供文本选择，与设计 §5.3 一致。
		ShareSelection: true,
		OnTask: func(line int, checked bool) {
			s.toggleTask(c, id, line, checked)
		},
	}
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
		c.Invalidate()
	})
}

func (s *State) collapseButton(c *ui.Context, st *mdState, t text, pal Palette) {
	label := t.expand
	if st.expanded {
		label = t.collapse
	}
	b := ui.ButtonBase(c).Padding(4, 0).AlignSelf(ui.Start).Shrink(0).Label(label)
	b.Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(pal.Muted)
	})
	if b.Clicked() {
		st.expanded = !st.expanded
		c.Invalidate()
	}
}

// emptyTodayRow 是今天没有记录时的一行提示；它仍在今天的红线段里。
func (s *State) emptyTodayRow(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.contentW).PaddingStart(g.bodyX).PaddingY(16).
		Draw(func(p *ui.Painter, box ui.Rect) {
			w := todaySpineW(pal)
			p.Fill(ui.Rect{X: box.X + g.spineX - w/2, Y: box.Y, W: w, H: box.H}, pal.Accent, 0)
		}).
		Children(func() {
			ui.Text(c, t.emptyToday).Width(g.bodyW).FontSize(16).LineHeight(1.7).TextColor(pal.Muted)
		})
}

// composerBlock 是「现在」刻度 + 速记行；它始终属于今天。
//
// 整块也是文件拖入的目标：拖到收起态会自动展开并把文件放进托盘。
func (s *State) composerBlock(c *ui.Context, t text, pal Palette, g geometry) {
	block := ui.Column(c).Width(g.contentW).
		Draw(func(p *ui.Painter, box ui.Rect) {
			w := todaySpineW(pal)
			p.Fill(ui.Rect{X: box.X + g.spineX - w/2, Y: box.Y, W: w, H: box.H}, pal.Accent, 0)
			if s.composer.drag {
				p.Fill(ui.Rect{X: box.X + g.bodyX, Y: box.Y, W: box.W - g.bodyX, H: box.H}, pal.Surface, 0)
			}
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			s.drawDropHint(p, box, s.composer.drag, t, pal, g.bodyX)
		}).
		Children(func() {
			s.nowTick(c, t, pal, g)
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

// nowTick 是「现在」：时间槽里两行字，一条淡朱红横线与一个圆点。
func (s *State) nowTick(c *ui.Context, t text, pal Palette, g geometry) {
	now := s.nowAt(c)
	ui.Row(c).Width(g.contentW).Height(g.nowH).AlignItems(ui.Center).
		Draw(func(p *ui.Painter, box ui.Rect) {
			y := box.Y + g.nowH/2
			x := box.X + g.spineX
			p.Fill(ui.Rect{X: x, Y: y - 0.5, W: g.bodyX + g.bodyW - x, H: 1}, pal.AccentLine, 0)
			p.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, pal.Accent, 3)
		}).
		Children(func() {
			ui.Column(c).Width(g.timeSlot).Children(func() {
				ui.Text(c, t.nowLabel).Width(g.timeSlot).TextAlign(ui.End).
					FontSize(10).TextColor(pal.Muted)
				ui.Text(c, s.clockNow(now)).Width(g.timeSlot).TextAlign(ui.End).NoWrap().
					Font("SF Mono").FontSize(11).FontWeight(500).TextColor(pal.Accent)
			})
		})
}

// composerCollapsed 是 56px 的收起态：一条写作线，右侧是草稿与 ⌘↩。
func (s *State) composerCollapsed(c *ui.Context, t text, pal Palette, g geometry) {
	size := float32(17)
	hasDraft := s.Draft != "" || len(s.ComposerTags) > 0
	if s.Draft != "" {
		size = 16
	}
	ui.Row(c).Width(g.contentW).Height(g.composerH).PaddingStart(g.bodyX).AlignItems(ui.Center).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(ui.Rect{X: box.X + g.bodyX, Y: box.Y + box.H - 0.5, W: box.W - g.bodyX, H: 1},
				pal.BorderStrong, 0)
			p.Fill(ui.Rect{X: box.X + g.bodyX - 8, Y: box.Y + (box.H-20)/2, W: 2, H: 20}, pal.Accent, 1)
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			if s.composer.focusVisible {
				p.Stroke(ui.Rect{X: box.X + g.bodyX - 2, Y: box.Y + 1,
					W: box.W - g.bodyX + 2, H: box.H - 2}, pal.Focus, 0, 2)
			}
		}).
		Children(func() {
			s.input(c, t, pal, g, size, 1, 1, 1.5)
			ui.Row(c).Grow(1).Justify(ui.End).AlignItems(ui.Center).Gap(8).Children(func() {
				if hasDraft {
					ui.Text(c, t.draftLabel).FontSize(10).TextColor(pal.Muted)
				}
				// 窄窗右侧只剩 20px，按设计说明 §12 先藏提示。
				if !g.narrow {
					ui.Text(c, "⌘↩").Font("SF Mono").FontSize(10).TextColor(pal.Muted)
				}
			})
		})
}

// composerExpanded 是纸面带：3–6 行正文、右侧操作行，错误在下方。
func (s *State) composerExpanded(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Column(c).Width(g.contentW).PaddingStart(g.bodyX).PaddingY(12).
		Draw(func(p *ui.Painter, box ui.Rect) {
			band := ui.Rect{X: box.X + g.bodyX, Y: box.Y, W: box.W - g.bodyX, H: box.H}
			p.Fill(band, pal.Surface2, 0)
			p.Fill(ui.Rect{X: band.X, Y: band.Y, W: band.W, H: 1}, pal.Border, 0)
			p.Fill(ui.Rect{X: band.X, Y: band.Y + band.H - 1, W: band.W, H: 1}, pal.Border, 0)
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			if s.composer.focusVisible {
				p.Stroke(ui.Rect{X: box.X + g.bodyX - 2, Y: box.Y + 1,
					W: box.W - g.bodyX + 2, H: box.H - 2}, pal.Focus, 0, 2)
			}
		}).
		Children(func() {
			s.input(c, t, pal, g, 16, 3, 6, 1.7)
			s.tagRow(c, t, pal, g.bodyW, &s.ComposerTags, &s.composer.tagInput, &s.composer.tagFocused, func() {
				s.composer.dirty = true
			})
			s.composerTray(c, t, pal, g)
			ui.Row(c).Width(g.bandW()).Justify(ui.End).AlignItems(ui.Center).Gap(8).
				Padding(8, 0, 6, 0).Children(func() {
				s.attachButton(c, t, pal, func() {
					s.pickFiles(c, func(files []string) {
						s.addPendingFiles(c, files, &s.composer.pending)
					})
				})
				ui.Text(c, "⌘↩").Font("SF Mono").FontSize(10).TextColor(pal.Muted)
				s.recordButton(c, t, pal)
			})
			if s.composer.err != "" {
				s.errorLine(c, t, pal, g)
			}
		})
}

// input 是两种状态共用的正文输入。min/max 行与行高按设计说明 §4。
func (s *State) input(c *ui.Context, t text, pal Palette, g geometry, size float32, minLines, maxLines int, lineHeight float32) {
	in := ui.TextAreaBase(c, &s.Draft).Width(g.bodyW).TextColor(pal.Ink).
		FontSize(size).LineHeight(lineHeight).Lines(minLines, maxLines).
		Placeholder(t.placeholder).PlaceholderColor(withAlpha(pal.Muted, 0.62)).
		Label(t.composerName)
	in.OnClick(func() {
		// 鼠标聚焦只显示光标，不画焦点环（设计说明 §4.1）。
		s.composer.ring = false
		if !s.composer.expanded {
			s.composer.expanded = true
			c.Invalidate()
		}
	})
	in.OnChange(func() {
		s.composer.dirty = true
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
	color := pal.Ink
	if !can {
		color = pal.Muted
	}
	b := ui.ButtonBase(c).Height(28).Padding(0, 10).Radius(4).
		Border(1, color).Label(t.record)
	if !can {
		b = b.Disabled(true)
	}
	b.Children(func() {
		ui.Text(c, t.record).FontSize(12).FontWeight(600).TextColor(color)
	})
	if b.Clicked() && can {
		s.submit(c)
	}
}

func (s *State) errorLine(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.bandW()).AlignItems(ui.Start).Gap(8).Padding(6, 0, 0, 0).Children(func() {
		ui.Box(c).Width(1).Height(16).Background(pal.Danger)
		ui.Text(c, s.composer.err).Grow(1).FontSize(12).LineHeight(1.4).TextColor(pal.Danger)
		r := ui.ButtonBase(c).Padding(0, 2).Label(t.retry)
		r.Children(func() {
			ui.Text(c, t.retry).FontSize(12).FontWeight(600).TextColor(pal.Danger)
		})
		if r.Clicked() {
			s.submit(c)
		}
	})
}

// metaRow 是记录下方的一行标签；点击标签按它筛选。
func (s *State) metaRow(c *ui.Context, ev app.EntryView, t text, pal Palette) {
	ui.Row(c).Wrap().GapX(12).GapY(4).Children(func() {
		for i := range ev.Tags {
			tag := ev.Tags[i]
			b := ui.ButtonBase(c).Height(16).Padding(0, 2).Shrink(0).Label(t.filterByTagName(tag.Name))
			hover := b.Hovered()
			b.Children(func() {
				color := pal.Muted
				if hover {
					color = pal.Ink
				}
				label := ui.Text(c, "#"+tag.Name).Font("SF Mono").FontSize(11).TextColor(color)
				if hover {
					label.Underline()
				}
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
	ui.Row(c).Width(g.contentW).Height(32).PaddingStart(g.bodyX).AlignItems(ui.Center).Gap(8).
		Children(func() {
			ui.Spinner(c).Size(12, 12).Label(t.loadingImage)
			ui.Text(c, t.loadingImage).FontSize(11).TextColor(pal.Muted).Role(ui.RoleStatus)
		})
}
