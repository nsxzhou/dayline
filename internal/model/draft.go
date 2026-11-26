package model

import (
	"fmt"
	"strings"
	"time"
)

// Draft 是输入框中尚未提交的文本与标签。它跨启动保留，但只有一份。
type Draft struct {
	Body      string
	Tags      []string // 用户输入的展示名，按添加顺序
	UpdatedAt time.Time
}

// Empty 报告草稿是否等同于没有内容（只含空白的正文且没有标签不算草稿）。
func (d Draft) Empty() bool {
	return strings.TrimSpace(d.Body) == "" && len(d.Tags) == 0
}

// Validate 检查草稿自身是否自洽。
func (d Draft) Validate() error {
	if d.UpdatedAt.IsZero() {
		return fmt.Errorf("model: 草稿缺少更新时间: %w", ErrInvalid)
	}
	return nil
}
