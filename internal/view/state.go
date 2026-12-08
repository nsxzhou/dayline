package view

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

// stateSignals 封装视图层的响应式信号与计时器；非 UI 测试直接读写导出字段时由 sig() 惰性接入。
type stateSignals struct {
	// 核心领域状态镜像（在信号变更时同步回导出字段，供宿主退出同步与测试直接检查）
	entries        *ui.Signal[[]app.EntryView]
	next           *ui.Signal[*app.TimelineCursor]
	draft          *ui.Signal[string]
	composerTags   *ui.Signal[[]model.TagKey]
	tags           *ui.Signal[[]model.Tag]
	theme          *ui.Signal[ThemeMode]
	lang           *ui.Signal[Lang]
	texts          *ui.Memo[text]
	unexportedDays *ui.Signal[int]
	pinned         *ui.Signal[bool]
	railSide       *ui.Signal[string]
	railDragging   *ui.Signal[bool]
	railPressed    *ui.Signal[bool]
	liveNow        *ui.Signal[time.Time]
	liveTimerStop  func()

	// 列表、选中与导航
	rows          *ui.Memo[[]row]
	selectedID    *ui.Signal[string]
	keyboardNav   *ui.Signal[bool]
	loadingMore   bool
	loadingShown  *ui.Signal[bool]
	loadingTimer  func()
	scrollToTop   *ui.Signal[uint64]
	pendingScroll *ui.Signal[string]
	pendingJump   *ui.Signal[model.Day]
	menuAction    *ui.Signal[MenuAction]
	menuSeq       *ui.Signal[uint64]

	// 速记行（composer）
	composerExpanded     *ui.Signal[bool]
	composerSubmitting   *ui.Signal[bool]
	composerComposing    bool
	composerFocused      *ui.Signal[bool]
	composerRing        *ui.Signal[bool]
	composerTagFocused  *ui.Signal[bool]
	composerTagInput    *ui.Signal[string]
	composerErr         *ui.Signal[string]
	composerPending     *ui.Signal[[]attachmentDraft]
	composerDrag        *ui.Signal[bool]
	composerFocusSeq     *ui.Signal[uint64]
	composerPendingFocus bool
	composerCollapseArm  bool
	composerDirty       bool
	composerSaved       string
	composerSavedTags   []model.TagKey
	composerDraftTimer  func()
	composerSubmitted   string

	// 行内编辑（edit）
	editingID      *ui.Signal[string]
	editExisting   []model.Attachment
	editRemoved    map[string]bool
	editRemovedVer *ui.Signal[int]
	editBody       *ui.Signal[string]
	editTags       *ui.Signal[[]model.TagKey]
	editTagInput   *ui.Signal[string]
	editTagFocused *ui.Signal[bool]
	editPending    *ui.Signal[[]attachmentDraft]
	editBusy       *ui.Signal[bool]
	editErr        *ui.Signal[string]
	editComposing  bool
	editDrag       *ui.Signal[bool]
	editFocusSeq   *ui.Signal[uint64]

	// 反馈与操作层
	flashID    *ui.Signal[string]
	flashTimer func()
	undo       *undoState
	errBar     *ui.Signal[*errorBar]

	// 导出对话框
	exportActive   *ui.Signal[bool]
	exportParent   string
	exportDone     *ui.Signal[int]
	exportTotal    *ui.Signal[int]
	exportCanceled *ui.Signal[bool]
	exportCancelFn func()

	// 回收站
	trashActive   *ui.Signal[bool]
	trashEntries  *ui.Signal[[]app.EntryView]
	trashExpanded map[string]*ui.Signal[bool]
	trashAnchorID string
	trashLoading  *ui.Signal[bool]
	trashLoaded   *ui.Signal[bool]
	trashFailed   *ui.Signal[bool]
	trashReturn   *trashReturnState

	// 搜索与标签筛选
	searchOpen         *ui.Signal[bool]
	searchInput        *ui.Signal[string]
	searchAppliedQuery *ui.Signal[string]
	searchAppliedTag   *ui.Signal[string]
	searchEntries      *ui.Signal[[]app.EntryView]
	searchNext         *ui.Signal[*app.TimelineCursor]
	searchTotal        *ui.Signal[int]
	searchLoading      *ui.Signal[bool]
	searchFailed       *ui.Signal[bool]
	searchSettled      *ui.Signal[bool]
	searchComposing    bool
	searchFocusSeq     *ui.Signal[uint64]
	searchTimer        func()
	searchGen          int
	searchAnchorID     string
	searchRestoreID    string

	filterTag    *ui.Signal[*model.Tag]
	filterOpen   *ui.Signal[bool]
	filterQuery  *ui.Signal[string]
	tagUsages    []model.TagUsage
	tagOverviews *ui.Signal[[]app.TagOverview]
	tagsLoaded   *ui.Signal[bool]
	tagsLoading  bool
	tagEdit      *ui.Signal[*tagEditState]
	tagEditInput *ui.Signal[string]
	tagEditBusy  *ui.Signal[bool]
	tagEditErr   *ui.Signal[string]
	tagEditTimer func()
	tagMerge     *ui.Signal[*tagMergeState]
	tagMergeBusy *ui.Signal[bool]

	// 日历跳转
	calendarOpen   *ui.Signal[bool]
	calendarYear   *ui.Signal[int]
	calendarMonth  *ui.Signal[time.Month]
	days           *ui.Signal[[]model.Day]
	daysLoaded     *ui.Signal[bool]
	daysLoading    bool
	jumpedDay      *ui.Signal[model.Day]
	jumpFlashDay   *ui.Signal[model.Day]
	jumpFlashTimer func()

	// 正文展开、缩略图与灯箱预览
	mdExpanded   map[string]*ui.Signal[bool]
	mdOverflow   map[string]*ui.Signal[bool]
	images       map[string]*ui.Signal[ImageResult]
	missingFiles map[string]*ui.Signal[bool]
	probedFiles  map[string]bool
	previewOpen  *ui.Signal[bool]
	previewAtts  *ui.Signal[[]model.Attachment]
	previewIndex *ui.Signal[int]

	lastPreviewH int
}

func (s *State) sig() *stateSignals {
	if s.signals != nil {
		return s.signals
	}
	initNow := s.Now
	if initNow.IsZero() {
		initNow = time.Now()
	}
	railSide := s.RailSide
	if railSide == "" {
		railSide = "right"
	}
	pendingMenu := s.pendingMenu
	var menuSeq uint64
	if pendingMenu != MenuNone {
		menuSeq = 1
	}
	s.pendingMenu = MenuNone

	sig := &stateSignals{
		entries:        ui.NewSignalFunc(append([]app.EntryView(nil), s.Entries...), nil),
		next:           ui.NewSignal(s.Next),
		draft:          ui.NewSignal(s.Draft),
		composerTags:   ui.NewSignalFunc(append([]model.TagKey(nil), s.ComposerTags...), nil),
		tags:           ui.NewSignalFunc(append([]model.Tag(nil), s.Tags...), nil),
		theme:          ui.NewSignal(s.Theme),
		lang:           ui.NewSignal(s.Lang),
		unexportedDays: ui.NewSignal(s.UnexportedDays),
		pinned:         ui.NewSignal(s.Pinned),
		railSide:       ui.NewSignal(railSide),
		railDragging:   ui.NewSignal(s.RailDragging),
		railPressed:    ui.NewSignal(false),
		liveNow:        ui.NewSignal(initNow),

		selectedID:    ui.NewSignal(""),
		keyboardNav:   ui.NewSignal(false),
		loadingShown:  ui.NewSignal(false),
		scrollToTop:   ui.NewSignal(uint64(0)),
		pendingScroll: ui.NewSignal(s.PendingScroll),
		pendingJump:   ui.NewSignal(model.Day("")),
		menuAction:    ui.NewSignal(pendingMenu),
		menuSeq:       ui.NewSignal(menuSeq),

		composerExpanded:   ui.NewSignal(false),
		composerSubmitting: ui.NewSignal(false),
		composerFocused:    ui.NewSignal(false),
		composerRing:       ui.NewSignal(false),
		composerTagFocused: ui.NewSignal(false),
		composerTagInput:   ui.NewSignal(""),
		composerErr:        ui.NewSignal(""),
		composerPending:    ui.NewSignalFunc([]attachmentDraft(nil), nil),
		composerDrag:       ui.NewSignal(false),
		composerFocusSeq:   ui.NewSignal(uint64(0)),
		composerSaved:      s.Draft,
		composerSavedTags:  append([]model.TagKey(nil), s.ComposerTags...),

		editingID:      ui.NewSignal(""),
		editRemovedVer: ui.NewSignal(0),
		editBody:       ui.NewSignal(""),
		editTags:       ui.NewSignalFunc([]model.TagKey(nil), nil),
		editTagInput:   ui.NewSignal(""),
		editTagFocused: ui.NewSignal(false),
		editPending:    ui.NewSignalFunc([]attachmentDraft(nil), nil),
		editBusy:       ui.NewSignal(false),
		editErr:        ui.NewSignal(""),
		editDrag:       ui.NewSignal(false),
		editFocusSeq:   ui.NewSignal(uint64(0)),

		flashID: ui.NewSignal(""),
		errBar:  ui.NewSignal[*errorBar](nil),

		exportActive:   ui.NewSignal(false),
		exportDone:     ui.NewSignal(0),
		exportTotal:    ui.NewSignal(0),
		exportCanceled: ui.NewSignal(false),

		trashActive:   ui.NewSignal(false),
		trashEntries:  ui.NewSignalFunc([]app.EntryView(nil), nil),
		trashExpanded: make(map[string]*ui.Signal[bool]),
		trashLoading:  ui.NewSignal(false),
		trashLoaded:   ui.NewSignal(false),
		trashFailed:   ui.NewSignal(false),

		searchOpen:         ui.NewSignal(false),
		searchInput:        ui.NewSignal(""),
		searchAppliedQuery: ui.NewSignal(""),
		searchAppliedTag:   ui.NewSignal(""),
		searchEntries:      ui.NewSignalFunc([]app.EntryView(nil), nil),
		searchNext:         ui.NewSignal[*app.TimelineCursor](nil),
		searchTotal:        ui.NewSignal(0),
		searchLoading:      ui.NewSignal(false),
		searchFailed:       ui.NewSignal(false),
		searchSettled:      ui.NewSignal(false),
		searchFocusSeq:     ui.NewSignal(uint64(0)),

		filterTag:    ui.NewSignal[*model.Tag](nil),
		filterOpen:   ui.NewSignal(false),
		filterQuery:  ui.NewSignal(""),
		tagOverviews: ui.NewSignalFunc([]app.TagOverview(nil), nil),
		tagsLoaded:   ui.NewSignal(false),
		tagEdit:      ui.NewSignal[*tagEditState](nil),
		tagEditInput: ui.NewSignal(""),
		tagEditBusy:  ui.NewSignal(false),
		tagEditErr:   ui.NewSignal(""),
		tagMerge:     ui.NewSignal[*tagMergeState](nil),
		tagMergeBusy: ui.NewSignal(false),

		calendarOpen:  ui.NewSignal(false),
		calendarYear:  ui.NewSignal(0),
		calendarMonth: ui.NewSignal(time.Month(0)),
		days:          ui.NewSignalFunc([]model.Day(nil), nil),
		daysLoaded:    ui.NewSignal(false),
		jumpedDay:     ui.NewSignal(model.Day("")),
		jumpFlashDay:  ui.NewSignal(model.Day("")),

		mdExpanded:   make(map[string]*ui.Signal[bool]),
		mdOverflow:   make(map[string]*ui.Signal[bool]),
		images:       make(map[string]*ui.Signal[ImageResult]),
		missingFiles: make(map[string]*ui.Signal[bool]),
		probedFiles:  make(map[string]bool),
		previewOpen:  ui.NewSignal(false),
		previewAtts:  ui.NewSignalFunc([]model.Attachment(nil), nil),
		previewIndex: ui.NewSignal(0),
	}
	s.signals = sig
	return sig
}

// setEntries 在事件或宿主同步回调中更新主列表并同步导出镜像。
func (s *State) setEntries(entries []app.EntryView, next *app.TimelineCursor) {
	cp := append([]app.EntryView(nil), entries...)
	s.Entries = cp
	s.Next = next
	if s.signals != nil {
		s.signals.entries.Set(cp)
		s.signals.next.Set(next)
	}
}

func (s *State) setDraft(v string) {
	s.Draft = v
	if s.signals != nil {
		s.signals.draft.Set(v)
	}
}

func (s *State) setComposerTags(tags []model.TagKey) {
	cp := append([]model.TagKey(nil), tags...)
	s.ComposerTags = cp
	if s.signals != nil {
		s.signals.composerTags.Set(cp)
	}
}

func (s *State) setTags(tags []model.Tag) {
	cp := append([]model.Tag(nil), tags...)
	s.Tags = cp
	if s.signals != nil {
		s.signals.tags.Set(cp)
	}
}

// SetTheme 更新主题模式；在宿主回调或测试中调用。
func (s *State) SetTheme(mode ThemeMode) {
	s.Theme = mode
	if s.signals != nil {
		s.signals.theme.Set(mode)
	}
}

// SetLang 更新显式语言覆盖；在宿主回调或测试中调用。
func (s *State) SetLang(lang Lang) {
	s.Lang = lang
	if s.signals != nil {
		s.signals.lang.Set(lang)
	}
}

// SetUnexportedDays 更新未导出天数角标计数。
func (s *State) SetUnexportedDays(n int) {
	s.UnexportedDays = n
	if s.signals != nil {
		s.signals.unexportedDays.Set(n)
	}
}

// SetPinned 更新边缘面板钉住状态。
func (s *State) SetPinned(v bool) {
	s.Pinned = v
	if s.signals != nil {
		s.signals.pinned.Set(v)
	}
}

// SetRailSide 更新贴边书签所在的屏幕侧边（"left" 或 "right"）。
func (s *State) SetRailSide(side string) {
	s.RailSide = side
	if side == "" {
		side = "right"
	}
	if s.signals != nil {
		s.signals.railSide.Set(side)
	}
}

// SetRailDragging 更新贴边书签拖拽态。
func (s *State) SetRailDragging(v bool) {
	s.RailDragging = v
	if s.signals != nil {
		s.signals.railDragging.Set(v)
	}
}

// SetPendingScroll 请求主窗口滚到并选中指定条目。
func (s *State) SetPendingScroll(id string) {
	s.PendingScroll = id
	if s.signals != nil {
		s.signals.pendingScroll.Set(id)
	}
}

// SetTags 更新自动补全标签列表。
func (s *State) SetTags(tags []model.Tag) {
	s.setTags(tags)
}

// SetDraftAndTags 从数据库同步速记草稿与标签，不触发重复存盘。
func (s *State) SetDraftAndTags(body string, tags []model.TagKey) {
	s.setDraft(body)
	s.setComposerTags(tags)
	if s.signals != nil {
		s.signals.composerSaved = body
		s.signals.composerSavedTags = cloneTagKeys(tags)
		s.signals.composerDirty = false
		if strings.TrimSpace(body) != "" || len(tags) > 0 {
			s.signals.composerExpanded.Set(true)
		}
	}
}

// ShowEntry 用包含目标记录的分页刷新主列表，并在视图中滚动选中它。
func (s *State) ShowEntry(page app.TimelinePage, id string) {
	s.setEntries(page.Entries, page.Next)
	s.SetPendingScroll(id)
}

// QueueMenuAction 排队或立即触发一个原生菜单动作。
func (s *State) QueueMenuAction(a MenuAction) {
	if s.signals == nil {
		s.pendingMenu = a
		return
	}
	s.signals.menuAction.Set(a)
	s.signals.menuSeq.Update(func(n uint64) uint64 { return n + 1 })
}

func (s *State) mdExpandedSig(id string) *ui.Signal[bool] {
	sig := s.sig()
	if es, ok := sig.mdExpanded[id]; ok {
		return es
	}
	es := ui.NewSignal(false)
	sig.mdExpanded[id] = es
	return es
}

func (s *State) mdOverflowSig(id string, initVal bool) *ui.Signal[bool] {
	sig := s.sig()
	if os, ok := sig.mdOverflow[id]; ok {
		return os
	}
	os := ui.NewSignal(initVal)
	sig.mdOverflow[id] = os
	return os
}

func (s *State) beginLoading(c *ui.Context) {
	sig := s.sig()
	sig.loadingMore = true
	sig.loadingShown.Set(false)
	stopTimer(&sig.loadingTimer)
	if c == nil {
		return
	}
	sig.loadingTimer = c.After(150*time.Millisecond, func() {
		sig.loadingTimer = nil
		if sig.loadingMore {
			sig.loadingShown.Set(true)
		}
	})
}

func (s *State) endLoading() {
	sig := s.sig()
	sig.loadingMore = false
	stopTimer(&sig.loadingTimer)
	sig.loadingShown.Set(false)
}

func (s *State) triggerEntryFlash(c *ui.Context, id string) {
	sig := s.sig()
	stopTimer(&sig.flashTimer)
	sig.flashID.Set(id)
	if c == nil || id == "" {
		return
	}
	sig.flashTimer = c.After(1200*time.Millisecond, func() {
		sig.flashTimer = nil
		if sig.flashID.Peek() == id {
			sig.flashID.Set("")
		}
	})
}

func (s *State) trashExpandedSig(id string) *ui.Signal[bool] {
	sig := s.sig()
	if es, ok := sig.trashExpanded[id]; ok {
		return es
	}
	es := ui.NewSignal(false)
	sig.trashExpanded[id] = es
	return es
}

func (s *State) missingFileSig(id string) *ui.Signal[bool] {
	sig := s.sig()
	if ms, ok := sig.missingFiles[id]; ok {
		return ms
	}
	ms := ui.NewSignal(false)
	sig.missingFiles[id] = ms
	return ms
}

func (s *State) stopTimers() {
	if s.signals == nil {
		return
	}
	for _, stop := range []*func(){
		&s.signals.liveTimerStop,
		&s.signals.loadingTimer,
		&s.signals.flashTimer,
		&s.signals.composerDraftTimer,
		&s.signals.searchTimer,
		&s.signals.tagEditTimer,
		&s.signals.jumpFlashTimer,
	} {
		if *stop != nil {
			(*stop)()
			*stop = nil
		}
	}
}

func (s *State) startLiveClock(c *ui.Context) {
	sig := s.sig()
	ui.OnCleanup(s.stopTimers)
	if !s.Live {
		return
	}
	var scheduleNext func()
	scheduleNext = func() {
		now := time.Now()
		wait := now.Truncate(time.Minute).Add(time.Minute).Sub(now)
		if wait <= 0 {
			wait = time.Minute
		}
		sig.liveTimerStop = c.After(wait, func() {
			sig.liveNow.Set(time.Now())
			scheduleNext()
		})
	}
	scheduleNext()
}

func stopTimer(fn *func()) {
	if *fn != nil {
		(*fn)()
		*fn = nil
	}
}

func (s *State) nowAt() time.Time {
	if !s.Live && !s.Now.IsZero() {
		return s.Now
	}
	if s.signals != nil {
		return s.signals.liveNow.Peek()
	}
	return time.Now()
}

func (s *State) nowAtSig() time.Time {
	if !s.Live && !s.Now.IsZero() {
		return s.Now
	}
	return s.sig().liveNow.Get()
}

func (s *State) todayModel() model.Day {
	return model.DayOf(s.nowAt())
}

func (s *State) todayModelSig() model.Day {
	return model.DayOf(s.nowAtSig())
}
