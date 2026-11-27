package view

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

// chrome 解析这一帧的主题、语言与调色板，三个边缘视图共用。
func (s *State) chrome(c *ui.Context) (Palette, text) {
	dark := s.Theme == ThemeDark || (s.Theme == ThemeAuto && c.Theme().Dark)
	pal := PaletteFor(dark)
	s.uiTheme = pal.Theme()
	c.SetTheme(s.uiTheme)
	lang := s.Lang
	if lang == LangAuto {
		lang = Lang(c.Locale())
	}
	s.uiLang = lang
	return pal, textFor(lang)
}

func (s *State) todayEntries(today model.Day) []app.EntryView {
	var out []app.EntryView
	for _, ev := range s.Entries {
		if ev.Entry.Day != today {
			if len(out) > 0 {
				break
			}
			continue
		}
		out = append(out, ev)
	}
	return out
}

// PreviewHeight 根据今日条目实际行数与标签返回紧凑自适应预览卡高度。
func (s *State) PreviewHeight() int {
	now := s.nowAt(nil)
	entries := s.todayEntries(model.DayOf(now))
	if len(entries) == 0 {
		return 100
	}
	// 上下内边距(24) + 头部与间距(28) + 底部轻提示与间距(22)
	h := float32(74)
	n := len(entries)
	if n > 2 {
		n = 2
	}
	for i := 0; i < n; i++ {
		if i > 0 {
			h += 8
		}
		ev := entries[i]
		lines := previewWrappedLines(previewLine(ev.Entry.Body), 220)
		h += 4 + float32(lines)*18
		if len(ev.Tags) > 0 {
			h += 22
		}
	}
	return int(h + 0.5)
}

func previewWrappedLines(line string, width float32) int {
	var w float32
	for _, r := range line {
		if r < 0x80 {
			w += 7
		} else {
			w += 13
		}
		if w > width {
			return 2
		}
	}
	return 1
}

func (s *State) monthLabel(now time.Time) string {
	lang := s.uiLang
	if lang == LangAuto {
		lang = Lang(s.localeTag())
	}
	if lang == LangEn {
		return now.Format("Jan")
	}
	return fmt.Sprintf("%d月", int(now.Month()))
}

// RailView 画右缘极简短胶囊（36×124）：今日日期（纯排版）、状态微点与轻盈 + 速记钮。
// 窗口是 Panel + ShowInactive，不拿键盘。
func (s *State) RailView(c *ui.Context) {
	w, h := c.Size()
	if w <= 0 {
		w = 36
	}
	if h <= 0 {
		h = 124
	}
	pal, t := s.chrome(c)
	now := s.nowAt(c)
	today := model.DayOf(now)
	if s.Live {
		c.After(time.Minute)
	}

	radius := w / 2
	b := ui.ButtonBase(c).Width(w).Height(h).Label(t.railLabel).Cursor(ui.CursorPointer)
	hover := b.Hovered()
	pressed := b.Pressed()
	targetBg := pal.Paper
	targetBorder := pal.BorderStrong
	targetBtnBg := pal.Surface
	targetIcon := pal.Ink
	if pressed {
		targetBg = pal.SurfacePressed
		targetBorder = withAlpha(pal.Accent, 0.50)
		targetBtnBg = pal.AccentHover
		targetIcon = pal.SealText
	} else if hover {
		targetBg = pal.Surface2
		targetBorder = withAlpha(pal.Accent, 0.35)
		targetBtnBg = pal.Accent
		targetIcon = pal.SealText
	}
	bg := b.AnimateColor("rail-bg", targetBg, hoverAnim)
	border := b.AnimateColor("rail-border", targetBorder, hoverAnim)
	btnBg := b.AnimateColor("rail-plus-bg", targetBtnBg, hoverAnim)
	iconColor := b.AnimateColor("rail-plus-fg", targetIcon, hoverAnim)
	plusScaleTarget := float32(1)
	if pressed {
		plusScaleTarget = 0.92
	}
	plusScale := b.AnimateTo("rail-plus-scale", plusScaleTarget, hoverAnim)
	b = b.Background(bg)
	if !s.NativeChrome {
		// 离屏测试无 macOS 窗口框，由视图自绘圆角与细描边；实机 Panel 由系统连续圆角与阴影承接，避免双重边框重叠。
		b = b.Radius(radius).Border(1, border)
	}

	b.Children(func() {
		ui.Column(c).Width(w).Height(h).Padding(12, 0, 6, 0).
			AlignItems(ui.Center).Children(func() {
			// 顶部：今日日期纯排版 + 轻量月份
			ui.Column(c).AlignItems(ui.Center).Gap(1).Children(func() {
				ui.Text(c, dayNumber(today)).FontSize(15).FontWeight(600).TextColor(pal.Ink)
				ui.Text(c, s.monthLabel(now)).FontSize(9).TextColor(pal.Muted)
			})

			ui.Box(c).Grow(1)

			// 中段：极克制的 6px「现在」状态微点
			ui.Box(c).Width(6).Height(6).Radius(3).Background(pal.Accent)

			ui.Box(c).Grow(1)

			// 底部：24px 轻盈圆形 + 速记钮
			ui.Box(c).Width(24).Height(24).Radius(12).Background(btnBg).
				Scale(plusScale, plusScale).
				AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, iconPlus).Size(12, 12).TextColor(iconColor)
			})
		})
	})

	if s.OnRailPress != nil && pressed != s.railPressed {
		s.railPressed = pressed
		s.OnRailPress(pressed)
	}
	if hover && !s.RailDragging {
		if s.OnRailHover != nil {
			s.OnRailHover(true)
		}
	} else if s.OnRailHover != nil {
		s.OnRailHover(false)
	}
	if b.Clicked() {
		if s.RailSuppressClick {
			s.RailSuppressClick = false
			return
		}
		if s.OnOpenPanel != nil {
			s.OnOpenPanel()
		}
	}
}

// PreviewView 画 300px 自适应高度的悬停预览卡：只读，最多展示今日两条记录。
func (s *State) PreviewView(c *ui.Context) {
	w, h := c.Size()
	if w <= 0 {
		w = 300
	}
	if h <= 0 {
		h = float32(s.PreviewHeight())
	}
	pal, t := s.chrome(c)
	now := s.nowAt(c)
	today := model.DayOf(now)
	entries := s.todayEntries(today)

	b := ui.ButtonBase(c).Width(w).Height(h).Label(t.railPreview).Cursor(ui.CursorPointer)
	hover := b.Hovered()
	pressed := b.Pressed()
	targetBg := pal.Paper
	targetFooter := pal.Muted
	if pressed {
		targetBg = pal.SurfacePressed
		targetFooter = pal.Accent
	} else if hover {
		targetBg = pal.Surface2
		targetFooter = pal.Ink
	}
	bg := b.AnimateColor("preview-bg", targetBg, hoverAnim)
	footerColor := b.AnimateColor("preview-footer", targetFooter, hoverAnim)
	b = b.Background(bg)
	if !s.NativeChrome {
		b = b.Radius(radiusWindow).Border(1, pal.Border)
	}
	b.Padding(12, 16).AlignItems(ui.Start).Children(func() {
		innerW := w - 32
		ui.Column(c).Width(innerW).Height(h - 24).AlignItems(ui.Start).Children(func() {
			// 轻盈排版头部：今天 + 右对齐月日
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(6).Height(6).Radius(3).Background(pal.Accent).MarginEnd(8)
				ui.Text(c, t.dayLabel(today, today)).FontSize(13.5).FontWeight(600).TextColor(pal.Ink)
				ui.Box(c).Grow(1)
				ui.Text(c, t.daySub(today, today)).FontSize(11).TextColor(pal.Muted)
			})
			ui.Box(c).Height(8)

			if len(entries) == 0 {
				ui.Text(c, t.emptyToday).Width(innerW).FontSize(12.5).LineHeight(1.45).
					TextColor(pal.Muted).MarginY(2)
			}
			for i, ev := range entries {
				if i >= 2 {
					break
				}
				if i > 0 {
					ui.Box(c).Height(8)
				}
				ui.Row(c).Width(innerW).AlignItems(ui.Start).Gap(10).Padding(2, 0).Children(func() {
					ui.Box(c).Width(38).Padding(2, 0, 0, 0).Children(func() {
						ui.Text(c, s.clock(ev.Entry)).Width(38).Font(fontMono).FontSize(11).
							TextColor(pal.Muted).NoWrap()
					})
					ui.Column(c).Width(innerW - 48).Gap(4).Children(func() {
						ui.Text(c, previewLine(ev.Entry.Body)).FontSize(13).
							LineHeight(1.4).TextColor(pal.Ink).MaxLines(2)
						if len(ev.Tags) > 0 {
							ui.Row(c).Wrap().GapX(6).Children(func() {
								for j, tag := range ev.Tags {
									if j >= 2 {
										break
									}
									ui.Box(c).Padding(1, 5).Radius(radiusSmall).Background(pal.Surface).Children(func() {
										ui.Text(c, "#"+tag.Name).FontSize(10.5).TextColor(pal.Muted)
									})
								}
							})
						}
					})
				})
			}
			ui.Box(c).Grow(1)
			footerLabel := t.railPreviewOpen
			if rem := len(entries) - 2; rem > 0 {
				if t.lang == LangEn {
					footerLabel = fmt.Sprintf("+%d more · %s", rem, t.railPreviewOpen)
				} else {
					footerLabel = fmt.Sprintf("还有 %d 条 · %s", rem, t.railPreviewOpen)
				}
			}
			ui.Row(c).Width(innerW).Padding(6, 0, 0, 0).AlignItems(ui.Center).Children(func() {
				ui.Text(c, footerLabel).FontSize(11).TextColor(footerColor)
				ui.Box(c).Grow(1)
				ui.Icon(c, iconChevronR).Size(10, 10).TextColor(footerColor)
			})
		})
	})

	if hover {
		if s.OnPreviewHover != nil {
			s.OnPreviewHover(true)
		}
	} else if s.OnPreviewHover != nil {
		s.OnPreviewHover(false)
	}
	if b.Clicked() && s.OnOpenPanel != nil {
		s.OnOpenPanel()
	}
}

func previewLine(body string) string {
	line := body
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	line = strings.TrimSpace(line)
	return line
}

// PanelView 画 340px 边缘悬浮面板：顶部 40px 轻量栏、速记卡与只读时间线。
func (s *State) PanelView(c *ui.Context) {
	w, h := c.Size()
	if w <= 0 {
		w = 340
	}
	if h <= 0 {
		h = 800
	}
	g := panelGeometry()
	pal, t := s.chrome(c)
	now := s.nowAt(c)
	today := model.DayOf(now)
	s.viewportH = h
	s.initComposer()
	s.initSelection()
	s.armDraft(c)
	s.armLoading(c)
	s.bindPanelKeys(c)
	if s.Live {
		c.After(time.Minute)
	}

	rows := s.rows(today)
	s.visible = rows
	s.list.Selected = &s.selected
	s.list.MoveAnimation = &ui.Animation{Duration: 180 * time.Millisecond}
	s.list.NearEnd = 8
	s.list.EndReached = func(int) { s.loadMore(c) }
	s.list.Header = nil
	s.list.Key = func(i int) any {
		switch r := rows[i]; r.kind {
		case rowHeader:
			return "day:" + string(r.day)
		case rowComposer:
			return "composer"
		case rowEmptyToday:
			return "empty:" + string(r.day)
		case rowBottomSpacer:
			return "bottom-spacer"
		default:
			return r.entry.Entry.ID
		}
	}
	s.list.Label = func(i int) string {
		switch r := rows[i]; r.kind {
		case rowHeader:
			return t.dayLabel(r.day, today) + " " + t.daySub(r.day, today)
		case rowComposer:
			return t.composerName
		case rowEmptyToday:
			return t.emptyToday
		case rowBottomSpacer:
			return ""
		default:
			return s.clock(r.entry.Entry) + " " + r.entry.Entry.Body
		}
	}
	s.hoverSet = false

	if s.composer.scrollTop {
		s.list.ScrollTo(0, ui.Start)
		s.composer.scrollTop = false
	}

	listH := h - 40
	if listH < 0 {
		listH = 0
	}
	var listEl ui.Element
	root := ui.Column(c).Fill().Background(pal.Paper)
	if !s.NativeChrome {
		root = root.Border(1, pal.Border).Radius(16)
	}
	root = root.ObserveInput(s.armComposerCollapse)
	root.Children(func() {
		s.panelTop(c, t, pal)
		listEl = ui.List(c, &s.list, len(rows), func(i int) {
			switch r := rows[i]; r.kind {
			case rowHeader:
				s.headerRow(c, r, today, t, pal, g, nil)
			case rowComposer:
				s.composerBlock(c, t, pal, g)
			case rowEmptyToday:
				s.emptyTodayRow(c, t, pal, g)
			case rowLoading:
				s.loadingRow(c, t, pal, g)
			case rowBottomSpacer:
				s.bottomSpacerRow(c, pal, g)
			default:
				s.entryRow(c, r, today, t, pal, g, i)
			}
		}).Width(w).Height(listH)
	})
	s.finishList(c, listEl, rows)
	if !s.hoverSet && s.hoverRow != -1 {
		s.hoverRow = -1
		c.Invalidate()
	}
	s.trimImages()
	s.applyComposerCollapse(c)
}

func (s *State) bindPanelKeys(c *ui.Context) {
	c.OnWindowShortcut(ui.Cmd, ui.KeyN, func() { s.focusComposer(c) })
	c.OnWindowShortcut(ui.Cmd, ui.KeyEnter, func() {
		if !s.composer.composing {
			s.submit(c)
		}
	})
	c.OnWindowShortcut(0, ui.KeyEscape, func() {
		if s.composer.expanded {
			s.composer.expanded = false
			c.Invalidate()
			return
		}
		if s.OnClosePanel != nil {
			s.OnClosePanel()
		}
	})
}

// panelTop 是面板的 40px 极简顶栏：Dayline 字标、钉住、在主窗口打开、收起。
// 左侧 16px 与下方日期头/输入卡严格同缘，右侧留白与面板内容右缘对齐。
func (s *State) panelTop(c *ui.Context, t text, pal Palette) {
	ui.Column(c).Width(340).Background(pal.Paper).Children(func() {
		ui.Row(c).Width(340).Height(39).Padding(0, 10, 0, 16).AlignItems(ui.Center).Gap(2).Children(func() {
			ui.Text(c, "Dayline").FontSize(13).FontWeight(600).TextColor(withAlpha(pal.Ink, 0.78))
			ui.Box(c).Grow(1)

			tint := pal.Muted
			if s.Pinned {
				tint = pal.Accent
			}
			pin := iconButtonTint(c, pal, iconPin, t.pinPanel, t.pinPanel, controlHit, 14, tint)
			if pin.Clicked() && s.OnPin != nil {
				s.OnPin()
			}

			open := iconButtonSized(c, pal, iconOpen, t.openInMain, t.openInMain, controlHit, 14)
			if open.Clicked() && s.OnOpenMain != nil {
				s.OnOpenMain()
			}
			close := iconButtonSized(c, pal, iconClose, t.closePanel, t.closePanel, controlHit, 12)
			if close.Clicked() && s.OnClosePanel != nil {
				s.OnClosePanel()
			}
		})
		ui.Box(c).Width(340).Height(1).Background(pal.Border)
	})
}

// NewEdgeState 从主窗口状态派生一个边缘宿主：只带数据、草稿、标签与用例，
// 不继承选择、搜索、回收站、编辑或列表状态。
func NewEdgeState(base *State) *State {
	if base == nil {
		return &State{Host: HostEdge, selected: -1}
	}
	return &State{
		Entries:      append([]app.EntryView(nil), base.Entries...),
		Next:         base.Next,
		Draft:        base.Draft,
		ComposerTags: append([]model.TagKey(nil), base.ComposerTags...),
		Tags:         append([]model.Tag(nil), base.Tags...),
		Now:          base.Now,
		Theme:        base.Theme,
		Lang:         base.Lang,
		Live:         base.Live,
		Clock:        base.Clock,
		Actions:      base.Actions,
		Host:         HostEdge,
		NativeChrome: base.NativeChrome,
		selected:     -1,
	}
}

// Reload 用一页新数据替换边缘宿主的列表。
func (s *State) Reload(page app.TimelinePage) {
	s.Entries = page.Entries
	s.Next = page.Next
	s.selected = -1
}

// CanAutoReload 报告当前是否处于常规时间线态，适合静默刷新首屏而不打断用户操作。
func (s *State) CanAutoReload() bool {
	return s.edit == nil &&
		s.trash == nil &&
		!s.searchActive() &&
		!s.search.open &&
		s.jumpedDay == ""
}

// ReloadMain 在处于常规时间线态时用最新首屏替换主窗口条目列表。
func (s *State) ReloadMain(page app.TimelinePage) bool {
	if !s.CanAutoReload() {
		return false
	}
	s.Entries = page.Entries
	s.Next = page.Next
	s.tagsLoaded = false
	s.daysLoaded = false
	if !s.keyboardNav {
		s.selected = -1
	}
	return true
}

// FocusComposer 让下一次渲染聚焦速记行；面板打开时用。
func (s *State) FocusComposer() { s.composer.focusNow = true; s.composer.ring = false }
