package library

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zhouzirui/dayline/internal/id"
	"github.com/zhouzirui/dayline/internal/model"
)

// maxNameRunes 限制落盘文件名里原文件名的长度，避免超出文件系统上限。
const maxNameRunes = 80

// Staged 是一次已完成的附件落盘。
type Staged struct {
	ID           string
	RelPath      string
	OriginalName string
	MIME         string
	SizeBytes    int64
	Kind         model.Kind
}

// Attachment 把落盘结果变成可以写库的附件。
func (s Staged) Attachment(entryID string, at time.Time) model.Attachment {
	return model.Attachment{
		ID:           s.ID,
		EntryID:      entryID,
		Kind:         s.Kind,
		RelPath:      s.RelPath,
		OriginalName: s.OriginalName,
		MIME:         s.MIME,
		SizeBytes:    s.SizeBytes,
		CreatedAt:    at.UTC(),
	}
}

// StageFile 把 src 复制进库：先写临时文件、fsync、改名，再 fsync 目录。
//
// 返回时文件已完整落盘；调用方随后才能在数据库事务里写引用它的记录。
func (l *Library) StageFile(src string, now time.Time) (Staged, error) {
	st, err := os.Stat(src)
	if err != nil {
		return Staged{}, fmt.Errorf("library: 读取 %s: %w", src, err)
	}
	if !st.Mode().IsRegular() {
		return Staged{}, fmt.Errorf("library: %s 不是普通文件: %w", src, model.ErrInvalid)
	}

	fileID, err := id.New()
	if err != nil {
		return Staged{}, err
	}
	original := filepath.Base(src)
	rel := filepath.Join("attachments", now.Format("2006"), now.Format("01"),
		fileID+"_"+sanitizeName(original))
	dst, err := l.Resolve(rel)
	if err != nil {
		return Staged{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return Staged{}, fmt.Errorf("library: 创建附件目录: %w", err)
	}

	size, err := copySync(src, dst)
	if err != nil {
		return Staged{}, err
	}
	mimeType, kind := detectMIME(dst, original)
	return Staged{
		ID:           fileID,
		RelPath:      rel,
		OriginalName: original,
		MIME:         mimeType,
		SizeBytes:    size,
		Kind:         kind,
	}, nil
}

// StageCopy 把库内已有的附件复制成一份新附件，用于"复制记录"。
//
// 复制而不是复用行：两条记录各自拥有自己的文件，删一条不影响另一条。
func (l *Library) StageCopy(rel, originalName string, now time.Time) (Staged, error) {
	src, err := l.Resolve(rel)
	if err != nil {
		return Staged{}, err
	}
	st, err := os.Stat(src)
	if err != nil {
		return Staged{}, fmt.Errorf("library: 读取 %s: %w", rel, err)
	}
	if !st.Mode().IsRegular() {
		return Staged{}, fmt.Errorf("library: %s 不是普通文件: %w", rel, model.ErrInvalid)
	}

	fileID, err := id.New()
	if err != nil {
		return Staged{}, err
	}
	dstRel := filepath.Join("attachments", now.Format("2006"), now.Format("01"),
		fileID+"_"+sanitizeName(originalName))
	dst, err := l.Resolve(dstRel)
	if err != nil {
		return Staged{}, err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return Staged{}, fmt.Errorf("library: 创建附件目录: %w", err)
	}
	size, err := copySync(src, dst)
	if err != nil {
		return Staged{}, err
	}
	mimeType, kind := detectMIME(dst, originalName)
	return Staged{
		ID:           fileID,
		RelPath:      dstRel,
		OriginalName: originalName,
		MIME:         mimeType,
		SizeBytes:    size,
		Kind:         kind,
	}, nil
}

// copySync 写临时文件并 fsync，最后原子改名。
func copySync(src, dst string) (int64, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, fmt.Errorf("library: 打开 %s: %w", src, err)
	}
	defer in.Close()

	tmp, err := os.CreateTemp(filepath.Dir(dst), ".stage-*")
	if err != nil {
		return 0, fmt.Errorf("library: 创建临时文件: %w", err)
	}
	name := tmp.Name()
	cleanup := func() { os.Remove(name) }

	n, err := io.Copy(tmp, in)
	if err != nil {
		tmp.Close()
		cleanup()
		return 0, fmt.Errorf("library: 复制 %s: %w", src, err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		cleanup()
		return 0, fmt.Errorf("library: fsync %s: %w", name, err)
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return 0, fmt.Errorf("library: 关闭 %s: %w", name, err)
	}
	if err := os.Rename(name, dst); err != nil {
		cleanup()
		return 0, fmt.Errorf("library: 落盘 %s: %w", dst, err)
	}
	if err := syncDir(filepath.Dir(dst)); err != nil {
		return 0, fmt.Errorf("library: fsync 目录 %s: %w", filepath.Dir(dst), err)
	}
	return n, nil
}

// detectMIME 先看扩展名，识别不出再读文件头。返回值同时决定附件类型。
func detectMIME(path, originalName string) (string, model.Kind) {
	mimeType := mime.TypeByExtension(strings.ToLower(filepath.Ext(originalName)))
	if i := strings.IndexByte(mimeType, ';'); i >= 0 {
		mimeType = strings.TrimSpace(mimeType[:i])
	}
	if mimeType == "" {
		if f, err := os.Open(path); err == nil {
			head := make([]byte, 512)
			n, _ := f.Read(head)
			f.Close()
			mimeType = http.DetectContentType(head[:n])
			if i := strings.IndexByte(mimeType, ';'); i >= 0 {
				mimeType = strings.TrimSpace(mimeType[:i])
			}
		}
	}
	if mimeType == "" || mimeType == "application/octet-stream" {
		mimeType = "application/octet-stream"
	}
	kind := model.KindFile
	if decodableImage(mimeType) {
		kind = model.KindImage
	}
	return mimeType, kind
}

// decodableImage 只把能真正解码并生成缩略图的图片当作 image。
//
// HEIC/HEIF、TIFF、AVIF、SVG 等 MIME 同样是 image/*，但 Go 标准库与
// golang.org/x/image 都解不了；把它们记成 image 只会在界面上得到一个
// 永远失败的内联框。v1 的选择是降级成文件卡片，用户仍能双击用系统
// 默认 app 打开（见 implementation-plan S6）。
func decodableImage(mimeType string) bool {
	switch mimeType {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp":
		return true
	}
	return false
}

// sanitizeName 只保留文件名本身，并把会破坏路径或显示字符换成下划线。
func sanitizeName(name string) string {
	name = filepath.Base(name)
	var b strings.Builder
	for _, r := range name {
		switch {
		case r < 0x20, r == 0x7f, r == '/', r == '\\', r == ':',
			r == '*', r == '?', r == '"', r == '<', r == '>', r == '|':
			b.WriteRune('_')
		default:
			b.WriteRune(r)
		}
	}
	s := strings.TrimSpace(b.String())
	s = strings.TrimLeft(s, ".")
	if s == "" {
		return "file"
	}
	if utf8.RuneCountInString(s) <= maxNameRunes {
		return s
	}
	ext := filepath.Ext(s)
	base := []rune(strings.TrimSuffix(s, ext))
	keep := maxNameRunes - utf8.RuneCountInString(ext)
	if keep < 1 {
		keep = 1
	}
	return string(base[:keep]) + ext
}
