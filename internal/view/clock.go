package view

import "time"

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

// formatClock 只用固定的 AM/PM；日期与区域的本地化留到 S10。
func formatClock(t time.Time, f TimeFormat) string {
	if f == TimeFormat12 {
		return t.Format("3:04 PM")
	}
	return t.Format("15:04")
}
