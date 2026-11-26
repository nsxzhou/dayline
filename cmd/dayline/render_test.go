package main

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// S0.4：落盘 → 单语句批写库 → 读回 → 渲染。顺带产出两张对照图。
func TestS0Flow(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()

	lib, err := openS0Lib(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	defer lib.db.Close()

	icon := filepath.Join("..", "..", "resources", "icon.png")
	if err := lib.seed(ctx, icon); err != nil {
		t.Fatal(err)
	}
	// 重复 seed 不产生第二条记录。
	if err := lib.seed(ctx, icon); err != nil {
		t.Fatal(err)
	}
	if n, err := lib.count(ctx); err != nil || n != 1 {
		t.Fatalf("entries = %d (%v), want 1", n, err)
	}

	e, err := lib.latest(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if e.Body == "" {
		t.Fatal("正文为空")
	}
	if len(e.Tags) != 2 {
		t.Fatalf("tags = %v, want 2", e.Tags)
	}
	if e.Attachments != 1 {
		t.Fatalf("attachments = %d, want 1", e.Attachments)
	}

	rows, err := lib.db.Query(ctx, `SELECT rel_path, size_bytes FROM attachments LIMIT 1`)
	if err != nil || len(rows.Values) != 1 {
		t.Fatalf("attachment row: %v", err)
	}
	rel, _ := rows.Values[0][0].(string)
	size, _ := rows.Values[0][1].(int64)
	st, err := os.Stat(filepath.Join(root, rel))
	if err != nil {
		t.Fatalf("附件文件不存在: %v", err)
	}
	if st.Size() != size || size == 0 {
		t.Fatalf("附件大小 %d，库里记 %d", st.Size(), size)
	}

	for _, tc := range []struct {
		name string
		dark bool
	}{
		{"light", false},
		{"dark", true},
	} {
		a := &app{dark: tc.dark, entry: e}
		tt := ui.NewTester(a.view, 760, 820)
		f, err := os.Create("/tmp/dayline-s0-" + tc.name + ".png")
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, tt.Image()); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
