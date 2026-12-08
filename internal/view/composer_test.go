package view

import (
	"errors"
	"image"
	"image/color"
	"io/fs"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

type toggleCall struct {
	id      string
	line    int
	checked bool
}

type searchCall struct {
	query string
	tag   string
	after *app.TimelineCursor
}

type editCall struct {
	id     string
	body   string
	tags   []string
	add    []app.Staged
	remove []string
}

type fakeActions struct {
	t              *testing.T
	at             time.Time
	fail           error
	calls          []string
	capturedTags   [][]string
	capturedStaged [][]app.Staged
	saves          []string
	savedTags      [][]string
	toggles        []toggleCall
	edits          []editCall
	copies         []string
	deletes        []string
	restore        []string
	mores          []app.TimelineCursor
	stageCalls     [][]string
	searches       []searchCall
	firstCalls     int
	trashEntries   []app.EntryView
	purges         []string
	purgeOlds      []time.Time
	settingsOpened int
	exportCalls    []string
	tagUsages      []model.TagUsage
	allTagUsages   []app.TagOverview
	unexportedDays int
	searchEntries  []app.EntryView
	firstEntries   []app.EntryView
	days           []model.Day
	uptoCalls      []model.Day

	// pick 是文件选择器“选中”的路径；nil 表示取消。
	pick []string
	// missing 让 Exists 报告指定附件缺失。
	missing map[string]bool
	// pathErr 让 AttachmentPath 失败。
	pathErr error

	// deferCapture 把回调留给测试手动触发，用来观察提交中的状态。
	deferCapture   bool
	done           func(app.EntryView, error)
	onToggle       func(id string, line int, checked bool, done func(app.EntryView, error))
	onCapture      func(body string, tags []string, done func(app.EntryView, error))
	onEdit         func(id, body string, tags []string, done func(app.EntryView, error))
	onCopy         func(id string, done func(app.CopyResult, error))
	onDelete       func(id string, done func(error))
	onRestore      func(id string, done func(error))
	onMore         func(after app.TimelineCursor, done func(app.TimelinePage, error))
	onStage        func(files []string, done func([]app.Staged, error))
	onThumb        func(att model.Attachment, maxEdge int, done func(ImageResult))
	onSearch       func(query, tag string, after *app.TimelineCursor, done func(app.SearchPage, error))
	onTagUsages    func(done func([]model.TagUsage, error))
	onAllTagUsages func(done func([]app.TagOverview, error))
	onRenameTag    func(id int64, newName, confirmTitle, confirmFmt, confirmBtn, cancelBtn string, done func(app.TagRenameResult, bool, error))
	onMergeTag     func(fromID, toID int64, title, message, confirmBtn, cancelBtn string, done func(model.Tag, bool, error))
	onDeleteTag    func(id int64, title, message, confirmBtn, cancelBtn string, done func(bool, error))
	onCleanUnused  func(done func(int, error))
	onFirst        func(done func(app.TimelinePage, error))
	onUpto         func(upto model.Day, done func(app.TimelinePage, error))
	onDays         func(done func([]model.Day, error))
	onTrash        func(done func([]app.EntryView, error))
	onPurge        func(id, title, message, confirm, cancel string, done func(bool, error))
	onPurgeOld     func(before time.Time, title, message, confirm, cancel string, done func(int, error))
	onPick         func(title, message string, done func(string, error))
	onExport       func(parent string, progress func(done, total int), done func(app.ExportResult, error)) func()
}

func (f *fakeActions) Capture(body string, tags []string, staged []app.Staged, done func(app.EntryView, error)) {
	f.calls = append(f.calls, body)
	f.capturedTags = append(f.capturedTags, tags)
	f.capturedStaged = append(f.capturedStaged, staged)
	if f.deferCapture {
		f.done = done
		return
	}
	if f.onCapture != nil {
		f.onCapture(body, tags, done)
		return
	}
	if f.fail != nil {
		done(app.EntryView{}, f.fail)
		return
	}
	out := ev(f.t, "captured", f.at, body, tags, 0)
	for _, s := range staged {
		out.Attachments = append(out.Attachments, model.Attachment{
			ID: s.ID, EntryID: out.Entry.ID, Kind: s.Kind, RelPath: s.RelPath,
			OriginalName: s.OriginalName, MIME: s.MIME, SizeBytes: s.SizeBytes,
			CreatedAt: s.StagedAt,
		})
	}
	done(out, nil)
}

func (f *fakeActions) SaveDraft(body string, tags []string, done func(error)) {
	f.saves = append(f.saves, body)
	f.savedTags = append(f.savedTags, tags)
	if done != nil {
		done(nil)
	}
}

func (f *fakeActions) ToggleTask(id string, line int, checked bool, done func(app.EntryView, error)) {
	f.toggles = append(f.toggles, toggleCall{id: id, line: line, checked: checked})
	if f.onToggle != nil {
		f.onToggle(id, line, checked, done)
	}
}

func (f *fakeActions) Edit(id, body string, tags []string, add []app.Staged, remove []string, done func(app.EntryView, error)) {
	f.edits = append(f.edits, editCall{id: id, body: body, tags: tags, add: add, remove: remove})
	if f.onEdit != nil {
		f.onEdit(id, body, tags, done)
	}
}

func (f *fakeActions) OpenSettings() { f.settingsOpened++ }

func (f *fakeActions) PickFolder(title, message string, done func(string, error)) {
	if f.onPick != nil {
		f.onPick(title, message, done)
		return
	}
	done("", nil)
}

func (f *fakeActions) Export(parent string, progress func(done, total int), done func(app.ExportResult, error)) func() {
	f.exportCalls = append(f.exportCalls, parent)
	if f.onExport != nil {
		return f.onExport(parent, progress, done)
	}
	done(app.ExportResult{}, nil)
	return func() {}
}

func (f *fakeActions) Trash(done func([]app.EntryView, error)) {
	if f.onTrash != nil {
		f.onTrash(done)
		return
	}
	done(f.trashEntries, nil)
}

func (f *fakeActions) Purge(id, title, message, confirm, cancel string, done func(bool, error)) {
	f.purges = append(f.purges, id)
	if f.onPurge != nil {
		f.onPurge(id, title, message, confirm, cancel, done)
		return
	}
	done(true, nil)
}

func (f *fakeActions) PurgeOld(before time.Time, title, message, confirm, cancel string, done func(int, error)) {
	f.purgeOlds = append(f.purgeOlds, before)
	if f.onPurgeOld != nil {
		f.onPurgeOld(before, title, message, confirm, cancel, done)
		return
	}
	done(0, nil)
}

func (f *fakeActions) FirstPage(done func(app.TimelinePage, error)) {
	f.firstCalls++
	if f.onFirst != nil {
		f.onFirst(done)
		return
	}
	done(app.TimelinePage{Entries: f.firstEntries}, nil)
}

func (f *fakeActions) TimelineUpto(upto model.Day, done func(app.TimelinePage, error)) {
	f.uptoCalls = append(f.uptoCalls, upto)
	if f.onUpto != nil {
		f.onUpto(upto, done)
		return
	}
	done(app.TimelinePage{}, nil)
}

func (f *fakeActions) Days(done func([]model.Day, error)) {
	if f.onDays != nil {
		f.onDays(done)
		return
	}
	done(f.days, nil)
}

func (f *fakeActions) Search(query, tag string, after *app.TimelineCursor, done func(app.SearchPage, error)) {
	f.searches = append(f.searches, searchCall{query: query, tag: tag, after: after})
	if f.onSearch != nil {
		f.onSearch(query, tag, after, done)
		return
	}
	var out []app.EntryView
	for _, ev := range f.searchEntries {
		if query != "" && !strings.Contains(strings.ToLower(ev.Entry.Body), strings.ToLower(query)) {
			matched := false
			for _, tg := range ev.Tags {
				if strings.Contains(strings.ToLower(tg.Name), strings.ToLower(query)) {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if tag != "" {
			matched := false
			for _, tg := range ev.Tags {
				if tg.Key == tag || strings.HasPrefix(tg.Key, tag+"/") {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, ev)
	}
	page := app.SearchPage{Entries: out, Total: len(out)}
	if after == nil {
		done(page, nil)
		return
	}
	done(app.SearchPage{}, nil)
}

func (f *fakeActions) TagUsages(done func([]model.TagUsage, error)) {
	if f.onTagUsages != nil {
		f.onTagUsages(done)
		return
	}
	done(f.tagUsages, nil)
}

func (f *fakeActions) AllTagUsages(done func([]app.TagOverview, error)) {
	if f.onAllTagUsages != nil {
		f.onAllTagUsages(done)
		return
	}
	if len(f.allTagUsages) > 0 {
		done(f.allTagUsages, nil)
		return
	}
	out := make([]app.TagOverview, len(f.tagUsages))
	for i, u := range f.tagUsages {
		out[i] = app.TagOverview{Tag: u.Tag, AliveEntries: u.Entries}
	}
	done(out, nil)
}

func (f *fakeActions) RenameTag(id int64, newName, confirmTitle, confirmFmt, confirmBtn, cancelBtn string, done func(app.TagRenameResult, bool, error)) {
	if f.onRenameTag != nil {
		f.onRenameTag(id, newName, confirmTitle, confirmFmt, confirmBtn, cancelBtn, done)
		return
	}
	done(app.TagRenameResult{}, true, nil)
}

func (f *fakeActions) MergeTag(fromID, toID int64, title, message, confirmBtn, cancelBtn string, done func(model.Tag, bool, error)) {
	if f.onMergeTag != nil {
		f.onMergeTag(fromID, toID, title, message, confirmBtn, cancelBtn, done)
		return
	}
	done(model.Tag{}, true, nil)
}

func (f *fakeActions) DeleteTag(id int64, title, message, confirmBtn, cancelBtn string, done func(bool, error)) {
	if f.onDeleteTag != nil {
		f.onDeleteTag(id, title, message, confirmBtn, cancelBtn, done)
		return
	}
	done(true, nil)
}

func (f *fakeActions) CleanUnusedTags(done func(int, error)) {
	if f.onCleanUnused != nil {
		f.onCleanUnused(done)
		return
	}
	done(0, nil)
}

func (f *fakeActions) UnexportedDays(done func(int, error)) {
	done(f.unexportedDays, nil)
}

func (f *fakeActions) Stage(files []string, done func([]app.Staged, error)) {
	f.stageCalls = append(f.stageCalls, files)
	if f.onStage != nil {
		f.onStage(files, done)
		return
	}
	out := make([]app.Staged, 0, len(files))
	for i, p := range files {
		name := p
		if j := strings.LastIndexAny(p, `/\`); j >= 0 {
			name = p[j+1:]
		}
		kind := model.KindFile
		lower := strings.ToLower(name)
		for _, ext := range []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".bmp"} {
			if strings.HasSuffix(lower, ext) {
				kind = model.KindImage
				break
			}
		}
		out = append(out, app.Staged{
			ID: "st-" + f.at.Format("150405") + "-" + strconv.Itoa(i), RelPath: "attachments/" + name,
			OriginalName: name, MIME: "application/octet-stream", SizeBytes: 2048,
			Kind: kind, StagedAt: f.at,
		})
	}
	done(out, nil)
}

func (f *fakeActions) PickFiles(done func([]string)) {
	if f.pick != nil {
		done(f.pick)
	}
}

func (f *fakeActions) Thumb(att model.Attachment, maxEdge int, done func(ImageResult)) {
	if f.onThumb != nil {
		f.onThumb(att, maxEdge, done)
		return
	}
	img := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for x := 0; x < 40; x++ {
		for y := 0; y < 30; y++ {
			img.Set(x, y, color.RGBA{R: 200, G: 160, B: 120, A: 255})
		}
	}
	done(ImageResult{Bitmap: ui.NewBitmap(img)})
}

func (f *fakeActions) Exists(att model.Attachment, done func(bool)) {
	done(f.missing[att.ID])
}

func (f *fakeActions) AttachmentPath(att model.Attachment) (string, error) {
	if f.pathErr != nil {
		return "", f.pathErr
	}
	return "/tmp/" + att.OriginalName, nil
}

func (f *fakeActions) Copy(id string, done func(app.CopyResult, error)) {
	f.copies = append(f.copies, id)
	if f.onCopy != nil {
		f.onCopy(id, done)
	}
}

func (f *fakeActions) Delete(id string, done func(error)) {
	f.deletes = append(f.deletes, id)
	if f.onDelete != nil {
		f.onDelete(id, done)
	}
}

func (f *fakeActions) Restore(id string, done func(error)) {
	f.restore = append(f.restore, id)
	if f.onRestore != nil {
		f.onRestore(id, done)
	}
}

func (f *fakeActions) More(after app.TimelineCursor, done func(app.TimelinePage, error)) {
	f.mores = append(f.mores, after)
	if f.onMore != nil {
		f.onMore(after, done)
	}
}

func at(t *testing.T) time.Time {
	t.Helper()
	return time.Date(2026, 11, 26, 10, 0, 0, 0, shanghai)
}

func TestComposerCollapsed(t *testing.T) {
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	for _, want := range []string{"现在", "10:00", "⌘↩", "今天", "速记"} {
		if !tt.HasText(want) {
			t.Errorf("收起态缺少 %q；现有文本 %q", want, tt.Texts())
		}
	}
	if s.sig().composerExpanded.Peek() {
		t.Errorf("收起态不应展开")
	}
	if _, ok := tt.Find("记录"); ok {
		t.Errorf("收起态不应出现记录按钮；现有文本 %q", tt.Texts())
	}
}

func TestComposerExpandsOnClick(t *testing.T) {
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	// 内容列在 760 宽窗口里居中（x=40）；顶栏 44 + 日期头 60 + 速记卡中心 28。
	tt.ClickAt(ui.Point{X: 200, Y: 44 + 60 + 28})
	if !s.sig().composerExpanded.Peek() {
		t.Fatalf("点击写作行后没有展开")
	}
	if _, ok := tt.Find("记录"); !ok {
		t.Errorf("展开态缺少记录按钮；现有文本 %q", tt.Texts())
	}
	if active, _ := tt.TextInputActive(); !active {
		t.Errorf("展开后写作行没有拿到输入焦点")
	}
}

func TestComposerCollapsesOnOutsidePressWhenEmpty(t *testing.T) {
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.ClickAt(ui.Point{X: 200, Y: 44 + 60 + 28})
	if !s.sig().composerExpanded.Peek() {
		t.Fatal("点击写作行后没有展开")
	}

	// 内容带右侧的空白处：在卡片外，也在窗口内。
	tt.ClickAt(ui.Point{X: 700, Y: 500})
	if s.sig().composerExpanded.Peek() {
		t.Errorf("空输入框点击卡片外部后没有自动收起")
	}
}

func TestComposerKeepsContentOnOutsidePress(t *testing.T) {
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Type("写到一半")
	tt.ClickAt(ui.Point{X: 700, Y: 500})

	if !s.sig().composerExpanded.Peek() {
		t.Errorf("有草稿时点击卡片外部不应收起")
	}
	if s.Draft != "写到一半" {
		t.Errorf("草稿 = %q", s.Draft)
	}
}

func TestComposerTagSuggestionKeepsComposerOpen(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := tagState(t, fake)
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	focusTagInput(t, tt)
	tt.Type("wo")
	if !tt.HasText("#work") {
		t.Fatalf("补全没有出现；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("#work"); err != nil {
		t.Fatal(err)
	}
	if !s.sig().composerExpanded.Peek() {
		t.Errorf("选择标签补全后速记卡不该收起")
	}
}

func TestComposerCollapsible(t *testing.T) {
	s := &State{Lang: LangZh}
	if !s.composerCollapsible() {
		t.Errorf("空输入框应可收起")
	}

	s.setDraft("别丢")
	if s.composerCollapsible() {
		t.Errorf("有草稿时不该收起")
	}
	s.setDraft("")

	s.setComposerTags(TagsFromNames([]string{"dayline"}))
	if s.composerCollapsible() {
		t.Errorf("有标签时不该收起")
	}
	s.setComposerTags(nil)

	s.sig().composerPending.Set([]attachmentDraft{{name: "photo.png"}})
	if s.composerCollapsible() {
		t.Errorf("有附件时不该收起")
	}
	s.sig().composerPending.Set(nil)

	s.sig().composerComposing = true
	if s.composerCollapsible() {
		t.Errorf("输入法组合期间不该收起")
	}
}

func TestComposerShortcutFocuses(t *testing.T) {
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	if !s.sig().composerExpanded.Peek() {
		t.Fatalf("⌘N 没有展开写作行")
	}
	if active, _ := tt.TextInputActive(); !active {
		t.Errorf("⌘N 后写作行没有拿到输入焦点")
	}
}

func TestComposerSubmit(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Type("今天记一句")
	tt.Key(ui.Cmd, ui.KeyEnter)

	if len(fake.calls) != 1 || fake.calls[0] != "今天记一句" {
		t.Fatalf("提交内容 = %v", fake.calls)
	}
	if s.Draft != "" {
		t.Errorf("提交成功后草稿还在: %q", s.Draft)
	}
	if s.sig().composerExpanded.Peek() {
		t.Errorf("提交成功后写作行仍展开")
	}
	if !tt.HasText("今天记一句") {
		t.Errorf("提交后的条目没有出现在时间线；现有文本 %q", tt.Texts())
	}
}

func TestComposerSubmitFailureKeepsDraft(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t), fail: errors.New("boom")}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Type("别丢")
	tt.Key(ui.Cmd, ui.KeyEnter)

	if s.Draft != "别丢" {
		t.Errorf("失败后草稿 = %q", s.Draft)
	}
	if !s.sig().composerExpanded.Peek() {
		t.Errorf("失败后写作行收起了")
	}
	if !tt.HasText("无法保存") || !tt.HasText("重试") {
		t.Errorf("失败后没有内联错误与重试；现有文本 %q", tt.Texts())
	}

	fake.fail = nil
	if err := tt.Click("重试"); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 2 || fake.calls[1] != "别丢" {
		t.Fatalf("重试的提交内容 = %v", fake.calls)
	}
	if s.Draft != "" {
		t.Errorf("重试成功后草稿还在: %q", s.Draft)
	}
}

func TestComposerSubmittingDisablesRecord(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t), deferCapture: true}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Type("等一等")
	tt.Key(ui.Cmd, ui.KeyEnter)

	if !s.sig().composerSubmitting.Peek() || len(fake.calls) != 1 {
		t.Fatalf("提交中没有进入提交状态: submitting=%v calls=%v", s.sig().composerSubmitting.Peek(), fake.calls)
	}
	// 再按一次不能重复提交。
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(fake.calls) != 1 {
		t.Errorf("提交中又发起了一次: %v", fake.calls)
	}

	fake.done(ev(t, "captured", at(t), "等一等", nil, 0), nil)
	if s.sig().composerSubmitting.Peek() {
		t.Errorf("回调后仍在提交中")
	}
}

func TestComposerDraftAutoSave(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Type("写到一半")
	tt.Advance(600 * time.Millisecond)

	if len(fake.saves) == 0 {
		t.Fatalf("停顿后没有保存草稿")
	}
	if got := fake.saves[len(fake.saves)-1]; got != "写到一半" {
		t.Errorf("保存的草稿 = %q", got)
	}
	if s.sig().composerSaved != "写到一半" {
		t.Errorf("视图记录的已保存草稿 = %q", s.sig().composerSaved)
	}
}

func TestComposerRestoredDraft(t *testing.T) {
	s := &State{Draft: "上次没写完", Now: at(t), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if s.Draft != "上次没写完" {
		t.Errorf("恢复的草稿 = %q", s.Draft)
	}
	if !tt.HasText("草稿") {
		t.Errorf("收起态没有草稿标记；现有文本 %q", tt.Texts())
	}
	if s.sig().composerExpanded.Peek() {
		t.Errorf("恢复草稿不应自动展开")
	}
}

func TestComposerEscapeCollapses(t *testing.T) {
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Type("保留")
	tt.Key(0, ui.KeyEscape)

	if s.sig().composerExpanded.Peek() {
		t.Errorf("Esc 后写作行仍展开")
	}
	if s.Draft != "保留" {
		t.Errorf("Esc 后草稿 = %q", s.Draft)
	}
	if !tt.HasText("草稿") {
		t.Errorf("收起后没有草稿标记；现有文本 %q", tt.Texts())
	}
}

func TestComposerIMECompositionDoesNotSubmit(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	tt.Compose("ni", 2)
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(fake.calls) != 0 {
		t.Fatalf("输入法组合期间提交了: %v", fake.calls)
	}

	tt.Type("你好")
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(fake.calls) != 1 || fake.calls[0] != "你好" {
		t.Fatalf("组合结束后没有提交: %v", fake.calls)
	}
}

func TestComposerEmptyRecordDisabled(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	if err := tt.Click("记录"); err != nil {
		t.Fatal(err)
	}
	if len(fake.calls) != 0 {
		t.Errorf("空正文时仍提交了: %v", fake.calls)
	}
}

func TestComposerNarrowWindow(t *testing.T) {
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight}
	tt := ui.NewTester(s.View, 480, 600)
	defer assertCleanSignals(t, tt)

	if !tt.HasText("现在") || !tt.HasText("速记") {
		t.Fatalf("窄窗没有写作行；现有文本 %q", tt.Texts())
	}
	if tt.HasText("⌘↩") {
		t.Errorf("窄窗收起态应当隐藏 ⌘↩ 提示；现有文本 %q", tt.Texts())
	}
	tt.Key(ui.Cmd, ui.KeyN)
	r, ok := tt.Find("记录")
	if !ok {
		t.Fatalf("窄窗展开后没有记录按钮；现有文本 %q", tt.Texts())
	}
	if r.X+r.W > 480 {
		t.Errorf("记录按钮超出 480 宽窗口: %+v", r)
	}
}

func TestSubmitErrorMessages(t *testing.T) {
	zh := textFor(LangZh)
	en := textFor(LangEn)
	cases := []struct {
		err  error
		want string
	}{
		{&os.PathError{Op: "write", Path: "x", Err: syscall.ENOSPC}, zh.saveDiskFull},
		{&os.PathError{Op: "write", Path: "x", Err: fs.ErrPermission}, zh.saveReadOnly},
		{errors.New("boom"), zh.saveOther},
	}
	for _, tc := range cases {
		if got := zh.submitError(tc.err); got != tc.want {
			t.Errorf("zh submitError(%v) = %q", tc.err, got)
		}
	}
	if zh.saveDiskFull == en.saveDiskFull {
		t.Errorf("中英文错误文案相同: %q", zh.saveDiskFull)
	}
}
