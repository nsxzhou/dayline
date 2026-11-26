package app

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhouzirui/dayline/internal/library"
	"github.com/zhouzirui/dayline/internal/model"
	"github.com/zhouzirui/dayline/internal/store"
)

var shanghai = time.FixedZone("UTC+8", 8*3600)

type fixture struct {
	app *App
	st  *store.Store
	lib *library.Library
	now time.Time
}

func newFixture(t *testing.T, opts Options) *fixture {
	t.Helper()
	ctx := context.Background()
	lib, err := library.Open(filepath.Join(t.TempDir(), "Dayline"))
	if err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(ctx, lib.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })

	f := &fixture{st: st, lib: lib, now: time.Date(2026, 11, 26, 9, 0, 0, 0, shanghai)}
	if opts.Now == nil {
		opts.Now = func() time.Time { return f.now }
	}
	f.app = New(st, lib, opts)
	return f
}

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 64, A: 255})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCapture(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	if err := f.app.SaveDraft(ctx, "还没写完"); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "shot.png")
	writePNG(t, src, 20, 10)

	got, err := f.app.Capture(ctx, CaptureCmd{
		Body:  "今天记一句",
		Tags:  []string{"Work/项目A"},
		Files: []string{src},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Entry.Body != "今天记一句" || got.Entry.Day != "2026-11-26" {
		t.Errorf("entry = %+v", got.Entry)
	}
	if len(got.Tags) != 1 || got.Tags[0].Key != "work/项目a" {
		t.Errorf("tags = %+v", got.Tags)
	}
	if len(got.Attachments) != 1 || got.Attachments[0].Kind != model.KindImage {
		t.Fatalf("attachments = %+v", got.Attachments)
	}
	full, err := f.lib.Resolve(got.Attachments[0].RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(full); err != nil {
		t.Errorf("附件没有落盘: %v", err)
	}
	if body, _ := f.app.Draft(ctx); body != "" {
		t.Errorf("提交后草稿还在: %q", body)
	}
}

func TestCaptureRejectsEmptyAndBadTags(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	if _, err := f.app.Capture(ctx, CaptureCmd{Body: "   "}); !errors.Is(err, ErrEmpty) {
		t.Errorf("空内容应当返回 ErrEmpty，得到 %v", err)
	}
	if _, err := f.app.Capture(ctx, CaptureCmd{Body: "x", Tags: []string{"//"}}); !errors.Is(err, model.ErrInvalid) {
		t.Errorf("非法标签应当被拒，得到 %v", err)
	}
	if n, _ := f.st.Days(ctx); len(n) != 0 {
		t.Errorf("被拒的提交写入了 %d 天", len(n))
	}
}

func TestCaptureMissingFileKeepsDraft(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	if err := f.app.SaveDraft(ctx, "草稿"); err != nil {
		t.Fatal(err)
	}
	_, err := f.app.Capture(ctx, CaptureCmd{
		Body:  "x",
		Files: []string{filepath.Join(t.TempDir(), "nope.png")},
	})
	if err == nil {
		t.Fatal("缺失文件没有被拒")
	}
	if body, _ := f.app.Draft(ctx); body != "草稿" {
		t.Errorf("失败后草稿被改了: %q", body)
	}
	if days, _ := f.st.Days(ctx); len(days) != 0 {
		t.Errorf("失败后仍写入了记录")
	}
}

func TestCaptureAsyncPostsToUIThread(t *testing.T) {
	posted := make(chan func(), 1)
	f := newFixture(t, Options{Post: func(fn func()) { posted <- fn }})
	ctx := context.Background()

	var got EntryView
	var gotErr error
	f.app.CaptureAsync(ctx, CaptureCmd{Body: "异步"}, func(v EntryView, err error) {
		got, gotErr = v, err
	})
	f.app.Wait()
	select {
	case fn := <-posted:
		if got.Entry.ID != "" {
			t.Fatal("回调在 Post 之前就执行了")
		}
		fn()
	default:
		t.Fatal("结果没有回到 UI 线程")
	}
	if gotErr != nil || got.Entry.Body != "异步" {
		t.Fatalf("结果 = %+v (%v)", got, gotErr)
	}
}

func TestEdit(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "a.png")
	writePNG(t, src, 8, 8)
	made, err := f.app.Capture(ctx, CaptureCmd{Body: "初稿", Tags: []string{"old"}, Files: []string{src}})
	if err != nil {
		t.Fatal(err)
	}

	f.now = f.now.Add(2 * time.Hour)
	next := filepath.Join(t.TempDir(), "b.png")
	writePNG(t, next, 8, 8)
	edited, err := f.app.Edit(ctx, EditCmd{
		ID:                made.Entry.ID,
		Body:              "改过",
		Tags:              []string{"new"},
		AddFiles:          []string{next},
		RemoveAttachments: []string{made.Attachments[0].ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if edited.Entry.Body != "改过" || !edited.Entry.CreatedAt.Equal(made.Entry.CreatedAt) {
		t.Errorf("entry = %+v", edited.Entry)
	}
	if len(edited.Tags) != 1 || edited.Tags[0].Key != "new" {
		t.Errorf("tags = %+v", edited.Tags)
	}
	if len(edited.Attachments) != 1 || edited.Attachments[0].ID == made.Attachments[0].ID {
		t.Errorf("attachments = %+v", edited.Attachments)
	}
}

func TestCopyDuplicatesFiles(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "shot.png")
	writePNG(t, src, 6, 6)
	made, err := f.app.Capture(ctx, CaptureCmd{Body: "原文", Tags: []string{"t"}, Files: []string{src}})
	if err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(time.Hour)
	copied, err := f.app.Copy(ctx, made.Entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	if copied.Entry.ID == made.Entry.ID || copied.Entry.Body != "原文" {
		t.Errorf("entry = %+v", copied.Entry)
	}
	if len(copied.Tags) != 1 || copied.Tags[0].Key != "t" {
		t.Errorf("tags = %+v", copied.Tags)
	}
	if len(copied.Attachments) != 1 {
		t.Fatalf("attachments = %+v", copied.Attachments)
	}
	if copied.Attachments[0].RelPath == made.Attachments[0].RelPath {
		t.Error("复制记录复用了同一个附件文件")
	}
	a, _ := f.lib.Resolve(made.Attachments[0].RelPath)
	b, _ := f.lib.Resolve(copied.Attachments[0].RelPath)
	ab, errA := os.ReadFile(a)
	bb, errB := os.ReadFile(b)
	if errA != nil || errB != nil || string(ab) != string(bb) {
		t.Error("复制出的附件内容不同")
	}

	// 原文件缺失时跳过附件，不阻断复制。
	if err := os.Remove(a); err != nil {
		t.Fatal(err)
	}
	skipped, err := f.app.Copy(ctx, made.Entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(skipped.Attachments) != 0 || len(skipped.Skipped) != 1 {
		t.Errorf("缺失附件时 attachments=%d skipped=%v", len(skipped.Attachments), skipped.Skipped)
	}
}

func TestDeleteRestore(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	made, err := f.app.Capture(ctx, CaptureCmd{Body: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.app.Delete(ctx, made.Entry.ID); err != nil {
		t.Fatal(err)
	}
	e, err := f.st.Entry(ctx, made.Entry.ID)
	if err != nil || e.Alive() {
		t.Fatalf("删除后 entry = %+v (%v)", e, err)
	}
	if err := f.app.Restore(ctx, made.Entry.ID); err != nil {
		t.Fatal(err)
	}
	e, _ = f.st.Entry(ctx, made.Entry.ID)
	if !e.Alive() {
		t.Error("恢复失败")
	}
}

func TestDraftRoundTrip(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	if err := f.app.SaveDraft(ctx, "写到一半"); err != nil {
		t.Fatal(err)
	}
	if body, _ := f.app.Draft(ctx); body != "写到一半" {
		t.Errorf("draft = %q", body)
	}
	if err := f.app.SaveDraft(ctx, " \n "); err != nil {
		t.Fatal(err)
	}
	if body, _ := f.app.Draft(ctx); body != "" {
		t.Errorf("空白草稿没有清掉: %q", body)
	}
}

func TestExport(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()

	src := filepath.Join(t.TempDir(), "shot.png")
	writePNG(t, src, 12, 8)
	f.now = time.Date(2026, 11, 20, 8, 15, 0, 0, shanghai)
	if _, err := f.app.Capture(ctx, CaptureCmd{
		Body:  "早餐",
		Tags:  []string{"health"},
		Files: []string{src},
	}); err != nil {
		t.Fatal(err)
	}

	f.now = time.Date(2026, 11, 20, 9, 40, 0, 0, shanghai)
	if _, err := f.app.Capture(ctx, CaptureCmd{
		Body: "把渲染层接完了",
		Tags: []string{"dayline", "progress"},
	}); err != nil {
		t.Fatal(err)
	}

	f.now = time.Date(2026, 11, 21, 21, 2, 0, 0, shanghai)
	missing := model.Attachment{
		ID: "missing-1", Kind: model.KindFile,
		RelPath: "attachments/2026/11/missing_设计稿.pdf", OriginalName: "设计稿.pdf",
		MIME: "application/pdf", SizeBytes: 10, CreatedAt: f.now.UTC(),
	}
	fileSrc := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(fileSrc, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	empty, err := f.app.Capture(ctx, CaptureCmd{Files: []string{fileSrc}})
	if err != nil {
		t.Fatal(err)
	}
	// 再加一个指向不存在文件的附件行。
	withMissing, err := f.st.Entry(ctx, empty.Entry.ID)
	if err != nil {
		t.Fatal(err)
	}
	missing.EntryID = empty.Entry.ID
	if err := f.st.UpdateEntry(ctx, withMissing, nil, []model.Attachment{missing}, nil); err != nil {
		t.Fatal(err)
	}

	deleted, err := f.app.Capture(ctx, CaptureCmd{Body: "要删掉的"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.app.Delete(ctx, deleted.Entry.ID); err != nil {
		t.Fatal(err)
	}

	parent := t.TempDir()
	res, err := f.app.Export(ctx, parent)
	if err != nil {
		t.Fatal(err)
	}
	if res.Days != 2 || res.Entries != 3 || res.Missing != 1 || res.Attachments != 2 {
		t.Errorf("统计 = %+v", res)
	}

	read := func(rel string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(res.Dir, rel))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		return string(b)
	}
	day1 := read("2026/2026-11-20.md")
	if !strings.Contains(day1, "day: 2026-11-20") || !strings.Contains(day1, "entries: 2") {
		t.Errorf("frontmatter 不对:\n%s", day1)
	}
	if strings.Index(day1, "## 08:15") > strings.Index(day1, "## 09:40") {
		t.Error("同一天内没有按时间正序")
	}
	if !strings.Contains(day1, "Tags: #health") || !strings.Contains(day1, "Tags: #dayline #progress") {
		t.Errorf("标签行不对:\n%s", day1)
	}
	if !strings.Contains(day1, "![shot.png](attachments/11/") {
		t.Errorf("图片链接不对:\n%s", day1)
	}
	day2 := read("2026/2026-11-21.md")
	if !strings.Contains(day2, "[notes.txt](attachments/11/") {
		t.Errorf("文件链接不对:\n%s", day2)
	}
	if !strings.Contains(day2, "> ⚠️ 附件缺失：设计稿.pdf") {
		t.Errorf("缺失附件没有警告:\n%s", day2)
	}
	if strings.Contains(day1+day2, "要删掉的") {
		t.Error("回收站里的记录被导出了")
	}
	if _, err := os.Stat(filepath.Join(res.Dir, "2026", "attachments", "11")); err != nil {
		t.Errorf("附件目录不存在: %v", err)
	}

	first := snapshot(t, res.Dir)
	if _, err := f.app.Export(ctx, parent); err != nil {
		t.Fatal(err)
	}
	second := snapshot(t, res.Dir)
	if len(first) != len(second) {
		t.Fatalf("两次导出的文件数不同: %d vs %d", len(first), len(second))
	}
	for name, content := range first {
		if second[name] != content {
			t.Errorf("%s 两次导出的内容不同", name)
		}
	}
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		out[rel] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSaveDraftAsync(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()

	done := make(chan error, 1)
	f.app.SaveDraftAsync(ctx, "半句", nil, func(err error) { done <- err })
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	f.app.Wait()
	if body, _ := f.app.Draft(ctx); body != "半句" {
		t.Errorf("草稿 = %q", body)
	}
}

func TestSaveDraftAsyncLatestWins(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()

	for i := 0; i < 20; i++ {
		f.app.SaveDraftAsync(ctx, fmt.Sprintf("v%d", i), nil, nil)
	}
	f.app.Wait()
	if body, _ := f.app.Draft(ctx); body != "v19" {
		t.Errorf("乱序保存后草稿 = %q，想要 v19", body)
	}
}

func TestToggleTask(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()

	e, err := model.NewEntry("e1", f.now, "- [ ] one\n- [x] two\nplain")
	if err != nil {
		t.Fatal(err)
	}
	key, err := model.NormalizeTag("work")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.st.CreateEntry(ctx, e, []model.TagKey{key}, nil); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(time.Minute)

	got, err := f.app.ToggleTask(ctx, "e1", 1, true)
	if err != nil {
		t.Fatal(err)
	}
	if want := "- [x] one\n- [x] two\nplain"; got.Entry.Body != want {
		t.Errorf("body = %q, want %q", got.Entry.Body, want)
	}
	if len(got.Tags) != 1 || got.Tags[0].Key != "work" {
		t.Errorf("勾选后标签 = %+v", got.Tags)
	}
	if !got.Entry.UpdatedAt.After(e.CreatedAt) {
		t.Errorf("updated_at 没有推进: %v", got.Entry.UpdatedAt)
	}

	got, err = f.app.ToggleTask(ctx, "e1", 2, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := "- [x] one\n- [ ] two\nplain"; got.Entry.Body != want {
		t.Errorf("body = %q, want %q", got.Entry.Body, want)
	}

	upper, err := model.NewEntry("e2", f.now, "- [X] upper")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.st.CreateEntry(ctx, upper, nil, nil); err != nil {
		t.Fatal(err)
	}
	got, err = f.app.ToggleTask(ctx, "e2", 1, false)
	if err != nil {
		t.Fatal(err)
	}
	if want := "- [ ] upper"; got.Entry.Body != want {
		t.Errorf("大写 X 没有取消: %q", got.Entry.Body)
	}

	if _, err := f.app.ToggleTask(ctx, "e1", 3, true); !errors.Is(err, model.ErrInvalid) {
		t.Errorf("非任务行应当被拒，得到 %v", err)
	}
	if _, err := f.app.ToggleTask(ctx, "e1", 99, true); !errors.Is(err, model.ErrInvalid) {
		t.Errorf("越界行应当被拒，得到 %v", err)
	}
}

func TestDeleteRestoreAsync(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	e, err := model.NewEntry("e1", f.now, "会被删除")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.st.CreateEntry(ctx, e, nil, nil); err != nil {
		t.Fatal(err)
	}

	deleted := make(chan error, 1)
	f.app.DeleteAsync(ctx, "e1", func(err error) { deleted <- err })
	if err := <-deleted; err != nil {
		t.Fatal(err)
	}
	f.app.Wait()
	got, err := f.app.Store().Entry(ctx, "e1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Alive() {
		t.Errorf("DeleteAsync 后条目仍然存活")
	}

	restored := make(chan error, 1)
	f.app.RestoreAsync(ctx, "e1", func(err error) { restored <- err })
	if err := <-restored; err != nil {
		t.Fatal(err)
	}
	f.app.Wait()
	got, err = f.app.Store().Entry(ctx, "e1")
	if err != nil {
		t.Fatal(err)
	}
	if !got.Alive() {
		t.Errorf("RestoreAsync 后条目仍在回收站")
	}
}

func TestTimelinePaging(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	day := model.DayOf(f.now)
	for i, id := range []string{"e1", "e2", "e3", "e4", "e5"} {
		e, err := model.NewEntry(id, f.now.Add(-time.Duration(i)*time.Hour), id)
		if err != nil {
			t.Fatal(err)
		}
		if err := f.st.CreateEntry(ctx, e, nil, nil); err != nil {
			t.Fatal(err)
		}
	}

	var got []string
	page, err := f.app.Timeline(ctx, day, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	for {
		for _, e := range page.Entries {
			got = append(got, e.Entry.ID)
		}
		if page.Next == nil {
			break
		}
		page, err = f.app.TimelineAfter(ctx, *page.Next, 2)
		if err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"e1", "e2", "e3", "e4", "e5"}
	if len(got) != len(want) {
		t.Fatalf("翻页结果 = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("翻页结果 = %v，想要 %v", got, want)
		}
	}
}

func TestDraftWithTagsAndTagList(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()

	if err := f.app.SaveDraftWithTags(ctx, "正文", []string{"Work", "life"}); err != nil {
		t.Fatal(err)
	}
	d, err := f.app.DraftState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if d.Body != "正文" || len(d.Tags) != 2 || d.Tags[0] != "Work" || d.Tags[1] != "life" {
		t.Errorf("草稿 = %+v", d)
	}

	if _, err := f.app.Capture(ctx, CaptureCmd{Body: "带标签", Tags: []string{"Work/项目A"}}); err != nil {
		t.Fatal(err)
	}
	tags, err := f.app.Tags(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 || tags[0].Key != "work/项目a" || tags[0].Name != "Work/项目A" {
		t.Errorf("标签列表 = %+v", tags)
	}
}

func TestStageAndCaptureOnlyAttachments(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "only.png")
	writePNG(t, src, 12, 8)

	staged, err := f.app.Stage(ctx, []string{src})
	if err != nil {
		t.Fatal(err)
	}
	if len(staged) != 1 || staged[0].ID == "" || staged[0].Kind != model.KindImage {
		t.Fatalf("暂存 = %+v", staged)
	}
	full, err := f.lib.Resolve(staged[0].RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(full); err != nil {
		t.Errorf("暂存文件不在库里: %v", err)
	}

	got, err := f.app.Capture(ctx, CaptureCmd{Staged: staged})
	if err != nil {
		t.Fatal(err)
	}
	if got.Entry.Body != "" {
		t.Errorf("正文 = %q", got.Entry.Body)
	}
	if len(got.Attachments) != 1 || got.Attachments[0].ID != staged[0].ID {
		t.Errorf("附件 = %+v", got.Attachments)
	}
}

func TestEditAddAndRemoveStaged(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	first := filepath.Join(t.TempDir(), "a.png")
	writePNG(t, first, 8, 8)
	made, err := f.app.Capture(ctx, CaptureCmd{Body: "有正文", Files: []string{first}})
	if err != nil {
		t.Fatal(err)
	}

	second := filepath.Join(t.TempDir(), "b.pdf")
	if err := os.WriteFile(second, []byte("pdf"), 0o644); err != nil {
		t.Fatal(err)
	}
	staged, err := f.app.Stage(ctx, []string{second})
	if err != nil {
		t.Fatal(err)
	}
	edited, err := f.app.Edit(ctx, EditCmd{
		ID: made.Entry.ID, Body: "有正文", AddStaged: staged,
		RemoveAttachments: []string{made.Attachments[0].ID},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(edited.Attachments) != 1 || edited.Attachments[0].ID != staged[0].ID {
		t.Fatalf("编辑后附件 = %+v", edited.Attachments)
	}
	if edited.Attachments[0].Kind != model.KindFile {
		t.Errorf("PDF 应当是文件，得到 %q", edited.Attachments[0].Kind)
	}
}

func TestThumbMissingAndCorrupt(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "shot.png")
	writePNG(t, src, 20, 10)
	made, err := f.app.Capture(ctx, CaptureCmd{Body: "图", Files: []string{src}})
	if err != nil {
		t.Fatal(err)
	}
	att := made.Attachments[0]

	var ok ThumbResult
	f.app.ThumbAsync(ctx, att, 128, func(r ThumbResult) { ok = r })
	f.app.Wait()
	if ok.Missing || ok.Failed || len(ok.Data) == 0 {
		t.Fatalf("缩略图 = %+v", ok)
	}

	// 同一个尺寸再取一次：缓存存在，但原图已经删掉，仍必须报缺失。
	full, err := f.lib.Resolve(att.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	var missing ThumbResult
	f.app.ThumbAsync(ctx, att, 128, func(r ThumbResult) { missing = r })
	f.app.Wait()
	if !missing.Missing {
		t.Errorf("原图缺失时 = %+v", missing)
	}

	bad := filepath.Join(t.TempDir(), "bad.png")
	if err := os.WriteFile(bad, []byte("not a png"), 0o644); err != nil {
		t.Fatal(err)
	}
	badStaged, err := f.app.Stage(ctx, []string{bad})
	if err != nil {
		t.Fatal(err)
	}
	var failed ThumbResult
	f.app.ThumbAsync(ctx, badStaged[0].attachment("e-x"), 128, func(r ThumbResult) { failed = r })
	f.app.Wait()
	if !failed.Failed {
		t.Errorf("坏图应当 Failed，得到 %+v", failed)
	}
}

func TestAttachmentExists(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "exists.txt")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	staged, err := f.app.Stage(ctx, []string{src})
	if err != nil {
		t.Fatal(err)
	}
	att := staged[0].attachment("e1")

	var exists bool
	f.app.AttachmentExistsAsync(ctx, att, func(v bool) { exists = v })
	f.app.Wait()
	if !exists {
		t.Fatal("文件明明在，Exists 说不在")
	}

	full, err := f.lib.Resolve(att.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	f.app.AttachmentExistsAsync(ctx, att, func(v bool) { exists = v })
	f.app.Wait()
	if exists {
		t.Error("文件删掉后 Exists 仍说在")
	}
	if p, err := f.app.AttachmentPath(att); err != nil || p != full {
		t.Errorf("AttachmentPath = %q, %v", p, err)
	}
}

func TestSearchAndTagUsages(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	if _, err := f.app.Capture(ctx, CaptureCmd{Body: "把评审意见整理成三条", Tags: []string{"work"}}); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(time.Minute)
	if _, err := f.app.Capture(ctx, CaptureCmd{Body: "项目会议", Tags: []string{"Work/项目A"}}); err != nil {
		t.Fatal(err)
	}

	page, err := f.app.Search(ctx, "评审", "", nil, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Entries) != 1 || page.Total != 1 {
		t.Fatalf("搜索 = %+v", page)
	}
	if len(page.Entries[0].Tags) != 1 || page.Entries[0].Tags[0].Key != "work" {
		t.Errorf("搜索结果没有带标签: %+v", page.Entries[0].Tags)
	}

	page, err = f.app.Search(ctx, "", "work", nil, 100)
	if err != nil {
		t.Fatal(err)
	}
	if page.Total != 2 {
		t.Errorf("父标签结果 = %d，想要 2", page.Total)
	}

	usages, err := f.app.TagUsages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(usages) != 2 {
		t.Fatalf("标签使用 = %+v", usages)
	}

	first, err := f.app.Timeline(ctx, model.DayOf(f.now), nil, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Entries) != 2 {
		t.Errorf("首屏 = %d 条", len(first.Entries))
	}
}

func TestTrashAndPurge(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	first, err := f.app.Capture(ctx, CaptureCmd{Body: "要删的", Tags: []string{"work"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.app.Delete(ctx, first.Entry.ID); err != nil {
		t.Fatal(err)
	}
	trash, err := f.app.Trash(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(trash) != 1 || len(trash[0].Tags) != 1 || trash[0].Tags[0].Key != "work" {
		t.Fatalf("回收站 = %+v", trash)
	}

	if err := f.app.Purge(ctx, first.Entry.ID); err != nil {
		t.Fatal(err)
	}
	trash, err = f.app.Trash(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(trash) != 0 {
		t.Errorf("彻底删除后回收站 = %+v", trash)
	}

	f.now = f.now.Add(time.Hour)
	kept, err := f.app.Capture(ctx, CaptureCmd{Body: "保留的"})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.app.Delete(ctx, kept.Entry.ID); err != nil {
		t.Fatal(err)
	}
	n, err := f.app.PurgeOld(ctx, f.now.Add(-30*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Errorf("刚删的记录不该被清理: %d", n)
	}
	if trash, _ := f.app.Trash(ctx); len(trash) != 1 {
		t.Errorf("保留的条目没了: %+v", trash)
	}
}

func TestCopyLibraryTo(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "pic.png")
	writePNG(t, src, 10, 8)
	if _, err := f.app.Capture(ctx, CaptureCmd{Body: "要复制过去", Files: []string{src}}); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "newlib")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	var copied int64
	if err := f.app.CopyLibraryTo(ctx, target, func(c, n int64) { copied = c }); err != nil {
		t.Fatal(err)
	}
	if copied == 0 {
		t.Errorf("没有进度")
	}
	if err := ValidateLibrary(ctx, target); err != nil {
		t.Errorf("副本校验失败: %v", err)
	}
	attDir := filepath.Join(target, "attachments")
	var files int
	_ = filepath.WalkDir(attDir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files++
		}
		return nil
	})
	if files != 1 {
		t.Errorf("附件复制了 %d 个", files)
	}

	if err := f.app.CopyLibraryTo(ctx, "/Users/me/Library/Mobile Documents/x", nil); !errors.Is(err, ErrUnsafeLocation) {
		t.Errorf("iCloud 路径应当被拒，得到 %v", err)
	}
	notEmpty := t.TempDir()
	if err := os.WriteFile(filepath.Join(notEmpty, "x.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := f.app.CopyLibraryTo(ctx, notEmpty, nil); !errors.Is(err, ErrTargetNotEmpty) {
		t.Errorf("非空目录应当被拒，得到 %v", err)
	}
}

func TestExportProgressAndCancel(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	if _, err := f.app.Capture(ctx, CaptureCmd{Body: "导出进度"}); err != nil {
		t.Fatal(err)
	}
	parent := t.TempDir()
	var steps []int
	res, err := f.app.ExportWith(ctx, parent, func(done, total int) {
		if done == 0 || done == total {
			steps = append(steps, done)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) < 2 || steps[0] != 0 || steps[len(steps)-1] != res.Days {
		t.Errorf("进度 = %v，天数 = %d", steps, res.Days)
	}

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	parent2 := t.TempDir()
	if _, err := f.app.ExportWith(canceled, parent2, nil); !errors.Is(err, context.Canceled) {
		t.Errorf("取消后 = %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent2, "Dayline Export")); !os.IsNotExist(err) {
		t.Errorf("取消后留下了导出目录")
	}
}
