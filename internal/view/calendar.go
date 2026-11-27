package view

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

const jumpFlashDuration = 450 * time.Millisecond

// openCalendar 打开月历跳转浮层，默认定位到 focusDay 所在月份（为空则用当前/已跳日）。
func (s *State) openCalendar(c *ui.Context, focusDay model.Day) {
	if s.trash != nil || s.Host != HostMain {
		return
	}
	if s.search.open || s.searchActive() {
		s.clearSearch(c)
	}
	ref := s.nowAt(c)
	if focusDay == "" {
		focusDay = s.jumpedDay
	}
	if focusDay != "" {
		if tm := focusDay.Time(time.Local); !tm.IsZero() {
			ref = tm
		}
	}
	s.calendarYear = ref.Year()
	s.calendarMonth = ref.Month()
	s.calendarOpen = true
	s.filterOpen = false
	s.loadDays(c)
	c.Invalidate()
}

func (s *State) loadDays(c *ui.Context) {
	if s.daysLoaded || s.daysLoading || s.Actions == nil {
		return
	}
	s.daysLoading = true
	s.Actions.Days(func(list []model.Day, err error) {
		s.daysLoading = false
		if err == nil {
			s.days = list
			s.daysLoaded = true
		}
		c.Invalidate()
	})
}

func (s *State) availableDays() map[model.Day]bool {
	out := make(map[model.Day]bool, len(s.days)+len(s.Entries))
	for _, d := range s.days {
		out[d] = true
	}
	for _, ev := range s.Entries {
		out[ev.Entry.Day] = true
	}
	return out
}

func (s *State) shiftCalendarMonth(delta int) {
	t := time.Date(s.calendarYear, s.calendarMonth+time.Month(delta), 1, 0, 0, 0, 0, time.Local)
	s.calendarYear = t.Year()
	s.calendarMonth = t.Month()
}

func (s *State) triggerJumpFlash(c *ui.Context, day model.Day) {
	s.jumpFlashDay = day
	s.jumpFlashUntil = c.Now().Add(jumpFlashDuration)
}

func (s *State) expireJumpFlash(c *ui.Context) {
	if s.jumpFlashDay == "" {
		return
	}
	now := c.Now()
	if !now.Before(s.jumpFlashUntil) {
		s.jumpFlashDay = ""
		s.jumpFlashUntil = time.Time{}
		return
	}
	c.After(s.jumpFlashUntil.Sub(now))
}

func (s *State) jumpToDay(c *ui.Context, day model.Day) {
	s.calendarOpen = false
	today := model.DayOf(s.nowAt(c))
	if day == today {
		s.backToToday(c)
		return
	}

	// 已在当前加载列表内时直接定位，避免多余查询。
	for _, ev := range s.Entries {
		if ev.Entry.Day == day {
			s.pendingJumpDay = day
			s.triggerJumpFlash(c, day)
			c.Invalidate()
			return
		}
	}

	if s.Actions == nil {
		return
	}
	s.loadingMore = true
	s.loadingSince = c.Now()
	s.loadingShown = false
	s.Actions.TimelineUpto(day, func(page app.TimelinePage, err error) {
		s.loadingMore = false
		s.loadingSince = time.Time{}
		s.loadingShown = false
		if err != nil {
			s.showError(s.text().loadFailed, func() { s.errBar = nil; s.jumpToDay(c, day) })
			c.Invalidate()
			return
		}
		s.Entries = page.Entries
		s.Next = page.Next
		s.jumpedDay = day
		s.selected = -1
		s.composer.scrollTop = true
		s.triggerJumpFlash(c, day)
		c.Invalidate()
	})
}

func (s *State) backToToday(c *ui.Context) {
	s.calendarOpen = false
	today := model.DayOf(s.nowAt(c))
	if s.jumpedDay == "" {
		s.composer.scrollTop = true
		s.triggerJumpFlash(c, today)
		c.Invalidate()
		return
	}
	if s.Actions == nil {
		s.jumpedDay = ""
		s.composer.scrollTop = true
		s.triggerJumpFlash(c, today)
		c.Invalidate()
		return
	}
	s.loadingMore = true
	s.loadingSince = c.Now()
	s.loadingShown = false
	s.Actions.FirstPage(func(page app.TimelinePage, err error) {
		s.loadingMore = false
		s.loadingSince = time.Time{}
		s.loadingShown = false
		if err != nil {
			s.showError(s.text().loadFailed, func() { s.errBar = nil; s.backToToday(c) })
			c.Invalidate()
			return
		}
		s.Entries = page.Entries
		s.Next = page.Next
		s.jumpedDay = ""
		s.selected = -1
		s.composer.scrollTop = true
		s.triggerJumpFlash(c, today)
		c.Invalidate()
	})
}

// calendarButton 是顶栏的日期跳转图标按钮。
func (s *State) calendarButton(c *ui.Context, t text, pal Palette) ui.Element {
	tint := pal.Muted
	if s.calendarOpen || s.jumpedDay != "" {
		tint = pal.Accent
	}
	tip := t.jumpToDate + " ⌘K"
	b := iconButtonTint(c, pal, iconCalendar, t.jumpToDate, tip, controlIcon, 15, tint)
	if b.Clicked() {
		if s.calendarOpen {
			s.calendarOpen = false
			c.Invalidate()
		} else {
			s.openCalendar(c, "")
		}
	}
	return b
}

// calendarPopover 是按月浏览历史并跳转的轻量月历浮层（设计说明 §6.3）。
func (s *State) calendarPopover(c *ui.Context, anchor ui.Element, t text, pal Palette) {
	now := s.nowAt(c)
	today := model.DayOf(now)
	if s.calendarYear == 0 || s.calendarMonth == 0 {
		s.calendarYear = now.Year()
		s.calendarMonth = now.Month()
	}
	year, month := s.calendarYear, s.calendarMonth
	avail := s.availableDays()

	first := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
	offset := int(first.Weekday())
	canNext := year < now.Year() || (year == now.Year() && month < now.Month())

	monthEntries := 0
	for d := 1; d <= daysInMonth; d++ {
		day := model.Day(fmt.Sprintf("%04d-%02d-%02d", year, month, d))
		if avail[day] {
			monthEntries++
		}
	}

	const (
		popW   = float32(260)
		innerW = float32(236)
		cell   = float32(32)
		gap    = float32(2)
	)

	ui.PopoverBase(c, anchor, &s.calendarOpen, func(panel ui.Element) {
		panel.Width(popW).Padding(12).Radius(radiusCard).Background(pal.Paper).
			Border(1, pal.Border).Children(func() {
			// 月份标题 + 左右切月
			title := i18n.FormatDate(string(t.lang), first, i18n.DateOptions{Skeleton: "yMMMM"})
			ui.Row(c).Width(innerW).Height(28).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).Grow(1).FontSize(13).FontWeight(600).TextColor(pal.Ink)
				prev := iconButtonSized(c, pal, iconChevronL, t.prevMonth, t.prevMonth, 24, 13)
				if prev.Clicked() {
					s.shiftCalendarMonth(-1)
					c.Invalidate()
				}
				next := iconButtonTint(c, pal, iconChevronR, t.nextMonth, t.nextMonth, 24, 13,
					func() ui.Color {
						if canNext {
							return pal.Muted
						}
						return withAlpha(pal.Muted, 0.30)
					}())
				if !canNext {
					next = next.Disabled(true)
				}
				if canNext && next.Clicked() {
					s.shiftCalendarMonth(1)
					c.Invalidate()
				}
			})

			// 星期标题行
			weekdays := []string{"日", "一", "二", "三", "四", "五", "六"}
			if t.lang == LangEn {
				weekdays = []string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}
			}
			ui.Row(c).Width(innerW).Padding(6, 0, 4, 0).Gap(gap).Children(func() {
				for _, wd := range weekdays {
					ui.Box(c).Width(cell).Height(18).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						ui.Text(c, wd).FontSize(sizeMicro).TextColor(pal.Muted)
					})
				}
			})

			// 日历格子
			totalCells := offset + daysInMonth
			rows := (totalCells + 6) / 7
			ui.Column(c).Width(innerW).Gap(gap).Children(func() {
				for r := 0; r < rows; r++ {
					ui.Row(c).Width(innerW).Gap(gap).Children(func() {
						for col := 0; col < 7; col++ {
							idx := r*7 + col
							d := idx - offset + 1
							if d < 1 || d > daysInMonth {
								ui.Box(c).Width(cell).Height(cell)
								continue
							}
							day := model.Day(fmt.Sprintf("%04d-%02d-%02d", year, month, d))
							isToday := day == today
							hasEntry := avail[day]
							enabled := isToday || hasEntry
							isSelected := (s.jumpedDay != "" && day == s.jumpedDay) || (s.jumpedDay == "" && isToday)

							b := ui.ButtonBase(c).Width(cell).Height(cell).Radius(radiusControl).
								AlignItems(ui.Center).Justify(ui.Center).
								Label(t.dayLabel(day, today))
							if hasEntry {
								b = b.Description(t.hasEntries)
							}
							if !enabled {
								b = b.Disabled(true)
							} else {
								b = b.Cursor(ui.CursorPointer)
							}
							hover := enabled && b.Hovered()
							pressed := enabled && b.Pressed()
							targetBg := ui.Transparent
							switch {
							case isSelected:
								targetBg = pal.Selection
							case pressed:
								targetBg = pal.SurfacePressed
							case hover:
								targetBg = pal.SurfaceHover
							}
							if bg := b.AnimateColor("cal-day-bg", targetBg, hoverAnim); bg.A > 0 {
								b = b.Background(bg)
							}
							if enabled {
								b = pressFeedback(b)
							}
							if isToday && !isSelected {
								b = b.Border(1.5, pal.Focus)
							}
							if b.FocusVisible() {
								b = b.DrawOver(func(p *ui.Painter, box ui.Rect) {
									p.Stroke(inset(box, 1), pal.Focus, radiusControl, 2)
								})
							}

							b.Children(func() {
								ui.Column(c).AlignItems(ui.Center).Justify(ui.Center).Gap(2).Children(func() {
									fg := withAlpha(pal.Muted, 0.35)
									weight := 400
									if enabled {
										fg = pal.Ink
									}
									if isToday || isSelected {
										weight = 600
									}
									ui.Text(c, strconv.Itoa(d)).Font(fontMono).FontSize(11.5).
										FontWeight(weight).TextColor(fg)
									dotColor := ui.Color{}
									if hasEntry {
										dotColor = pal.Muted
										if isToday || isSelected {
											dotColor = pal.Accent
										}
									}
									ui.Box(c).Width(3).Height(3).Radius(1.5).Background(dotColor)
								})
							})
							if enabled && b.Clicked() {
								s.jumpToDay(c, day)
							}
						}
					})
				}
			})

			// 底部：本月有记录天数 + 回到今天
			ui.Box(c).Width(innerW).Height(1).Background(pal.Border).MarginY(8)
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Children(func() {
				count := len(avail)
				if !s.daysLoaded && len(s.days) == 0 && monthEntries > 0 {
					count = monthEntries
				}
				ui.Text(c, t.historyDaysCount(count)).FontSize(sizeMicro).TextColor(pal.Muted)
				ui.Box(c).Grow(1)
				todayBtn := ui.ButtonBase(c).Height(24).Padding(0, 8).Radius(radiusControl).Label(t.today)
				todayBtn = paperHover(todayBtn, pal, true)
				todayBtn.Children(func() {
					ui.Text(c, t.today).FontSize(sizeMeta).FontWeight(500).TextColor(pal.Accent)
				})
				if todayBtn.Clicked() {
					s.jumpToDay(c, today)
				}
			})
		})
	})
}

// jumpBannerRow 在跳转到更早分页的历史日期时，顶部提供轻量的"回到今天"入口。
func (s *State) jumpBannerRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.contentW).Padding(10, 0, 4, 0).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(box, pal.Paper, 0)
		}).
		Children(func() {
			ui.Box(c).Width(g.bandX())
			ui.Row(c).Width(g.bandW()).Padding(8, 10, 8, 12).Radius(radiusCard).
				Background(pal.Surface).Border(1, pal.Border).AlignItems(ui.Center).Gap(8).
				Children(func() {
					ui.Icon(c, iconCalendar).Size(13, 13).TextColor(pal.Muted)
					ui.Text(c, t.historyFromDay(t.dayLabel(r.day, today))).Grow(1).
						FontSize(sizeSmall).TextColor(pal.Muted)
					b := ui.ButtonBase(c).Height(24).Padding(0, 10).Radius(radiusControl).
						Label(t.backToToday)
					b = filledButtonHover(b, pal, true)
					b = paperFocus(b, pal)
					b.Children(func() {
						ui.Text(c, t.backToToday).FontSize(sizeMeta).FontWeight(500).TextColor(pal.Ink)
					})
					if b.Clicked() {
						s.backToToday(c)
					}
				})
		})
}
