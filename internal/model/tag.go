package model

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// MaxTagLen 是一条标签（归一化后）允许的最大字符数。
// 上限存在的理由是界面：标签在时间线上是行内文字，不该能长到破坏布局。
const MaxTagLen = 64

// TagKey 是一条标签的归一化结果。
//
// Key 用于唯一性与查询：NFKC、小写、层级用 /。
// Name 用于展示：保留用户输入的大小写。
type TagKey struct {
	Key  string
	Name string
}

// NormalizeTag 把用户输入变成 Key 与 Name。
//
// 规则见 docs/data-model.md：NFKC → 去首尾空白 → 分隔符统一为 / →
// 合并连续 / → 小写得到 Key。Work 与 work 是同一个 Key。
func NormalizeTag(raw string) (TagKey, error) {
	s := norm.NFKC.String(raw)
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "#")
	s = strings.ReplaceAll(s, `\`, "/")

	parts := make([]string, 0, 4)
	for _, p := range strings.Split(s, "/") {
		p = strings.Join(strings.Fields(p), " ")
		if p != "" {
			parts = append(parts, p)
		}
	}
	if len(parts) == 0 {
		return TagKey{}, fmt.Errorf("model: 标签为空: %w", ErrInvalid)
	}
	name := strings.Join(parts, "/")
	if utf8.RuneCountInString(name) > MaxTagLen {
		return TagKey{}, fmt.Errorf("model: 标签超过 %d 字: %w", MaxTagLen, ErrInvalid)
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return TagKey{}, fmt.Errorf("model: 标签含控制字符: %w", ErrInvalid)
		}
	}
	return TagKey{Key: strings.ToLower(name), Name: name}, nil
}

// Tag 是挂在 Entry 上的一等实体。
type Tag struct {
	ID        int64 // 数据库生成；未落库时为 0
	Key       string
	Name      string
	CreatedAt time.Time
}

// Validate 检查 Tag 自身是否自洽。
func (t Tag) Validate() error {
	if t.Key == "" || t.Name == "" {
		return fmt.Errorf("model: 标签缺少 key 或 name: %w", ErrInvalid)
	}
	norm, err := NormalizeTag(t.Name)
	if err != nil {
		return fmt.Errorf("model: 标签 name %q: %w", t.Name, err)
	}
	if norm.Key != t.Key {
		return fmt.Errorf("model: 标签 key %q 与 name %q 不一致: %w", t.Key, t.Name, ErrInvalid)
	}
	if t.CreatedAt.IsZero() {
		return fmt.Errorf("model: 标签缺少创建时间: %w", ErrInvalid)
	}
	return nil
}

// TagUsage 是一个标签与它当前被多少条存活记录使用。
type TagUsage struct {
	Tag     Tag
	Entries int
}
