package model

import (
	"fmt"
	"path"
	"strings"
	"time"
)

// Kind 是附件的两种形态。音频不在 v1 里，见 ADR-0003。
type Kind string

const (
	KindImage Kind = "image"
	KindFile  Kind = "file"
)

func (k Kind) Valid() bool { return k == KindImage || k == KindFile }

// Attachment 是归属于某条 Entry 的文件。
//
// RelPath 相对库根，不存绝对路径：库目录整体移动后数据依然有效。
type Attachment struct {
	ID           string
	EntryID      string
	Kind         Kind
	RelPath      string
	OriginalName string
	MIME         string
	SizeBytes    int64
	// SHA256 是预留列：v1 不写入、不索引、不参与任何逻辑。
	SHA256    string
	CreatedAt time.Time
}

// Validate 检查附件元数据；不检查文件是否存在（缺失是允许的展示状态）。
func (a Attachment) Validate() error {
	if a.ID == "" || a.EntryID == "" {
		return fmt.Errorf("model: 附件缺少 id 或 entry id: %w", ErrInvalid)
	}
	if !a.Kind.Valid() {
		return fmt.Errorf("model: 附件 %s 的类型 %q 无效: %w", a.ID, a.Kind, ErrInvalid)
	}
	if a.OriginalName == "" {
		return fmt.Errorf("model: 附件 %s 缺少原文件名: %w", a.ID, ErrInvalid)
	}
	if a.MIME == "" {
		return fmt.Errorf("model: 附件 %s 缺少 MIME: %w", a.ID, ErrInvalid)
	}
	if a.SizeBytes < 0 {
		return fmt.Errorf("model: 附件 %s 的大小为负: %w", a.ID, ErrInvalid)
	}
	if a.CreatedAt.IsZero() {
		return fmt.Errorf("model: 附件 %s 缺少创建时间: %w", a.ID, ErrInvalid)
	}
	if err := validateRelPath(a.RelPath); err != nil {
		return fmt.Errorf("model: 附件 %s: %w", a.ID, err)
	}
	return nil
}

// IsImage 供视图决定内联显示还是文件卡片。
func (a Attachment) IsImage() bool { return a.Kind == KindImage }

func validateRelPath(p string) error {
	if p == "" {
		return fmt.Errorf("路径为空: %w", ErrInvalid)
	}
	if strings.HasPrefix(p, "/") || (len(p) > 1 && p[1] == ':') {
		return fmt.Errorf("路径 %q 是绝对路径: %w", p, ErrInvalid)
	}
	clean := path.Clean(strings.ReplaceAll(p, `\`, "/"))
	if clean == "." || strings.HasPrefix(clean, "../") || clean == ".." {
		return fmt.Errorf("路径 %q 越出库目录: %w", p, ErrInvalid)
	}
	return nil
}
