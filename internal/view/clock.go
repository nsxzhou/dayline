package view

import (
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// TimeFormat 是时间槽的 24/12 小时显示。
type TimeFormat string

const (
	TimeFormat24 TimeFormat = "24"
	TimeFormat12 TimeFormat = "12"
)

// ClockPrefs 是两个窗口共享的时间格式。
type ClockPrefs struct {
	Format TimeFormat
	sig    *ui.Signal[TimeFormat]
}

func (cp *ClockPrefs) ensureSignal() *ui.Signal[TimeFormat] {
	if cp.sig == nil {
		f := cp.Format
		if f == "" {
			f = TimeFormat24
		}
		cp.sig = ui.NewSignal(f)
	}
	return cp.sig
}

// Set 更新时间格式并通知所有订阅窗口刷新时间显示。
func (cp *ClockPrefs) Set(f TimeFormat) {
	if f == "" {
		f = TimeFormat24
	}
	cp.Format = f
	if cp.sig != nil {
		cp.sig.Set(f)
	}
}

// Get 响应式读取当前时间格式；在绑定或 Memo 中读取会自动追踪。
func (cp *ClockPrefs) Get() TimeFormat {
	if cp == nil {
		return TimeFormat24
	}
	return cp.ensureSignal().Get()
}

// Peek 读取当前时间格式而不追踪依赖。
func (cp *ClockPrefs) Peek() TimeFormat {
	if cp == nil || cp.Format == "" {
		return TimeFormat24
	}
	if cp.sig != nil {
		return cp.sig.Peek()
	}
	return cp.Format
}

func (s *State) timeFormat() TimeFormat {
	return s.Clock.Get()
}

func (s *State) peekTimeFormat() TimeFormat {
	return s.Clock.Peek()
}

// localeTag 是当前视图的 BCP 47 标签。
func (s *State) localeTag() string {
	return string(s.currentLang())
}

// formatClock 用 CLDR 的 jm 骨架写时间，12 小时制的上午/下午随语言。
func formatClock(t time.Time, f TimeFormat, locale string) string {
	cycle := 24
	if f == TimeFormat12 {
		cycle = 12
	}
	return i18n.FormatDate(locale, t, i18n.DateOptions{Skeleton: "jm", HourCycle: cycle})
}
