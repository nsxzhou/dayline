package view

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

func imageAtt(id, entryID, name string) model.Attachment {
	return model.Attachment{
		ID: id, EntryID: entryID, Kind: model.KindImage,
		RelPath: "attachments/2026/11/" + name, OriginalName: name,
		MIME: "image/png", SizeBytes: 4096,
	}
}

func fileAtt(id, entryID, name string) model.Attachment {
	return model.Attachment{
		ID: id, EntryID: entryID, Kind: model.KindFile,
		RelPath: "attachments/2026/11/" + name, OriginalName: name,
		MIME: "application/pdf", SizeBytes: 1_300_000,
	}
}

func TestComposerAttachAndSubmitWithoutBody(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t), pick: []string{"/tmp/cat.png"}}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	tt.Key(ui.Cmd, ui.KeyN)
	if err := tt.Click("添加附件"); err != nil {
		t.Fatal(err)
	}
	if p := s.sig().composerPending.Peek(); len(p) != 1 || p[0].staged == nil {
		t.Fatalf("托盘 = %+v", p)
	}
	if !tt.HasText("移除附件 cat.png") {
		t.Errorf("托盘里没有移除按钮；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("记录"); err != nil {
		t.Fatalf("只有附件时记录按钮应当可用: %v", err)
	}
	if len(fake.calls) != 1 || fake.calls[0] != "" {
		t.Fatalf("提交调用 = %v", fake.calls)
	}
	if len(fake.capturedStaged) != 1 || len(fake.capturedStaged[0]) != 1 {
		t.Fatalf("提交附件 = %+v", fake.capturedStaged)
	}
	if p, exp := s.sig().composerPending.Peek(), s.sig().composerExpanded.Peek(); len(p) != 0 || exp {
		t.Errorf("提交后托盘 = %+v，expanded = %v", p, exp)
	}
}

func TestComposerRemovePendingAttachment(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t), pick: []string{"/tmp/cat.png"}}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Key(ui.Cmd, ui.KeyN)
	if err := tt.Click("添加附件"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("移除附件 cat.png"); err != nil {
		t.Fatal(err)
	}
	if p := s.sig().composerPending.Peek(); len(p) != 0 {
		t.Fatalf("移除后托盘 = %+v", p)
	}
	// 按钮已禁用；即使命中也不该提交，见下面的调用断言。
	_ = tt.Click("记录")
	if len(fake.calls) != 0 {
		t.Errorf("不该提交: %v", fake.calls)
	}
}

func TestComposerDropFilesExpands(t *testing.T) {
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	now, ok := tt.Find("现在")
	if !ok {
		t.Fatalf("找不到现在刻度；现有文本 %q", tt.Texts())
	}
	if !tt.DropFiles(ui.Point{X: now.X, Y: now.Y}, "/tmp/dragged.pdf") {
		t.Fatalf("写作行没有接住拖入的文件")
	}
	if p := s.sig().composerPending.Peek(); len(p) != 1 || p[0].staged == nil {
		t.Fatalf("拖入后托盘 = %+v", p)
	}
	if !s.sig().composerExpanded.Peek() {
		t.Errorf("拖入后速记行没有展开")
	}
	if len(fake.stageCalls) != 1 || fake.stageCalls[0][0] != "/tmp/dragged.pdf" {
		t.Errorf("暂存调用 = %v", fake.stageCalls)
	}
}

func TestEntryAttachmentImageAndFile(t *testing.T) {
	src := ev(t, "e1", at(t), "带附件的一条", nil, 0)
	src.Attachments = []model.Attachment{
		imageAtt("img1", "e1", "cat.png"),
		fileAtt("f1", "e1", "doc.pdf"),
	}
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	if _, ok := tt.Find("预览图片，cat.png"); !ok {
		t.Fatalf("没有图片按钮；现有文本 %q", tt.Texts())
	}
	if !tt.HasText("doc.pdf") || !tt.HasText("1.2 MB") {
		t.Errorf("文件行不完整；现有文本 %q", tt.Texts())
	}
	if tt.HasText("个附件") {
		t.Errorf("附件已经在正文下方，不该再统计数量")
	}
	if err := tt.Click("打开文件，doc.pdf"); err != nil {
		t.Fatal(err)
	}
	opened := tt.OpenedURLs()
	if len(opened) != 1 || !strings.HasSuffix(opened[0], "/tmp/doc.pdf") {
		t.Errorf("打开的文件 = %v", opened)
	}
}

func TestFileRowMissingIsNotClickable(t *testing.T) {
	src := ev(t, "e1", at(t), "文件丢了", nil, 0)
	src.Attachments = []model.Attachment{fileAtt("f1", "e1", "gone.pdf")}
	fake := &fakeActions{t: t, at: at(t), missing: map[string]bool{"f1": true}}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	if !tt.HasText("文件缺失") {
		t.Errorf("没有缺失状态；现有文本 %q", tt.Texts())
	}
	if _, ok := tt.Find("打开文件，gone.pdf"); ok {
		t.Errorf("缺失的文件不该可点")
	}
}

func TestImagePreviewNextAndClose(t *testing.T) {
	src := ev(t, "e1", at(t), "三张图", nil, 0)
	src.Attachments = []model.Attachment{
		imageAtt("i1", "e1", "a.png"),
		imageAtt("i2", "e1", "b.png"),
		imageAtt("i3", "e1", "c.png"),
	}
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	if err := tt.Click("预览图片，a.png"); err != nil {
		t.Fatal(err)
	}
	if !s.sig().previewOpen.Peek() || s.sig().previewIndex.Peek() != 0 {
		t.Fatalf("预览没有打开: open=%v index=%d", s.sig().previewOpen.Peek(), s.sig().previewIndex.Peek())
	}
	if !tt.HasText("1 / 3") {
		t.Errorf("没有计数器；现有文本 %q", tt.Texts())
	}
	if err := tt.Click("下一张图片"); err != nil {
		t.Fatal(err)
	}
	if !s.sig().previewOpen.Peek() || s.sig().previewIndex.Peek() != 1 {
		t.Fatalf("下一张后: open=%v index=%d", s.sig().previewOpen.Peek(), s.sig().previewIndex.Peek())
	}
	if !tt.HasText("2 / 3") {
		t.Errorf("计数器没变；现有文本 %q", tt.Texts())
	}
	tt.Key(0, ui.KeyRight)
	if !s.sig().previewOpen.Peek() || s.sig().previewIndex.Peek() != 2 {
		t.Errorf("方向键右键未翻页: open=%v index=%d", s.sig().previewOpen.Peek(), s.sig().previewIndex.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	if !s.sig().previewOpen.Peek() || s.sig().previewIndex.Peek() != 1 {
		t.Errorf("方向键左键未翻页: open=%v index=%d", s.sig().previewOpen.Peek(), s.sig().previewIndex.Peek())
	}
	if err := tt.Click("关闭预览"); err != nil {
		t.Fatal(err)
	}
	if s.sig().previewOpen.Peek() {
		t.Errorf("关闭后预览仍在")
	}
}

func TestEditorAttachmentRemoveAndAdd(t *testing.T) {
	src := ev(t, "e1", at(t), "编辑附件", nil, 0)
	src.Attachments = []model.Attachment{imageAtt("img1", "e1", "cat.png")}
	fake := &fakeActions{t: t, at: at(t), pick: []string{"/tmp/new.png"}}
	fake.onEdit = func(id, body string, tags []string, done func(app.EntryView, error)) {
		done(editUpdated(t, src, body), nil)
	}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)

	if err := tt.Click("编辑附件"); err != nil {
		t.Fatal(err)
	}
	if s.sig().editingID.Peek() == "" {
		t.Fatalf("单击正文应直接进入编辑态")
	}
	if err := tt.Click("移除附件 cat.png"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("添加附件（编辑）"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyEnter)

	if len(fake.edits) != 1 {
		t.Fatalf("编辑调用 = %+v", fake.edits)
	}
	call := fake.edits[0]
	if len(call.remove) != 1 || call.remove[0] != "img1" {
		t.Errorf("移除 = %v", call.remove)
	}
	if len(call.add) != 1 || call.add[0].OriginalName != "new.png" {
		t.Errorf("新增 = %+v", call.add)
	}
}

func TestUnsupportedImageShowsFileCard(t *testing.T) {
	att := fileAtt("h1", "e1", "photo.heic")
	att.MIME = "image/heic"
	src := ev(t, "e1", at(t), "HEIC 降级", nil, 0)
	src.Attachments = []model.Attachment{att}
	fake := &fakeActions{t: t, at: at(t)}
	s := &State{Entries: []app.EntryView{src}, Now: at(t), Lang: LangZh, Theme: ThemeLight, Actions: fake}
	tt := ui.NewTester(s.View, 760, 820)
	defer assertCleanSignals(t, tt)
	tt.Frame()

	if _, ok := tt.Find("预览图片，photo.heic"); ok {
		t.Errorf("HEIC 不该走图片预览")
	}
	if _, ok := tt.Find("打开文件，photo.heic"); !ok {
		t.Errorf("HEIC 应当是文件行；现有文本 %q", tt.Texts())
	}
}

func TestSizeLabel(t *testing.T) {
	cases := map[int64]string{
		12: "12 B", 2048: "2 KB", 5 * 1024 * 1024: "5.0 MB", 3 << 30: "3.0 GB",
	}
	for n, want := range cases {
		if got := sizeLabel(n); got != want {
			t.Errorf("sizeLabel(%d) = %q，want %q", n, got, want)
		}
	}
}
