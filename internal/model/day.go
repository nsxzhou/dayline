package model

import (
	"fmt"
	"time"
)

// Day 是本地时区下的一个日历日，形如 2026-11-26。
//
// 它是 Entry 的分组维度，不是实体：没有自己的属性，也不需要被引用。
// 值一旦写定就不再随回看时的时区改变。
type Day string

const dayLayout = "2006-01-02"

// DayOf 返回 t 在它自己时区里的日历日。
func DayOf(t time.Time) Day {
	return Day(t.Format(dayLayout))
}

// ParseDay 解析 YYYY-MM-DD；宽松输入一律拒绝。
func ParseDay(s string) (Day, error) {
	t, err := time.ParseInLocation(dayLayout, s, time.UTC)
	if err != nil {
		return "", fmt.Errorf("model: 日期 %q: %w", s, err)
	}
	if t.Format(dayLayout) != s {
		return "", fmt.Errorf("model: 日期 %q 不是 YYYY-MM-DD: %w", s, ErrInvalid)
	}
	return Day(s), nil
}

// Time 返回该日 00:00 在 loc 里的时刻，用于查询区间。
func (d Day) Time(loc *time.Location) time.Time {
	t, err := time.ParseInLocation(dayLayout, string(d), loc)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Before 报告 d 是否早于 other。
func (d Day) Before(other Day) bool { return d < other }

// String 让 Day 能直接作为 SQL 参数与 map 键使用。
func (d Day) String() string { return string(d) }
