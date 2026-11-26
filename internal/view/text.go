package view

import (
	"fmt"
	"time"

	"github.com/zhouzirui/dayline/internal/model"
)

// Lang 是界面语言。
//
// M0 先把两套文案收在这一个文件里，M1 接到 MyGo 的 locales 目录时，
// 这里只保留查表，不再有硬编码字符串。
type Lang string

const (
	LangZh Lang = "zh-Hans"
	LangEn Lang = "en"
)

type text struct {
	lang             Lang
	today, yesterday string
	months           []string
	shortMonths      []string
	weekdays         []string
	emptyTitle       string
	emptyHint        string
	attachments      func(n int) string
}

var zhText = text{
	lang:      LangZh,
	today:     "今天",
	yesterday: "昨天",
	months: []string{"一月", "二月", "三月", "四月", "五月", "六月",
		"七月", "八月", "九月", "十月", "十一月", "十二月"},
	weekdays:   []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"},
	emptyTitle: "今天还没有记录。",
	emptyHint:  "记下此刻…",
	attachments: func(n int) string {
		return fmt.Sprintf("%d 个附件", n)
	},
}

var enText = text{
	lang:      LangEn,
	today:     "Today",
	yesterday: "Yesterday",
	months: []string{"January", "February", "March", "April", "May", "June",
		"July", "August", "September", "October", "November", "December"},
	shortMonths: []string{"Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
	weekdays:   []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
	emptyTitle: "Nothing yet today.",
	emptyHint:  "Capture this moment…",
	attachments: func(n int) string {
		if n == 1 {
			return "1 attachment"
		}
		return fmt.Sprintf("%d attachments", n)
	},
}

func textFor(l Lang) text {
	if l == LangEn {
		return enText
	}
	return zhText
}

// dayLabel 返回日期头的主行：今天 / 昨天 / 11月23日。
func (t text) dayLabel(d model.Day, today model.Day) string {
	switch d {
	case today:
		return t.today
	case prevDay(today):
		return t.yesterday
	}
	tm := d.Time(time.Local)
	if t.lang == LangEn {
		return fmt.Sprintf("%s %d", t.shortMonths[int(tm.Month())-1], tm.Day())
	}
	return fmt.Sprintf("%d月%d日", int(tm.Month()), tm.Day())
}

// daySub 返回日期头的副行：十一月 · 周一。
func (t text) daySub(d model.Day) string {
	tm := d.Time(time.Local)
	return fmt.Sprintf("%s · %s", t.months[int(tm.Month())-1], t.weekdays[int(tm.Weekday())])
}

func prevDay(d model.Day) model.Day {
	return model.Day(d.Time(time.Local).AddDate(0, 0, -1).Format("2006-01-02"))
}
