package view

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/model"
	"github.com/nsxzhou/dayline/locales"
)

// Lang 是界面语言。LangAuto 跟随系统；测试用 LangZh / LangEn 固定。
type Lang string

const (
	LangAuto Lang = ""
	LangZh   Lang = "zh-Hans"
	LangEn   Lang = "en"
)

// text 是一帧里用到的全部文案。
//
// 所有字符串来自 locales/ 的目录（`go tool mygo generate` 生成访问器）；
// 这里只做一次查表，视图各处继续按字段取。
type text struct {
	lang             Lang
	today, yesterday string

	emptyToday   string
	nowLabel     string
	placeholder  string
	draftLabel   string
	record       string
	retry        string
	composerName string
	expand       string
	collapse     string

	railLabel        string
	railPreview      string
	railPreviewOpen  string
	previewCountOpen func(count int) string
	previewEmptyOpen string
	pinPanel        string
	openInMain      string
	closePanel      string

	edit        string
	duplicate   string
	delete      string
	moreActions string
	saveEdit    string
	cancelEdit  string

	addTag         string
	tagPlaceholder string
	noTagMatch     string
	removeTag      func(name string) string
	newTag         func(name string) string

	addAttachment     string
	addAttachmentEdit string
	dropToAdd         string
	removeAttachment  func(name string) string
	fileMissing       string
	imageFailed       string
	loadingImage      string
	attachFailed      string
	openFailed        string
	previewImage      func(name string) string
	openFile          func(name string) string
	imagePreview      string
	closePreview      string
	prevImage         string
	nextImage         string

	movedToTrash  string
	undo          string
	deleteFailed  string
	restoreFailed string
	copyFailed    string
	loadFailed    string

	saveDiskFull string
	saveReadOnly string
	saveOther    string

	editDiskFull string
	editReadOnly string
	editOther    string

	attachments func(n int) string

	settings            string
	settingsAction      string
	dismiss             string
	exporting           string
	exportCanceling     string
	general             string
	librarySection      string
	exportSection       string
	about               string
	language            string
	systemLanguage      string
	simplifiedChinese   string
	english             string
	timeFormat          string
	hour24              string
	hour12              string
	libraryLocation     string
	showInFinder        string
	change              string
	lastExport          string
	never               string
	exportAction        string
	version             func(version string) string
	versionLabel        string
	oldLibraryRemains   func(path string) string
	copyingLibrary      string
	libraryCopyFailed   func(reason string) string
	libraryCopyGeneric  string
	unsafePath          string
	openExistingLibrary string
	openLibrary         string
	folderNotEmpty      string
	exportNote          string
	exportSuccess       func(days, entries int) string
	exportFailed        string
	chooseExportFolder  string
	chooseLibraryFolder string
	cancel              string
	settingsLoadFailed  string

	searchLabel           string
	recycleBin            string
	backToTimeline        string
	restore               string
	deletePermanently     string
	restoredTo            func(day string) string
	view                  string
	cleanable             string
	cleanableCount        func(n int) string
	cleanUp               string
	cleanUpConfirm        string
	cleanUpTitle          string
	cleanUpMessage        func(n int) string
	cleanedUp             func(n int) string
	purgeTitle            string
	purgeMessage          string
	emptyTrash            string
	trashLoadFailed       string
	purgeFailed           string
	cleanUpFailed         string
	searchPlaceholder     string
	clearSearch           string
	filterByTag           string
	filterByTagName       func(name string) string
	moreMenu              string
	searchResults         func(n int) string
	noResults             func(query string) string
	noTagResults          func(name string) string
	noResultsBoth         func(name, query string) string
	clearFilters          string
	clearTagFilter        string
	filterTagsPlaceholder string
	noTags                string
	noTagsHint            string
	openResult            func(clock string) string
	searchFailed          string

	jumpToDate       string
	prevMonth        string
	nextMonth        string
	backToToday      string
	historyFromDay   func(day string) string
	historyDaysCount func(n int) string
	hasEntries       string

	renameTag            string
	mergeTag             string
	deleteTag            string
	renameTagPlaceholder string
	mergeIntoPrompt      func(name string) string
	mergeTagTitle        string
	mergeTagMessage      func(from, to string) string
	mergeTagConfirm      string
	deleteTagTitle       func(name string) string
	deleteTagMessage     func(count int) string
	unusedTagsTitle      string
	trashedOnlyBadge     string
	cleanUnusedTags      func(count int) string
	cleanedUnusedTags    func(count int) string
	tagRenameFailed      string
	tagMergeFailed       string
	tagDeleteFailed      string
	unexportedDays       func(count int) string
	exportPendingShort   func(count int) string
	openAtLogin          string
	openAtLoginFailed    string
}

func textFor(l Lang) text {
	lc := locales.In(string(l))
	return text{
		lang:      l,
		today:     lc.Today(),
		yesterday: lc.Yesterday(),

		emptyToday:   lc.EmptyToday(),
		nowLabel:     lc.NowLabel(),
		placeholder:  lc.Placeholder(),
		draftLabel:   lc.DraftLabel(),
		record:       lc.Record(),
		retry:        lc.Retry(),
		composerName: lc.ComposerName(),
		expand:       lc.Expand(),
		collapse:     lc.Collapse(),

		railLabel:        lc.RailLabel(),
		railPreview:      lc.RailPreview(),
		railPreviewOpen:  lc.RailPreviewOpen(),
		previewCountOpen: lc.PreviewCountOpen,
		previewEmptyOpen: lc.PreviewEmptyOpen(),
		pinPanel:        lc.PinPanel(),
		openInMain:      lc.OpenInMain(),
		closePanel:      lc.ClosePanel(),

		edit:        lc.Edit(),
		duplicate:   lc.Duplicate(),
		delete:      lc.Delete(),
		moreActions: lc.MoreActions(),
		saveEdit:    lc.SaveEdit(),
		cancelEdit:  lc.CancelEdit(),

		addTag:         lc.AddTag(),
		tagPlaceholder: lc.TagPlaceholder(),
		noTagMatch:     lc.NoTagMatch(),
		removeTag:      lc.RemoveTag,
		newTag:         lc.NewTag,

		addAttachment:     lc.AddAttachment(),
		addAttachmentEdit: lc.AddAttachmentEdit(),
		dropToAdd:         lc.DropToAdd(),
		removeAttachment:  lc.RemoveAttachment,
		fileMissing:       lc.FileMissing(),
		imageFailed:       lc.ImageFailed(),
		loadingImage:      lc.Loading(),
		attachFailed:      lc.AttachFailed(),
		openFailed:        lc.OpenFailed(),
		previewImage:      lc.PreviewImage,
		openFile:          lc.OpenFile,
		imagePreview:      lc.ImagePreview(),
		closePreview:      lc.ClosePreview(),
		prevImage:         lc.PrevImage(),
		nextImage:         lc.NextImage(),

		movedToTrash:  lc.MovedToTrash(),
		undo:          lc.Undo(),
		deleteFailed:  lc.DeleteFailed(),
		restoreFailed: lc.RestoreFailed(),
		copyFailed:    lc.CopyFailed(),
		loadFailed:    lc.LoadFailed(),

		saveDiskFull: lc.SaveDiskFull(),
		saveReadOnly: lc.SaveReadOnly(),
		saveOther:    lc.SaveOther(),

		editDiskFull: lc.EditDiskFull(),
		editReadOnly: lc.EditReadOnly(),
		editOther:    lc.EditOther(),

		attachments: lc.AttachmentsCount,

		settings:            lc.Settings(),
		settingsAction:      lc.SettingsAction(),
		dismiss:             lc.Dismiss(),
		exporting:           lc.Exporting(),
		exportCanceling:     lc.ExportCanceling(),
		general:             lc.General(),
		librarySection:      lc.LibrarySection(),
		exportSection:       lc.ExportSection(),
		about:               lc.About(),
		language:            lc.Language(),
		systemLanguage:      lc.System(),
		simplifiedChinese:   lc.SimplifiedChinese(),
		english:             lc.English(),
		timeFormat:          lc.TimeFormat(),
		hour24:              lc.Hour24(),
		hour12:              lc.Hour12(),
		libraryLocation:     lc.LibraryLocation(),
		showInFinder:        lc.ShowInFinder(),
		change:              lc.Change(),
		lastExport:          lc.LastExport(),
		never:               lc.Never(),
		exportAction:        lc.ExportAction(),
		version:             lc.Version,
		versionLabel:        lc.VersionLabel(),
		oldLibraryRemains:   lc.OldLibraryRemains,
		copyingLibrary:      lc.CopyingLibrary(),
		libraryCopyFailed:   lc.LibraryCopyFailed,
		libraryCopyGeneric:  lc.LibraryCopyGeneric(),
		unsafePath:          lc.UnsafePath(),
		openExistingLibrary: lc.OpenExistingLibrary(),
		openLibrary:         lc.OpenLibrary(),
		folderNotEmpty:      lc.FolderNotEmpty(),
		exportNote:          lc.ExportNote(),
		exportSuccess:       lc.ExportSuccess,
		exportFailed:        lc.ExportFailed(),
		chooseExportFolder:  lc.ChooseExportFolder(),
		chooseLibraryFolder: lc.ChooseLibraryFolder(),
		cancel:              lc.Cancel(),
		settingsLoadFailed:  lc.SettingsLoadFailed(),

		searchLabel:           lc.Search(),
		recycleBin:            lc.RecycleBin(),
		backToTimeline:        lc.BackToTimeline(),
		restore:               lc.Restore(),
		deletePermanently:     lc.DeletePermanently(),
		restoredTo:            lc.RestoredTo,
		view:                  lc.View(),
		cleanable:             lc.Cleanable(),
		cleanableCount:        lc.CleanableCount,
		cleanUp:               lc.CleanUp(),
		cleanUpConfirm:        lc.CleanUpConfirm(),
		cleanUpTitle:          lc.CleanUpTitle(),
		cleanUpMessage:        lc.CleanUpMessage,
		cleanedUp:             lc.CleanedUp,
		purgeTitle:            lc.PurgeTitle(),
		purgeMessage:          lc.PurgeMessage(),
		emptyTrash:            lc.EmptyTrash(),
		trashLoadFailed:       lc.TrashLoadFailed(),
		purgeFailed:           lc.PurgeFailed(),
		cleanUpFailed:         lc.CleanUpFailed(),
		searchPlaceholder:     lc.SearchPlaceholder(),
		clearSearch:           lc.ClearSearch(),
		filterByTag:           lc.FilterByTag(),
		filterByTagName:       lc.FilterByTagName,
		moreMenu:              lc.More(),
		searchResults:         lc.SearchResults,
		noResults:             lc.NoResults,
		noTagResults:          lc.NoTagResults,
		noResultsBoth:         lc.NoResultsBoth,
		clearFilters:          lc.ClearFilters(),
		clearTagFilter:        lc.ClearTagFilter(),
		filterTagsPlaceholder: lc.FilterTagsPlaceholder(),
		noTags:                lc.NoTags(),
		noTagsHint:            lc.NoTagsHint(),
		openResult:            lc.OpenResult,
		searchFailed:          lc.SearchFailed(),

		jumpToDate:       lc.JumpToDate(),
		prevMonth:        lc.PrevMonth(),
		nextMonth:        lc.NextMonth(),
		backToToday:      lc.BackToToday(),
		historyFromDay:   lc.HistoryFromDay,
		historyDaysCount: lc.HistoryDaysCount,
		hasEntries:       lc.HasEntries(),

		renameTag:            lc.RenameTag(),
		mergeTag:             lc.MergeTag(),
		deleteTag:            lc.DeleteTag(),
		renameTagPlaceholder: lc.RenameTagPlaceholder(),
		mergeIntoPrompt:      lc.MergeIntoPrompt,
		mergeTagTitle:        lc.MergeTagTitle(),
		mergeTagMessage:      lc.MergeTagMessage,
		mergeTagConfirm:      lc.MergeTagConfirm(),
		deleteTagTitle:       lc.DeleteTagTitle,
		deleteTagMessage:     lc.DeleteTagMessage,
		unusedTagsTitle:      lc.UnusedTagsTitle(),
		trashedOnlyBadge:     lc.TrashedOnlyBadge(),
		cleanUnusedTags:      lc.CleanUnusedTags,
		cleanedUnusedTags:    lc.CleanedUnusedTags,
		tagRenameFailed:      lc.TagRenameFailed(),
		tagMergeFailed:       lc.TagMergeFailed(),
		tagDeleteFailed:      lc.TagDeleteFailed(),
		unexportedDays:       lc.UnexportedDays,
		exportPendingShort:   lc.ExportPendingShort,
		openAtLogin:          lc.OpenAtLogin(),
		openAtLoginFailed:    lc.OpenAtLoginFailed(),
	}
}

// dayLabel 返回日期头的主行：今天 / 昨天 / 11月23日。
//
// 非今年带年份；月日与年份的写法交给 CLDR，不手工拼接。
func (t text) dayLabel(d model.Day, today model.Day) string {
	switch d {
	case today:
		return t.today
	case prevDay(today):
		return t.yesterday
	}
	tm := d.Time(time.Local)
	todayTime := today.Time(time.Local)
	skeleton := "MMMd"
	if tm.Year() != todayTime.Year() {
		skeleton = "yMMMd"
	}
	return i18n.FormatDate(string(t.lang), tm, i18n.DateOptions{Skeleton: skeleton})
}

// daySub 返回日期头的副行：今天/昨天是「十一月 · 周一」，更早只给周几。
//
// 更早的主行已经有月日，副行再重复月份会显得啰嗦。
func (t text) daySub(d, today model.Day) string {
	tm := d.Time(time.Local)
	weekday := i18n.FormatDate(string(t.lang), tm, i18n.DateOptions{Skeleton: "EEE"})
	if d != today && d != prevDay(today) {
		return weekday
	}
	month := i18n.FormatDate(string(t.lang), tm, i18n.DateOptions{Skeleton: "MMMM"})
	return month + " · " + weekday
}

func prevDay(d model.Day) model.Day {
	return model.Day(d.Time(time.Local).AddDate(0, 0, -1).Format("2006-01-02"))
}

// text 返回当前语言对应的文案快照（仅在回调或非响应式逻辑中使用）。
func (s *State) text() text {
	if s.signals != nil && s.signals.texts != nil {
		return s.signals.texts.Peek()
	}
	return textFor(s.currentLang())
}

func (s *State) currentLang() Lang {
	if s.signals != nil {
		if l := s.signals.lang.Peek(); l != LangAuto {
			return l
		}
	} else if s.Lang != LangAuto {
		return s.Lang
	}
	if s.uiLang != LangAuto {
		return s.uiLang
	}
	if c := ui.Current(); c != nil {
		if loc := c.Locale(); loc != "" {
			return Lang(loc)
		}
	}
	return Lang(i18n.Locale())
}

func (s *State) textsMemo(c *ui.Context) *ui.Memo[text] {
	sig := s.sig()
	if sig.texts == nil {
		sig.texts = ui.NewMemoFunc(func() text {
			l := sig.lang.Get()
			if l == LangAuto {
				if loc := c.Locale(); loc != "" {
					l = Lang(loc)
				} else {
					l = Lang(i18n.Locale())
				}
			}
			return textFor(l)
		}, func(a, b text) bool { return a.lang == b.lang })
	}
	return sig.texts
}

func textsMemoForLocale(c *ui.Context, langOverride *ui.Signal[Lang]) *ui.Memo[text] {
	return ui.NewMemoFunc(func() text {
		var l Lang
		if langOverride != nil {
			l = langOverride.Get()
		}
		if l == LangAuto {
			if loc := c.Locale(); loc != "" {
				l = Lang(loc)
			} else {
				l = Lang(i18n.Locale())
			}
		}
		return textFor(l)
	}, func(a, b text) bool { return a.lang == b.lang })
}
