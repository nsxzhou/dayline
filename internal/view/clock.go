package view

import (
	"time"

	"github.com/egoist/mygo/i18n"
)

// TimeFormat 是时间槽的 24/12 小时显示。
type TimeFormat string

const (
	TimeFormat24 TimeFormat = "24"
	TimeFormat12 TimeFormat = "12"
)

// ClockPrefs 是两个窗口共享的时间格式。
type ClockPrefs struct{ Format TimeFormat }

func (s *State) timeFormat() TimeFormat {
	if s.Clock == nil || s.Clock.Format == "" {
		return TimeFormat24
	}
	return s.Clock.Format
}

// localeTag 是本帧的 BCP 47 标签；回调在主线程之外触发时用上一帧。
func (s *State) localeTag() string {
	if s.uiLang != LangAuto {
		return string(s.uiLang)
	}
	return string(s.Lang)
}

// formatClock 用 CLDR 的 jm 骨架写时间，12 小时制的上午/下午随语言。
func formatClock(t time.Time, f TimeFormat, locale string) string {
	cycle := 24
	if f == TimeFormat12 {
		cycle = 12
	}
	return i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: "jm", HourCycle: cycle})
}
