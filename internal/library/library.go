// Package library 管理库目录：附件落盘、缩略图缓存与相对路径解析。
//
// 耐久性不变式（见 architecture.md）：附件必须先完整写盘并 fsync，
// 才能有数据库记录引用它。反过来的顺序会在崩溃后留下坏引用。
package library

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var (
	// ErrEscape 表示路径越出了库目录。
	ErrEscape = errors.New("library: 路径越出库目录")
	// ErrNotImage 表示附件不是图片，不能生成缩略图。
	ErrNotImage = errors.New("library: 不是图片")
)

// Library 是一个库目录。它是备份、导出与迁移的单位。
type Library struct {
	root string
}

// DefaultRoot 返回默认库位置：~/Documents/Dayline。
//
// 刻意不放在 iCloud 的 Mobile Documents 下：WAL 附属文件被乱序同步会损坏数据库。
func DefaultRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("library: 定位用户目录: %w", err)
	}
	return filepath.Join(home, "Documents", "Dayline"), nil
}

// Open 打开（必要时创建）库目录，并准备好附件与缓存目录。
func Open(root string) (*Library, error) {
	if strings.TrimSpace(root) == "" {
		return nil, fmt.Errorf("library: 库位置为空: %w", ErrInvalidRoot)
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("library: 解析 %s: %w", root, err)
	}
	l := &Library{root: abs}
	for _, dir := range []string{l.root, l.AttachmentsDir(), l.ThumbsDir()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("library: 创建 %s: %w", dir, err)
		}
	}
	return l, nil
}

// ErrInvalidRoot 表示库位置不可用。
var ErrInvalidRoot = errors.New("library: 库位置无效")

// Root 返回库的绝对路径。
func (l *Library) Root() string { return l.root }

// DBPath 返回数据库文件的位置。
func (l *Library) DBPath() string { return filepath.Join(l.root, "dayline.db") }

// AttachmentsDir 返回附件的根目录。
func (l *Library) AttachmentsDir() string { return filepath.Join(l.root, "attachments") }

// ThumbsDir 返回缩略图缓存目录；它可随时删除重建，不参与备份与导出。
func (l *Library) ThumbsDir() string { return filepath.Join(l.root, ".cache", "thumbs") }

// Resolve 把库内的相对路径转成绝对路径，并拒绝任何越界。
//
// 数据库里永远存相对路径：库目录整体移动后数据依然有效。
func (l *Library) Resolve(rel string) (string, error) {
	if rel == "" {
		return "", fmt.Errorf("library: 路径为空: %w", ErrEscape)
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("library: %q 是绝对路径: %w", rel, ErrEscape)
	}
	clean := filepath.Clean(rel)
	if clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("library: %q 越出库目录: %w", rel, ErrEscape)
	}
	return filepath.Join(l.root, clean), nil
}

// syncDir 让目录项也落盘：否则崩溃后文件可能不在。
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
