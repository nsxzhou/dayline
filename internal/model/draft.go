package model

import (
	"fmt"
	"strings"
	"time"
)

// Draft 是输入框中尚未提交的文本。它跨启动保留，但只有一份。
type Draft struct {
	Body      string
	UpdatedAt time.Time
}

// Empty 报告草稿是否等同于没有内容（只含空白的输入不算草稿）。
func (d Draft) Empty() bool { return strings.TrimSpace(d.Body) == "" }

// Validate 检查草稿自身是否自洽。
func (d Draft) Validate() error {
	if d.UpdatedAt.IsZero() {
		return fmt.Errorf("model: 草稿缺少更新时间: %w", ErrInvalid)
	}
	return nil
}
