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

	emptyToday   string
	nowLabel     string
	placeholder  string
	draftLabel   string
	record       string
	retry        string
	composerName string
	expand       string
	collapse     string

	edit        string
	duplicate   string
	delete      string
	moreActions string
	saveEdit    string
	cancelEdit  string

	addTag         string
	tagPlaceholder string
	noTagMatch     string
	removeTag      func(name string) string
	newTag         func(name string) string

	addAttachment    string
	dropToAdd        string
	removeAttachment func(name string) string
	fileMissing      string
	imageFailed      string
	loadingImage     string
	attachFailed     string
	openFailed       string
	previewImage     func(name string) string
	openFile         func(name string) string
	imagePreview     string
	closePreview     string
	prevImage        string
	nextImage        string

	movedToTrash  string
	undo          string
	deleteFailed  string
	restoreFailed string
	copyFailed    string
	loadFailed    string

	saveDiskFull string
	saveReadOnly string
	saveOther    string

	editDiskFull string
	editReadOnly string
	editOther    string

	attachments func(n int) string
}

var zhText = text{
	lang:      LangZh,
	today:     "今天",
	yesterday: "昨天",
	months: []string{"一月", "二月", "三月", "四月", "五月", "六月",
		"七月", "八月", "九月", "十月", "十一月", "十二月"},
	weekdays:       []string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"},
	emptyToday:     "今天还没有记录。写下的第一句话会出现在这里。",
	nowLabel:       "现在",
	placeholder:    "记下此刻…",
	draftLabel:     "草稿",
	record:         "记录",
	retry:          "重试",
	composerName:   "速记",
	expand:         "展开",
	collapse:       "收起",
	edit:           "编辑",
	duplicate:      "复制",
	delete:         "删除",
	moreActions:    "更多操作",
	saveEdit:       "保存",
	cancelEdit:     "取消",
	addTag:         "添加标签",
	tagPlaceholder: "标签名",
	noTagMatch:     "没有匹配的标签",
	removeTag:      func(name string) string { return "移除标签 " + name },
	newTag:         func(name string) string { return "新建 #" + name },

	addAttachment:    "添加附件",
	dropToAdd:        "松开以添加附件",
	removeAttachment: func(name string) string { return "移除附件 " + name },
	fileMissing:      "文件缺失",
	imageFailed:      "无法显示这张图片",
	loadingImage:     "加载中…",
	attachFailed:     "无法添加附件。请重试。",
	openFailed:       "无法打开文件。",
	previewImage:     func(name string) string { return "预览图片，" + name },
	openFile:         func(name string) string { return "打开文件，" + name },
	imagePreview:     "图片预览",
	closePreview:     "关闭预览",
	prevImage:        "上一张图片",
	nextImage:        "下一张图片",
	movedToTrash:     "已移到回收站",
	undo:             "撤销",
	deleteFailed:     "无法移到回收站。请重试。",
	restoreFailed:    "无法恢复。请重试。",
	copyFailed:       "无法复制。请重试。",
	loadFailed:       "无法加载更多记录。请重试。",

	saveDiskFull: "无法保存：磁盘已满。请腾出空间后重试。草稿已保留。",
	saveReadOnly: "无法保存：库是只读的。请检查文件夹权限后重试。草稿已保留。",
	saveOther:    "无法保存。请重试；如果问题持续，检查库文件夹是否可写。草稿已保留。",

	editDiskFull: "无法保存修改：磁盘已满。请腾出空间后重试。",
	editReadOnly: "无法保存修改：库是只读的。请检查文件夹权限后重试。",
	editOther:    "无法保存修改。请重试；如果问题持续，检查库文件夹是否可写。",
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
	weekdays:       []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"},
	emptyToday:     "Nothing yet today. The first thing you write will appear here.",
	nowLabel:       "Now",
	placeholder:    "Capture this moment…",
	draftLabel:     "Draft",
	record:         "Save",
	retry:          "Retry",
	composerName:   "Capture",
	expand:         "Show more",
	collapse:       "Show less",
	edit:           "Edit",
	duplicate:      "Duplicate",
	delete:         "Delete",
	moreActions:    "More actions",
	saveEdit:       "Save",
	cancelEdit:     "Cancel",
	addTag:         "Add tag",
	tagPlaceholder: "Tag name",
	noTagMatch:     "No matching tags",
	removeTag:      func(name string) string { return "Remove tag " + name },
	newTag:         func(name string) string { return "Create #" + name },

	addAttachment:    "Add attachment",
	dropToAdd:        "Drop to add",
	removeAttachment: func(name string) string { return "Remove " + name },
	fileMissing:      "File missing",
	imageFailed:      "Can't display this image",
	loadingImage:     "Loading…",
	attachFailed:     "Couldn't add attachments. Try again.",
	openFailed:       "Couldn't open the file.",
	previewImage:     func(name string) string { return "Preview image, " + name },
	openFile:         func(name string) string { return "Open file, " + name },
	imagePreview:     "Image Preview",
	closePreview:     "Close Preview",
	prevImage:        "Previous Image",
	nextImage:        "Next Image",
	movedToTrash:     "Moved to Recycle Bin",
	undo:             "Undo",
	deleteFailed:     "Couldn't move to the Recycle Bin. Try again.",
	restoreFailed:    "Couldn't restore. Try again.",
	copyFailed:       "Couldn't duplicate. Try again.",
	loadFailed:       "Couldn't load more entries. Try again.",

	saveDiskFull: "Couldn't save: the disk is full. Free up space and try again. Your draft is safe.",
	saveReadOnly: "Couldn't save: the library is read-only. Check the folder permissions and try again. Your draft is safe.",
	saveOther:    "Couldn't save. Try again; if it keeps happening, check that the library folder is writable. Your draft is safe.",

	editDiskFull: "Couldn't save changes: the disk is full. Free up space and try again.",
	editReadOnly: "Couldn't save changes: the library is read-only. Check the folder permissions and try again.",
	editOther:    "Couldn't save changes. Try again; if it keeps happening, check that the library folder is writable.",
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
