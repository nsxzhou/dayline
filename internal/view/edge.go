package view

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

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

const (
	previewHeaderH     = float32(36)
	previewFooterH     = float32(32)
	previewEmptyH      = float32(108)
	previewDefaultMaxH = float32(560)
)

func (s *State) maxPreviewH() float32 {
	if s.MaxPreviewHeight > 0 {
		return s.MaxPreviewHeight
	}
	return previewDefaultMaxH
}

// PreviewHeight 返回悬停预览卡的初始估算高度；真实渲染后若内容高度不同会再经 OnPreviewHeight 校准。
func (s *State) PreviewHeight() int {
	now := s.nowAt(nil)
	entries := s.todayEntries(model.DayOf(now))
	if len(entries) == 0 {
		return int(previewEmptyH)
	}
	maxH := s.maxPreviewH()
	h := previewHeaderH + previewFooterH + 10
	for i := range entries {
		ev := entries[i]
		lines := estimatePreviewLines(ev.Entry.Body)
		h += 16 + float32(lines)*13.5*1.55
		var hasImg, hasFile bool
		for _, a := range ev.Attachments {
			if a.IsImage() {
				hasImg = true
			} else {
				hasFile = true
			}
		}
		if hasImg {
			h += 168
		}
		if hasFile {
			h += 46
		}
		if len(ev.Tags) > 0 {
			h += 24
		}
		if h >= maxH {
			return int(maxH)
		}
	}
	if h < previewEmptyH {
		h = previewEmptyH
	}
	return int(h + 0.5)
}

func estimatePreviewLines(body string) int {
	if strings.TrimSpace(body) == "" {
		return 0
	}
	total := 0
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			total++
			continue
		}
		var w float32
		lines := 1
		for _, r := range line {
			if r < 0x80 {
				w += 7.5
			} else {
				w += 13.5
			}
			if w > 248 {
				lines++
				w = 0
			}
		}
		total += lines
	}
	if total < 1 {
		return 1
	}
	return total
}

// RailView 画贴边极简书签（30×68）：常态低对比静谧收敛，仅保留 5px 系统 Accent 状态点与今日日期；
// 悬停时位置保持稳定，仅做平滑的底色、中性描边与状态点提亮过渡。
// 窗口是 Panel + ShowInactive，不拿键盘；窗口不开系统阴影，圆角与 1px 细描边由这里自绘，
// 否则系统会给内容描一圈离开底板约 2pt 的浅色 hairline，小尺寸上像多叠了一层边框。
func (s *State) RailView(c *ui.Context) {
	w, h := c.Size()
	if w <= 0 {
		w = EdgeRailW
	}
	if h <= 0 {
		h = EdgeRailH
	}
	pal, t := s.chrome(c)
	now := s.nowAt(c)
	today := model.DayOf(now)
	if s.Live {
		c.After(time.Minute)
	}

	b := ui.ButtonBase(c).Width(w).Height(h).Label(t.railLabel).Cursor(ui.CursorPointer)
	hover := b.Hovered()
	pressed := b.Pressed()

	restBg := pal.Surface
	hoverBg := pal.Paper
	if pal.Dark {
		restBg = pal.Surface2
		hoverBg = pal.SurfaceHover
	}
	targetBg := restBg
	targetBorder := pal.Border
	targetInk := withAlpha(pal.Ink, 0.72)
	targetDot := withAlpha(pal.Accent, 0.78)
	scaleTarget := float32(1)
	if pressed {
		targetBg = pal.SurfacePressed
		targetBorder = pal.BorderStrong
		targetInk = pal.Ink
		targetDot = pal.AccentHover
		scaleTarget = 0.94
	} else if hover {
		targetBg = hoverBg
		targetBorder = pal.BorderStrong
		targetInk = pal.Ink
		targetDot = pal.Accent
	}

	bg := b.AnimateColor("rail-bg", targetBg, hoverAnim)
	border := b.AnimateColor("rail-border", targetBorder, hoverAnim)
	ink := b.AnimateColor("rail-ink", targetInk, hoverAnim)
	dot := b.AnimateColor("rail-dot", targetDot, hoverAnim)
	contentScale := b.AnimateTo("rail-scale", scaleTarget, hoverAnim)

	b = b.Background(bg)
	b = b.Radius(EdgeRailRadius).Border(1, border)

	b.Children(func() {
		ui.Column(c).Width(w).Height(h).
			AlignItems(ui.Center).Justify(ui.Center).Gap(6).
			Scale(contentScale, contentScale).Children(func() {
			ui.Box(c).Width(5).Height(5).Radius(2.5).Background(dot)
			ui.Text(c, dayNumber(today)).FontSize(15).FontWeight(600).TextColor(ink)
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

// PreviewView 画 340px 悬停预览卡：完整只读展示今天全部记录，超出安全高度时中间区域可内滚动。
func (s *State) PreviewView(c *ui.Context) {
	w, h := c.Size()
	if w <= 0 {
		w = EdgePreviewW
	}
	if h <= 0 {
		h = float32(s.PreviewHeight())
	}
	g := previewGeometry()
	g.contentW = w
	g.bandWidth = w - 32
	g.bodyW = w - g.bodyX - 16
	pal, t := s.chrome(c)
	now := s.nowAt(c)
	today := model.DayOf(now)
	entries := s.todayEntries(today)

	root := ui.Column(c).Width(w).Height(h).Background(pal.Paper).Clip()
	if !s.NativeChrome {
		root = root.Radius(radiusWindow).Border(1, pal.Border)
	}
	var contentCol ui.Element
	root.Children(func() {
		if len(entries) == 0 {
			emptyBtn := ui.ButtonBase(c).Width(w).Height(h).Label(t.railPreview).Cursor(ui.CursorPointer)
			targetBg := pal.Paper
			targetFooter := pal.Muted
			if emptyBtn.Pressed() {
				targetBg = pal.SurfacePressed
				targetFooter = pal.Accent
			} else if emptyBtn.Hovered() {
				targetBg = pal.Surface2
				targetFooter = pal.Ink
			}
			emptyBtn = emptyBtn.Background(emptyBtn.AnimateColor("prev-empty-bg", targetBg, hoverAnim))
			footerColor := emptyBtn.AnimateColor("prev-empty-ft", targetFooter, hoverAnim)
			emptyBtn.Children(func() {
				ui.Column(c).Width(w).Height(h).Children(func() {
					ui.Row(c).Width(w).Height(previewHeaderH).Padding(0, 16).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Width(6).Height(6).Radius(3).Background(pal.Accent).MarginEnd(8)
						ui.Text(c, t.dayLabel(today, today)).FontSize(13.5).FontWeight(600).TextColor(pal.Ink)
						ui.Box(c).Grow(1)
						ui.Text(c, t.daySub(today, today)).FontSize(11).TextColor(pal.Muted)
					})
					ui.Box(c).Width(w).Height(1).Background(pal.Border)
					ui.Column(c).Width(w).Grow(1).Padding(12, 16).Justify(ui.Center).Children(func() {
						ui.Text(c, t.emptyToday).Width(w - 32).FontSize(12.5).LineHeight(1.45).TextColor(pal.Muted)
					})
					ui.Box(c).Width(w).Height(1).Background(pal.Border)
					ui.Row(c).Width(w).Height(previewFooterH).Padding(0, 16).AlignItems(ui.Center).Children(func() {
						ui.Text(c, t.previewEmptyOpen).FontSize(11).TextColor(footerColor)
						ui.Box(c).Grow(1)
						ui.Icon(c, iconChevronR).Size(10, 10).TextColor(footerColor)
					})
				})
			})
			if emptyBtn.Clicked() && s.OnOpenPanel != nil {
				s.OnOpenPanel()
			}
			return
		}

		// 固定头部：点击展开 Edge panel。
		hdr := ui.ButtonBase(c).Width(w).Height(previewHeaderH).Padding(0, 16).
			Label(t.railPreviewOpen).Cursor(ui.CursorPointer)
		hdrBg := pal.Paper
		if hdr.Pressed() {
			hdrBg = pal.SurfacePressed
		} else if hdr.Hovered() {
			hdrBg = pal.RowHover
		}
		hdr = hdr.Background(hdr.AnimateColor("prev-hdr-bg", hdrBg, hoverAnim))
		hdr.Children(func() {
			ui.Row(c).Width(w - 32).Height(previewHeaderH).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(6).Height(6).Radius(3).Background(pal.Accent).MarginEnd(8)
				ui.Text(c, t.dayLabel(today, today)).FontSize(13.5).FontWeight(600).TextColor(pal.Ink)
				ui.Box(c).Grow(1)
				ui.Text(c, t.daySub(today, today)).FontSize(11).TextColor(pal.Muted)
			})
		})
		if hdr.Clicked() && s.OnOpenPanel != nil {
			s.OnOpenPanel()
		}
		ui.Box(c).Width(w).Height(1).Background(pal.Border)

		// 中部可滚动完整今日记录区：固定头尾 74px + 两条 1px 分隔线。
		scrollH := h - previewHeaderH - previewFooterH - 2
		if scrollH < 0 {
			scrollH = 0
		}
		ui.Scroll(c).Width(w).Height(scrollH).Children(func() {
			contentCol = ui.Column(c).Width(w).Padding(4, 0).Children(func() {
				for i := range entries {
					s.previewEntryRow(c, entries[i], i, len(entries), t, pal, g)
				}
			})
		})

		// 固定底栏：显示今日总条数与面板入口。
		ui.Box(c).Width(w).Height(1).Background(pal.Border)
		ftr := ui.ButtonBase(c).Width(w).Height(previewFooterH).Padding(0, 16).
			Label(t.previewCountOpen(len(entries))).Cursor(ui.CursorPointer)
		ftrBg := pal.Paper
		ftrFg := pal.Muted
		if ftr.Pressed() {
			ftrBg = pal.SurfacePressed
			ftrFg = pal.Accent
		} else if ftr.Hovered() {
			ftrBg = pal.RowHover
			ftrFg = pal.Ink
		}
		ftr = ftr.Background(ftr.AnimateColor("prev-ftr-bg", ftrBg, hoverAnim))
		fgColor := ftr.AnimateColor("prev-ftr-fg", ftrFg, hoverAnim)
		ftr.Children(func() {
			ui.Row(c).Width(w - 32).Height(previewFooterH).AlignItems(ui.Center).Children(func() {
				ui.Text(c, t.previewCountOpen(len(entries))).FontSize(11).TextColor(fgColor)
				ui.Box(c).Grow(1)
				ui.Icon(c, iconChevronR).Size(10, 10).TextColor(fgColor)
			})
		})
		if ftr.Clicked() && s.OnOpenPanel != nil {
			s.OnOpenPanel()
		}
	})

	if contentCol.Valid() && s.OnPreviewHeight != nil {
		if bh := contentCol.Bounds().H; bh > 0 {
			s.previewProbeSent = s.previewProbeSeq
			desired := int(bh + previewHeaderH + previewFooterH + 2 + 0.5)
			maxH := int(s.maxPreviewH())
			if desired > maxH {
				desired = maxH
			}
			if desired < int(previewEmptyH) {
				desired = int(previewEmptyH)
			}
			cur := int(h + 0.5)
			if desired-cur > 2 || cur-desired > 2 {
				s.OnPreviewHeight(desired)
			}
		} else if s.previewProbeSent == s.previewProbeSeq {
			s.previewProbeSeq++
			c.Invalidate()
		}
	}

	if root.Hovered() {
		if s.OnPreviewHover != nil {
			s.OnPreviewHover(true)
		}
	} else if s.OnPreviewHover != nil {
		s.OnPreviewHover(false)
	}
}

func (s *State) previewEntryRow(c *ui.Context, ev app.EntryView, idx, total int, t text, pal Palette, g geometry) {
	label := s.clock(ev.Entry) + " " + ev.Entry.Body
	if strings.TrimSpace(ev.Entry.Body) == "" && len(ev.Attachments) > 0 {
		label = s.clock(ev.Entry) + " " + t.attachments(len(ev.Attachments))
	}
	var rowBg, dotColor ui.Color
	b := ui.ButtonBase(c).Width(g.contentW).Padding(g.rowPadY, 0, g.rowPadY, 0).
		AlignItems(ui.Start).Cursor(ui.CursorPointer).Label(label).
		Draw(func(p *ui.Painter, box ui.Rect) {
			if rowBg.A > 0 {
				p.Fill(rowHighlightRect(box, g), rowBg, radiusCard)
			}
			x := box.X + g.spineX
			y := box.Y + g.rowPadY + g.bodyLineH()/2
			if total >= 2 {
				if idx > 0 {
					p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: y - box.Y}, pal.Border, 0)
				}
				if idx < total-1 {
					p.Fill(ui.Rect{X: x - 0.5, Y: y, W: 1, H: box.Y + box.H - y}, pal.Border, 0)
				}
			}
			p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, dotColor, 2.5)
		})
	hover := b.Hovered()
	pressed := b.Pressed()
	targetBg := ui.Color{}
	targetDot := pal.BorderStrong
	switch {
	case pressed:
		targetBg = pal.SurfacePressed
		targetDot = pal.Accent
	case hover:
		targetBg = pal.RowHover
		targetDot = pal.Accent
	}
	rowBg = b.AnimateColor("prev-row-bg", targetBg, rowHoverAnim)
	dotColor = b.AnimateColor("prev-row-dot", targetDot, hoverAnim)

	b.Children(func() {
		ui.Row(c).Width(g.contentW).AlignItems(ui.Start).Children(func() {
			ui.Box(c).Width(g.timePadL)
			ui.Column(c).Width(g.timeSlot).Padding((g.bodyLineH()-sizeMeta)/2, 0, 0, 0).Children(func() {
				ui.Text(c, s.clock(ev.Entry)).Width(g.timeSlot).TextAlign(ui.End).NoWrap().
					Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
			})
			ui.Box(c).Width(g.bodyX - g.timePadL - g.timeSlot)
			ui.Column(c).Width(g.bodyW).Gap(5).Children(func() {
				if ev.Entry.Body != "" {
					src := ev.Entry.Body
					if utf8.RuneCountInString(src) > longBodyRunes {
						src = truncateMarkdownPrefix(src, 40, longBodyRunes)
					}
					opts := s.markdownOptions(c, ev.Entry.ID, pal, g)
					markdown.View(c, src, opts).Width(g.bodyW)
				}
				if len(ev.Attachments) > 0 {
					s.entryAttachments(c, ev, t, pal, g)
				}
				if len(ev.Tags) > 0 {
					s.metaRow(c, ev, t, pal)
				}
			})
			ui.Box(c).Width(g.rightGutter())
		})
	})
	if b.Clicked() {
		if s.OnOpenEntry != nil {
			s.OnOpenEntry(ev.Entry.Day, ev.Entry.ID)
		} else if s.OnOpenPanel != nil {
			s.OnOpenPanel()
		}
	}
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
		s.panelTop(c, t, pal, w)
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
func (s *State) panelTop(c *ui.Context, t text, pal Palette, w float32) {
	ui.Column(c).Width(w).Background(pal.Paper).Children(func() {
		ui.Row(c).Width(w).Height(39).Padding(0, 10, 0, 16).AlignItems(ui.Center).Gap(2).Children(func() {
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
