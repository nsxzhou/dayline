package view

import (
	"fmt"
	"strconv"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

const jumpFlashDuration = 450 * time.Millisecond

// openCalendar 打开月历跳转浮层，默认定位到 focusDay 所在月份（为空则用当前/已跳日）。
func (s *State) openCalendar(focusDay model.Day) {
	sig := s.sig()
	if sig.trashActive.Peek() || s.Host != HostMain {
		return
	}
	if sig.searchOpen.Peek() || s.searchActive() {
		s.clearSearch()
	}
	ref := s.nowAt()
	if focusDay == "" {
		focusDay = sig.jumpedDay.Peek()
	}
	if focusDay != "" {
		if tm := focusDay.Time(time.Local); !tm.IsZero() {
			ref = tm
		}
	}
	sig.calendarYear.Set(ref.Year())
	sig.calendarMonth.Set(ref.Month())
	sig.calendarOpen.Set(true)
	sig.filterOpen.Set(false)
	s.loadDays()
}

func (s *State) loadDays() {
	sig := s.sig()
	if sig.daysLoaded.Peek() || sig.daysLoading || s.Actions == nil {
		return
	}
	sig.daysLoading = true
	s.Actions.Days(func(list []model.Day, err error) {
		sig.daysLoading = false
		if err == nil {
			sig.days.Set(list)
			sig.daysLoaded.Set(true)
		}
	})
}

func availableDaysMap(days []model.Day, entries []app.EntryView) map[model.Day]bool {
	out := make(map[model.Day]bool, len(days)+len(entries))
	for _, d := range days {
		out[d] = true
	}
	for _, ev := range entries {
		out[ev.Entry.Day] = true
	}
	return out
}

func (s *State) shiftCalendarMonth(delta int) {
	sig := s.sig()
	t := time.Date(sig.calendarYear.Peek(), sig.calendarMonth.Peek()+time.Month(delta), 1, 0, 0, 0, 0, time.Local)
	sig.calendarYear.Set(t.Year())
	sig.calendarMonth.Set(t.Month())
}

func (s *State) triggerJumpFlash(day model.Day) {
	c := ui.Current()
	sig := s.sig()
	stopTimer(&sig.jumpFlashTimer)
	sig.jumpFlashDay.Set(day)
	if c == nil {
		return
	}
	sig.jumpFlashTimer = c.After(jumpFlashDuration, func() {
		sig.jumpFlashTimer = nil
		if sig.jumpFlashDay.Peek() == day {
			sig.jumpFlashDay.Set("")
		}
	})
}

func (s *State) jumpToDay(day model.Day) {
	c := ui.Current()
	sig := s.sig()
	sig.calendarOpen.Set(false)
	today := s.todayModel()
	if day == today {
		s.backToToday()
		return
	}

	// 已在当前加载列表内时直接定位，避免多余查询。
	for _, ev := range sig.entries.Peek() {
		if ev.Entry.Day == day {
			sig.pendingJump.Set(day)
			s.triggerJumpFlash(day)
			return
		}
	}

	if s.Actions == nil {
		return
	}
	s.beginLoading(c)
	s.Actions.TimelineUpto(day, func(page app.TimelinePage, err error) {
		s.endLoading()
		if err != nil {
			s.showError(s.text().loadFailed, func() {
				sig.errBar.Set(nil)
				s.jumpToDay(day)
			})
			return
		}
		s.setEntries(page.Entries, page.Next)
		sig.jumpedDay.Set(day)
		sig.selectedID.Set("")
		sig.keyboardNav.Set(false)
		sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
		s.triggerJumpFlash(day)
	})
}

func (s *State) backToToday() {
	c := ui.Current()
	sig := s.sig()
	sig.calendarOpen.Set(false)
	today := s.todayModel()
	if sig.jumpedDay.Peek() == "" {
		sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
		s.triggerJumpFlash(today)
		return
	}
	if s.Actions == nil {
		sig.jumpedDay.Set("")
		sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
		s.triggerJumpFlash(today)
		return
	}
	s.beginLoading(c)
	s.Actions.FirstPage(func(page app.TimelinePage, err error) {
		s.endLoading()
		if err != nil {
			s.showError(s.text().loadFailed, func() {
				sig.errBar.Set(nil)
				s.backToToday()
			})
			return
		}
		s.setEntries(page.Entries, page.Next)
		sig.jumpedDay.Set("")
		sig.selectedID.Set("")
		sig.keyboardNav.Set(false)
		sig.scrollToTop.Update(func(n uint64) uint64 { return n + 1 })
		s.triggerJumpFlash(today)
	})
}

// calendarButton 是顶栏的日期跳转图标按钮。
func (s *State) calendarButton(texts *ui.Memo[text]) ui.Element {
	sig := s.sig()
	active := func() bool { return sig.calendarOpen.Get() || sig.jumpedDay.Get() != "" }
	b := iconButtonTint(
		iconCalendar,
		func() string { return texts.Get().jumpToDate },
		func() string { return texts.Get().jumpToDate + " ⌘K" },
		controlIcon, 15,
		func() style.Color {
			if active() {
				return style.Palette.Accent
			}
			return style.Palette.TextMuted
		},
	)
	b.Style(style.When(active, style.Background(colPinActiveBg)))
	b.OnClick(func() {
		if sig.calendarOpen.Peek() {
			sig.calendarOpen.Set(false)
		} else {
			s.openCalendar("")
		}
	})
	return b
}

// calendarPopover 是按月浏览历史并跳转的轻量月历浮层。
func (s *State) calendarPopover(anchor ui.Element, texts *ui.Memo[text]) {
	sig := s.sig()
	const (
		popW   = float32(260)
		innerW = float32(236)
		cell   = float32(32)
		gap    = float32(2)
	)

	canNext := func(year int, month time.Month, now time.Time) bool {
		return year < now.Year() || (year == now.Year() && month < now.Month())
	}

	ui.PopoverBase(anchor, sig.calendarOpen, func(panel ui.Element) {
		panel.Style(stylePopoverPanel, style.Width(popW), style.Padding(12)).Children(func() {
			// 月份标题 + 左右切月
			ui.Row().Style(style.Width(innerW), style.Height(28), style.Align(style.Center)).Children(func() {
				ui.Text(func() string {
					year := sig.calendarYear.Get()
					month := sig.calendarMonth.Get()
					if year == 0 || month == 0 {
						now := s.nowAtSig()
						year, month = now.Year(), now.Month()
					}
					first := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
					return i18n.FormatDate(string(texts.Get().lang), first, i18n.DateOptions{Skeleton: "yMMMM"})
				}).Style(styleTabularNum, style.Grow(1), style.FontSize(13), style.FontWeight(style.Semibold), style.TextColor(style.Palette.Text))

				iconButtonSized(
					iconChevronL,
					func() string { return texts.Get().prevMonth },
					func() string { return texts.Get().prevMonth },
					24, 13,
				).OnClick(func() {
					s.shiftCalendarMonth(-1)
				})

				nextDisabled := func() bool {
					year := sig.calendarYear.Get()
					month := sig.calendarMonth.Get()
					now := s.nowAtSig()
					if year == 0 || month == 0 {
						year, month = now.Year(), now.Month()
					}
					return !canNext(year, month, now)
				}
				iconButtonTint(
					iconChevronR,
					func() string { return texts.Get().nextMonth },
					func() string { return texts.Get().nextMonth },
					24, 13,
					func() style.Color {
						if !nextDisabled() {
							return style.Palette.TextMuted
						}
						return colDisabledArrow
					},
				).Disabled(nextDisabled).OnClick(func() {
					now := s.nowAt()
					year := sig.calendarYear.Peek()
					month := sig.calendarMonth.Peek()
					if canNext(year, month, now) {
						s.shiftCalendarMonth(1)
					}
				})
			})

			// 星期标题行
			ui.Row().Style(style.Width(innerW), style.Padding(6, 0, 4, 0), style.Gap(gap)).Children(func() {
				zhNames := [7]string{"日", "一", "二", "三", "四", "五", "六"}
				enNames := [7]string{"Su", "Mo", "Tu", "We", "Th", "Fr", "Sa"}
				for i := 0; i < 7; i++ {
					i := i
					ui.Box().Style(style.Width(cell), style.Height(18), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text(func() string {
							if texts.Get().lang == LangEn {
								return enNames[i]
							}
							return zhNames[i]
						}).Style(style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
					})
				}
			})

			// 日历格子 + 底部统计
			ui.Dynamic(func() {
				t := texts.Get()
				now := s.nowAtSig()
				today := model.DayOf(now)
				year := sig.calendarYear.Get()
				month := sig.calendarMonth.Get()
				if year == 0 || month == 0 {
					year, month = now.Year(), now.Month()
				}
				avail := availableDaysMap(sig.days.Get(), sig.entries.Get())
				jumped := sig.jumpedDay.Get()
				daysLoaded := sig.daysLoaded.Get()

				first := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
				daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
				offset := int(first.Weekday())

				monthEntries := 0
				for d := 1; d <= daysInMonth; d++ {
					day := model.Day(fmt.Sprintf("%04d-%02d-%02d", year, month, d))
					if avail[day] {
						monthEntries++
					}
				}

				totalCells := offset + daysInMonth
				rows := (totalCells + 6) / 7
				ui.Column().Style(style.Width(innerW), style.Gap(gap)).Children(func() {
					for r := 0; r < rows; r++ {
						ui.Row().Style(style.Width(innerW), style.Gap(gap)).Children(func() {
							for col := 0; col < 7; col++ {
								idx := r*7 + col
								d := idx - offset + 1
								if d < 1 || d > daysInMonth {
									ui.Box().Style(style.Width(cell), style.Height(cell))
									continue
								}
								day := model.Day(fmt.Sprintf("%04d-%02d-%02d", year, month, d))
								isToday := day == today
								hasEntry := avail[day]
								enabled := isToday || hasEntry
								isSelected := (jumped != "" && day == jumped) || (jumped == "" && isToday)

								var attrs []style.Attr
								attrs = append(attrs,
									style.Width(cell), style.Height(cell),
									style.Radius(radiusControl),
									style.Align(style.Center), style.Justify(style.Center),
								)
								if isSelected {
									attrs = append(attrs,
										style.Background(style.Palette.Selection),
										style.BorderWidth(1),
										style.BorderColor(colAccentBorder),
									)
								} else if enabled {
									attrs = append(attrs,
										style.Cursor(style.CursorPointer),
										style.Hover(style.Background(style.Palette.SurfaceHover)),
										style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.97)),
										ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
									)
								}
								if isToday && !isSelected {
									attrs = append(attrs, style.BorderWidth(1.25), style.BorderColor(style.Palette.Accent))
								}

								b := ui.ButtonBase().Style(attrs...).FocusRingOffset(-1).Label(t.dayLabel(day, today))
								if hasEntry {
									b = b.Description(t.hasEntries)
								}
								if !enabled {
									b = b.Disabled(true)
								} else {
									b = b.OnClick(func() {
										s.jumpToDay(day)
									})
								}

								b.Children(func() {
									ui.Column().Style(style.Align(style.Center), style.Justify(style.Center), style.Gap(2)).Children(func() {
										fg := colDisabledDay
										weight := style.Weight(400)
										if enabled {
											fg = style.Palette.Text
										}
										if isSelected {
											fg = style.Palette.Accent
											weight = style.Weight(600)
										} else if isToday {
											weight = style.Weight(600)
										}
										ui.Text(strconv.Itoa(d)).Style(styleMonoNum, style.FontSize(11.5), style.FontWeight(weight), style.TextColor(fg))

										dotColor := style.Transparent
										if hasEntry {
											dotColor = style.Palette.TextMuted
											if isToday || isSelected {
												dotColor = style.Palette.Accent
											}
										}
										ui.Box().Style(style.Width(3.5), style.Height(3.5), style.Radius(1.75), style.Background(dotColor))
									})
								})
							}
						})
					}
				})

				// 底部：本月有记录天数 + 回到今天
				ui.Box().Style(style.Width(innerW), style.Height(1), style.Background(style.Palette.Border), style.Margin(8, 0, 8, 0))
				ui.Row().Style(style.Width(innerW), style.Align(style.Center)).Children(func() {
					count := len(avail)
					if !daysLoaded && monthEntries > 0 {
						count = monthEntries
					}
					ui.Text(t.historyDaysCount(count)).Style(styleTabularNum, style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
					ui.Box().Style(style.Grow(1))
					ui.ButtonBase().
						Style(style.Height(24), style.Padding(0, 9), style.Radius(radiusControl), stylePaperHover).
						Label(t.today).
						OnClick(func() {
							s.jumpToDay(today)
						}).
						Children(func() {
							ui.Text(t.today).Style(style.FontSize(sizeMeta), style.FontWeight(style.Medium), style.TextColor(style.Palette.Accent))
						})
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: 6})
}

// jumpBannerRow 在跳转到更早分页的历史日期时，顶部提供轻量的"回到今天"入口。
func (s *State) jumpBannerRow(r row, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	ui.Row().Style(
		style.Width(func() float32 { return g.Get().contentW }),
		style.Padding(10, 0, 4, 0),
		style.Background(style.Palette.Background),
	).Children(func() {
		ui.Box().Style(style.Width(func() float32 { return g.Get().bodyX }))
		ui.Row().Style(
			style.Width(func() float32 { return g.Get().bodyW }),
			style.Padding(8, 10, 8, 12),
			style.Radius(radiusCard),
			style.Background(style.Palette.Surface),
			style.Shadow(style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true}),
			style.Align(style.Center),
			style.Gap(8),
		).Children(func() {
			ui.Icon(iconCalendar).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.Accent))
			ui.Text(func() string {
				t := texts.Get()
				return t.historyFromDay(t.dayLabel(r.day, s.todayModelSig()))
			}).Style(styleTabularNum, style.Grow(1), style.FontSize(sizeSmall), style.TextColor(style.Palette.TextMuted))

			ui.ButtonBase().
				Style(style.Height(24), style.Padding(0, 10), style.Radius(radiusControl), styleElevatedPillHover).
				Label(func() string { return texts.Get().backToToday }).
				OnClick(s.backToToday).
				Children(func() {
					ui.Text(func() string { return texts.Get().backToToday }).
						Style(style.FontSize(sizeMeta), style.FontWeight(style.Medium), style.TextColor(style.Palette.Text))
				})
		})
	})
}
