// Package view 是 MyGo 的视图函数：状态进、界面出。
//
// 视图不做 IO、不开 goroutine、不持有跨帧的可变引用；所有数据由用例层
// 预先取好。列表一律用 ui.List 虚拟化，按天分组的标题用 ListState.Header。
package view

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"syscall"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zhouzirui/dayline/internal/app"
	"github.com/zhouzirui/dayline/internal/model"
)

// ThemeMode 选择浅色、深色，或跟随系统。
type ThemeMode int

const (
	ThemeAuto ThemeMode = iota
	ThemeLight
	ThemeDark
)

// draftDelay 是草稿静默写入前的停顿。设计说明 §4.3。
const draftDelay = 500 * time.Millisecond

// Actions 是视图发起用例的入口，由 cmd/dayline 接到 app。
//
// 回调由 app 保证回到 UI 线程；视图只在回调里改状态。
type Actions interface {
	Capture(body string, done func(app.EntryView, error))
	SaveDraft(body string, done func(error))
}

// State 是主窗口的全部界面状态。
type State struct {
	Entries []app.EntryView // 已按 day 倒序、组内时间倒序排好
	Draft   string
	Now     time.Time
	Theme   ThemeMode
	Lang    Lang
	// Live 让主窗口跟随真实时间；测试里保持 false，用 Now 固定"今天"。
	Live    bool
	Actions Actions

	list     ui.ListState
	composer composerState
}

// composerState 是速记行的界面状态。除展开/提交外，其余是内部调度。
type composerState struct {
	inited       bool
	expanded     bool
	submitting   bool
	composing    bool
	focusNow     bool
	ring         bool // ⌘N 等键盘路径要求显示焦点环
	focusVisible bool
	err          string

	saved string // 最近一次写进库的草稿
	dirty bool
	due   time.Time

	scrollTop bool
	submitted string
}

type rowKind uint8

const (
	rowHeader rowKind = iota
	rowComposer
	rowEmptyToday
	rowEntry
)

type row struct {
	kind  rowKind
	day   model.Day
	entry app.EntryView
}

// rows 把今天的日期头与速记行放在最前，再按天分组。
//
// 今天没有记录时日期头仍然出现，下面是空态；这与设计说明 §5.1 一致。
func (s *State) rows(today model.Day) []row {
	out := make([]row, 0, len(s.Entries)+4)
	out = append(out, row{kind: rowHeader, day: today}, row{kind: rowComposer})

	hasToday := false
	for _, ev := range s.Entries {
		if ev.Entry.Day == today {
			hasToday = true
			break
		}
	}
	if !hasToday {
		out = append(out, row{kind: rowEmptyToday, day: today})
	}

	last := today
	for _, ev := range s.Entries {
		if ev.Entry.Day != last {
			out = append(out, row{kind: rowHeader, day: ev.Entry.Day})
			last = ev.Entry.Day
		}
		out = append(out, row{kind: rowEntry, entry: ev})
	}
	return out
}

// View 画主窗口。
func (s *State) View(c *ui.Context) {
	w, _ := c.Size()
	if w <= 0 {
		w = 760
	}
	g := geometryFor(w)

	dark := s.Theme == ThemeDark || (s.Theme == ThemeAuto && c.Theme().Dark)
	pal := PaletteFor(dark)
	c.SetTheme(pal.Theme())
	t := textFor(s.Lang)

	now := s.nowAt(c)
	today := model.DayOf(now)
	s.initComposer()
	s.armDraft(c)
	s.bindKeys(c)
	if s.Live {
		// 让"现在"刻度在跨分钟时自己走。
		c.After(time.Minute)
	}

	rows := s.rows(today)
	s.list.Header = func(i int) bool { return rows[i].kind == rowHeader }
	s.list.Key = func(i int) any {
		switch r := rows[i]; r.kind {
		case rowHeader:
			return "day:" + string(r.day)
		case rowComposer:
			return "composer"
		case rowEmptyToday:
			return "empty:" + string(r.day)
		default:
			return r.entry.Entry.ID
		}
	}
	s.list.Label = func(i int) string {
		switch r := rows[i]; r.kind {
		case rowHeader:
			return t.dayLabel(r.day, today) + " " + t.daySub(r.day)
		case rowComposer:
			return t.composerName
		case rowEmptyToday:
			return t.emptyToday
		default:
			return clock(r.entry.Entry) + " " + r.entry.Entry.Body
		}
	}
	if s.composer.scrollTop {
		s.list.ScrollTo(0, ui.Start)
		s.composer.scrollTop = false
	}

	ui.Column(c).Fill().Background(pal.Paper).Children(func() {
		ui.Column(c).Fill().AlignItems(ui.Center).Children(func() {
			ui.Column(c).Fill().MaxWidth(g.contentW).Children(func() {
				ui.List(c, &s.list, len(rows), func(i int) {
					switch r := rows[i]; r.kind {
					case rowHeader:
						s.headerRow(c, r, today, t, pal, g)
					case rowComposer:
						s.composerBlock(c, t, pal, g)
					case rowEmptyToday:
						s.emptyTodayRow(c, t, pal, g)
					default:
						s.entryRow(c, r, today, t, pal, g)
					}
				}).Fill()
			})
		})
	})
}

// bindKeys 声明速记的键盘入口：⌘N 聚焦、⌘↩ 提交、Esc 收起。
func (s *State) bindKeys(c *ui.Context) {
	c.OnWindowShortcut(ui.Cmd, ui.KeyN, func() { s.focusComposer(c) })
	c.OnWindowShortcut(ui.Cmd, ui.KeyEnter, func() {
		if !s.composer.composing {
			s.submit(c)
		}
	})
	c.OnWindowShortcut(0, ui.KeyEscape, func() {
		if s.composer.expanded && !s.composer.composing {
			s.composer.expanded = false
			c.Invalidate()
		}
	})
}

func (s *State) initComposer() {
	if s.composer.inited {
		return
	}
	s.composer.inited = true
	s.composer.saved = s.Draft
}

// armDraft 在输入停顿 draftDelay 后把草稿交给用例层。
//
// 视图只排一次计时与一次后台调用；写入顺序由 app 保证。
func (s *State) armDraft(c *ui.Context) {
	now := c.Now()
	if s.composer.dirty {
		s.composer.dirty = false
		s.composer.due = now.Add(draftDelay)
	}
	if s.composer.due.IsZero() {
		return
	}
	if now.Before(s.composer.due) {
		c.After(s.composer.due.Sub(now))
		return
	}
	s.composer.due = time.Time{}
	if s.Actions == nil || s.Draft == s.composer.saved {
		return
	}
	body := s.Draft
	s.Actions.SaveDraft(body, func(err error) {
		if err == nil {
			s.composer.saved = body
		}
	})
}

func (s *State) nowAt(c *ui.Context) time.Time {
	if s.Live && c != nil {
		return c.Now()
	}
	if !s.Now.IsZero() {
		return s.Now
	}
	if c != nil {
		return c.Now()
	}
	return time.Now()
}

func (s *State) focusComposer(c *ui.Context) {
	s.composer.expanded = true
	s.composer.focusNow = true
	s.composer.ring = true
	s.composer.scrollTop = true
	c.Invalidate()
}

// submit 提交当前草稿。成功时清空（除非用户在提交期间又写了字）。
func (s *State) submit(c *ui.Context) {
	body := s.Draft
	if s.Actions == nil || s.composer.submitting || strings.TrimSpace(body) == "" {
		return
	}
	s.composer.submitting = true
	s.composer.err = ""
	s.composer.submitted = body
	c.Invalidate()

	s.Actions.Capture(body, func(ev app.EntryView, err error) {
		s.composer.submitting = false
		if err != nil {
			s.composer.expanded = true
			s.composer.err = textFor(s.Lang).submitError(err)
			c.Invalidate()
			return
		}
		if s.Draft == s.composer.submitted {
			s.Draft = ""
			s.composer.saved = ""
			s.composer.due = time.Time{}
			s.composer.dirty = false
			s.composer.expanded = false
			s.composer.ring = false
			s.composer.focusVisible = false
		}
		s.Entries = append([]app.EntryView{ev}, s.Entries...)
		s.composer.scrollTop = true
		c.Invalidate()
	})
}

func (t text) submitError(err error) string {
	switch {
	case errors.Is(err, syscall.ENOSPC):
		return t.saveDiskFull
	case errors.Is(err, fs.ErrPermission):
		return t.saveReadOnly
	}
	return t.saveOther
}

// headerRow 是日期头：印章压在脊线上，右侧是日期两行字。
func (s *State) headerRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry) {
	isToday := r.day == today
	size := g.pastSeal
	if isToday {
		size = g.sealSize
	}
	ui.Row(c).Width(g.contentW).Height(g.headerH).Background(pal.Paper).AlignItems(ui.Start).
		Draw(func(p *ui.Painter, box ui.Rect) {
			x := box.X + g.spineX
			lineColor, lineW := pal.BorderStrong, float32(1)
			if isToday {
				lineColor, lineW = pal.Accent, todaySpineW(pal)
			}
			sealY := float32(g.headerH-size) / 2
			p.Fill(ui.Rect{X: x - lineW/2, Y: box.Y, W: lineW, H: sealY}, lineColor, 0)
			p.Fill(ui.Rect{X: x - lineW/2, Y: box.Y + sealY + size, W: lineW,
				H: g.headerH - sealY - size}, lineColor, 0)

			seal := ui.Rect{X: x - size/2, Y: box.Y + sealY, W: size, H: size}
			numColor := pal.Muted
			if isToday {
				p.Fill(seal, pal.Seal, 4)
				p.Stroke(inset(seal, 3), pal.Paper, 3, 1)
				numColor = pal.Paper
			} else {
				p.Stroke(seal, pal.BorderStrong, 4, 1)
			}
			span := ui.Span{Text: dayNumber(r.day), Font: "New York", Size: size * 0.545, Color: numColor}
			if w, h := p.MeasureText(seal.W, span); w > 0 {
				p.RichText(seal.X+(seal.W-w)/2, seal.Y+(seal.H-h)/2, seal.W, span)
			}
		}).
		Children(func() {
			ui.Box(c).Width(g.bodyX)
			ui.Column(c).Padding((g.headerH-size)/2+4, 0, 0, 0).Children(func() {
				ui.Text(c, t.dayLabel(r.day, today)).FontSize(g.titleSize).FontWeight(600).TextColor(pal.Ink)
				ui.Text(c, t.daySub(r.day)).Padding(3, 0, 0, 0).FontSize(g.subSize).TextColor(pal.Muted)
			})
		})
}

// entryRow 是一条记录：时间槽、脊线、正文与元信息。
func (s *State) entryRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry) {
	ev := r.entry
	isToday := ev.Entry.Day == today
	ui.Row(c).Width(g.contentW).Padding(g.rowPadY, 0, g.rowPadY, 0).AlignItems(ui.Start).
		Draw(func(p *ui.Painter, box ui.Rect) {
			x := box.X + g.spineX
			if isToday {
				p.Fill(ui.Rect{X: x - todaySpineW(pal)/2, Y: box.Y, W: todaySpineW(pal), H: box.H}, pal.Accent, 0)
			} else {
				p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: box.H}, pal.BorderStrong, 0)
			}
			// 正文首行的视觉中心：一条 10px 刻度。
			if ev.Entry.Body != "" {
				y := box.Y + g.rowPadY + 16*1.7/2
				p.Fill(ui.Rect{X: x - 5, Y: y - 0.5, W: 10, H: 1}, pal.BorderStrong, 0)
			}
		}).
		Children(func() {
			ui.Column(c).Width(g.timeSlot).Padding(2, 0, 0, 0).Children(func() {
				ui.Text(c, clock(ev.Entry)).TextAlign(ui.End).
					Font("SF Mono").FontSize(11).TextColor(pal.Muted)
			})
			ui.Box(c).Width(g.bodyX - g.timeSlot)
			ui.Column(c).Width(g.bodyW).Gap(8).Children(func() {
				if ev.Entry.Body != "" {
					ui.Text(c, ev.Entry.Body).FontSize(16).LineHeight(1.7).TextColor(pal.Ink)
				}
				if meta := metaLine(ev, t); meta != "" {
					ui.Text(c, meta).Font("SF Mono").FontSize(11).TextColor(pal.Muted)
				}
			})
		})
}

// emptyTodayRow 是今天没有记录时的一行提示；它仍在今天的红线段里。
func (s *State) emptyTodayRow(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.contentW).PaddingStart(g.bodyX).PaddingY(16).
		Draw(func(p *ui.Painter, box ui.Rect) {
			w := todaySpineW(pal)
			p.Fill(ui.Rect{X: box.X + g.spineX - w/2, Y: box.Y, W: w, H: box.H}, pal.Accent, 0)
		}).
		Children(func() {
			ui.Text(c, t.emptyToday).Width(g.bodyW).FontSize(16).LineHeight(1.7).TextColor(pal.Muted)
		})
}

// composerBlock 是「现在」刻度 + 速记行；它始终属于今天。
func (s *State) composerBlock(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Column(c).Width(g.contentW).
		Draw(func(p *ui.Painter, box ui.Rect) {
			w := todaySpineW(pal)
			p.Fill(ui.Rect{X: box.X + g.spineX - w/2, Y: box.Y, W: w, H: box.H}, pal.Accent, 0)
		}).
		Children(func() {
			s.nowTick(c, t, pal, g)
			if s.composer.expanded {
				s.composerExpanded(c, t, pal, g)
			} else {
				s.composerCollapsed(c, t, pal, g)
			}
		})
}

// nowTick 是「现在」：时间槽里两行字，一条淡朱红横线与一个圆点。
func (s *State) nowTick(c *ui.Context, t text, pal Palette, g geometry) {
	now := s.nowAt(c)
	ui.Row(c).Width(g.contentW).Height(g.nowH).AlignItems(ui.Center).
		Draw(func(p *ui.Painter, box ui.Rect) {
			y := box.Y + g.nowH/2
			x := box.X + g.spineX
			p.Fill(ui.Rect{X: x, Y: y - 0.5, W: g.bodyX + g.bodyW - x, H: 1}, pal.AccentLine, 0)
			p.Fill(ui.Rect{X: x - 3, Y: y - 3, W: 6, H: 6}, pal.Accent, 3)
		}).
		Children(func() {
			ui.Column(c).Width(g.timeSlot).Children(func() {
				ui.Text(c, t.nowLabel).Width(g.timeSlot).TextAlign(ui.End).
					FontSize(10).TextColor(pal.Muted)
				ui.Text(c, clockAt(now)).Width(g.timeSlot).TextAlign(ui.End).
					Font("SF Mono").FontSize(11).FontWeight(500).TextColor(pal.Accent)
			})
		})
}

// composerCollapsed 是 56px 的收起态：一条写作线，右侧是草稿与 ⌘↩。
func (s *State) composerCollapsed(c *ui.Context, t text, pal Palette, g geometry) {
	size := float32(17)
	if s.Draft != "" {
		size = 16
	}
	ui.Row(c).Width(g.contentW).Height(g.composerH).PaddingStart(g.bodyX).AlignItems(ui.Center).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(ui.Rect{X: box.X + g.bodyX, Y: box.Y + box.H - 0.5, W: box.W - g.bodyX, H: 1},
				pal.BorderStrong, 0)
			p.Fill(ui.Rect{X: box.X + g.bodyX - 8, Y: box.Y + (box.H-20)/2, W: 2, H: 20}, pal.Accent, 1)
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			if s.composer.focusVisible {
				p.Stroke(ui.Rect{X: box.X + g.bodyX - 2, Y: box.Y + 1,
					W: box.W - g.bodyX + 2, H: box.H - 2}, pal.Focus, 0, 2)
			}
		}).
		Children(func() {
			s.input(c, t, pal, g, size, 1, 1, 1.5)
			ui.Row(c).Grow(1).Justify(ui.End).AlignItems(ui.Center).Gap(8).Children(func() {
				if s.Draft != "" {
					ui.Text(c, t.draftLabel).FontSize(10).TextColor(pal.Muted)
				}
				// 窄窗右侧只剩 20px，按设计说明 §12 先藏提示。
				if !g.narrow {
					ui.Text(c, "⌘↩").Font("SF Mono").FontSize(10).TextColor(pal.Muted)
				}
			})
		})
}

// composerExpanded 是纸面带：3–6 行正文、右侧操作行，错误在下方。
func (s *State) composerExpanded(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Column(c).Width(g.contentW).PaddingStart(g.bodyX).PaddingY(12).
		Draw(func(p *ui.Painter, box ui.Rect) {
			band := ui.Rect{X: box.X + g.bodyX, Y: box.Y, W: box.W - g.bodyX, H: box.H}
			p.Fill(band, pal.Surface2, 0)
			p.Fill(ui.Rect{X: band.X, Y: band.Y, W: band.W, H: 1}, pal.Border, 0)
			p.Fill(ui.Rect{X: band.X, Y: band.Y + band.H - 1, W: band.W, H: 1}, pal.Border, 0)
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			if s.composer.focusVisible {
				p.Stroke(ui.Rect{X: box.X + g.bodyX - 2, Y: box.Y + 1,
					W: box.W - g.bodyX + 2, H: box.H - 2}, pal.Focus, 0, 2)
			}
		}).
		Children(func() {
			s.input(c, t, pal, g, 16, 3, 6, 1.7)
			ui.Row(c).Width(g.bandW()).Justify(ui.End).AlignItems(ui.Center).Gap(8).
				Padding(8, 0, 6, 0).Children(func() {
				ui.Text(c, "⌘↩").Font("SF Mono").FontSize(10).TextColor(pal.Muted)
				s.recordButton(c, t, pal)
			})
			if s.composer.err != "" {
				s.errorLine(c, t, pal, g)
			}
		})
}

// input 是两种状态共用的正文输入。min/max 行与行高按设计说明 §4。
func (s *State) input(c *ui.Context, t text, pal Palette, g geometry, size float32, minLines, maxLines int, lineHeight float32) {
	in := ui.TextAreaBase(c, &s.Draft).Width(g.bodyW).
		FontSize(size).LineHeight(lineHeight).Lines(minLines, maxLines).
		Placeholder(t.placeholder).PlaceholderColor(withAlpha(pal.Muted, 0.62)).
		Label(t.composerName)
	in.OnClick(func() {
		// 鼠标聚焦只显示光标，不画焦点环（设计说明 §4.1）。
		s.composer.ring = false
		if !s.composer.expanded {
			s.composer.expanded = true
			c.Invalidate()
		}
	})
	in.OnChange(func() {
		s.composer.dirty = true
		s.composer.err = ""
		s.composer.expanded = true
	})
	if s.composer.focusNow {
		in.Focus()
		s.composer.focusNow = false
	}
	if !in.Focused() {
		s.composer.ring = false
	}
	s.composer.focusVisible = s.composer.ring || in.FocusVisible()
	s.composer.composing = in.Composing()
}

func (s *State) recordButton(c *ui.Context, t text, pal Palette) {
	can := s.Actions != nil && strings.TrimSpace(s.Draft) != "" && !s.composer.submitting
	color := pal.Ink
	if !can {
		color = pal.Muted
	}
	b := ui.ButtonBase(c).Height(28).Padding(0, 10).Radius(4).
		Border(1, color).Label(t.record)
	if !can {
		b = b.Disabled(true)
	}
	b.Children(func() {
		ui.Text(c, t.record).FontSize(12).FontWeight(600).TextColor(color)
	})
	if b.Clicked() && can {
		s.submit(c)
	}
}

func (s *State) errorLine(c *ui.Context, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.bandW()).AlignItems(ui.Start).Gap(8).Padding(6, 0, 0, 0).Children(func() {
		ui.Box(c).Width(1).Height(16).Background(pal.Danger)
		ui.Text(c, s.composer.err).Grow(1).FontSize(12).LineHeight(1.4).TextColor(pal.Danger)
		r := ui.ButtonBase(c).Padding(0, 2).Label(t.retry)
		r.Children(func() {
			ui.Text(c, t.retry).FontSize(12).FontWeight(600).TextColor(pal.Danger)
		})
		if r.Clicked() {
			s.submit(c)
		}
	})
}

// metaLine 是记录下方的一行元信息：标签与附件数量。
func metaLine(ev app.EntryView, t text) string {
	parts := make([]string, 0, len(ev.Tags)+1)
	for _, tag := range ev.Tags {
		parts = append(parts, "#"+tag.Name)
	}
	line := strings.Join(parts, "  ")
	if n := len(ev.Attachments); n > 0 {
		if line != "" {
			line += "   · "
		}
		line += t.attachments(n)
	}
	return line
}

// clock 按记录发生时的时区偏移显示时间。
func clock(e model.Entry) string {
	return e.CreatedAt.In(time.FixedZone("", e.TZOffsetMin*60)).Format("15:04")
}

func clockAt(t time.Time) string { return t.Format("15:04") }

// todaySpineW 是今天脊线的宽度：浅色 2px，深色 1px。
func todaySpineW(pal Palette) float32 {
	if pal.Dark {
		return 1
	}
	return 2
}

// dayNumber 返回印章上的日：26。
func dayNumber(d model.Day) string {
	tm := d.Time(time.Local)
	if tm.IsZero() {
		return "?"
	}
	return fmt.Sprintf("%02d", tm.Day())
}

func inset(r ui.Rect, by float32) ui.Rect {
	return ui.Rect{X: r.X + by, Y: r.Y + by, W: r.W - 2*by, H: r.H - 2*by}
}
