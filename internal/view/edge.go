package view

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

func todayEntriesFrom(entries []app.EntryView, today model.Day) []app.EntryView {
	var out []app.EntryView
	for _, ev := range entries {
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
	now := s.nowAt()
	entries := s.Entries
	if s.signals != nil {
		entries = s.signals.entries.Peek()
	}
	todayEntries := todayEntriesFrom(entries, model.DayOf(now))
	if len(todayEntries) == 0 {
		return int(previewEmptyH)
	}
	maxH := s.maxPreviewH()
	h := previewHeaderH + previewFooterH + 10
	for i := range todayEntries {
		ev := todayEntries[i]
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

// RailView 画贴边极简书签（30×68）：支持原生 Vibrancy 通透材质、左右停靠方向标识与拖拽态反馈。
func (s *State) RailView() {
	c := ui.Current()
	sig := s.sig()
	applyWindowTheme(c, sig.theme)
	applyVibrancyRoot(c)
	texts := s.textsMemo(c)
	s.startLiveClock(c)

	wFn := func() float32 {
		w := c.Size().Get().Width
		if w <= 0 {
			return EdgeRailW
		}
		return w
	}
	hFn := func() float32 {
		h := c.Size().Get().Height
		if h <= 0 {
			return EdgeRailH
		}
		return h
	}
	railHovered := ui.NewSignal(false)
	railBg := func() style.Color {
		if railHovered.Get() {
			return vibrancyBg(c, colRailHoverBg, colRailGlassHover)
		}
		return vibrancyBg(c, colRailBg, colRailGlassBg)
	}

	var b ui.Element
	b = ui.ButtonBase().Group().
		Style(
			style.Width(wFn), style.Height(hFn),
			style.Cursor(style.CursorPointer),
			style.Radius(EdgeRailRadius),
			style.BorderWidth(1),
			style.BorderColor(func() style.Color {
				if sig.railDragging.Get() {
					return style.Palette.Accent
				}
				if railHovered.Get() {
					return style.Palette.BorderStrong
				}
				return style.Palette.Border
			}),
			style.Background(railBg),
			style.Shadow(style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true}),
			style.Pressed(style.Background(style.Palette.SurfacePressed), style.BorderColor(style.Palette.BorderStrong)),
			style.When(sig.railDragging.Get, style.Scale(0.95)),
			ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
		).
		FocusRingOffset(-1).
		Label(func() string { return texts.Get().railLabel }).
		Draw(func(p *ui.Painter, box ui.Rect) {
			side := sig.railSide.Peek()
			gripX := box.X + box.W - 3.5
			if side == "left" {
				gripX = box.X + 2
			}
			gripH := float32(12)
			gripColor := style.Palette.BorderStrong
			if sig.railDragging.Peek() {
				gripColor = style.Palette.Accent
			}
			p.Fill(ui.Rect{X: gripX, Y: box.Y + (box.H-gripH)/2, W: 1.5, H: gripH}, gripColor, 0.75)
		}).
		OnHover(func(in bool) {
			railHovered.Set(in)
			if s.OnRailHover != nil {
				s.OnRailHover(in && !sig.railDragging.Peek())
			}
		}).
		OnPointer(func(ev ui.PointerEvent) {
			var next *bool
			switch ev.Kind {
			case ui.PointerPress:
				v := true
				next = &v
			case ui.PointerRelease, ui.PointerCancel:
				v := false
				next = &v
			}
			if next != nil && *next != sig.railPressed.Peek() {
				sig.railPressed.Set(*next)
				if s.OnRailPress != nil {
					s.OnRailPress(*next)
				}
			}
		}).
		OnClick(func() {
			if s.RailSuppressClick {
				s.RailSuppressClick = false
				return
			}
			if s.OnOpenPanel != nil {
				s.OnOpenPanel()
			}
		})

	ui.Effect(func() {
		sig.railSide.Get()
		sig.railDragging.Get()
		b.Repaint()
	})

	b.Children(func() {
		ui.Column().Style(
			style.Width(wFn), style.Height(hFn),
			style.Align(style.Center), style.Justify(style.Center), style.Gap(6),
			style.Scale(1),
			style.GroupPressed(style.Scale(0.94)),
			ui.Animate(&ui.Transition{Pose: true, Animation: hoverAnim}),
		).Children(func() {
			ui.Box().Style(
				style.Width(5), style.Height(5), style.Radius(2.5),
				style.Background(colRailDot),
				style.GroupHover(style.Background(style.Palette.Accent)),
				style.GroupPressed(style.Background(style.Palette.AccentHover)),
				ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
			)
			ui.Text(func() string {
				return dayNumber(s.todayModelSig())
			}).Style(
				styleMonoNum,
				style.FontSize(13.5), style.FontWeight(style.Semibold),
				style.TextColor(colRailInk),
				style.GroupHover(style.TextColor(style.Palette.Text)),
				style.GroupPressed(style.TextColor(style.Palette.Text)),
				ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
			)
		})
	})
}

// PreviewView 画 340px 悬停预览卡：支持原生 Vibrancy 通透材质，完整只读展示今天全部记录。
func (s *State) PreviewView() {
	c := ui.Current()
	sig := s.sig()
	applyWindowTheme(c, sig.theme)
	applyVibrancyRoot(c)
	texts := s.textsMemo(c)
	s.startLiveClock(c)
	installChromePolish(c, texts)

	gMemo := ui.NewMemo(func() geometry {
		w := c.Size().Get().Width
		if w <= 0 {
			w = EdgePreviewW
		}
		f := TimeFormat("")
		if s.Clock != nil {
			f = s.Clock.Get()
		}
		g := geometryFor(w, f)
		pg := previewGeometry()
		g.panel = pg.panel
		g.preview = pg.preview
		g.contentW = w
		g.bandWidth = w - 32
		g.timePadL = pg.timePadL
		g.timeSlot = pg.timeSlot
		g.spineX = pg.spineX
		g.bodyX = pg.bodyX
		g.bodyW = w - pg.bodyX - 16
		g.bodySize = pg.bodySize
		g.bodyLH = pg.bodyLH
		g.rowPadY = pg.rowPadY
		return g
	})

	wFn := func() float32 {
		w := c.Size().Get().Width
		if w <= 0 {
			return EdgePreviewW
		}
		return w
	}
	hFn := func() float32 {
		h := c.Size().Get().Height
		if h <= 0 {
			return float32(s.PreviewHeight())
		}
		return h
	}

	todayEntries := ui.NewMemoFunc(func() []app.EntryView {
		return todayEntriesFrom(sig.entries.Get(), s.todayModelSig())
	}, nil)

	previewBg := func() style.Color {
		return vibrancyBg(c, style.Palette.Background, colPreviewGlassBg)
	}
	rootStyle := []style.Attr{
		style.Width(wFn), style.Height(hFn),
		style.Background(previewBg),
		style.Overflow(style.Clip),
	}
	if !s.NativeChrome {
		rootStyle = append(rootStyle, style.Radius(radiusWindow), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	}

	root := ui.Column().Style(rootStyle...)
	if s.OnPreviewHover != nil {
		root.OnHover(s.OnPreviewHover)
	}

	type previewItem struct {
		ev    app.EntryView
		idx   int
		total int
	}

	root.Children(func() {
		ui.Show(func() bool { return len(todayEntries.Get()) == 0 }, func() {
			emptyBtn := ui.ButtonBase().Group().
				Style(
					style.Width(wFn), style.Height(hFn), style.Cursor(style.CursorPointer),
					style.Background(style.Transparent),
					style.Hover(style.Background(colRowHover)),
					style.Pressed(style.Background(style.Palette.SurfacePressed)),
					ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
				).
				Label(func() string { return texts.Get().railPreview }).
				OnClick(func() {
					if s.OnOpenPanel != nil {
						s.OnOpenPanel()
					}
				})

			footerStyle := style.Of(
				style.TextColor(style.Palette.TextMuted),
				style.GroupHover(style.TextColor(style.Palette.Text)),
				style.GroupPressed(style.TextColor(style.Palette.Accent)),
				ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
			)
			emptyBtn.Children(func() {
				ui.Column().Style(style.Width(wFn), style.Height(hFn)).Children(func() {
					ui.Row().Style(style.Width(wFn), style.Height(previewHeaderH), style.Padding(0, 16), style.Align(style.Center)).Children(func() {
						ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(style.Palette.Accent), style.MarginEnd(8))
						ui.Text(func() string {
							today := s.todayModelSig()
							return texts.Get().dayLabel(today, today)
						}).Style(style.FontSize(13.5), style.FontWeight(style.Semibold), style.TextColor(style.Palette.Text))
						ui.Box().Style(style.Grow(1))
						ui.Text(func() string {
							today := s.todayModelSig()
							return texts.Get().daySub(today, today)
						}).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
					})
					ui.Box().Style(style.Width(wFn), style.Height(1), style.Background(style.Palette.Border))
					ui.Column().Style(style.Width(wFn), style.Grow(1), style.Padding(12, 16), style.Justify(style.Center)).Children(func() {
						ui.Text(func() string { return texts.Get().emptyToday }).
							Style(style.Width(func() float32 { return wFn() - 32 }), style.FontSize(12.5), style.LineHeight(1.45), style.TextColor(style.Palette.TextMuted))
					})
					ui.Box().Style(style.Width(wFn), style.Height(1), style.Background(style.Palette.Border))
					ui.Row().Style(style.Width(wFn), style.Height(previewFooterH), style.Padding(0, 16), style.Align(style.Center)).Children(func() {
						ui.Text(func() string { return texts.Get().previewEmptyOpen }).Style(style.FontSize(11), footerStyle)
						ui.Box().Style(style.Grow(1))
						ui.Icon(iconChevronR).Style(style.Width(10), style.Height(10), footerStyle)
					})
				})
			})
		}, func() {
			// 固定头部：点击展开 Edge panel。
			ui.ButtonBase().
				Style(
					style.Width(wFn), style.Height(previewHeaderH), style.Padding(0, 16), style.Cursor(style.CursorPointer),
					style.Background(style.Transparent),
					style.Hover(style.Background(colRowHover)),
					style.Pressed(style.Background(style.Palette.SurfacePressed)),
					ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
				).
				Label(func() string { return texts.Get().railPreviewOpen }).
				OnClick(func() {
					if s.OnOpenPanel != nil {
						s.OnOpenPanel()
					}
				}).
				Children(func() {
					ui.Row().Style(style.Width(func() float32 { return wFn() - 32 }), style.Height(previewHeaderH), style.Align(style.Center)).Children(func() {
						ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(style.Palette.Accent), style.MarginEnd(8))
						ui.Text(func() string {
							today := s.todayModelSig()
							return texts.Get().dayLabel(today, today)
						}).Style(style.FontSize(13.5), style.FontWeight(600), style.TextColor(style.Palette.Text))
						ui.Box().Style(style.Grow(1))
						ui.Text(func() string {
							today := s.todayModelSig()
							return texts.Get().daySub(today, today)
						}).Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
					})
				})

			ui.Box().Style(style.Width(wFn), style.Height(1), style.Background(style.Palette.Border))

			scrollH := func() float32 {
				sh := hFn() - previewHeaderH - previewFooterH - 2
				if sh < 0 {
					return 0
				}
				return sh
			}

			var contentCol ui.Element
			ui.ScrollView().Style(style.Width(wFn), style.Height(scrollH)).Children(func() {
				itemsMemo := ui.NewMemoFunc(func() []previewItem {
					list := todayEntries.Get()
					out := make([]previewItem, len(list))
					for i, ev := range list {
						out[i] = previewItem{ev: ev, idx: i, total: len(list)}
					}
					return out
				}, nil)

				contentCol = ui.Column().Style(style.Width(wFn), style.Padding(4, 0, 8, 0)).Children(func() {
					ui.For(itemsMemo, func(it previewItem) string { return it.ev.Entry.ID }, func(it previewItem) {
						s.previewEntryRow(c, it.ev, it.idx, it.total, texts, gMemo)
					})
				})
			})

			contentSize := contentCol.Size()
			ui.Effect(func() {
				bh := contentSize.Get().Height
				if bh <= 0 || s.OnPreviewHeight == nil {
					return
				}
				desired := int(bh + previewHeaderH + previewFooterH + 2 + 0.5)
				maxH := int(s.maxPreviewH())
				if desired > maxH {
					desired = maxH
				}
				if desired < int(previewEmptyH) {
					desired = int(previewEmptyH)
				}
				cur := int(c.Size().Get().Height + 0.5)
				if (desired-cur > 2 || cur-desired > 2) && desired != sig.lastPreviewH {
					sig.lastPreviewH = desired
					s.OnPreviewHeight(desired)
				}
			})

			ui.Box().Style(style.Width(wFn), style.Height(1), style.Background(style.Palette.Border))

			ftrStyle := style.Of(
				style.TextColor(style.Palette.TextMuted),
				style.GroupHover(style.TextColor(style.Palette.Text)),
				style.GroupPressed(style.TextColor(style.Palette.Accent)),
				ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
			)
			ui.ButtonBase().Group().
				Style(
					style.Width(wFn), style.Height(previewFooterH), style.Padding(0, 16), style.Cursor(style.CursorPointer),
					style.Background(style.Transparent),
					style.Hover(style.Background(colRowHover)),
					style.Pressed(style.Background(style.Palette.SurfacePressed)),
					ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
				).
				Label(func() string { return texts.Get().previewCountOpen(len(todayEntries.Get())) }).
				OnClick(func() {
					if s.OnOpenPanel != nil {
						s.OnOpenPanel()
					}
				}).
				Children(func() {
					ui.Row().Style(style.Width(func() float32 { return wFn() - 32 }), style.Height(previewFooterH), style.Align(style.Center)).Children(func() {
						ui.Text(func() string {
							return texts.Get().previewCountOpen(len(todayEntries.Get()))
						}).Style(styleTabularNum, style.FontSize(11), ftrStyle)
						ui.Box().Style(style.Grow(1))
						ui.Icon(iconChevronR).Style(style.Width(10), style.Height(10), ftrStyle)
					})
				})
		})
	})
}

func (s *State) previewEntryRow(c *ui.Context, ev app.EntryView, idx, total int, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)

	rowBg := ui.AnimateColorTo(func() style.Color {
		if pressed.Get() {
			return style.Palette.SurfacePressed
		}
		if hovered.Get() {
			return colRowHover
		}
		return style.Transparent
	}, rowHoverAnim)
	dotColor := ui.AnimateColorTo(func() style.Color {
		if pressed.Get() || hovered.Get() {
			return style.Palette.Accent
		}
		return style.Palette.BorderStrong
	}, hoverAnim)

	b := ui.ButtonBase().
		Style(
			style.Width(func() float32 { return g.Get().contentW }),
			style.Padding(func() style.Edges { return style.Pad(g.Get().rowPadY, 0) }),
			style.Align(style.Start),
			style.Cursor(style.CursorPointer),
		).
		FocusRingOffset(-1).
		Label(func() string {
			t := texts.Get()
			if s.Clock != nil {
				_ = s.Clock.Get()
			}
			label := s.clock(ev.Entry) + " " + ev.Entry.Body
			if strings.TrimSpace(ev.Entry.Body) == "" && len(ev.Attachments) > 0 {
				label = s.clock(ev.Entry) + " " + t.attachments(len(ev.Attachments))
			}
			return label
		}).
		Draw(func(p *ui.Painter, box ui.Rect) {
			curG := g.Peek()
			if bg := rowBg.Peek(); bg.A > 0 {
				p.Fill(rowHighlightRect(box, curG), bg, radiusCard)
			}
			x := box.X + curG.spineX
			y := box.Y + curG.rowPadY + curG.bodyLineH()/2
			if total >= 2 {
				if idx > 0 {
					p.Fill(ui.Rect{X: x - 0.5, Y: box.Y, W: 1, H: y - box.Y}, style.Palette.Border, 0)
				}
				if idx < total-1 {
					p.Fill(ui.Rect{X: x - 0.5, Y: y, W: 1, H: box.Y + box.H - y}, style.Palette.Border, 0)
				}
			}
			p.Fill(ui.Rect{X: x - 2.5, Y: y - 2.5, W: 5, H: 5}, dotColor.Peek(), 2.5)
		}).
		OnHover(hovered.Set).
		OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				pressed.Set(true)
			case ui.PointerRelease, ui.PointerCancel:
				pressed.Set(false)
			}
		}).
		OnClick(func() {
			if s.OnOpenEntry != nil {
				s.OnOpenEntry(ev.Entry.Day, ev.Entry.ID)
			} else if s.OnOpenPanel != nil {
				s.OnOpenPanel()
			}
		})

	ui.Effect(func() {
		rowBg.Get()
		dotColor.Get()
		g.Get()
		b.Repaint()
	})

	b.Children(func() {
		ui.Row().Style(style.Width(func() float32 { return g.Get().contentW }), style.Align(style.Start)).Children(func() {
			ui.Box().Style(style.Width(func() float32 { return g.Get().timePadL }))
			ui.Column().Style(
				style.Width(func() float32 { return g.Get().timeSlot }),
				style.Padding(func() style.Edges { return style.Pad((g.Get().bodyLineH()-sizeMeta)/2, 0, 0, 0) }),
			).Children(func() {
				ui.Text(func() string {
					if s.Clock != nil {
						_ = s.Clock.Get()
					}
					_ = texts.Get()
					return s.clock(ev.Entry)
				}).Style(
					styleMonoNum,
					style.Width(func() float32 { return g.Get().timeSlot }),
					style.TextAlign(style.End), style.NoWrap(true),
					style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted),
				)
			})
			ui.Box().Style(style.Width(func() float32 {
				curG := g.Get()
				return curG.bodyX - curG.timePadL - curG.timeSlot
			}))
			ui.Column().Style(style.Width(func() float32 { return g.Get().bodyW }), style.Gap(6)).Children(func() {
				if ev.Entry.Body != "" {
					src := ev.Entry.Body
					if utf8.RuneCountInString(src) > longBodyRunes {
						src = truncateMarkdownPrefix(src, 40, longBodyRunes)
					}
					opts := s.markdownOptions(ev.Entry.ID, c, g.Peek())
					markdown.View(src, opts).Style(style.Width(func() float32 { return g.Get().bodyW }))
				}
				if len(ev.Attachments) > 0 {
					s.entryAttachments(ev, texts, g)
				}
				if len(ev.Tags) > 0 {
					s.metaRow(ev, texts)
				}
			})
			ui.Box().Style(style.Width(func() float32 { return g.Get().rightGutter() }))
		})
	})
}

// PanelView 画 340px 边缘悬浮面板：支持原生 Vibrancy 通透材质、顶部轻量栏、速记卡、时间线与反馈层。
func (s *State) PanelView() {
	c := ui.Current()
	sig := s.sig()
	applyWindowTheme(c, sig.theme)
	applyVibrancyRoot(c)
	texts := s.textsMemo(c)
	s.startLiveClock(c)
	installChromePolish(c, texts)

	gMemo := ui.NewMemo(func() geometry {
		if s.Clock != nil {
			_ = s.Clock.Get()
		}
		return panelGeometry()
	})

	sig.rows = ui.NewMemoFunc(func() []row {
		return annotateSpine(s.timelineRows(s.todayModelSig()))
	}, nil)
	sel := ui.NewSelector(sig.selectedID)

	s.bindPanelKeys()

	wFn := func() float32 {
		w := c.Size().Get().Width
		if w <= 0 {
			return 340
		}
		return w
	}
	listHFn := func() float32 {
		h := c.Size().Get().Height
		if h <= 0 {
			h = 800
		}
		lh := h - 40
		if lh < 0 {
			return 0
		}
		return lh
	}
	panelBg := func() style.Color {
		return vibrancyBg(c, style.Palette.Background, colPanelGlassBg)
	}

	rootStyle := []style.Attr{
		style.Width(style.Fill),
		style.Height(style.Fill),
		style.Background(panelBg),
	}
	if !s.NativeChrome {
		rootStyle = append(rootStyle, style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(16))
	}

	var listEl *ui.ListElement[row, string]
	ui.Column().
		Style(rootStyle...).
		ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == ui.InputPointerDown {
				sig.composerCollapseArm = false
			} else if ev.Kind == ui.InputPointerUp {
				if sig.composerExpanded.Peek() && s.composerCollapsible() {
					sig.composerCollapseArm = true
					c.Post(func() {
						if sig.composerCollapseArm && sig.composerExpanded.Peek() && s.composerCollapsible() {
							sig.composerCollapseArm = false
							sig.composerExpanded.Set(false)
							sig.composerRing.Set(false)
						}
					})
				}
			}
		}).
		Children(func() {
			s.panelTop(texts, wFn)

			listEl = ui.List(sig.rows, (row).key, func(r row, lr ui.ListRow) {
				lr.Element().Label(func() string { return s.rowAccessLabel(r, texts.Get()) })
				switch r.kind {
				case rowHeader:
					s.headerRow(c, r, texts, gMemo, nil, lr)
				case rowComposer:
					s.composerBlock(c, texts, gMemo)
				case rowEmptyToday:
					s.emptyTodayRow(texts, gMemo)
				case rowLoading:
					s.loadingRow(texts, gMemo)
				case rowBottomSpacer:
					s.bottomSpacerRow(gMemo)
				default:
					s.entryRow(c, r, texts, gMemo, sel, listEl)
				}
			}).
				MoveAnimation(ui.Animation{Duration: 180 * time.Millisecond}).
				NearEnd(8).
				EndReached(func(int) { s.loadMore() }).
				RowLabel(func(r row) string { return s.rowAccessLabel(r, texts.Peek()) }).
				Style(style.Width(wFn), style.Height(listHFn))
		})

	s.listEl = listEl
	ui.Watch(sig.scrollToTop.Get, func(seq, prev uint64) {
		if seq > 0 && seq != prev && s.listEl != nil {
			ui.Flush()
			s.listEl.ScrollTo(0, style.Start)
		}
	})
	s.errorBarLayer(texts, gMemo)
}

func (s *State) bindPanelKeys() {
	sig := s.sig()
	ui.Shortcut(ui.Cmd, ui.KeyN, func() { s.focusComposer() })
	ui.Shortcut(ui.Cmd, ui.KeyEnter, func() {
		if !sig.composerComposing {
			s.submit()
		}
	})
	ui.Shortcut(0, ui.KeyEscape, func() {
		if sig.composerExpanded.Peek() {
			sig.composerExpanded.Set(false)
			sig.composerRing.Set(false)
			return
		}
		if s.OnClosePanel != nil {
			s.OnClosePanel()
		}
	})
}

// panelTop 是面板的 40px 极简顶栏：Dayline 字标、钉住（激活态带 Accent 底囊）、在主窗口打开、收起。
func (s *State) panelTop(texts *ui.Memo[text], wFn func() float32) {
	sig := s.sig()
	ui.Column().Style(style.Width(wFn)).Children(func() {
		ui.Row().Style(style.Width(wFn), style.Height(39), style.Padding(0, 10, 0, 16), style.Align(style.Center), style.Gap(3)).Children(func() {
			ui.Text("Dayline").Style(style.FontSize(13), style.FontWeight(style.Semibold), style.TextColor(colEdgeInkMuted))
			ui.Box().Style(style.Grow(1))

			pinBtn := iconButtonTint(
				iconPin,
				func() string { return texts.Get().pinPanel },
				func() string { return texts.Get().pinPanel },
				controlHit, 14,
				func() style.Color {
					if sig.pinned.Get() {
						return style.Palette.Accent
					}
					return style.Palette.TextMuted
				},
			)
			pinBtn.Style(style.When(sig.pinned.Get, style.Background(colPinActiveBg)))
			pinBtn.OnClick(func() {
				if s.OnPin != nil {
					s.OnPin()
				}
			})

			iconButtonSized(
				iconOpen,
				func() string { return texts.Get().openInMain },
				func() string { return texts.Get().openInMain },
				controlHit, 14,
			).OnClick(func() {
				if s.OnOpenMain != nil {
					s.OnOpenMain()
				}
			})

			iconButtonSized(
				iconClose,
				func() string { return texts.Get().closePanel },
				func() string { return texts.Get().closePanel },
				controlHit, 12,
			).OnClick(func() {
				if s.OnClosePanel != nil {
					s.OnClosePanel()
				}
			})
		})
		ui.Box().Style(style.Width(wFn), style.Height(1), style.Background(style.Palette.Border))
	})
}

// NewEdgeState 从主窗口状态派生一个边缘宿主：只带数据、草稿、标签与用例，
// 不继承选择、搜索、回收站、编辑或列表状态。
func NewEdgeState(base *State) *State {
	if base == nil {
		return &State{Host: HostEdge}
	}
	entries := base.Entries
	next := base.Next
	draft := base.Draft
	ct := base.ComposerTags
	tags := base.Tags
	theme := base.Theme
	lang := base.Lang
	unexp := base.UnexportedDays
	if base.signals != nil {
		entries = base.signals.entries.Peek()
		next = base.signals.next.Peek()
		draft = base.signals.draft.Peek()
		ct = base.signals.composerTags.Peek()
		tags = base.signals.tags.Peek()
		theme = base.signals.theme.Peek()
		lang = base.signals.lang.Peek()
		unexp = base.signals.unexportedDays.Peek()
	}
	return &State{
		Entries:        append([]app.EntryView(nil), entries...),
		Next:           next,
		Draft:          draft,
		ComposerTags:   append([]model.TagKey(nil), ct...),
		Tags:           append([]model.Tag(nil), tags...),
		Now:            base.Now,
		Theme:          theme,
		Lang:           lang,
		Live:           base.Live,
		Clock:          base.Clock,
		Actions:        base.Actions,
		Host:           HostEdge,
		NativeChrome:   base.NativeChrome,
		UnexportedDays: unexp,
	}
}

// Reload 用一页新数据替换边缘宿主的列表。
func (s *State) Reload(page app.TimelinePage) {
	s.setEntries(page.Entries, page.Next)
	if s.signals != nil {
		s.signals.selectedID.Set("")
		s.signals.keyboardNav.Set(false)
	}
}

// CanAutoReload 报告当前是否处于常规时间线态，适合静默刷新首屏而不打断用户操作。
func (s *State) CanAutoReload() bool {
	sig := s.sig()
	return sig.editingID.Peek() == "" &&
		!sig.trashActive.Peek() &&
		!s.searchActive() &&
		!sig.searchOpen.Peek() &&
		sig.jumpedDay.Peek() == ""
}

// ReloadMain 在处于常规时间线态时用最新首屏替换主窗口条目列表。
func (s *State) ReloadMain(page app.TimelinePage) bool {
	if !s.CanAutoReload() {
		return false
	}
	sig := s.sig()
	s.setEntries(page.Entries, page.Next)
	sig.tagsLoaded.Set(false)
	sig.daysLoaded.Set(false)
	if !sig.keyboardNav.Peek() {
		sig.selectedID.Set("")
	}
	return true
}

// FocusComposer 让边缘速记面板聚焦速记行；面板打开时用。
func (s *State) FocusComposer() {
	sig := s.sig()
	sig.composerExpanded.Set(true)
	sig.composerRing.Set(false)
	sig.composerPendingFocus = true
	sig.composerFocusSeq.Update(func(n uint64) uint64 { return n + 1 })
}
