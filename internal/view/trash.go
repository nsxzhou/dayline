package view

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

// trashRetention 是「可清理」的界限。超过 30 天的条目可以由用户确认后清理，
// 不自动删除。设计说明 §7。
const trashRetention = 30 * 24 * time.Hour

type trashState struct {
	entries    []app.EntryView
	expanded   map[string]bool
	anchorID   string
	selectedID string
	loading    bool
	loaded     bool
	failed     bool
}

// trashReturnState 是退出回收站后要回去的视口与选中。
type trashReturnState struct {
	anchorID   string
	selectedID string
}

func trashCutoff(now time.Time) time.Time { return now.Add(-trashRetention) }

func cleanableEntry(ev app.EntryView, now time.Time) bool {
	return ev.Entry.DeletedAt != nil && ev.Entry.DeletedAt.Before(trashCutoff(now))
}

// cleanableCount 返回回收站里超过 30 天的条数。
func (s *State) cleanableCount(now time.Time) int {
	if s.trash == nil {
		return 0
	}
	n := 0
	for _, ev := range s.trash.entries {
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

func (s *State) trashClock(ev app.EntryView) string {
	if ev.Entry.DeletedAt == nil {
		return ""
	}
	return formatClock(ev.Entry.DeletedAt.In(time.Local), s.timeFormat(), s.localeTag())
}

// enterTrash 切到回收站，记住时间线的视口与选中。
func (s *State) enterTrash(c *ui.Context) {
	if s.trash != nil {
		return
	}
	anchor := s.firstVisibleEntryID()
	selected := s.selectedEntryID()
	if s.search.open || s.searchActive() {
		s.clearSearch(c)
	}
	s.composer.focused = false
	s.composer.focusVisible = false
	s.trash = &trashState{
		expanded: make(map[string]bool),
		anchorID: anchor, selectedID: selected,
		loading: true,
	}
	s.selected = -1
	s.list.Choose(-1)
	s.loadTrash(c)
	c.Invalidate()
}

// exitTrash 回到时间线，恢复进入前的视口与选中。
func (s *State) exitTrash(c *ui.Context) {
	if s.trash == nil {
		return
	}
	s.trashReturn = &trashReturnState{
		anchorID: s.trash.anchorID, selectedID: s.trash.selectedID,
	}
	s.trash = nil
	s.selected = -1
	s.list.Choose(-1)
	c.Invalidate()
}

// leaveTrashTo 回到时间线并把某条记录滚进视口（恢复后的「查看」）。
func (s *State) leaveTrashTo(c *ui.Context, ev app.EntryView) {
	s.trashReturn = &trashReturnState{anchorID: ev.Entry.ID, selectedID: ev.Entry.ID}
	s.trash = nil
	s.selected = -1
	s.list.Choose(-1)
	if !s.hasTimelineEntry(ev.Entry.ID) {
		s.Entries = insertEntry(s.Entries, ev)
	}
	c.Invalidate()
}

func (s *State) hasTimelineEntry(id string) bool {
	for _, ev := range s.Entries {
		if ev.Entry.ID == id {
			return true
		}
	}
	return false
}

func (s *State) loadTrash(c *ui.Context) {
	if s.Actions == nil {
		return
	}
	s.Actions.Trash(func(list []app.EntryView, err error) {
		if s.trash == nil {
			return
		}
		s.trash.loading = false
		if err != nil {
			s.trash.failed = true
			s.showError(s.text().trashLoadFailed, func() { s.errBar = nil; s.loadTrash(c) })
			c.Invalidate()
			return
		}
		s.trash.loaded = true
		s.trash.failed = false
		s.trash.entries = list
		c.Invalidate()
	})
}

// selectedEntryID 返回当前选中的条目 id；选中行不是条目时返回空。
func (s *State) selectedEntryID() string {
	if s.selected < 0 || s.selected >= len(s.visible) {
		return ""
	}
	r := s.visible[s.selected]
	if r.kind == rowEntry || r.kind == rowTrashEntry {
		return r.entry.Entry.ID
	}
	return ""
}

// applyTrashReturn 在列表构建前把恢复后的滚动与选中放回时间线。
func (s *State) applyTrashReturn(rows []row) {
	r := s.trashReturn
	if r == nil {
		return
	}
	s.trashReturn = nil
	for i, row := range rows {
		if row.kind != rowEntry {
			continue
		}
		if r.anchorID != "" && row.entry.Entry.ID == r.anchorID {
			s.list.ScrollTo(i, ui.Start)
		}
		if r.selectedID != "" && row.entry.Entry.ID == r.selectedID {
			s.list.Choose(i)
		}
	}
}

// trashRows 按删除日分组，组内保持 deleted_at 倒序。
func (s *State) trashRows(today model.Day) []row {
	if s.trash == nil {
		return nil
	}
	if len(s.trash.entries) == 0 {
		return []row{{kind: rowTrashEmpty}}
	}
	out := make([]row, 0, len(s.trash.entries)+4)
	last := model.Day("")
	for _, ev := range s.trash.entries {
		day := deletionDay(ev)
		if day != last {
			out = append(out, row{kind: rowTrashHeader, day: day})
			last = day
		}
		out = append(out, row{kind: rowTrashEntry, entry: ev})
	}
	return out
}

// trashHeaderRow 是 40px 的纯排版删除日头。
func (s *State) trashHeaderRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry) {
	ui.Row(c).Width(g.contentW).Height(40).Background(pal.Paper).AlignItems(ui.Center).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(box, pal.Paper, 0)
			p.Fill(ui.Rect{X: box.X + g.bandX(), Y: box.Y + box.H - 1, W: g.bandW(), H: 1}, pal.Border, 0)
		}).
		Children(func() {
			ui.Box(c).Width(g.bandX())
			ui.Row(c).AlignItems(ui.End).Gap(8).Children(func() {
				ui.Text(c, t.dayLabel(r.day, today)).FontSize(13).FontWeight(600).TextColor(pal.Ink)
				ui.Box(c).Padding(0, 0, 1, 0).Children(func() {
					ui.Text(c, t.daySub(r.day, today)).FontSize(11).TextColor(pal.Muted)
				})
			})
		})
}

// trashEmptyRow 是回收站为空时的居中提示。
func (s *State) trashEmptyRow(c *ui.Context, t text, pal Palette, g geometry) {
	h := s.viewportH - 44 - 140
	if h < 220 {
		h = 220
	}
	if s.trash != nil && s.trash.failed {
		return
	}
	if s.trash != nil && !s.trash.loaded {
		ui.Column(c).Width(g.contentW).Height(h).AlignItems(ui.Center).Justify(ui.Center).Gap(8).
			Children(func() {
				ui.Spinner(c).Size(14, 14).Label(t.loadingImage)
				ui.Text(c, t.loadingImage).FontSize(13).TextColor(pal.Muted).Role(ui.RoleStatus)
			})
		return
	}
	ui.Column(c).Width(g.contentW).Height(h).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Text(c, t.emptyTrash).Width(g.bodyW).TextAlign(ui.Center).FontSize(14).LineHeight(1.6).
			TextColor(pal.Muted).Role(ui.RoleStatus)
	})
}

// trashEntryRow 是回收站里的一条记录：灰色正文、附件计数、标签与行内操作。
func (s *State) trashEntryRow(c *ui.Context, r row, today model.Day, t text, pal Palette, g geometry, idx int) {
	ev := r.entry
	id := ev.Entry.ID
	selected := s.selected == idx
	prevHover := s.hoverRow
	hovered := prevHover == idx
	expanded := s.trash != nil && s.trash.expanded[id]
	now := s.nowAt(c)
	cleanable := cleanableEntry(ev, now)
	body := ev.Entry.Body
	if !expanded {
		body = firstLines(body, 2)
	}

	var rowBg, dotColor ui.Color
	rowEl := ui.Row(c).Width(g.contentW).Padding(g.rowPadY, 0, g.rowPadY, 0).AlignItems(ui.Start).
		Cursor(ui.CursorPointer).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(box, pal.Paper, 0)
			if rowBg.A > 0 {
				p.Fill(rowHighlightRect(box, g), rowBg, 10)
			}
			x := box.X + g.spineX
			y := box.Y + g.rowPadY + 10
			if r.hasSpine {
				if r.spineTop {
					p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: y - box.Y}, pal.Border, 0)
				}
				if r.spineBottom {
					p.Fill(ui.Rect{X: x - 0.5, Y: y, W: 1, H: box.Y + box.H - y}, pal.Border, 0)
				}
			}
			p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, dotColor, 2.5)
		}).
		DrawOver(func(p *ui.Painter, box ui.Rect) {
			if selected && c.FocusWithin(s.list.Handle) {
				p.Stroke(rowHighlightRect(box, g), withAlpha(pal.Accent, 0.45), 10, 1.5)
			}
		})
	targetRowBg := ui.Transparent
	targetDot := pal.BorderStrong
	if selected {
		targetRowBg = pal.Selection
		targetDot = pal.Accent
	} else if hovered {
		targetRowBg = pal.RowHover
		targetDot = pal.Accent
	}
	rowBg = rowEl.AnimateColor("trash-row-bg", targetRowBg, rowHoverAnim)
	dotColor = rowEl.AnimateColor("trash-row-dot", targetDot, rowHoverAnim)
	rowEl.Children(func() {
		ui.Box(c).Width(g.bodyX)
		ui.Column(c).Width(g.bodyW).Gap(5).Children(func() {
			ui.Row(c).Width(g.bodyW).Height(20).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, s.trashClock(ev)).NoWrap().Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
				if cleanable {
					ui.Box(c).Padding(1, 6).Radius(radiusSmall).Background(pal.Surface).Border(1, pal.Border).Children(func() {
						ui.Text(c, t.cleanable).FontSize(sizeMicro).TextColor(pal.Muted)
					})
				}
				ui.Box(c).Grow(1)
				if selected || hovered {
					restore := ui.ButtonBase(c).Height(22).Padding(0, 8).Radius(radiusSmall).Label(t.restore)
					restore = paperHover(restore, pal, true)
					restore.Children(func() {
						ui.Text(c, t.restore).FontSize(11).FontWeight(500).TextColor(pal.Ink)
					})
					if restore.Clicked() {
						s.restoreFromTrash(c, ev)
					}
					purge := ui.ButtonBase(c).Height(22).Padding(0, 8).Radius(radiusSmall).Label(t.deletePermanently)
					purge = paperHover(purge, pal, true)
					purge.Children(func() {
						ui.Text(c, t.deletePermanently).FontSize(11).TextColor(pal.Danger)
					})
					if purge.Clicked() {
						s.purgeFromTrash(c, ev)
					}
				}
			})
			if body != "" {
				ui.Text(c, body).FontSize(g.bodySize).LineHeight(g.bodyLH).TextColor(pal.Muted)
			}
			if len(ev.Attachments) > 0 || len(ev.Tags) > 0 {
				ui.Row(c).Wrap().GapX(6).GapY(4).Children(func() {
					if n := len(ev.Attachments); n > 0 {
						ui.Text(c, t.attachments(n)).FontSize(11).TextColor(pal.Muted)
					}
					for _, tag := range ev.Tags {
						ui.Box(c).Padding(1, 6).Radius(radiusPill).Background(pal.Surface).Children(func() {
							ui.Text(c, "#"+tag.Name).FontSize(11).TextColor(pal.Muted)
						})
					}
				})
			}
		})
	})

	if rowEl.RowClicked() {
		if s.trash != nil {
			s.trash.expanded[id] = !expanded
			c.Invalidate()
		}
	}
	rowEl.ContextMenu(func(m *ui.Menu) {
		if m.Item(t.restore).Chosen() {
			s.restoreFromTrash(c, ev)
		}
		m.Separator()
		if m.Item(t.deletePermanently).Chosen() {
			s.purgeFromTrash(c, ev)
		}
	})
	if rowEl.Hovered() {
		if s.hoverRow != idx {
			s.hoverRow = idx
			c.Invalidate()
		}
		s.hoverSet = true
	}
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
	if s.trash == nil {
		return
	}
	for i := range s.trash.entries {
		if s.trash.entries[i].Entry.ID == id {
			s.trash.entries = append(s.trash.entries[:i], s.trash.entries[i+1:]...)
			delete(s.trash.expanded, id)
			return
		}
	}
}

func (s *State) restoreFromTrash(c *ui.Context, ev app.EntryView) {
	if s.Actions == nil {
		return
	}
	s.Actions.Restore(ev.Entry.ID, func(err error) {
		t := s.text()
		if err != nil {
			s.showError(t.restoreFailed, func() { s.errBar = nil; s.restoreFromTrash(c, ev) })
			c.Invalidate()
			return
		}
		s.removeTrashEntry(ev.Entry.ID)
		day := t.dayLabel(ev.Entry.Day, model.DayOf(s.nowAt(c)))
		s.pendingToast = &toastRequest{
			id: "restore-" + ev.Entry.ID, title: t.restoredTo(day),
			action: t.view, timeout: 5 * time.Second,
			onAction: func() { s.leaveTrashTo(c, ev) },
		}
		c.Invalidate()
	})
}

func (s *State) purgeFromTrash(c *ui.Context, ev app.EntryView) {
	if s.Actions == nil {
		return
	}
	t := s.text()
	s.Actions.Purge(ev.Entry.ID, t.purgeTitle, t.purgeMessage, t.deletePermanently, t.cancelEdit,
		func(ok bool, err error) {
			if err != nil {
				s.showError(s.text().purgeFailed, func() { s.errBar = nil; s.purgeFromTrash(c, ev) })
				c.Invalidate()
				return
			}
			if !ok {
				return
			}
			s.removeTrashEntry(ev.Entry.ID)
			c.Invalidate()
		})
}

// cleanUpTrash 清理超过 30 天的条目，先弹原生确认。
func (s *State) cleanUpTrash(c *ui.Context) {
	if s.Actions == nil || s.trash == nil {
		return
	}
	now := s.nowAt(c)
	n := s.cleanableCount(now)
	if n == 0 {
		return
	}
	cutoff := trashCutoff(now)
	t := s.text()
	s.Actions.PurgeOld(cutoff, t.cleanUpTitle, t.cleanUpMessage(n), t.cleanUpConfirm, t.cancelEdit,
		func(removed int, err error) {
			if err != nil {
				s.showError(s.text().cleanUpFailed, func() { s.errBar = nil; s.cleanUpTrash(c) })
				c.Invalidate()
				return
			}
			if s.trash == nil {
				return
			}
			kept := s.trash.entries[:0]
			for _, ev := range s.trash.entries {
				if ev.Entry.DeletedAt != nil && ev.Entry.DeletedAt.Before(cutoff) {
					delete(s.trash.expanded, ev.Entry.ID)
					continue
				}
				kept = append(kept, ev)
			}
			s.trash.entries = kept
			if removed > 0 {
				s.queueToast(s.text().cleanedUp(removed))
			}
			c.Invalidate()
		})
}

// trashTopBar 是回收站视图的顶栏：返回、标题、可清理计数、清理与更多。
func (s *State) trashTopBar(c *ui.Context, t text, pal Palette, g geometry, w float32) {
	bar := c.TitleBar()
	barH := s.topBarHeight(c)
	left := bar.Left + 12
	if left < 16 {
		left = 16
	}
	ui.Row(c).Width(w).Height(barH).Background(pal.Paper).DragWindow().
		AlignItems(ui.Center).Padding(0, 16, 0, left).
		Draw(func(p *ui.Painter, box ui.Rect) {
			p.Fill(ui.Rect{X: box.X, Y: box.Y + box.H - 1, W: box.W, H: 1}, pal.Border, 0)
		}).
		Children(func() {
		back := iconButtonSized(c, pal, iconChevronL, t.backToTimeline, t.backToTimeline, controlIcon, 16)
		if back.Clicked() {
			s.exitTrash(c)
		}
		ui.Text(c, t.recycleBin).Padding(0, 0, 0, 6).FontSize(14).FontWeight(600).TextColor(pal.Ink)
		ui.Box(c).Grow(1)

		n := s.cleanableCount(s.nowAt(c))
		if n > 0 && !g.narrow {
			ui.Text(c, t.cleanableCount(n)).FontSize(sizeMeta).TextColor(pal.Muted).Padding(0, 8, 0, 8)
		}
		if n > 0 {
			b := ui.ButtonBase(c).Height(controlHit).Padding(0, 8).Radius(radiusSmall).Label(t.cleanUp)
			b = paperHover(b, pal, true)
			b.Children(func() {
				ui.Text(c, t.cleanUp).FontSize(sizeSmall).TextColor(pal.Ink)
			})
			if b.Clicked() {
				s.cleanUpTrash(c)
			}
		}
		more := iconButton(c, pal, iconMore, t.moreMenu, t.moreMenu)
		more.Menu(func(m *ui.Menu) {
			if m.Item(t.backToTimeline).Chosen() {
				s.exitTrash(c)
			}
			exportLabel := t.exportAction
			if s.UnexportedDays > 0 {
				exportLabel = t.exportPendingShort(s.UnexportedDays)
			}
			if m.Item(exportLabel).Chosen() {
				s.chooseExport(c)
			}
			m.Separator()
			if m.Item(t.settingsAction).Chosen() && s.Actions != nil {
				s.Actions.OpenSettings()
			}
		})
	})
}
