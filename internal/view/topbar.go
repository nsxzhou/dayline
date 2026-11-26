package view

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/zhouzirui/dayline/internal/model"
)

// topBar 是 44px 的自定义顶栏：字标、搜索、标签筛选与更多。
//
// 窗口用 hiddenInset，红绿灯由系统画在这一行左侧；内容整体从顶栏下方开始。
func (s *State) topBar(c *ui.Context, t text, pal Palette, g geometry, w float32) {
	if s.trash != nil {
		s.trashTopBar(c, t, pal, g, w)
		return
	}
	bar := c.TitleBar()
	left := bar.Left + 10
	if left < 16 {
		left = 16
	}
	ui.Row(c).Width(w).Height(44).Background(pal.Paper).AlignItems(ui.Center).
		Padding(0, 12, 0, left).DragWindow().Children(func() {
		ui.Box(c).Width(5).Height(5).Background(pal.Accent)
		ui.Text(c, "DAYLINE").Padding(0, 0, 0, 7).Font("SF Mono").FontSize(11).
			FontWeight(500).LetterSpacing(1.76).TextColor(pal.Ink)
		ui.Box(c).Grow(1)

		anchor := ui.Element{}
		hasAnchor := false
		if s.search.open {
			s.searchTop(c, t, pal, g)
			anchor, hasAnchor = s.filterButton(c, t, pal), true
		} else {
			s.searchButton(c, t, pal)
			anchor, hasAnchor = s.moreButton(c, t, pal), true
		}
		if s.filterOpen && hasAnchor {
			s.tagPopover(c, anchor, t, pal)
		}
	})
}

// searchTop 是展开态的搜索行：结果数、标签筛选 chip、搜索框、筛选按钮。
func (s *State) searchTop(c *ui.Context, t text, pal Palette, g geometry) {
	if s.searchActive() && s.search.settled && !g.narrow {
		ui.Text(c, t.searchResults(s.search.total)).FontSize(11).TextColor(pal.Muted).
			Role(ui.RoleStatus).Padding(0, 6, 0, 6)
	}
	chipW := float32(0)
	if s.filterTag != nil {
		chipW = s.filterChip(c, t, pal)
	}
	base := float32(240)
	if g.narrow {
		base = 200
	}
	fieldW := base - chipW
	if fieldW < 110 {
		fieldW = 110
	}
	f := ui.SearchField(c, &s.search.input).Width(fieldW).Height(28).FontSize(12).
		Placeholder(t.searchPlaceholder).Label(t.searchLabel)
	if s.search.focusNow {
		f.Focus()
		s.search.focusNow = false
	}
	if f.Changed() {
		if strings.TrimSpace(s.search.input) == "" && s.filterTag == nil {
			s.clearQuery(c)
		} else {
			s.search.due = c.Now().Add(searchDelay)
		}
	}
	s.search.composing = f.Composing()
	if f.Submitted() && !f.Composing() {
		s.search.due = time.Time{}
		s.issueSearch(c, strings.TrimSpace(s.search.input), s.searchTagKey(), nil)
	}
}

// filterChip 是「#标签 ×」；返回它占的宽度。
func (s *State) filterChip(c *ui.Context, t text, pal Palette) float32 {
	name := s.filterTag.Name
	w := float32(40)
	for _, r := range name {
		if r < 0x80 {
			w += 7
		} else {
			w += 12
		}
	}
	if w > 100 {
		w = 100
	}
	ui.Row(c).Width(w).Height(22).Shrink(0).Clip().Padding(0, 6).MarginEnd(8).Gap(4).Radius(3).
		Background(pal.Surface2).Border(1, pal.Border).AlignItems(ui.Center).Children(func() {
		ui.Box(c).Width(w - 28).Height(22).Draw(func(p *ui.Painter, box ui.Rect) {
			p.Text(box.X, box.Y+4, "#"+name, 11, pal.Ink)
		})
		x := ui.ButtonBase(c).Width(12).Height(12).Padding(0).Label(t.clearTagFilter)
		x.Children(func() {
			ui.Text(c, "×").FontSize(10).TextColor(pal.Muted)
		})
		if x.Clicked() {
			s.setFilter(c, nil)
		}
	})
	return w + 8
}

func (s *State) searchButton(c *ui.Context, t text, pal Palette) {
	b := ui.ButtonBase(c).Width(26).Height(26).Radius(4).Label(t.searchLabel)
	b.Children(func() {
		ui.Icon(c, magnifierSVG).Size(15, 15).TextColor(pal.Muted)
	})
	if b.Clicked() {
		s.openSearch(c)
	}
}

func (s *State) filterButton(c *ui.Context, t text, pal Palette) ui.Element {
	b := ui.ButtonBase(c).Width(26).Height(26).Radius(4).Label(t.filterByTag)
	b.Children(func() {
		ui.Icon(c, filterSVG).Size(15, 15).TextColor(pal.Muted)
	})
	if b.Clicked() {
		s.openFilter(c)
	}
	return b
}

func (s *State) moreButton(c *ui.Context, t text, pal Palette) ui.Element {
	b := ui.ButtonBase(c).Width(26).Height(26).Radius(4).Label(t.moreMenu)
	b.Children(func() {
		ui.Text(c, "···").FontSize(14).TextColor(pal.Muted)
	})
	b.Menu(s.moreMenu(c, t))
	return b
}

// tagPopover 是标签筛选浮层：筛选框 + 按层级缩进的标签树。
func (s *State) tagPopover(c *ui.Context, anchor ui.Element, t text, pal Palette) {
	ui.PopoverBase(c, anchor, &s.filterOpen, func(panel ui.Element) {
		panel.Width(240).Padding(10).Radius(6).Background(pal.Paper).
			Border(1, pal.Border).Children(func() {
			ui.TextInputBase(c, &s.filterQuery).Width(220).Height(26).FontSize(12).
				Placeholder(t.filterTagsPlaceholder).Label(t.filterByTag).
				PlaceholderColor(withAlpha(pal.Muted, 0.62)).
				Background(pal.Surface).TextColor(pal.Ink)
			ui.Scroll(c).Width(220).MaxHeight(260).Padding(4, 0, 0, 0).Children(func() {
				if !s.tagsLoaded {
					ui.Text(c, t.loadingImage).Padding(6, 6).FontSize(11).TextColor(pal.Muted)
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
					ui.Text(c, msg).Padding(6, 6).FontSize(11).TextColor(pal.Muted)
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
	b := ui.ButtonBase(c).Width(220).Height(26).Padding(0, 6).Radius(3).
		Label(label)
	if selected {
		b = b.Background(pal.Selection)
	}
	b.Children(func() {
		ui.Row(c).Width(208).AlignItems(ui.Center).Children(func() {
			if depth > 0 {
				ui.Box(c).Width(float32(depth * 12))
			}
			color := pal.Ink
			if depth < 0 {
				color = pal.Muted
			}
			ui.Text(c, label).Grow(1).FontSize(12).TextColor(color)
			if count > 0 {
				ui.Text(c, strconv.Itoa(count)).Font("SF Mono").FontSize(10).TextColor(pal.Muted)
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

var magnifierSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="10.5" cy="10.5" r="6.5" fill="none" stroke="currentColor" stroke-width="1.6"/><path d="M15.4 15.4 21 21" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/></svg>`))

var filterSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 7h16M7 12h10M10 17h4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round"/></svg>`))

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
