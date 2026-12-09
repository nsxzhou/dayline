package view

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

type tagEditState struct {
	tag model.Tag
}

type tagMergeState struct {
	from model.Tag
}

func (s *State) topBarHeight(c *ui.Context) float32 {
	if bar := c.TitleBar().Get(); bar.Height > 0 {
		return bar.Height
	}
	return 44
}

// topBar 是自定义顶栏：在普通时间线/搜索与回收站顶栏之间切换。
func (s *State) topBar(texts *ui.Memo[text], g *ui.Memo[geometry]) {
	c := ui.Current()
	sig := s.sig()
	ui.Show(sig.trashActive, func() {
		s.trashTopBar(c, texts, g)
	}, func() {
		s.mainTopBar(c, texts, g)
	})
}

func (s *State) mainTopBar(c *ui.Context, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()

	type topLayout struct {
		winW      float32
		barH      float32
		leftSlotW float32
		rightW    float32
	}
	const (
		rightPad    = float32(16)
		rightGap    = float32(4)
		rightIconsW = float32(controlIcon*3) + rightGap*2
		rightSlotW  = rightIconsW + rightPad
	)
	slots := ui.NewMemo(func() topLayout {
		winW := c.Size().Get().Width
		if winW <= 0 {
			winW = 760
		}
		bar := c.TitleBar().Get()
		barH := bar.Height
		if barH <= 0 {
			barH = 44
		}
		leftPad := bar.Left + 12
		if leftPad < 16 {
			leftPad = 16
		}
		leftSlotW := leftPad
		rightW := rightSlotW
		if !g.Get().narrow {
			sideW := leftPad
			if rightSlotW > sideW {
				sideW = rightSlotW
			}
			leftSlotW = sideW
			rightW = sideW
		}
		return topLayout{winW: winW, barH: barH, leftSlotW: leftSlotW, rightW: rightW}
	})
	winW := func() float32 { return slots.Get().winW }
	barH := func() float32 { return slots.Get().barH }
	leftSlotW := func() float32 { return slots.Get().leftSlotW }
	rightW := func() float32 { return slots.Get().rightW }

	ui.Watch(sig.filterOpen.Get, func(open, prev bool) {
		if prev && !open {
			sig.tagEdit.Set(nil)
			sig.tagMerge.Set(nil)
		}
	})

	ui.Row().
		Style(
			style.Width(winW),
			style.Height(barH),
			style.Background(style.Palette.Background),
			style.Align(style.Center),
		).
		DragWindow().
		Children(func() {
			ui.Box().Style(style.Width(leftSlotW), style.NoShrink(true))

			ui.Row().Style(style.Grow(1), style.Height(barH), style.Justify(style.Center), style.Align(style.Center)).Children(func() {
				s.searchTop(c, texts, leftSlotW, rightW)
			})

			var filterAnchor, calAnchor ui.Element
			ui.Row().Style(
				style.Width(rightW),
				style.Height(barH),
				style.NoShrink(true),
				style.Padding(0, rightPad, 0, 0),
				style.Justify(style.End),
				style.Align(style.Center),
				style.Gap(rightGap),
			).Children(func() {
				filterAnchor = s.filterButton(texts)
				calAnchor = s.calendarButton(texts)
				s.moreButton(texts)
			})
			s.calendarPopover(calAnchor, texts)
			s.tagPopover(filterAnchor, texts)
		})
}

func chipDisplayWidth(name string) float32 {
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
	return w
}

// searchTop 是顶栏居中的纯搜索区：可选标签筛选 chip + 无硬边凹槽搜索框。
func (s *State) searchTop(c *ui.Context, texts *ui.Memo[text], leftW, rightW func() float32) {
	sig := s.sig()
	ui.Row().Style(style.Align(style.Center)).Children(func() {
		ui.Show(func() bool { return sig.filterTag.Get() != nil }, func() {
			s.filterChip(texts)
		})

		fieldW := func() float32 {
			w := c.Size().Get().Width
			if w <= 0 {
				w = 760
			}
			chipW := float32(0)
			if ft := sig.filterTag.Get(); ft != nil {
				chipW = chipDisplayWidth(ft.Name) + 8
			}
			avail := w - leftW() - rightW() - 24
			base := float32(280)
			if avail < base {
				base = avail
			}
			if base < 140 {
				base = 140
			}
			fw := base - chipW
			if fw < 100 {
				return 100
			}
			return fw
		}

		var f *ui.TextInputElement
		f = ui.SearchField(sig.searchInput).
			Placeholder(func() string { return texts.Get().searchPlaceholder }).
			OnChange(func() {
				sig.searchComposing = f.Composing()
				if strings.TrimSpace(sig.searchInput.Peek()) == "" && sig.filterTag.Peek() == nil {
					s.clearQuery()
					return
				}
				if !sig.searchOpen.Peek() {
					sig.searchAnchorID = s.firstVisibleEntryID()
					sig.searchOpen.Set(true)
				}
				if f.Composing() {
					return
				}
				s.scheduleSearch(c)
			}).
			OnSubmit(func() {
				if f.Composing() {
					return
				}
				if !sig.searchOpen.Peek() {
					sig.searchAnchorID = s.firstVisibleEntryID()
				}
				sig.searchOpen.Set(true)
				stopTimer(&sig.searchTimer)
				s.issueSearch(strings.TrimSpace(sig.searchInput.Peek()), s.searchTagKey(), nil)
			})
		f.Style(
			style.Width(fieldW),
			style.Height(28),
			style.FontSize(sizeSmall),
			style.Radius(radiusControl+1),
			style.Background(colLightChipBg),
			style.BorderWidth(1),
			style.BorderColor(style.Transparent),
			style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: colInsetTrack, Inset: true}),
			style.Hover(style.Background(colLightChipHover)),
			style.Focused(
				style.Background(colSurface2),
				style.BorderColor(style.Palette.Focus),
				style.Shadow(style.BoxShadow{}),
			),
			ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
		).
			Label(func() string { return texts.Get().searchLabel })

		ui.Watch(sig.searchFocusSeq.Get, func(seq, prev uint64) {
			if seq > prev {
				f.Focus()
			}
		})
	})
}

// filterChip 是「#标签 ×」轻量强调胶囊。
func (s *State) filterChip(texts *ui.Memo[text]) {
	sig := s.sig()
	chipW := func() float32 {
		if ft := sig.filterTag.Get(); ft != nil {
			return chipDisplayWidth(ft.Name)
		}
		return 42
	}
	ui.Row().Style(
		style.Width(chipW),
		style.Height(24),
		style.NoShrink(true),
		style.Overflow(style.Clip),
		style.Padding(0, 4, 0, 8),
		style.MarginEnd(8),
		style.Gap(3),
		style.Radius(radiusControl),
		style.Background(style.Palette.Selection),
		style.Align(style.Center),
	).Children(func() {
		ui.Text(func() string {
			if ft := sig.filterTag.Get(); ft != nil {
				return "#" + ft.Name
			}
			return ""
		}).Style(style.Grow(1), style.NoWrap(true), style.FontSize(11), style.FontWeight(style.Medium), style.TextColor(style.Palette.Accent))

		iconButtonSized(
			iconClose,
			func() string { return texts.Get().clearTagFilter },
			func() string { return texts.Get().clearTagFilter },
			18, 10,
		).OnClick(func() {
			s.setFilter(nil)
		})
	})
}

func (s *State) filterButton(texts *ui.Memo[text]) ui.Element {
	sig := s.sig()
	active := func() bool { return sig.filterOpen.Get() || sig.filterTag.Get() != nil }
	b := iconButtonTint(
		iconFilter,
		func() string { return texts.Get().filterByTag },
		func() string { return texts.Get().filterByTag },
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
		if sig.filterOpen.Peek() {
			sig.filterOpen.Set(false)
			return
		}
		s.openFilter()
	})
	return b
}

func (s *State) moreButton(texts *ui.Memo[text]) ui.Element {
	b := iconButton(
		iconMore,
		func() string { return texts.Get().moreMenu },
		func() string { return texts.Get().moreMenu },
	)
	b.Menu(s.moreMenu(texts))
	return b
}

// tagPopover 是标签筛选与管理浮层：投影浮层、无硬边搜索槽、层级树与页脚清理。
func (s *State) tagPopover(anchor ui.Element, texts *ui.Memo[text]) {
	sig := s.sig()
	const (
		popW   = float32(280)
		innerW = float32(256)
	)

	ui.PopoverBase(anchor, sig.filterOpen, func(panel ui.Element) {
		panel.Style(stylePopoverPanel, style.Width(popW), style.Padding(12)).Children(func() {
			ui.Dynamic(func() {
				if sig.tagEdit.Get() != nil {
					s.tagRenameHeader(texts, innerW)
					return
				}
				if sig.tagMerge.Get() != nil {
					s.tagMergeHeader(texts, innerW)
					return
				}
				inputShell(innerW, 32, func() {
					ui.Icon(iconSearch).Style(style.Width(13), style.Height(13), style.TextColor(style.Palette.TextMuted))
					ui.TextInputBase(sig.filterQuery).
						Placeholder(func() string { return texts.Get().filterTagsPlaceholder }).
						Style(style.Grow(1), style.FontSize(sizeSmall), style.PlaceholderColor(colPlaceholder), style.TextColor(style.Palette.Text)).
						Label(func() string { return texts.Get().filterByTag })
					ui.Show(func() bool { return sig.filterQuery.Get() != "" }, func() {
						iconButtonSized(
							iconClose,
							func() string { return texts.Get().clearFilters },
							func() string { return texts.Get().clearFilters },
							18, 10,
						).OnClick(func() {
							sig.filterQuery.Set("")
						})
					})
				})
			})

			ui.ScrollView().Style(style.Width(innerW), style.MaxHeight(296), style.Padding(8, 0, 0, 0)).Children(func() {
				ui.Dynamic(func() {
					t := texts.Get()
					if !sig.tagsLoaded.Get() {
						ui.Row().Style(style.Width(innerW), style.Padding(14, 8), style.Gap(8), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
							ui.Spinner().Style(style.Width(12), style.Height(12)).Label(t.loading)
							ui.Text(t.loading).Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
						})
						return
					}
					merging := sig.tagMerge.Get()
					editing := sig.tagEdit.Get()
					if sig.filterTag.Get() != nil && merging == nil {
						s.tagClearRow(texts, innerW)
					}
					active, unused := filteredTagOverviews(sig.tagOverviews.Get(), sig.filterQuery.Get())
					if len(active) == 0 && len(unused) == 0 {
						msg := t.noTags
						hint := t.noTagsHint
						if strings.TrimSpace(sig.filterQuery.Get()) != "" {
							msg = t.noTagMatch
							hint = ""
						}
						ui.Box().Style(style.Width(innerW), style.Padding(18, 4)).Children(func() {
							emptyStateBlock(innerW-8, iconFilter, func() string { return msg }, func() string { return hint }, nil)
						})
						return
					}
					for i := range active {
						s.tagManageRow(texts, innerW, active[i], false)
					}
					if len(unused) > 0 {
						ui.Box().Style(style.Width(innerW), style.Height(1), style.Background(style.Palette.Border), style.Margin(6, 0, 6, 0))
						ui.Row().Style(style.Width(innerW), style.Padding(2, 6, 4, 6), style.Align(style.Center)).Children(func() {
							ui.Text(t.unusedTagsTitle).Style(style.FontSize(sizeMicro), style.FontWeight(style.Medium), style.TextColor(style.Palette.TextMuted))
						})
						cleanable := 0
						for i := range unused {
							if unused[i].TrashedEntries == 0 {
								cleanable++
							}
							s.tagManageRow(texts, innerW, unused[i], true)
						}
						if cleanable > 0 && merging == nil && editing == nil {
							s.cleanUnusedRow(texts, innerW, cleanable)
						}
					}
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: style.End, Offset: 6})
}

func (s *State) tagRenameHeader(texts *ui.Memo[text], width float32) {
	sig := s.sig()
	ui.Column().Style(style.Width(width), style.Gap(6), style.Padding(0, 0, 6, 0)).Children(func() {
		ui.Row().Style(style.Width(width), style.Align(style.Center), style.Gap(6)).Children(func() {
			inputW := width - 88
			if inputW < 100 {
				inputW = 100
			}
			inputShell(inputW, 30, func() {
				var in *ui.TextInputElement
				in = ui.TextInputBase(sig.tagEditInput).
					Placeholder(func() string { return texts.Get().renameTagPlaceholder }).
					OnChange(func() { sig.tagEditErr.Set("") }).
					OnSubmit(func() {
						if !in.Composing() && !sig.tagEditBusy.Peek() {
							s.submitRenameTag()
						}
					})
				in.Style(style.Grow(1), style.FontSize(sizeSmall), style.PlaceholderColor(colPlaceholder), style.TextColor(style.Palette.Text)).
					Label(func() string { return texts.Get().renameTag }).
					AutoFocus()
			})

			busy := sig.tagEditBusy.Get
			ui.ButtonBase().
				Style(
					style.NoShrink(true),
					style.Height(28), style.Padding(0, 10), style.Radius(radiusControl),
					style.When(func() bool { return !busy() }, stylePrimaryHover),
					style.When(busy, style.Of(style.Background(colDisabledBtnBg))),
				).
				FocusRingOffset(-1).
				Disabled(sig.tagEditBusy).
				Label(func() string { return texts.Get().saveEdit }).
				OnClick(func() {
					if !sig.tagEditBusy.Peek() {
						s.submitRenameTag()
					}
				}).
				Children(func() {
					ui.Text(func() string { return texts.Get().saveEdit }).
						Style(style.NoWrap(true), style.FontSize(sizeMeta), style.FontWeight(style.Medium), style.TextColor(func() style.Color {
							if busy() {
								return style.Palette.TextMuted
							}
							return style.Palette.AccentText
						}))
				})

			iconButtonSized(
				iconClose,
				func() string { return texts.Get().cancelEdit },
				func() string { return texts.Get().cancelEdit },
				24, 11,
			).OnClick(func() {
				sig.tagEdit.Set(nil)
			})
		})

		ui.Show(func() bool { return sig.tagEditErr.Get() != "" }, func() {
			ui.Text(sig.tagEditErr).Style(style.Width(width), style.FontSize(sizeMicro), style.TextColor(style.Palette.Danger))
		})
		ui.Box().Style(style.Width(width), style.Height(1), style.Background(style.Palette.Border))
	})
}

func (s *State) tagMergeHeader(texts *ui.Memo[text], width float32) {
	sig := s.sig()
	ui.Column().Style(style.Width(width), style.Gap(6), style.Padding(0, 0, 6, 0)).Children(func() {
		ui.Row().Style(style.Width(width), style.Align(style.Center), style.Gap(6)).Children(func() {
			ui.Text(func() string {
				m := sig.tagMerge.Get()
				if m == nil {
					return ""
				}
				return texts.Get().mergeIntoPrompt(m.from.Name)
			}).Style(style.Grow(1), style.FontSize(sizeMeta), style.LineHeight(1.35), style.TextColor(style.Palette.Text))

			ui.ButtonBase().
				Style(style.Height(24), style.Padding(0, 8), style.Radius(radiusSmall), styleFilledButtonHover).
				FocusRingOffset(-1).
				Label(func() string { return texts.Get().cancelEdit }).
				OnClick(func() { sig.tagMerge.Set(nil) }).
				Children(func() {
					ui.Text(func() string { return texts.Get().cancelEdit }).
						Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
				})
		})
		ui.Box().Style(style.Width(width), style.Height(1), style.Background(style.Palette.Border))
	})
}

func (s *State) tagClearRow(texts *ui.Memo[text], width float32) {
	ui.ButtonBase().
		Style(style.Width(width), style.Height(28), style.Padding(0, 8), style.Radius(radiusControl), stylePaperHover).
		FocusRingOffset(-1).
		Label(func() string { return texts.Get().clearFilters }).
		OnClick(func() { s.setFilter(nil) }).
		Children(func() {
			ui.Row().Style(style.Width(width-16), style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Icon(iconClose).Style(style.Width(11), style.Height(11), style.TextColor(style.Palette.TextMuted))
				ui.Text(func() string { return texts.Get().clearFilters }).
					Style(style.Grow(1), style.FontSize(sizeSmall), style.TextColor(style.Palette.TextMuted))
			})
		})
}

func (s *State) tagManageRow(texts *ui.Memo[text], width float32, o app.TagOverview, isUnused bool) {
	sig := s.sig()
	tag := o.Tag
	depth := strings.Count(tag.Key, "/")
	label := "#" + tag.Name
	merging := sig.tagMerge.Peek() != nil
	isMergeSelf := merging && sig.tagMerge.Peek().from.ID == tag.ID
	clickable := !isMergeSelf && (merging || !isUnused)
	hovered := ui.NewSignal(false)

	isSelected := func() bool {
		if sig.tagMerge.Get() != nil {
			return false
		}
		ft := sig.filterTag.Get()
		return ft != nil && ft.Key == tag.Key
	}

	rowEl := ui.Row().
		Style(
			style.Width(width), style.Height(30), style.Padding(0, 6, 0, 8),
			style.Radius(radiusControl), style.Align(style.Center),
			style.Background(style.Transparent),
			style.Hover(style.Background(colRowHover)),
			style.When(func() bool { return isMergeSelf }, style.Background(style.Palette.Surface)),
			style.When(isSelected, style.Background(style.Palette.Selection)),
			ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
		).
		OnHover(hovered.Set)

	if !merging && !isMergeSelf {
		rowEl.ContextMenu(s.tagRowMenu(o, texts))
	}

	rowEl.Children(func() {
		btn := ui.ButtonBase().
			Style(
				style.Grow(1), style.Height(30),
				style.When(func() bool { return clickable }, style.Cursor(style.CursorPointer)),
			).
			FocusRingOffset(-1).
			Label(label).
			Disabled(isMergeSelf)

		if !merging && !isMergeSelf {
			btn.ContextMenu(s.tagRowMenu(o, texts))
		}
		if !isMergeSelf {
			btn.OnClick(func() {
				if m := sig.tagMerge.Peek(); m != nil {
					if !sig.tagMergeBusy.Peek() {
						s.submitMergeTag(m.from, tag)
					}
					return
				}
				if !isUnused {
					s.setFilter(&tag)
				}
			})
		}

		btn.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Gap(6)).Children(func() {
				if depth > 0 {
					ui.Box().Style(style.Width(float32(depth*14)), style.Height(18)).Draw(func(p *ui.Painter, box ui.Rect) {
						gx := box.X + box.W - 8
						p.Fill(ui.Rect{X: gx, Y: box.Y + 2, W: 1, H: box.H - 4}, style.Palette.BorderStrong, 0)
						p.Fill(ui.Rect{X: gx, Y: box.Y + box.H/2 - 0.5, W: 5, H: 1}, style.Palette.BorderStrong, 0)
					})
				}
				fg := style.Palette.Text
				if isUnused || isMergeSelf {
					fg = style.Palette.TextMuted
				}
				ui.Text(label).Style(
					style.Grow(1), style.SingleLine(true), style.FontSize(sizeSmall),
					style.When(isSelected, style.FontWeight(style.Medium)),
					style.TextColor(fg),
				).TruncateMiddle()
				if isUnused && o.TrashedEntries > 0 {
					ui.Box().Style(style.Padding(2, 6), style.Radius(radiusSmall), style.Background(colLightChipBg)).Children(func() {
						ui.Text(func() string { return texts.Get().trashedOnlyBadge }).Style(style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
					})
				} else if o.AliveEntries > 0 {
					ui.Text(strconv.Itoa(o.AliveEntries)).Style(styleMonoNum, style.FontSize(sizeMicro), style.TextColor(style.Palette.TextMuted))
				}
			})
		})

		ui.Show(func() bool { return sig.tagMerge.Get() == nil && hovered.Get() }, func() {
			more := iconButtonSized(
				iconMore,
				func() string { return texts.Get().moreActions + " " + label },
				func() string { return texts.Get().moreActions },
				22, 13,
			)
			more.Menu(s.tagRowMenu(o, texts))
		})
	})
}

func (s *State) cleanUnusedRow(texts *ui.Memo[text], width float32, count int) {
	c := ui.Current()
	sig := s.sig()
	label := texts.Peek().cleanUnusedTags(count)
	ui.Column().Style(style.Width(width), style.Padding(6, 0, 0, 0), style.Gap(6)).Children(func() {
		ui.Box().Style(style.Width(width), style.Height(1), style.Background(style.Palette.Border))
		ui.Row().Style(style.Width(width), style.Justify(style.End)).Children(func() {
			ui.ButtonBase().Group().
				Style(
					style.Height(26), style.Padding(0, 10), style.Radius(radiusPill),
					style.Cursor(style.CursorPointer),
					style.Background(colLightChipBg),
					style.Hover(style.Background(colDangerHoverBg)),
					style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.97)),
					ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
				).
				FocusRingOffset(-1).
				Label(label).
				OnClick(func() {
					if s.Actions == nil {
						return
					}
					s.Actions.CleanUnusedTags(func(removed int, err error) {
						if err != nil {
							s.showError(s.text().tagDeleteFailed, nil)
							return
						}
						sig.tagsLoaded.Set(false)
						s.reloadTags()
						if s.OnTagsChanged != nil {
							s.OnTagsChanged()
						}
						if removed > 0 {
							addToast(c, ui.Toast{Title: s.text().cleanedUnusedTags(removed)})
						}
					})
				}).
				Children(func() {
					ui.Row().Style(style.Align(style.Center), style.Gap(5)).Children(func() {
						ui.Icon(iconTrash).Style(
							style.Width(12), style.Height(12),
							style.TextColor(style.Palette.TextMuted),
							style.GroupHover(style.TextColor(style.Palette.Danger)),
							ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
						)
						ui.Text(label).Style(
							style.FontSize(sizeMeta), style.FontWeight(style.Medium),
							style.TextColor(style.Palette.TextMuted),
							style.GroupHover(style.TextColor(style.Palette.Danger)),
							ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
						)
					})
				})
		})
	})
}

func (s *State) tagRowMenu(o app.TagOverview, texts *ui.Memo[text]) func(*ui.Menu) {
	sig := s.sig()
	return func(m *ui.Menu) {
		t := texts.Peek()
		m.Item(t.renameTag).OnClick(func() {
			sig.tagMerge.Set(nil)
			sig.tagEditInput.Set(o.Tag.Name)
			sig.tagEditErr.Set("")
			sig.tagEditBusy.Set(false)
			sig.tagEdit.Set(&tagEditState{tag: o.Tag})
		})
		m.Item(t.mergeTag).
			Disabled(len(sig.tagOverviews.Peek()) < 2).
			OnClick(func() {
				sig.tagEdit.Set(nil)
				sig.tagMergeBusy.Set(false)
				sig.tagMerge.Set(&tagMergeState{from: o.Tag})
			})
		m.Separator()
		m.Item(t.deleteTag).OnClick(func() {
			s.deleteTag(o)
		})
	}
}

func (s *State) submitRenameTag() {
	sig := s.sig()
	ed := sig.tagEdit.Peek()
	if ed == nil || sig.tagEditBusy.Peek() || s.Actions == nil {
		return
	}
	norm, err := model.NormalizeTag(sig.tagEditInput.Peek())
	if err != nil {
		sig.tagEditErr.Set(s.text().tagRenameFailed)
		return
	}
	sig.tagEditBusy.Set(true)
	t := s.text()
	confirmFmt := t.mergeTagMessage(ed.tag.Name, "%s")
	s.Actions.RenameTag(ed.tag.ID, norm.Name, t.mergeTagTitle, confirmFmt, t.mergeTagConfirm, t.cancelEdit,
		func(res app.TagRenameResult, ok bool, err error) {
			if sig.tagEdit.Peek() == ed {
				sig.tagEditBusy.Set(false)
			}
			if err != nil {
				if sig.tagEdit.Peek() == ed {
					sig.tagEditErr.Set(s.text().tagRenameFailed)
				}
				return
			}
			if !ok {
				return
			}
			sig.tagEdit.Set(nil)
			s.applyTagMappings(res.Mappings)
			sig.tagsLoaded.Set(false)
			s.reloadTags()
			if s.searchActive() {
				s.issueSearch(strings.TrimSpace(sig.searchInput.Peek()), s.searchTagKey(), nil)
			}
			if s.OnTagsChanged != nil {
				s.OnTagsChanged()
			}
		})
}

func (s *State) submitMergeTag(from, to model.Tag) {
	sig := s.sig()
	if sig.tagMerge.Peek() == nil || sig.tagMergeBusy.Peek() || s.Actions == nil {
		return
	}
	sig.tagMergeBusy.Set(true)
	t := s.text()
	s.Actions.MergeTag(from.ID, to.ID, t.mergeTagTitle, t.mergeTagMessage(from.Name, to.Name),
		t.mergeTagConfirm, t.cancelEdit, func(dst model.Tag, ok bool, err error) {
			if sig.tagMerge.Peek() != nil {
				sig.tagMergeBusy.Set(false)
			}
			if err != nil {
				s.showError(s.text().tagMergeFailed, nil)
				return
			}
			if !ok {
				return
			}
			sig.tagMerge.Set(nil)
			s.applyTagMappings([]app.TagMapping{{OldKey: from.Key, NewKey: dst.Key, NewName: dst.Name, Merged: true}})
			sig.tagsLoaded.Set(false)
			s.reloadTags()
			if s.searchActive() {
				s.issueSearch(strings.TrimSpace(sig.searchInput.Peek()), s.searchTagKey(), nil)
			}
			if s.OnTagsChanged != nil {
				s.OnTagsChanged()
			}
		})
}

func (s *State) deleteTag(o app.TagOverview) {
	sig := s.sig()
	if s.Actions == nil {
		return
	}
	t := s.text()
	total := o.AliveEntries + o.TrashedEntries
	s.Actions.DeleteTag(o.Tag.ID, t.deleteTagTitle(o.Tag.Name), t.deleteTagMessage(total),
		t.delete, t.cancelEdit, func(ok bool, err error) {
			if err != nil {
				s.showError(s.text().tagDeleteFailed, nil)
				return
			}
			if !ok {
				return
			}
			s.applyTagDelete(o.Tag.Key)
			sig.tagsLoaded.Set(false)
			s.reloadTags()
			if ft := sig.filterTag.Peek(); ft != nil && ft.Key == o.Tag.Key {
				s.setFilter(nil)
			} else if s.searchActive() {
				s.issueSearch(strings.TrimSpace(sig.searchInput.Peek()), s.searchTagKey(), nil)
			}
			if s.OnTagsChanged != nil {
				s.OnTagsChanged()
			}
		})
}

func (s *State) applyTagMappings(mappings []app.TagMapping) {
	if len(mappings) == 0 {
		return
	}
	sig := s.sig()
	byOld := make(map[string]app.TagMapping, len(mappings))
	for _, m := range mappings {
		byOld[m.OldKey] = m
	}
	remappedCT := remapTagKeys(sig.composerTags.Peek(), byOld)
	s.setComposerTags(remappedCT)
	if sig.composerDirty || len(remappedCT) > 0 {
		sig.composerDirty = true
	}

	entries := append([]app.EntryView(nil), sig.entries.Peek()...)
	for i := range entries {
		entries[i].Tags = remapEntryTags(entries[i].Tags, byOld)
	}
	s.setEntries(entries, sig.next.Peek())

	sEntries := append([]app.EntryView(nil), sig.searchEntries.Peek()...)
	for i := range sEntries {
		sEntries[i].Tags = remapEntryTags(sEntries[i].Tags, byOld)
	}
	sig.searchEntries.Set(sEntries)

	if ft := sig.filterTag.Peek(); ft != nil {
		if m, ok := byOld[ft.Key]; ok {
			updated := *ft
			updated.Key = m.NewKey
			updated.Name = m.NewName
			sig.filterTag.Set(&updated)
		}
	}
}

func (s *State) applyTagDelete(key string) {
	sig := s.sig()
	rem := filterOutTagKey(sig.composerTags.Peek(), key)
	s.setComposerTags(rem)
	if len(rem) != len(sig.composerSavedTags) {
		sig.composerDirty = true
	}

	entries := append([]app.EntryView(nil), sig.entries.Peek()...)
	for i := range entries {
		entries[i].Tags = filterOutEntryTag(entries[i].Tags, key)
	}
	s.setEntries(entries, sig.next.Peek())

	sEntries := append([]app.EntryView(nil), sig.searchEntries.Peek()...)
	for i := range sEntries {
		sEntries[i].Tags = filterOutEntryTag(sEntries[i].Tags, key)
	}
	sig.searchEntries.Set(sEntries)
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
		return nil
	}
	out := make([]model.TagKey, 0, len(list))
	for _, k := range list {
		if k.Key != key {
			out = append(out, k)
		}
	}
	return out
}

func filterOutEntryTag(list []model.Tag, key string) []model.Tag {
	if len(list) == 0 {
		return nil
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
func (s *State) moreMenu(texts *ui.Memo[text]) func(*ui.Menu) {
	sig := s.sig()
	return func(m *ui.Menu) {
		t := texts.Peek()
		m.Item(t.recycleBin).OnClick(s.enterTrash)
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
	}
}
