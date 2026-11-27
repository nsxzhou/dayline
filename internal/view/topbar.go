package view

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/model"
)

func (s *State) topBarHeight(c *ui.Context) float32 {
	if bar := c.TitleBar(); bar.Height > 0 {
		return bar.Height
	}
	return 44
}

// topBar 是自定义顶栏：左字标、居中常驻搜索胶囊 + 标签筛选、右固定日历与更多。
//
// 窗口用 hiddenInset，红绿灯由系统画在左侧；内容行高度跟随 TitleBar().Height 以与红绿灯垂直居中对齐。
func (s *State) topBar(c *ui.Context, t text, pal Palette, g geometry, w float32) {
	if s.trash != nil {
		s.trashTopBar(c, t, pal, g, w)
		return
	}
	bar := c.TitleBar()
	barH := s.topBarHeight(c)
	left := bar.Left + 10
	if left < 16 {
		left = 16
	}
	ui.Row(c).Width(w).Height(barH).Background(pal.Paper).AlignItems(ui.Center).
		Padding(0, 16, 0, left).DragWindow().Children(func() {
		ui.Text(c, "Dayline").FontSize(13).FontWeight(600).TextColor(withAlpha(pal.Ink, 0.78))
		ui.Box(c).Grow(1)

		filterAnchor := s.searchTop(c, t, pal, g, w, left)

		ui.Box(c).Grow(1)
		// 宽窗下补偿左侧红绿灯占宽，让搜索栏相对整窗真正居中、与下方单轴内容中线对齐。
		if !g.narrow {
			if bal := (left + 48) - (16 + 54); bal > 0 {
				ui.Box(c).Width(bal)
			}
		}
		var calAnchor ui.Element
		ui.Row(c).AlignItems(ui.Center).Gap(2).Children(func() {
			calAnchor = s.calendarButton(c, t, pal)
			s.moreButton(c, t, pal)
		})
		if s.calendarOpen {
			s.calendarPopover(c, calAnchor, t, pal)
		}
		if s.filterOpen {
			s.tagPopover(c, filterAnchor, t, pal)
		}
	})
}

// searchTop 是顶栏居中的常驻搜索区：可选标签筛选 chip、搜索框、筛选按钮。
func (s *State) searchTop(c *ui.Context, t text, pal Palette, g geometry, w, left float32) ui.Element {
	var filterEl ui.Element
	ui.Row(c).AlignItems(ui.Center).Gap(4).Children(func() {
		chipW := float32(0)
		if s.filterTag != nil {
			chipW = s.filterChip(c, t, pal)
		}
		avail := w - left - 16 - 56 - 56 - 24
		base := float32(280)
		if avail < base {
			base = avail
		}
		if base < 150 {
			base = 150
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
		filterEl = s.filterButton(c, t, pal)
	})
	return filterEl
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
		Background(pal.Surface).Border(1, pal.Border).AlignItems(ui.Center).Children(func() {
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

// tagPopover 是标签筛选浮层：筛选框 + 按层级缩进的标签树。
func (s *State) tagPopover(c *ui.Context, anchor ui.Element, t text, pal Palette) {
	ui.PopoverBase(c, anchor, &s.filterOpen, func(panel ui.Element) {
		panel.Width(240).Padding(10).Radius(radiusCard).Background(pal.Paper).
			Border(1, pal.Border).Children(func() {
			ui.TextInputBase(c, &s.filterQuery).Width(220).Height(28).FontSize(sizeSmall).
				Placeholder(t.filterTagsPlaceholder).Label(t.filterByTag).
				PlaceholderColor(withAlpha(pal.Muted, 0.65)).
				Background(pal.Surface).TextColor(pal.Ink).Radius(radiusControl)
			ui.Scroll(c).Width(220).MaxHeight(260).Padding(6, 0, 0, 0).Children(func() {
				if !s.tagsLoaded {
					ui.Text(c, t.loadingImage).Padding(6, 6).FontSize(sizeMeta).TextColor(pal.Muted)
					return
				}
				if s.filterTag != nil {
					s.tagTreeRow(c, t, pal, -1, nil, t.clearFilters, 0)
				}
				tags := s.filteredTags()
				if len(tags) == 0 {
					msg := t.noTags
					if strings.TrimSpace(s.filterQuery) != "" {
						msg = t.noTagMatch
					}
					ui.Text(c, msg).Padding(6, 6).FontSize(sizeMeta).TextColor(pal.Muted)
					return
				}
				for i := range tags {
					u := tags[i]
					depth := strings.Count(u.Tag.Key, "/")
					s.tagTreeRow(c, t, pal, depth, &u.Tag, "#"+u.Tag.Name, u.Entries)
				}
			})
		})
	})
}

// tagTreeRow 是一行标签；depth 为 -1 表示「清除筛选」。
func (s *State) tagTreeRow(c *ui.Context, t text, pal Palette, depth int, tag *model.Tag, label string, count int) {
	selected := false
	if depth < 0 {
		depth = 0
	} else if s.filterTag != nil && tag != nil && s.filterTag.Key == tag.Key {
		selected = true
	}
	b := ui.ButtonBase(c).Width(220).Height(28).Padding(0, 8).Radius(radiusControl).
		Label(label).Cursor(ui.CursorPointer)
	targetBg := ui.Transparent
	if selected {
		targetBg = pal.Selection
	} else if b.Pressed() {
		targetBg = pal.SurfacePressed
	} else if b.Hovered() {
		targetBg = pal.SurfaceHover
	}
	if bg := b.AnimateColor("tag-tree-bg", targetBg, hoverAnim); bg.A > 0 {
		b = b.Background(bg)
	}
	b = pressFeedback(b)
	b.Children(func() {
		ui.Row(c).Width(204).AlignItems(ui.Center).Children(func() {
			if depth > 0 {
				ui.Box(c).Width(float32(depth * 12))
			}
			color := pal.Ink
			if depth < 0 {
				color = pal.Muted
			}
			ui.Text(c, label).Grow(1).FontSize(sizeSmall).TextColor(color)
			if count > 0 {
				ui.Text(c, strconv.Itoa(count)).Font(fontMono).FontSize(sizeMicro).TextColor(pal.Muted)
			}
		})
	})
	if b.Clicked() {
		if depth < 0 {
			s.setFilter(c, nil)
			return
		}
		if tag != nil {
			s.setFilter(c, tag)
		}
	}
}

// moreMenu 是主窗口的「更多」菜单。
func (s *State) moreMenu(c *ui.Context, t text) func(*ui.Menu) {
	return func(m *ui.Menu) {
		if m.Item(t.recycleBin).Chosen() {
			s.enterTrash(c)
		}
		if m.Item(t.exportAction).Chosen() {
			s.chooseExport(c)
		}
		if m.Item(t.settingsAction).Chosen() {
			if s.Actions != nil {
				s.Actions.OpenSettings()
			}
		}
		m.Separator()
		if m.Item(t.filterByTag).Chosen() {
			s.openFilter(c)
		}
	}
}
