package view

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

type tagEditState struct {
	tag   model.Tag
	input string
	focus bool
	busy  bool
	err   string
}

type tagMergeState struct {
	from model.Tag
	busy bool
}

func (s *State) topBarHeight(c *ui.Context) float32 {
	if bar := c.TitleBar(); bar.Height > 0 {
		return bar.Height
	}
	return 44
}

// topBar 是自定义顶栏：左红绿灯留白、严格居中的纯搜索区、右对称三图标（标签筛选 / 日历 / 更多）。
//
// 窗口用 hiddenInset，红绿灯由系统画在左侧；内容行直接占满 TitleBar().Height 并垂直居中，
// 与红绿灯中心线对齐。
func (s *State) topBar(c *ui.Context, t text, pal Palette, g geometry, w float32) {
	if s.trash != nil {
		s.trashTopBar(c, t, pal, g, w)
		return
	}
	bar := c.TitleBar()
	barH := s.topBarHeight(c)
	leftPad := bar.Left + 12
	if leftPad < 16 {
		leftPad = 16
	}
	const (
		rightPad    = float32(16)
		rightGap    = float32(2)
		rightIconsW = float32(controlIcon*3) + rightGap*2
		rightSlotW  = rightIconsW + rightPad
	)
	leftSlotW := leftPad
	rightW := rightSlotW
	if !g.narrow {
		sideW := leftPad
		if rightSlotW > sideW {
			sideW = rightSlotW
		}
		leftSlotW = sideW
		rightW = sideW
	}

	ui.Row(c).Width(w).Height(barH).Background(pal.Paper).DragWindow().
		AlignItems(ui.Center).Children(func() {
		ui.Box(c).Width(leftSlotW).Shrink(0)

		ui.Row(c).Grow(1).Height(barH).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
			s.searchTop(c, t, pal, w, leftSlotW, rightW)
		})

		var filterAnchor, calAnchor ui.Element
		ui.Row(c).Width(rightW).Height(barH).Shrink(0).Padding(0, rightPad, 0, 0).
			Justify(ui.End).AlignItems(ui.Center).Gap(rightGap).Children(func() {
			filterAnchor = s.filterButton(c, t, pal)
			calAnchor = s.calendarButton(c, t, pal)
			s.moreButton(c, t, pal)
		})
		if s.calendarOpen {
			s.calendarPopover(c, calAnchor, t, pal)
		}
		if s.filterOpen {
			s.tagPopover(c, filterAnchor, t, pal)
		} else if s.tagEdit != nil || s.tagMerge != nil {
			s.tagEdit = nil
			s.tagMerge = nil
		}
	})
}

// searchTop 是顶栏居中的纯搜索区：可选标签筛选 chip + 搜索框。
func (s *State) searchTop(c *ui.Context, t text, pal Palette, w, leftW, rightW float32) {
	ui.Row(c).AlignItems(ui.Center).Children(func() {
		chipW := float32(0)
		if s.filterTag != nil {
			chipW = s.filterChip(c, t, pal)
		}
		avail := w - leftW - rightW - 24
		base := float32(280)
		if avail < base {
			base = avail
		}
		if base < 140 {
			base = 140
		}
		fieldW := base - chipW
		if fieldW < 100 {
			fieldW = 100
		}
		f := ui.SearchField(c, &s.search.input).Width(fieldW).Height(28).FontSize(sizeSmall).
			Placeholder(t.searchPlaceholder).Label(t.searchLabel)
		if s.search.focusNow {
			f.Focus()
			s.search.focusNow = false
		}
		if f.Changed() {
			if strings.TrimSpace(s.search.input) == "" && s.filterTag == nil {
				s.clearQuery(c)
			} else {
				if !s.search.open {
					s.search.anchorID = s.firstVisibleEntryID()
					s.search.open = true
				}
				s.search.due = c.Now().Add(searchDelay)
			}
		}
		s.search.composing = f.Composing()
		if f.Submitted() && !f.Composing() {
			s.search.open = true
			s.search.due = time.Time{}
			s.issueSearch(c, strings.TrimSpace(s.search.input), s.searchTagKey(), nil)
		}
	})
}

// filterChip 是「#标签 ×」；返回它占的宽度。
func (s *State) filterChip(c *ui.Context, t text, pal Palette) float32 {
	name := s.filterTag.Name
	w := float32(42)
	for _, r := range name {
		if r < 0x80 {
			w += 7
		} else {
			w += 12
		}
	}
	if w > 104 {
		w = 104
	}
	ui.Row(c).Width(w).Height(24).Shrink(0).Clip().Padding(0, 4, 0, 8).MarginEnd(8).Gap(3).Radius(radiusControl).
		Background(pal.Selection).Border(1, withAlpha(pal.Accent, 0.25)).AlignItems(ui.Center).Children(func() {
		ui.Text(c, "#"+name).Grow(1).NoWrap().FontSize(11).TextColor(pal.Ink)
		x := iconButtonSized(c, pal, iconClose, t.clearTagFilter, t.clearTagFilter, 18, 10)
		if x.Clicked() {
			s.setFilter(c, nil)
		}
	})
	return w + 8
}

func (s *State) filterButton(c *ui.Context, t text, pal Palette) ui.Element {
	tint := pal.Muted
	if s.filterOpen || s.filterTag != nil {
		tint = pal.Accent
	}
	b := iconButtonTint(c, pal, iconFilter, t.filterByTag, t.filterByTag, controlIcon, 15, tint)
	if b.Clicked() {
		s.openFilter(c)
	}
	return b
}

func (s *State) moreButton(c *ui.Context, t text, pal Palette) ui.Element {
	b := iconButton(c, pal, iconMore, t.moreMenu, t.moreMenu)
	b.Menu(s.moreMenu(c, t))
	return b
}

// tagPopover 是标签筛选与管理浮层：右对齐投影面板、内边距搜索框、层级树与未使用清理。
func (s *State) tagPopover(c *ui.Context, anchor ui.Element, t text, pal Palette) {
	const (
		popW   = float32(276)
		innerW = float32(252)
	)
	ui.PopoverBase(c, anchor, &s.filterOpen, func(panel ui.Element) {
		popoverPanel(panel, anchor, pal).Width(popW).Padding(12).Children(func() {
			if s.tagEdit != nil {
				s.tagRenameHeader(c, t, pal, innerW)
			} else if s.tagMerge != nil {
				s.tagMergeHeader(c, t, pal, innerW)
			} else {
				var in ui.Element
				inputShell(c, pal, s.filterFocused, innerW, 32, func() {
					ui.Icon(c, iconSearch).Size(13, 13).TextColor(pal.Muted)
					in = ui.TextInputBase(c, &s.filterQuery).Grow(1).FontSize(sizeSmall).
						Placeholder(t.filterTagsPlaceholder).Label(t.filterByTag).
						PlaceholderColor(withAlpha(pal.Muted, 0.65)).TextColor(pal.Ink)
					if s.filterQuery != "" {
						clr := iconButtonSized(c, pal, iconClose, t.clearFilters, t.clearFilters, 18, 10)
						if clr.Clicked() {
							s.filterQuery = ""
							c.Invalidate()
						}
					}
				})
				s.filterFocused = in.Valid() && in.Focused()
			}
			ui.Scroll(c).Width(innerW).MaxHeight(288).Padding(8, 0, 0, 0).Children(func() {
				if !s.tagsLoaded {
					ui.Row(c).Width(innerW).Padding(12, 8).Gap(8).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						ui.Spinner(c).Size(12, 12).Label(t.loadingImage)
						ui.Text(c, t.loadingImage).FontSize(sizeMeta).TextColor(pal.Muted)
					})
					return
				}
				if s.filterTag != nil && s.tagMerge == nil {
					s.tagClearRow(c, t, pal, innerW)
				}
				active, unused := s.filteredTagOverviews()
				if len(active) == 0 && len(unused) == 0 {
					msg := t.noTags
					hint := t.noTagsHint
					if strings.TrimSpace(s.filterQuery) != "" {
						msg = t.noTagMatch
						hint = ""
					}
					ui.Column(c).Width(innerW).Padding(18, 8).Gap(5).AlignItems(ui.Center).Children(func() {
						ui.Icon(c, iconFilter).Size(16, 16).TextColor(withAlpha(pal.Muted, 0.55))
						ui.Text(c, msg).FontSize(sizeSmall).TextColor(pal.Muted).TextAlign(ui.Center)
						if hint != "" {
							ui.Text(c, hint).FontSize(sizeMicro).TextColor(withAlpha(pal.Muted, 0.78)).TextAlign(ui.Center)
						}
					})
					return
				}
				for i := range active {
					s.tagManageRow(c, t, pal, innerW, active[i], false)
				}
				if len(unused) > 0 {
					ui.Box(c).Width(innerW).Height(1).Background(pal.Border).MarginY(6)
					ui.Row(c).Width(innerW).Padding(2, 6, 4, 6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, t.unusedTagsTitle).FontSize(sizeMicro).FontWeight(500).TextColor(pal.Muted)
					})
					cleanable := 0
					for i := range unused {
						if unused[i].TrashedEntries == 0 {
							cleanable++
						}
						s.tagManageRow(c, t, pal, innerW, unused[i], true)
					}
					if cleanable > 0 && s.tagMerge == nil && s.tagEdit == nil {
						s.cleanUnusedRow(c, t, pal, innerW, cleanable)
					}
				}
			})
		})
	})
}

func (s *State) tagRenameHeader(c *ui.Context, t text, pal Palette, width float32) {
	ed := s.tagEdit
	ui.Column(c).Width(width).Gap(6).Padding(0, 0, 6, 0).Children(func() {
		ui.Row(c).Width(width).AlignItems(ui.Center).Gap(6).Children(func() {
			var in ui.Element
			inputW := width - 82
			if inputW < 100 {
				inputW = 100
			}
			inputShell(c, pal, true, inputW, 30, func() {
				in = ui.TextInputBase(c, &ed.input).Grow(1).FontSize(sizeSmall).
					Placeholder(t.renameTagPlaceholder).Label(t.renameTag).
					PlaceholderColor(withAlpha(pal.Muted, 0.65)).TextColor(pal.Ink)
			})
			in.OnChange(func() { ed.err = "" })
			if ed.focus {
				in.Focus()
				ed.focus = false
			}
			if in.Submitted() && !in.Composing() && !ed.busy {
				s.submitRenameTag(c)
			}
			save := ui.ButtonBase(c).Height(28).Padding(0, 10).Radius(radiusControl).Label(t.saveEdit)
			save = primaryHover(save, pal, !ed.busy)
			save.Children(func() {
				ui.Text(c, t.saveEdit).FontSize(sizeMeta).FontWeight(500).TextColor(pal.SealText)
			})
			if save.Clicked() && !ed.busy {
				s.submitRenameTag(c)
			}
			cancel := iconButtonSized(c, pal, iconClose, t.cancelEdit, t.cancelEdit, 24, 11)
			if cancel.Clicked() {
				s.tagEdit = nil
				c.Invalidate()
			}
		})
		if ed.err != "" {
			ui.Text(c, ed.err).Width(width).FontSize(sizeMicro).TextColor(pal.Danger)
		}
		ui.Box(c).Width(width).Height(1).Background(pal.Border)
	})
}

func (s *State) tagMergeHeader(c *ui.Context, t text, pal Palette, width float32) {
	ui.Column(c).Width(width).Gap(6).Padding(0, 0, 6, 0).Children(func() {
		ui.Row(c).Width(width).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, t.mergeIntoPrompt(s.tagMerge.from.Name)).Grow(1).FontSize(sizeMeta).
				LineHeight(1.35).TextColor(pal.Ink)
			cancel := ui.ButtonBase(c).Height(24).Padding(0, 6).Radius(radiusSmall).Label(t.cancelEdit)
			cancel = paperHover(cancel, pal, true)
			cancel.Children(func() {
				ui.Text(c, t.cancelEdit).FontSize(sizeMeta).TextColor(pal.Muted)
			})
			if cancel.Clicked() {
				s.tagMerge = nil
				c.Invalidate()
			}
		})
		ui.Box(c).Width(width).Height(1).Background(pal.Border)
	})
}

func (s *State) tagClearRow(c *ui.Context, t text, pal Palette, width float32) {
	b := ui.ButtonBase(c).Width(width).Height(28).Padding(0, 8).Radius(radiusControl).
		Label(t.clearFilters).Cursor(ui.CursorPointer)
	b = paperHover(b, pal, true)
	b.Children(func() {
		ui.Row(c).Width(width - 16).AlignItems(ui.Center).Children(func() {
			ui.Text(c, t.clearFilters).Grow(1).FontSize(sizeSmall).TextColor(pal.Muted)
		})
	})
	if b.Clicked() {
		s.setFilter(c, nil)
	}
}

func (s *State) tagManageRow(c *ui.Context, t text, pal Palette, width float32, o app.TagOverview, isUnused bool) {
	tag := o.Tag
	depth := strings.Count(tag.Key, "/")
	label := "#" + tag.Name
	merging := s.tagMerge != nil
	isMergeSelf := merging && s.tagMerge.from.ID == tag.ID
	selected := !merging && s.filterTag != nil && s.filterTag.Key == tag.Key

	row := ui.Row(c).Width(width).Height(30).Padding(0, 6, 0, 8).Radius(radiusControl).AlignItems(ui.Center)
	hovered := row.Hovered()
	targetBg := ui.Transparent
	switch {
	case selected:
		targetBg = pal.Selection
	case isMergeSelf:
		targetBg = pal.Surface
	case hovered:
		targetBg = pal.SurfaceHover
	}
	if bg := row.AnimateColor("tag-tree-bg", targetBg, hoverAnim); bg.A > 0 {
		row = row.Background(bg)
	}
	if !merging && !isMergeSelf {
		row.ContextMenu(s.tagRowMenu(c, o, t))
	}

	row.Children(func() {
		btn := ui.ButtonBase(c).Grow(1).Height(30).Label(label)
		if !isMergeSelf {
			btn = btn.Cursor(ui.CursorPointer)
		} else {
			btn = btn.Disabled(true)
		}
		if !merging && !isMergeSelf {
			btn.ContextMenu(s.tagRowMenu(c, o, t))
		}
		btn.Children(func() {
			ui.Row(c).Fill().AlignItems(ui.Center).Gap(6).Children(func() {
				if depth > 0 {
					ui.Box(c).Width(float32(depth * 14)).Height(16).Draw(func(p *ui.Painter, box ui.Rect) {
						p.Fill(ui.Rect{X: box.X + box.W - 6, Y: box.Y + 2, W: 1, H: box.H - 4}, pal.Border, 0)
					})
				}
				fg := pal.Ink
				if isUnused || isMergeSelf {
					fg = pal.Muted
				}
				ui.Text(c, label).Grow(1).SingleLine().TruncateMiddle().FontSize(sizeSmall).TextColor(fg)
				if isUnused && o.TrashedEntries > 0 {
					ui.Box(c).Padding(1, 5).Radius(radiusSmall).Background(pal.Surface).Border(1, pal.Border).Children(func() {
						ui.Text(c, t.trashedOnlyBadge).FontSize(sizeMicro).TextColor(pal.Muted)
					})
				} else if o.AliveEntries > 0 {
					ui.Text(c, strconv.Itoa(o.AliveEntries)).Font(fontMono).FontSize(sizeMicro).TextColor(pal.Muted)
				}
			})
		})
		if btn.Clicked() {
			if merging {
				if !isMergeSelf && !s.tagMerge.busy {
					s.submitMergeTag(c, s.tagMerge.from, tag)
				}
				return
			}
			if !isUnused {
				s.setFilter(c, &tag)
			}
		}

		if !merging && hovered {
			more := iconButtonSized(c, pal, iconMore, t.moreActions+" "+label, t.moreActions, 22, 13)
			more.Menu(s.tagRowMenu(c, o, t))
		}
	})
}

func (s *State) cleanUnusedRow(c *ui.Context, t text, pal Palette, width float32, count int) {
	label := t.cleanUnusedTags(count)
	b := ui.ButtonBase(c).Width(width).Height(28).Margin(6, 0, 0, 0).Padding(0, 10).Radius(radiusControl).
		Label(label)
	b = filledButtonHover(b, pal, true)
	b.Children(func() {
		ui.Text(c, label).FontSize(sizeMeta).FontWeight(500).TextColor(pal.Ink)
	})
	if b.Clicked() && s.Actions != nil {
		s.Actions.CleanUnusedTags(func(removed int, err error) {
			if err != nil {
				s.showError(s.text().tagDeleteFailed, nil)
				c.Invalidate()
				return
			}
			s.tagsLoaded = false
			s.reloadTags(c)
			if s.OnTagsChanged != nil {
				s.OnTagsChanged()
			}
			if removed > 0 {
				s.queueToast(s.text().cleanedUnusedTags(removed))
			}
			c.Invalidate()
		})
	}
}

func (s *State) tagRowMenu(c *ui.Context, o app.TagOverview, t text) func(*ui.Menu) {
	return func(m *ui.Menu) {
		if m.Item(t.renameTag).Chosen() {
			s.tagMerge = nil
			s.tagEdit = &tagEditState{tag: o.Tag, input: o.Tag.Name, focus: true}
			c.Invalidate()
		}
		mergeItem := m.Item(t.mergeTag)
		if len(s.tagOverviews) < 2 {
			mergeItem.Disabled(true)
		}
		if mergeItem.Chosen() {
			s.tagEdit = nil
			s.tagMerge = &tagMergeState{from: o.Tag}
			c.Invalidate()
		}
		m.Separator()
		if m.Item(t.deleteTag).Chosen() {
			s.deleteTag(c, o)
		}
	}
}

func (s *State) submitRenameTag(c *ui.Context) {
	ed := s.tagEdit
	if ed == nil || ed.busy || s.Actions == nil {
		return
	}
	norm, err := model.NormalizeTag(ed.input)
	if err != nil {
		ed.err = s.text().tagRenameFailed
		c.Invalidate()
		return
	}
	ed.busy = true
	t := s.text()
	confirmFmt := t.mergeTagMessage(ed.tag.Name, "%s")
	s.Actions.RenameTag(ed.tag.ID, norm.Name, t.mergeTagTitle, confirmFmt, t.mergeTagConfirm, t.cancelEdit,
		func(res app.TagRenameResult, ok bool, err error) {
			if s.tagEdit == ed {
				ed.busy = false
			}
			if err != nil {
				if s.tagEdit == ed {
					ed.err = s.text().tagRenameFailed
				}
				c.Invalidate()
				return
			}
			if !ok {
				c.Invalidate()
				return
			}
			s.tagEdit = nil
			s.applyTagMappings(res.Mappings)
			s.tagsLoaded = false
			s.reloadTags(c)
			if s.searchActive() {
				s.issueSearch(c, strings.TrimSpace(s.search.input), s.searchTagKey(), nil)
			}
			if s.OnTagsChanged != nil {
				s.OnTagsChanged()
			}
			c.Invalidate()
		})
}

func (s *State) submitMergeTag(c *ui.Context, from, to model.Tag) {
	if s.tagMerge == nil || s.tagMerge.busy || s.Actions == nil {
		return
	}
	s.tagMerge.busy = true
	t := s.text()
	s.Actions.MergeTag(from.ID, to.ID, t.mergeTagTitle, t.mergeTagMessage(from.Name, to.Name),
		t.mergeTagConfirm, t.cancelEdit, func(dst model.Tag, ok bool, err error) {
			if s.tagMerge != nil {
				s.tagMerge.busy = false
			}
			if err != nil {
				s.showError(s.text().tagMergeFailed, nil)
				c.Invalidate()
				return
			}
			if !ok {
				c.Invalidate()
				return
			}
			s.tagMerge = nil
			s.applyTagMappings([]app.TagMapping{{OldKey: from.Key, NewKey: dst.Key, NewName: dst.Name, Merged: true}})
			s.tagsLoaded = false
			s.reloadTags(c)
			if s.searchActive() {
				s.issueSearch(c, strings.TrimSpace(s.search.input), s.searchTagKey(), nil)
			}
			if s.OnTagsChanged != nil {
				s.OnTagsChanged()
			}
			c.Invalidate()
		})
}

func (s *State) deleteTag(c *ui.Context, o app.TagOverview) {
	if s.Actions == nil {
		return
	}
	t := s.text()
	total := o.AliveEntries + o.TrashedEntries
	s.Actions.DeleteTag(o.Tag.ID, t.deleteTagTitle(o.Tag.Name), t.deleteTagMessage(total),
		t.delete, t.cancelEdit, func(ok bool, err error) {
			if err != nil {
				s.showError(s.text().tagDeleteFailed, nil)
				c.Invalidate()
				return
			}
			if !ok {
				return
			}
			s.applyTagDelete(o.Tag.Key)
			s.tagsLoaded = false
			s.reloadTags(c)
			if s.filterTag != nil && s.filterTag.Key == o.Tag.Key {
				s.setFilter(c, nil)
			} else if s.searchActive() {
				s.issueSearch(c, strings.TrimSpace(s.search.input), s.searchTagKey(), nil)
			}
			if s.OnTagsChanged != nil {
				s.OnTagsChanged()
			}
			c.Invalidate()
		})
}

func (s *State) applyTagMappings(mappings []app.TagMapping) {
	if len(mappings) == 0 {
		return
	}
	byOld := make(map[string]app.TagMapping, len(mappings))
	for _, m := range mappings {
		byOld[m.OldKey] = m
	}
	s.ComposerTags = remapTagKeys(s.ComposerTags, byOld)
	if s.composer.dirty || len(s.ComposerTags) > 0 {
		s.composer.dirty = true
	}
	for i := range s.Entries {
		s.Entries[i].Tags = remapEntryTags(s.Entries[i].Tags, byOld)
	}
	for i := range s.search.entries {
		s.search.entries[i].Tags = remapEntryTags(s.search.entries[i].Tags, byOld)
	}
	if s.filterTag != nil {
		if m, ok := byOld[s.filterTag.Key]; ok {
			updated := *s.filterTag
			updated.Key = m.NewKey
			updated.Name = m.NewName
			s.filterTag = &updated
		}
	}
}

func (s *State) applyTagDelete(key string) {
	s.ComposerTags = filterOutTagKey(s.ComposerTags, key)
	if len(s.ComposerTags) != len(s.composer.savedTags) {
		s.composer.dirty = true
	}
	for i := range s.Entries {
		s.Entries[i].Tags = filterOutEntryTag(s.Entries[i].Tags, key)
	}
	for i := range s.search.entries {
		s.search.entries[i].Tags = filterOutEntryTag(s.search.entries[i].Tags, key)
	}
}

func remapTagKeys(list []model.TagKey, byOld map[string]app.TagMapping) []model.TagKey {
	if len(list) == 0 {
		return list
	}
	out := make([]model.TagKey, 0, len(list))
	seen := make(map[string]bool, len(list))
	for _, k := range list {
		if m, ok := byOld[k.Key]; ok {
			k = model.TagKey{Key: m.NewKey, Name: m.NewName}
		}
		if seen[k.Key] {
			continue
		}
		seen[k.Key] = true
		out = append(out, k)
	}
	return out
}

func remapEntryTags(list []model.Tag, byOld map[string]app.TagMapping) []model.Tag {
	if len(list) == 0 {
		return list
	}
	out := make([]model.Tag, 0, len(list))
	seen := make(map[string]bool, len(list))
	for _, tg := range list {
		if m, ok := byOld[tg.Key]; ok {
			tg.Key = m.NewKey
			tg.Name = m.NewName
		}
		if seen[tg.Key] {
			continue
		}
		seen[tg.Key] = true
		out = append(out, tg)
	}
	return out
}

func filterOutTagKey(list []model.TagKey, key string) []model.TagKey {
	if len(list) == 0 {
		return list
	}
	out := list[:0]
	for _, k := range list {
		if k.Key != key {
			out = append(out, k)
		}
	}
	return out
}

func filterOutEntryTag(list []model.Tag, key string) []model.Tag {
	if len(list) == 0 {
		return list
	}
	out := make([]model.Tag, 0, len(list))
	for _, tg := range list {
		if tg.Key != key {
			out = append(out, tg)
		}
	}
	return out
}

// moreMenu 是主窗口的「更多」菜单。
func (s *State) moreMenu(c *ui.Context, t text) func(*ui.Menu) {
	return func(m *ui.Menu) {
		if m.Item(t.recycleBin).Chosen() {
			s.enterTrash(c)
		}
		exportLabel := t.exportAction
		if s.UnexportedDays > 0 {
			exportLabel = t.exportPendingShort(s.UnexportedDays)
		}
		if m.Item(exportLabel).Chosen() {
			s.chooseExport(c)
		}
		m.Separator()
		if m.Item(t.settingsAction).Chosen() {
			if s.Actions != nil {
				s.Actions.OpenSettings()
			}
		}
	}
}
