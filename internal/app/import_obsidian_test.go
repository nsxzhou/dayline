package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestImportObsidianTimeline(t *testing.T) {
	f := newFixture(t, Options{})
	ctx := context.Background()

	dir := t.TempDir()
	julDir := filepath.Join(dir, "2026", "07")
	sepDir := filepath.Join(dir, "2026", "09")
	if err := os.MkdirAll(julDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(sepDir, 0o755); err != nil {
		t.Fatal(err)
	}

	jul := `---
type: timeline-day
date: 2026-07-21
---

## 12:53 ^tl-20260721-125335-5a3b

<!-- timeline-entry
{
  "schemaVersion": 1,
  "id": "tl-20260721-125335-5a3b",
  "date": "2026-07-21",
  "time": "12:53",
  "createdAt": "2026-07-21T12:53:35.000Z",
  "updatedAt": "2026-08-26T03:50:21.205Z",
  "tags": []
}
-->

- 实现AI招聘项目，用NotebookLM协助阅读

`
	sep := `---
type: timeline-day
date: 2026-09-10
---

## 15:21 ^tl-20260910-152133-98b9

<!-- timeline-entry
{
  "schemaVersion": 1,
  "id": "tl-20260910-152133-98b9",
  "date": "2026-09-10",
  "time": "15:21",
  "createdAt": "2026-09-10T07:21:33.762Z",
  "updatedAt": "2026-09-10T07:21:33.762Z",
  "tags": ["work"]
}
-->

换房念想直接断绝。。。。。。。😓
`

	if err := os.WriteFile(filepath.Join(julDir, "2026-07-21.md"), []byte(jul), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sepDir, "2026-09-10.md"), []byte(sep), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := f.app.ImportObsidianTimeline(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if res.Files != 2 || res.Imported != 2 || res.Skipped != 0 {
		t.Fatalf("res = %+v", res)
	}

	eJul, err := f.st.Entry(ctx, "tl-20260721-125335-5a3b")
	if err != nil {
		t.Fatal(err)
	}
	if got := eJul.CreatedAt.In(shanghai).Format("2006-01-02 15:04"); got != "2026-07-21 12:53" {
		t.Errorf("7月时间校准失败: %s", got)
	}
	if want := "- 实现 AI 招聘项目，用 NotebookLM 协助阅读"; eJul.Body != want {
		t.Errorf("body = %q, want %q", eJul.Body, want)
	}

	eSep, err := f.st.Entry(ctx, "tl-20260910-152133-98b9")
	if err != nil {
		t.Fatal(err)
	}
	if got := eSep.CreatedAt.In(shanghai).Format("2006-01-02 15:04:05"); got != "2026-09-10 15:21:33" {
		t.Errorf("9月精确秒数丢失: %s", got)
	}
	if want := "换房念想直接断绝……😓"; eSep.Body != want {
		t.Errorf("body = %q, want %q", eSep.Body, want)
	}

	// 幂等重复导入：正文未变应全部跳过
	res2, err := f.app.ImportObsidianTimeline(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	if res2.Imported != 0 || res2.Updated != 0 || res2.Skipped != 2 {
		t.Fatalf("重复导入应全部跳过: %+v", res2)
	}
	if days, _ := f.st.Days(ctx); len(days) != 2 || days[0] != "2026-07-21" || days[1] != "2026-09-10" {
		t.Errorf("days = %v", days)
	}
	_ = time.UTC
}
