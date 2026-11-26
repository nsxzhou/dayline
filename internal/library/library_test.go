package library

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/zhouzirui/dayline/internal/model"
)

var at = time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)

func newLib(t *testing.T) *Library {
	t.Helper()
	l, err := Open(filepath.Join(t.TempDir(), "Dayline"))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func writePNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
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

func TestOpenCreatesLayout(t *testing.T) {
	l := newLib(t)
	for _, dir := range []string{l.Root(), l.AttachmentsDir(), l.ThumbsDir()} {
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			t.Errorf("%s 不存在或不是目录 (%v)", dir, err)
		}
	}
	if !strings.HasSuffix(l.DBPath(), filepath.Join("Dayline", "dayline.db")) {
		t.Errorf("DBPath = %s", l.DBPath())
	}
	if !strings.Contains(l.ThumbsDir(), filepath.Join(".cache", "thumbs")) {
		t.Errorf("ThumbsDir = %s", l.ThumbsDir())
	}
}

func TestDefaultRoot(t *testing.T) {
	root, err := DefaultRoot()
	if err != nil {
		t.Skip("没有用户目录")
	}
	if !strings.HasSuffix(root, filepath.Join("Documents", "Dayline")) {
		t.Errorf("DefaultRoot = %s", root)
	}
}

func TestResolve(t *testing.T) {
	l := newLib(t)
	if _, err := l.Resolve("attachments/2026/11/a.png"); err != nil {
		t.Errorf("相对路径被拒: %v", err)
	}
	for _, rel := range []string{"", "/etc/passwd", "../x", "attachments/../../x"} {
		if _, err := l.Resolve(rel); !errors.Is(err, ErrEscape) {
			t.Errorf("Resolve(%q) 应当被拒，得到 %v", rel, err)
		}
	}
}

func TestStageHEICDegradesToFile(t *testing.T) {
	l := newLib(t)
	src := filepath.Join(t.TempDir(), "IMG_0001.HEIC")
	if err := os.WriteFile(src, []byte("not really heic"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := l.StageFile(src, at)
	if err != nil {
		t.Fatal(err)
	}
	if s.Kind != model.KindFile {
		t.Errorf("HEIC 应当降级成文件卡片，得到 kind = %q (mime %q)", s.Kind, s.MIME)
	}
	if _, err := l.Thumb(s.Attachment("e1", at), 128); !errors.Is(err, ErrNotImage) {
		t.Errorf("非图片不该生成缩略图，得到 %v", err)
	}
}

func TestStageFile(t *testing.T) {
	l := newLib(t)
	src := filepath.Join(t.TempDir(), "截图.png")
	writePNG(t, src, 20, 10)

	s, err := l.StageFile(src, at)
	if err != nil {
		t.Fatal(err)
	}
	if s.Kind != model.KindImage || s.MIME != "image/png" {
		t.Errorf("MIME = %q，kind = %q", s.MIME, s.Kind)
	}
	if s.OriginalName != "截图.png" {
		t.Errorf("原文件名 = %q", s.OriginalName)
	}
	if !strings.HasPrefix(s.RelPath, filepath.Join("attachments", "2026", "11")) {
		t.Errorf("相对路径 = %q", s.RelPath)
	}
	if !strings.HasPrefix(filepath.Base(s.RelPath), s.ID+"_") {
		t.Errorf("文件名未以附件 id 开头: %q", s.RelPath)
	}
	dst, err := l.Resolve(s.RelPath)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := os.ReadFile(src)
	got, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("落盘内容与原文件不一致")
	}
	if s.SizeBytes != int64(len(got)) {
		t.Errorf("SizeBytes = %d，实际 %d", s.SizeBytes, len(got))
	}
	if _, err := os.Stat(filepath.Dir(dst)); err != nil {
		t.Errorf("附件目录不存在: %v", err)
	}
}

func TestStageDetectsMIMEWithoutExtension(t *testing.T) {
	l := newLib(t)
	src := filepath.Join(t.TempDir(), "screenshot")
	writePNG(t, src, 4, 4)

	s, err := l.StageFile(src, at)
	if err != nil {
		t.Fatal(err)
	}
	if s.MIME != "image/png" || s.Kind != model.KindImage {
		t.Errorf("无扩展名文件的 MIME = %q，kind = %q", s.MIME, s.Kind)
	}
}

func TestStageFileKindsAndUniqueness(t *testing.T) {
	l := newLib(t)
	src := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(src, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := l.StageFile(src, at)
	if err != nil {
		t.Fatal(err)
	}
	if a.Kind != model.KindFile || a.MIME != "text/plain" {
		t.Errorf("MIME = %q，kind = %q", a.MIME, a.Kind)
	}
	b, err := l.StageFile(src, at)
	if err != nil {
		t.Fatal(err)
	}
	if a.RelPath == b.RelPath {
		t.Error("两次落盘用了同一个路径")
	}
}

func TestStageRejectsMissingAndDirectories(t *testing.T) {
	l := newLib(t)
	if _, err := l.StageFile(filepath.Join(t.TempDir(), "missing.png"), at); err == nil {
		t.Error("缺失的文件没有被拒")
	}
	if _, err := l.StageFile(t.TempDir(), at); !errors.Is(err, model.ErrInvalid) {
		t.Errorf("目录应当被拒，得到 %v", err)
	}
}

func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"shot.png":        "shot.png",
		"../../etc/x.png": "x.png",
		"a:b*c?.txt":      "a_b_c_.txt",
		".hidden":         "hidden",
		" 空格 名 .png ":     "空格 名 .png",
		"":                "file",
	}
	for in, want := range cases {
		if got := sanitizeName(in); got != want {
			t.Errorf("sanitizeName(%q) = %q，想要 %q", in, got, want)
		}
	}
	long := strings.Repeat("长", 200) + ".png"
	got := sanitizeName(long)
	if n := len([]rune(got)); n > maxNameRunes {
		t.Errorf("长文件名没有截断: %d 字", n)
	}
	if !strings.HasSuffix(got, ".png") {
		t.Errorf("截断丢了扩展名: %q", got)
	}
}

func TestThumbGeneratesAndReuses(t *testing.T) {
	l := newLib(t)
	src := filepath.Join(t.TempDir(), "wide.png")
	writePNG(t, src, 1000, 400)
	s, err := l.StageFile(src, at)
	if err != nil {
		t.Fatal(err)
	}
	att := s.Attachment("e1", at)

	path, err := l.Thumb(att, 256)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := decodeConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 256 || cfg.Height != 102 {
		t.Errorf("缩略图 %dx%d，想要 256x102", cfg.Width, cfg.Height)
	}
	st1, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	again, err := l.Thumb(att, 256)
	if err != nil {
		t.Fatal(err)
	}
	st2, err := os.Stat(again)
	if err != nil {
		t.Fatal(err)
	}
	if again != path || !st1.ModTime().Equal(st2.ModTime()) {
		t.Error("第二次调用重新生成了缩略图")
	}
}

func TestThumbDoesNotUpscale(t *testing.T) {
	l := newLib(t)
	src := filepath.Join(t.TempDir(), "small.png")
	writePNG(t, src, 100, 50)
	s, err := l.StageFile(src, at)
	if err != nil {
		t.Fatal(err)
	}
	path, err := l.Thumb(s.Attachment("e1", at), 512)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := decodeConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Width != 100 || cfg.Height != 50 {
		t.Errorf("小图被放大到 %dx%d", cfg.Width, cfg.Height)
	}
}

func TestThumbErrors(t *testing.T) {
	l := newLib(t)

	if _, err := l.Thumb(model.Attachment{ID: "a1", Kind: model.KindFile, RelPath: "x"}, 256); !errors.Is(err, ErrNotImage) {
		t.Errorf("文件附件应当返回 ErrNotImage，得到 %v", err)
	}

	src := filepath.Join(t.TempDir(), "shot.png")
	writePNG(t, src, 10, 10)
	s, err := l.StageFile(src, at)
	if err != nil {
		t.Fatal(err)
	}
	att := s.Attachment("e1", at)
	full, _ := l.Resolve(s.RelPath)
	if err := os.Remove(full); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Thumb(att, 256); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("原图缺失应当返回 os.ErrNotExist，得到 %v", err)
	}

	bad := filepath.Join(t.TempDir(), "bad.png")
	if err := os.WriteFile(bad, []byte("not really a png"), 0o644); err != nil {
		t.Fatal(err)
	}
	bs, err := l.StageFile(bad, at)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Thumb(bs.Attachment("e1", at), 256); err == nil {
		t.Error("损坏的图片没有报错")
	}
}

func TestInspectDirStates(t *testing.T) {
	dir := t.TempDir()
	state, err := InspectDir(dir)
	if err != nil || state != DirEmpty {
		t.Fatalf("空目录 = %v, %v", state, err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".DS_Store"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if state, _ := InspectDir(dir); state != DirEmpty {
		t.Errorf("只有 .DS_Store 应当是空目录，得到 %v", state)
	}
	if err := os.WriteFile(filepath.Join(dir, "other.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if state, _ := InspectDir(dir); state != DirUnknown {
		t.Errorf("陌生文件应当 Unknown，得到 %v", state)
	}
	if err := os.WriteFile(filepath.Join(dir, "dayline.db"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if state, _ := InspectDir(dir); state != DirLibrary {
		t.Errorf("有 dayline.db 应当 Library，得到 %v", state)
	}
}

func TestUnsafeLocation(t *testing.T) {
	for _, p := range []string{
		"/Users/me/Library/Mobile Documents/com~apple~CloudDocs/Dayline",
		"/Users/me/CloudStorage/Dropbox/Dayline",
	} {
		if !UnsafeLocation(p) {
			t.Errorf("%s 应当被拒", p)
		}
	}
	if UnsafeLocation("/Users/me/Documents/Dayline") {
		t.Errorf("本地目录被拒")
	}
}

func TestCopyLibrary(t *testing.T) {
	src := newLib(t)
	att := filepath.Join(src.AttachmentsDir(), "2026", "11", "a.png")
	if err := os.MkdirAll(filepath.Dir(att), 0o755); err != nil {
		t.Fatal(err)
	}
	writePNG(t, att, 4, 4)
	if err := os.WriteFile(filepath.Join(src.Root(), "dayline.db"), []byte("db"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(src.ThumbsDir(), "thumb.png"), []byte("cache"), 0o644); err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "copy")
	if err := os.MkdirAll(dst, 0o755); err != nil {
		t.Fatal(err)
	}
	var copied, total int64
	if err := CopyLibrary(context.Background(), src.Root(), dst, func(c, n int64) {
		copied, total = c, n
	}); err != nil {
		t.Fatal(err)
	}
	if copied == 0 || copied != total {
		t.Errorf("进度 = %d / %d", copied, total)
	}
	for _, rel := range []string{"dayline.db", filepath.Join("attachments", "2026", "11", "a.png")} {
		if _, err := os.Stat(filepath.Join(dst, rel)); err != nil {
			t.Errorf("%s 没有复制: %v", rel, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, ".cache")); !os.IsNotExist(err) {
		t.Errorf(".cache 不该复制")
	}
	RemoveCopy(dst)
	if _, err := os.Stat(filepath.Join(dst, "dayline.db")); !os.IsNotExist(err) {
		t.Errorf("RemoveCopy 没删数据库")
	}
}
