package model

import (
	"errors"
	"fmt"
	"time"
)

// ErrInvalid 是所有不变量失败的错误类别。
var ErrInvalid = errors.New("model: 无效值")

// Entry 是最小记录单位。
//
// 时间语义见 docs/data-model.md：CreatedAt 是唯一时间真相（UTC）；
// Day 是创建那一刻的本地日历日，写入时算一次，之后永不重算；
// TZOffsetMin 是创建时的本地时区偏移，用来原样重现当时的时间。
type Entry struct {
	ID          string
	CreatedAt   time.Time // UTC
	Day         Day
	TZOffsetMin int
	Body        string     // Markdown 源文本，允许为空
	UpdatedAt   time.Time  // UTC
	DeletedAt   *time.Time // nil = 存活
}

// NewEntry 用"此刻"创建一条记录。
//
// now 必须带时区：Day 与 TZOffsetMin 都从它取，而不是从 UTC 换算。
func NewEntry(id string, now time.Time, body string) (Entry, error) {
	if id == "" {
		return Entry{}, fmt.Errorf("model: 记录缺少 id: %w", ErrInvalid)
	}
	if now.IsZero() {
		return Entry{}, fmt.Errorf("model: 记录缺少创建时间: %w", ErrInvalid)
	}
	_, off := now.Zone()
	e := Entry{
		ID:          id,
		CreatedAt:   now.UTC(),
		Day:         DayOf(now),
		TZOffsetMin: off / 60,
		Body:        body,
		UpdatedAt:   now.UTC(),
	}
	if err := e.Validate(); err != nil {
		return Entry{}, err
	}
	return e, nil
}

// Validate 检查 Entry 自身是否自洽，包括 Day 与时间、偏移的一致性。
func (e Entry) Validate() error {
	if e.ID == "" {
		return fmt.Errorf("model: 记录缺少 id: %w", ErrInvalid)
	}
	if e.CreatedAt.IsZero() || e.UpdatedAt.IsZero() {
		return fmt.Errorf("model: 记录 %s 缺少时间: %w", e.ID, ErrInvalid)
	}
	if e.UpdatedAt.Before(e.CreatedAt) {
		return fmt.Errorf("model: 记录 %s 的更新时间早于创建时间: %w", e.ID, ErrInvalid)
	}
	if e.TZOffsetMin < -14*60 || e.TZOffsetMin > 14*60 {
		return fmt.Errorf("model: 记录 %s 的时区偏移 %d 越界: %w", e.ID, e.TZOffsetMin, ErrInvalid)
	}
	loc := time.FixedZone("", e.TZOffsetMin*60)
	if got := DayOf(e.CreatedAt.In(loc)); got != e.Day {
		return fmt.Errorf("model: 记录 %s 的 day %q 与创建时间不符（应为 %q）: %w",
			e.ID, e.Day, got, ErrInvalid)
	}
	if e.DeletedAt != nil && e.DeletedAt.Before(e.CreatedAt) {
		return fmt.Errorf("model: 记录 %s 的删除时间早于创建时间: %w", e.ID, ErrInvalid)
	}
	return nil
}

// Alive 报告记录是否不在回收站。
func (e Entry) Alive() bool { return e.DeletedAt == nil }

// WithBody 返回修改正文后的副本。创建时间与 Day 不变，只推进 UpdatedAt。
func (e Entry) WithBody(body string, at time.Time) (Entry, error) {
	e.Body = body
	e.UpdatedAt = at.UTC()
	if err := e.Validate(); err != nil {
		return Entry{}, err
	}
	return e, nil
}

// Deleted 返回软删除后的副本。正文与时间不变，只写入 DeletedAt。
func (e Entry) Deleted(at time.Time) Entry {
	t := at.UTC()
	e.DeletedAt = &t
	return e
}

// Restored 返回从回收站恢复后的副本。
func (e Entry) Restored() Entry {
	e.DeletedAt = nil
	return e
}
