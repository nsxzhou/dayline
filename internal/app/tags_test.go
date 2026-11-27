package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestAppTagManagementAndUnexportedDays(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()

	ev1, err := f.app.Capture(ctx, CaptureCmd{Body: "第一天", Tags: []string{"Work", "Work/Sub"}})
	if err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(24 * time.Hour)
	if _, err := f.app.Capture(ctx, CaptureCmd{Body: "第二天", Tags: []string{"Other"}}); err != nil {
		t.Fatal(err)
	}

	// 从未导出过返回 0（界面按"从未导出"显示）。
	if n, err := f.app.UnexportedDays(ctx, time.Time{}); err != nil || n != 0 {
		t.Fatalf("从未导出期望 0，得到 %d, %v", n, err)
	}
	// 上次导出在第一天之后，第二天未导出。
	if n, err := f.app.UnexportedDays(ctx, ev1.Entry.CreatedAt.Add(time.Minute)); err != nil || n != 1 {
		t.Fatalf("未导出天数 = %d, %v", n, err)
	}

	overviews, err := f.app.AllTagUsages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(overviews) != 3 {
		t.Fatalf("标签数 = %d", len(overviews))
	}

	var workID, otherID int64
	for _, o := range overviews {
		if o.Tag.Key == "work" {
			workID = o.Tag.ID
		}
		if o.Tag.Key == "other" {
			otherID = o.Tag.ID
		}
	}
	prev, err := f.app.PreviewRenameTag(ctx, workID, "Other")
	if err != nil || !prev.WillMerge {
		t.Fatalf("预览合并 = %+v, %v", prev, err)
	}
	res, err := f.app.RenameTag(ctx, workID, "Company")
	if err != nil {
		t.Fatal(err)
	}
	if res.Merged || len(res.Mappings) != 2 {
		t.Fatalf("重命名结果 = %+v", res)
	}

	if _, err := f.app.MergeTag(ctx, otherID, workID); err != nil {
		t.Fatal(err)
	}
	if err := f.app.DeleteTag(ctx, workID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.st.Entry(ctx, ev1.Entry.ID); err != nil {
		t.Fatalf("删标签不应删记录: %v", err)
	}
}

func TestAppThumbSync(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()
	src := filepath.Join(t.TempDir(), "pic.png")
	writePNG(t, src, 40, 20)
	ev, err := f.app.Capture(ctx, CaptureCmd{Body: "图", Files: []string{src}})
	if err != nil {
		t.Fatal(err)
	}
	r := f.app.Thumb(ev.Attachments[0], 128)
	if r.Missing || r.Failed || len(r.Data) == 0 {
		t.Fatalf("Thumb 返回异常: %+v", r)
	}
}
