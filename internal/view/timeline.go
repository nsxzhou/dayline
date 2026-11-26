// Package view 是 MyGo 的视图函数：状态进、界面出。
//
// 视图不做 IO、不开 goroutine、不持有跨帧的可变引用；所有数据由用例层
// 预先取好。列表一律用 ui.List 虚拟化，按天分组的标题用 ListState.Header。
package view

import (
	"fmt"
	"strings"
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

// State 是主窗口的全部界面状态。
type State struct {
	Entries []app.EntryView // 已按 day 倒序、组内时间倒序排好
	Draft   string
	Now     time.Time
	Theme   ThemeMode
	Lang    Lang

	list ui.ListState
}

type row struct {
	header bool
	day    model.Day
	entry  app.EntryView
}

func (s *State) today() model.Day {
	if s.Now.IsZero() {
		return model.DayOf(time.Now())
	}
	return model.DayOf(s.Now)
}

func (s *State) rows() []row {
	out := make([]row, 0, len(s.Entries)+4)
	var last model.Day
	for _, ev := range s.Entries {
		if ev.Entry.Day != last {
			out = append(out, row{header: true, day: ev.Entry.Day})
			last = ev.Entry.Day
		}
		out = append(out, row{entry: ev})
	}
	return out
}

// View 画主窗口。
func (s *State) View(c *ui.Context) {
	dark := s.Theme == ThemeDark || (s.Theme == ThemeAuto && c.Theme().Dark)
	pal := PaletteFor(dark)
	c.SetTheme(pal.Theme())
	t := textFor(s.Lang)
	today := s.today()
	rows := s.rows()

	s.list.Header = func(i int) bool { return rows[i].header }
	s.list.Key = func(i int) any {
		if rows[i].header {
			return "day:" + string(rows[i].day)
		}
		return rows[i].entry.Entry.ID
	}
	s.list.Label = func(i int) string {
		if rows[i].header {
			return t.dayLabel(rows[i].day, today) + " " + t.daySub(rows[i].day)
		}
		e := rows[i].entry.Entry
		return clock(e) + " " + e.Body
	}

	ui.Column(c).Fill().Background(pal.Paper).Children(func() {
		if len(rows) == 0 {
			ui.Column(c).Fill().Center().Gap(8).Children(func() {
				ui.Text(c, t.emptyTitle).FontSize(17).TextColor(pal.Ink)
				ui.Text(c, t.emptyHint).FontSize(13).TextColor(pal.Muted)
			})
			return
		}
		ui.Column(c).Fill().AlignItems(ui.Center).Children(func() {
			ui.Column(c).Fill().MaxWidth(contentMaxW).Children(func() {
				ui.List(c, &s.list, len(rows), func(i int) {
					if rows[i].header {
						s.headerRow(c, rows[i], today, t, pal)
					} else {
						s.entryRow(c, rows[i], today, t, pal)
					}
				}).Fill()
			})
		})
	})
}

// headerRow 是 84px 的日期头：朱红印章压在脊线上，右侧是日期两行字。
func (s *State) headerRow(c *ui.Context, r row, today model.Day, t text, pal Palette) {
	isToday := r.day == today
	ui.Row(c).Height(headerH).Background(pal.Paper).AlignItems(ui.Start).
		Draw(func(p *ui.Painter, box ui.Rect) {
			x := box.X + spineX
			lineColor, lineW := pal.Border, float32(1)
			if isToday {
				lineColor, lineW = pal.Seal, 2
			}
			sealY := float32(headerH-sealSize) / 2
			p.Fill(ui.Rect{X: x - lineW/2, Y: box.Y, W: lineW, H: sealY}, lineColor, 0)
			p.Fill(ui.Rect{X: x - lineW/2, Y: box.Y + sealY + sealSize, W: lineW,
				H: headerH - sealY - sealSize}, lineColor, 0)

			seal := ui.Rect{X: x - sealSize/2, Y: box.Y + sealY, W: sealSize, H: sealSize}
			numColor := pal.Seal
			if isToday {
				p.Fill(seal, pal.Seal, 4)
				p.Stroke(inset(seal, 3), pal.Paper, 3, 1)
				numColor = pal.Paper
			} else {
				p.Stroke(seal, pal.Seal, 4, 1.5)
			}
			span := ui.Span{Text: dayNumber(r.day), Font: "New York", Size: 22, Color: numColor}
			if w, h := p.MeasureText(seal.W, span); w > 0 {
				p.RichText(seal.X+(seal.W-w)/2, seal.Y+(seal.H-h)/2, seal.W, span)
			}
		}).
		Children(func() {
			ui.Box(c).Width(bodyX)
			ui.Column(c).Padding((headerH-sealSize)/2+4, 0, 0, 0).Children(func() {
				ui.Text(c, t.dayLabel(r.day, today)).FontSize(17).TextColor(pal.Ink)
				ui.Text(c, t.daySub(r.day)).Padding(3, 0, 0, 0).FontSize(11).TextColor(pal.Muted)
			})
		})
}

// entryRow 是一条记录：时间槽、脊线、正文与元信息。
func (s *State) entryRow(c *ui.Context, r row, today model.Day, t text, pal Palette) {
	ev := r.entry
	isToday := ev.Entry.Day == today
	ui.Row(c).Padding(rowPadY, 0, rowPadY, 0).AlignItems(ui.Start).
		Draw(func(p *ui.Painter, box ui.Rect) {
			x := box.X + spineX
			if isToday {
				p.Fill(ui.Rect{X: x - 1, Y: box.Y, W: 2, H: box.H}, pal.Seal, 0)
			} else {
				p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: box.H}, pal.Border, 0)
			}
		}).
		Children(func() {
			ui.Column(c).Width(timeSlot).Padding(2, 0, 0, 0).Children(func() {
				ui.Text(c, clock(ev.Entry)).TextAlign(ui.End).
					Font("SF Mono").FontSize(11).TextColor(pal.Muted)
			})
			ui.Box(c).Width(bodyX - timeSlot)
			ui.Column(c).Width(bodyW).Gap(8).Children(func() {
				if ev.Entry.Body != "" {
					ui.Text(c, ev.Entry.Body).FontSize(16).LineHeight(1.7).TextColor(pal.Ink)
				}
				if meta := metaLine(ev, t); meta != "" {
					ui.Text(c, meta).Font("SF Mono").FontSize(11).TextColor(pal.Muted)
				}
			})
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
