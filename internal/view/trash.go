package view

import (
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

// trashRetention 是「可清理」的界限。超过 30 天的条目可以由用户确认后清理，
// 不自动删除。
const trashRetention = 30 * 24 * time.Hour

// trashReturnState 是退出回收站后要回去的视口与选中。
type trashReturnState struct {
	anchorID   string
	selectedID string
}

func trashCutoff(now time.Time) time.Time { return now.Add(-trashRetention) }

func cleanableEntry(ev app.EntryView, now time.Time) bool {
	return ev.Entry.DeletedAt != nil && ev.Entry.DeletedAt.Before(trashCutoff(now))
}

func cleanableCount(entries []app.EntryView, now time.Time) int {
	n := 0
	for _, ev := range entries {
		if cleanableEntry(ev, now) {
			n++
		}
	}
	return n
}

func deletionDay(ev app.EntryView) model.Day {
	if ev.Entry.DeletedAt == nil {
		return ev.Entry.Day
	}
	return model.Day(ev.Entry.DeletedAt.In(time.Local).Format("2006-01-02"))
}

func (s *State) trashClock(ev app.EntryView, f TimeFormat, lang Lang) string {
	if ev.Entry.DeletedAt == nil {
		return ""
	}
	return formatClock(ev.Entry.DeletedAt.In(time.Local), f, string(lang))
}

// enterTrash 切到回收站，记住时间线的视口与选中。
func (s *State) enterTrash() {
	sig := s.sig()
	if sig.trashActive.Peek() {
		return
	}
	anchor := s.firstVisibleEntryID()
	selected := s.selectedEntryID()
	if sig.searchOpen.Peek() || s.searchActive() {
		s.clearSearch()
	}
	sig.composerFocused.Set(false)
	sig.composerRing.Set(false)
	sig.trashAnchorID = anchor
	sig.trashReturn = &trashReturnState{anchorID: anchor, selectedID: selected}
	sig.trashEntries.Set(nil)
	sig.trashExpanded = make(map[string]*ui.Signal[bool])
	sig.trashLoading.Set(true)
	sig.trashLoaded.Set(false)
	sig.trashFailed.Set(false)
	sig.selectedID.Set("")
	sig.keyboardNav.Set(false)
	sig.trashActive.Set(true)
	s.loadTrash()
}

// exitTrash 回到时间线，恢复进入前的视口与选中。
func (s *State) exitTrash() {
	sig := s.sig()
	if !sig.trashActive.Peek() {
		return
	}
	sig.trashActive.Set(false)
	sig.selectedID.Set("")
	sig.keyboardNav.Set(false)
	s.applyTrashReturn()
}

// leaveTrashTo 回到时间线并把某条记录滚进视口（恢复后的「查看」）。
func (s *State) leaveTrashTo(ev app.EntryView) {
	sig := s.sig()
	sig.trashReturn = &trashReturnState{anchorID: ev.Entry.ID, selectedID: ev.Entry.ID}
	sig.trashActive.Set(false)
	sig.selectedID.Set("")
	sig.keyboardNav.Set(false)
	if !s.hasTimelineEntry(ev.Entry.ID) {
		s.setEntries(insertEntry(sig.entries.Peek(), ev), sig.next.Peek())
	}
	s.applyTrashReturn()
}

func (s *State) hasTimelineEntry(id string) bool {
	for _, ev := range s.sig().entries.Peek() {
		if ev.Entry.ID == id {
			return true
		}
	}
	return false
}

func (s *State) loadTrash() {
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	s.Actions.Trash(func(list []app.EntryView, err error) {
		if !sig.trashActive.Peek() {
			return
		}
		sig.trashLoading.Set(false)
		if err != nil {
			sig.trashFailed.Set(true)
			s.showError(s.text().trashLoadFailed, func() {
				sig.errBar.Set(nil)
				s.loadTrash()
			})
			return
		}
		sig.trashLoaded.Set(true)
		sig.trashFailed.Set(false)
		sig.trashEntries.Set(append([]app.EntryView(nil), list...))
	})
}

// selectedEntryID 返回当前选中的条目 id；未选中时返回空。
func (s *State) selectedEntryID() string {
	if s.signals == nil {
		return ""
	}
	return s.signals.selectedID.Peek()
}

// applyTrashReturn 把恢复后的滚动与选中放回时间线。
func (s *State) applyTrashReturn() {
	if s.signals == nil {
		return
	}
	sig := s.signals
	r := sig.trashReturn
	sig.trashReturn = nil
	if r == nil || s.listEl == nil || sig.rows == nil {
		return
	}
	ui.Flush()
	for _, row := range sig.rows.Peek() {
		if row.kind != rowEntry {
			continue
		}
		if r.selectedID != "" && row.entry.Entry.ID == r.selectedID {
			sig.selectedID.Set(r.selectedID)
			sig.keyboardNav.Set(true)
		}
	}
	for i, row := range sig.rows.Peek() {
		if row.kind == rowEntry && r.anchorID != "" && row.entry.Entry.ID == r.anchorID {
			s.listEl.ScrollTo(i, style.Start)
			break
		}
	}
}

// trashRows 按删除日分组，组内保持 deleted_at 倒序。
func (s *State) trashRows() []row {
	sig := s.sig()
	entries := sig.trashEntries.Get()
	_ = sig.trashLoaded.Get()
	_ = sig.trashFailed.Get()
	if len(entries) == 0 {
		return []row{{kind: rowTrashEmpty}}
	}
	out := make([]row, 0, len(entries)+4)
	last := model.Day("")
	for _, ev := range entries {
		day := deletionDay(ev)
		if day != last {
			out = append(out, row{kind: rowTrashHeader, day: day})
			last = day
		}
		out = append(out, row{kind: rowTrashEntry, entry: ev})
	}
	return out
}

// trashEmptyRow 是回收站为空时的居中提示。
func (s *State) trashEmptyRow(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	minAreaH := func() float32 {
		h := c.Size().Get().Height - 44 - 140
		if h < 220 {
			return 220
		}
		return h
	}
	ui.Show(func() bool { return !sig.trashFailed.Get() }, func() {
		ui.Show(func() bool { return !sig.trashLoaded.Get() }, func() {
			ui.Column().Style(
				style.Width(func() float32 { return g.Get().contentW }),
				style.Height(minAreaH),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Gap(8),
			).Children(func() {
				ui.Spinner().Style(style.Width(14), style.Height(14)).Label(func() string { return texts.Get().loadingImage })
				ui.Text(func() string { return texts.Get().loadingImage }).
					Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleStatus)
			})
		}, func() {
			ui.Column().Style(
				style.Width(func() float32 { return g.Get().contentW }),
				style.Height(minAreaH),
				style.Align(style.Center),
				style.Justify(style.Center),
			).Children(func() {
				ui.Text(func() string { return texts.Get().emptyTrash }).
					Style(
						style.Width(func() float32 { return g.Get().bodyW }),
						style.TextAlign(style.Center),
						style.FontSize(14), style.LineHeight(1.6),
						style.TextColor(style.Palette.TextMuted),
					).Role(ui.RoleStatus)
			})
		})
	})
}

// trashEntryRow 是回收站里的一条记录：灰色正文、附件计数、标签与行内操作。
func (s *State) trashEntryRow(r row, texts *ui.Memo[text], g *ui.Memo[geometry], sel *ui.Selector[string], listEl *ui.ListElement[row, string]) {
	sig := s.sig()
	ev := r.entry
	id := ev.Entry.ID
	expandedSig := s.trashExpandedSig(id)
	hovered := ui.NewSignal(false)
	selected := func() bool { return sel.Is(id) }

	rowBg := ui.AnimateColorTo(func() style.Color {
		if selected() {
			return style.Palette.Selection
		}
		if hovered.Get() {
			return colRowHover
		}
		return style.Transparent
	}, rowHoverAnim)
	dotColor := ui.AnimateColorTo(func() style.Color {
		if selected() || hovered.Get() {
			return style.Palette.Accent
		}
		return style.Palette.BorderStrong
	}, rowHoverAnim)

	var rowEl ui.Element
	rowEl = ui.Row().
		Style(
			style.Width(func() float32 { return g.Get().contentW }),
			style.Padding(func() style.Edges {
				return style.Pad(g.Get().rowPadY, 0)
			}),
			style.Align(style.Start),
			style.Cursor(style.CursorPointer),
		).
		Draw(func(p *ui.Painter, box ui.Rect) {
			curG := g.Peek()
			p.Fill(box, style.Palette.Background, 0)
			if bg := rowBg.Peek(); bg.A > 0 {
				p.Fill(rowHighlightRect(box, curG), bg, 10)
			}
			x := box.X + curG.spineX
			y := box.Y + curG.rowPadY + 10
			if r.hasSpine {
				if r.spineTop {
					p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: y - box.Y}, style.Palette.Border, 0)
				}
				if r.spineBottom {
					p.Fill(ui.Rect{X: x - 0.5, Y: y, W: 1, H: box.Y + box.H - y}, style.Palette.Border, 0)
				}
			}
			p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, dotColor.Peek(), 2.5)
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			if sig.selectedID.Peek() == id && listEl != nil && listEl.FocusWithin() {
				p.Border(rowHighlightRect(box, g.Peek()), colKeyboardRing, 1.5, 10)
			}
		}).
		OnHover(hovered.Set).
		OnClick(func() {
			expandedSig.Update(func(v bool) bool { return !v })
		}).
		ContextMenu(func(m *ui.Menu) {
			t := texts.Peek()
			m.Item(t.restore).OnClick(func() { s.restoreFromTrash(ev) })
			m.Separator()
			m.Item(t.deletePermanently).OnClick(func() { s.purgeFromTrash(ev) })
		})

	ui.Effect(func() {
		rowBg.Get()
		dotColor.Get()
		g.Get()
		_ = selected() && listEl.FocusWithin()
		rowEl.Repaint()
	})

	rowEl.Children(func() {
		ui.Box().Style(style.Width(func() float32 { return g.Get().bodyX }))
		ui.Column().Style(style.Width(func() float32 { return g.Get().bodyW }), style.Gap(5)).Children(func() {
			ui.Row().Style(style.Width(func() float32 { return g.Get().bodyW }), style.Height(20), style.Align(style.Center), style.Gap(8)).Children(func() {
				ui.Text(func() string {
					return s.trashClock(ev, s.timeFormat(), texts.Get().lang)
				}).Style(style.NoWrap(true), style.Font(fontMono), style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))

				ui.Show(func() bool { return cleanableEntry(ev, s.nowAtSig()) }, func() {
					ui.Box().Style(style.Padding(1, 6), style.Radius(radiusSmall), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
						ui.Text(func() string { return texts.Get().cleanable }).Style(style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
					})
				})

				ui.Box().Style(style.Grow(1))

				ui.Show(func() bool { return selected() || hovered.Get() }, func() {
					ui.ButtonBase().
						Style(style.Height(22), style.Padding(0, 8), style.Radius(radiusSmall), stylePaperHover).
						FocusRingOffset(-1).
						Label(func() string { return texts.Get().restore }).
						OnClick(func() { s.restoreFromTrash(ev) }).
						Children(func() {
							ui.Text(func() string { return texts.Get().restore }).
								Style(style.FontSize(11), style.FontWeight(500), style.TextColor(style.Palette.Text))
						})

					ui.ButtonBase().
						Style(style.Height(22), style.Padding(0, 8), style.Radius(radiusSmall), stylePaperHover).
						FocusRingOffset(-1).
						Label(func() string { return texts.Get().deletePermanently }).
						OnClick(func() { s.purgeFromTrash(ev) }).
						Children(func() {
							ui.Text(func() string { return texts.Get().deletePermanently }).
								Style(style.FontSize(11), style.TextColor(style.Palette.Danger))
						})
				})
			})

			if ev.Entry.Body != "" {
				ui.Text(func() string {
					if expandedSig.Get() {
						return ev.Entry.Body
					}
					return firstLines(ev.Entry.Body, 2)
				}).Style(
					style.FontSize(func() float32 { return g.Get().bodySize }),
					style.LineHeight(func() float32 { return g.Get().bodyLH }),
					style.TextColor(style.Palette.TextMuted),
				)
			}

			if len(ev.Attachments) > 0 || len(ev.Tags) > 0 {
				ui.Row().Style(style.Wrap(true), style.GapX(6), style.GapY(4)).Children(func() {
					if n := len(ev.Attachments); n > 0 {
						ui.Text(func() string { return texts.Get().attachments(n) }).
							Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
					}
					for _, tag := range ev.Tags {
						ui.Box().Style(style.Padding(1, 6), style.Radius(radiusPill), style.Background(style.Palette.Surface)).Children(func() {
							ui.Text("#"+tag.Name).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
						})
					}
				})
			}
		})
	})
	_ = sig
}

// firstLines 只取正文前 n 行，用于回收站里的预览。
func firstLines(body string, n int) string {
	if body == "" {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	if len(lines) <= n {
		return body
	}
	return strings.Join(lines[:n], "\n") + "…"
}

func (s *State) removeTrashEntry(id string) {
	sig := s.sig()
	if !sig.trashActive.Peek() {
		return
	}
	entries := sig.trashEntries.Peek()
	next := make([]app.EntryView, 0, len(entries))
	for _, ev := range entries {
		if ev.Entry.ID != id {
			next = append(next, ev)
		}
	}
	sig.trashEntries.Set(next)
	delete(sig.trashExpanded, id)
}

func (s *State) restoreFromTrash(ev app.EntryView) {
	c := ui.Current()
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	s.Actions.Restore(ev.Entry.ID, func(err error) {
		t := s.text()
		if err != nil {
			s.showError(t.restoreFailed, func() {
				sig.errBar.Set(nil)
				s.restoreFromTrash(ev)
			})
			return
		}
		s.removeTrashEntry(ev.Entry.ID)
		day := t.dayLabel(ev.Entry.Day, s.todayModel())
		addToast(c, ui.Toast{
			ID:       "restore-" + ev.Entry.ID,
			Title:    t.restoredTo(day),
			Action:   t.view,
			Timeout:  5 * time.Second,
			OnAction: func() { s.leaveTrashTo(ev) },
		})
	})
}

func (s *State) purgeFromTrash(ev app.EntryView) {
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	t := s.text()
	s.Actions.Purge(ev.Entry.ID, t.purgeTitle, t.purgeMessage, t.deletePermanently, t.cancelEdit,
		func(ok bool, err error) {
			if err != nil {
				s.showError(s.text().purgeFailed, func() {
					sig.errBar.Set(nil)
					s.purgeFromTrash(ev)
				})
				return
			}
			if !ok {
				return
			}
			s.removeTrashEntry(ev.Entry.ID)
		})
}

// cleanUpTrash 清理超过 30 天的条目，先弹原生确认。
func (s *State) cleanUpTrash() {
	c := ui.Current()
	sig := s.sig()
	if s.Actions == nil || !sig.trashActive.Peek() {
		return
	}
	now := s.nowAt()
	n := cleanableCount(sig.trashEntries.Peek(), now)
	if n == 0 {
		return
	}
	cutoff := trashCutoff(now)
	t := s.text()
	s.Actions.PurgeOld(cutoff, t.cleanUpTitle, t.cleanUpMessage(n), t.cleanUpConfirm, t.cancelEdit,
		func(removed int, err error) {
			if err != nil {
				s.showError(s.text().cleanUpFailed, func() {
					sig.errBar.Set(nil)
					s.cleanUpTrash()
				})
				return
			}
			if !sig.trashActive.Peek() {
				return
			}
			entries := sig.trashEntries.Peek()
			kept := make([]app.EntryView, 0, len(entries))
			for _, ev := range entries {
				if ev.Entry.DeletedAt != nil && ev.Entry.DeletedAt.Before(cutoff) {
					delete(sig.trashExpanded, ev.Entry.ID)
					continue
				}
				kept = append(kept, ev)
			}
			sig.trashEntries.Set(kept)
			if removed > 0 {
				addToast(c, ui.Toast{Title: s.text().cleanedUp(removed)})
			}
		})
}

// trashTopBar 是回收站视图的顶栏：返回、标题、可清理计数、清理与更多。
func (s *State) trashTopBar(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	barH := func() float32 { return s.topBarHeight(c) }
	leftPad := func() float32 {
		l := c.TitleBar().Get().Left + 12
		if l < 16 {
			return 16
		}
		return l
	}

	ui.Row().
		Style(
			style.Width(func() float32 { return g.Get().contentW }),
			style.Height(barH),
			style.Background(style.Palette.Background),
			style.Align(style.Center),
			style.Padding(func() style.Edges {
				return style.Pad(0, 16, 0, leftPad())
			}),
		).
		DragWindow().
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(ui.Rect{X: box.X, Y: box.Y + box.H - 1, W: box.W, H: 1}, style.Palette.Border, 0)
		}).
		Children(func() {
			iconButtonSized(
				iconChevronL,
				func() string { return texts.Get().backToTimeline },
				func() string { return texts.Get().backToTimeline },
				controlIcon, 16,
			).OnClick(s.exitTrash)

			ui.Text(func() string { return texts.Get().recycleBin }).
				Style(style.Padding(0, 0, 0, 6), style.FontSize(14), style.FontWeight(600), style.TextColor(style.Palette.Text))

			ui.Box().Style(style.Grow(1))

			cleanCount := ui.NewMemo(func() int {
				return cleanableCount(sig.trashEntries.Get(), s.nowAtSig())
			})

			ui.Show(func() bool { return cleanCount.Get() > 0 && !g.Get().narrow }, func() {
				ui.Text(func() string { return texts.Get().cleanableCount(cleanCount.Get()) }).
					Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted), style.Padding(0, 8, 0, 8))
			})

			ui.Show(func() bool { return cleanCount.Get() > 0 }, func() {
				ui.ButtonBase().
					Style(style.Height(controlHit), style.Padding(0, 8), style.Radius(radiusSmall), stylePaperHover).
					FocusRingOffset(-1).
					Label(func() string { return texts.Get().cleanUp }).
					OnClick(s.cleanUpTrash).
					Children(func() {
						ui.Text(func() string { return texts.Get().cleanUp }).
							Style(style.FontSize(sizeSmall), style.TextColor(style.Palette.Text))
					})
			})

			more := iconButton(
				iconMore,
				func() string { return texts.Get().moreMenu },
				func() string { return texts.Get().moreMenu },
			)
			more.Menu(func(m *ui.Menu) {
				t := texts.Peek()
				m.Item(t.backToTimeline).OnClick(s.exitTrash)
				exportLabel := t.exportAction
				if n := sig.unexportedDays.Peek(); n > 0 {
					exportLabel = t.exportPendingShort(n)
				}
				m.Item(exportLabel).OnClick(s.chooseExport)
				m.Separator()
				m.Item(t.settingsAction).OnClick(func() {
					if s.Actions != nil {
						s.Actions.OpenSettings()
					}
				})
			})
		})
}
