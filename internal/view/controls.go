package view

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// 统一动效常量：高频交互灵敏跟手，浮层与模态遵循 ReduceMotion。
	hoverAnim   = ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	rowHoverAnim = ui.Animation{Duration: 130 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	popoverAnim = &ui.Transition{
		Animation:    ui.Animation{Duration: 150 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 100 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
		Flip:         true,
	}
	modalAnim = &ui.Transition{
		Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
	}
	toastAnim = &ui.Transition{
		Animation:    ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut},
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseIn,
		Opacity:      true,
		Pose:         true,
	}

	// 等宽数字样式：时间槽、日历日期、计数器与版本号统一对齐不抖动。
	styleTabularNum = style.FontFeatures("tnum")
	styleMonoNum    = style.Of(style.Font(fontMono), styleTabularNum)

	styleSegTrack = style.Of(
		style.Grow(1),
		style.Height(controlButton+4),
		style.Radius(radiusControl+2),
		style.Padding(3),
		style.Background(colSegTrack),
		style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: colInsetTrack, Inset: true}),
		style.Gap(2),
	)
	styleSegItem = style.Of(
		style.Grow(1),
		style.Height(controlButton-2),
		style.Radius(radiusPill),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(colSegActiveHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.98)),
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
	)
	styleSegActive = style.Of(
		style.Background(colSegActive),
		style.Shadow(
			style.BoxShadow{Y: 1, Blur: 3, Color: colCardShadow},
			style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
		),
		style.Hover(style.Background(colSegActive)),
	)
	styleSegLabel = style.Of(
		style.FontSize(sizeSmall),
		style.FontWeight(style.Regular),
		style.TextColor(style.Palette.TextMuted),
		style.GroupHover(style.TextColor(style.Palette.Text)),
		ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
	)
	styleSegLabelActive = style.Of(
		style.FontWeight(style.Medium),
		style.TextColor(style.Palette.Text),
	)

	stylePaperHover = style.Of(
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.97)),
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
	)
	styleFilledButtonHover = style.Of(
		style.Cursor(style.CursorPointer),
		style.Background(colLightChipBg),
		style.Shadow(style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true}),
		style.Hover(style.Background(colLightChipHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.97)),
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
	)
	styleElevatedPillHover = style.Of(
		style.Cursor(style.CursorPointer),
		style.Background(colSurface2),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Shadow(
			style.BoxShadow{Y: 1, Blur: 3, Color: colCardShadow},
			style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
		),
		style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.BorderStrong)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.97)),
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
	)
	stylePrimaryHover = style.Of(
		style.Cursor(style.CursorPointer),
		style.Background(style.Palette.Accent),
		style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: colCardShadow}),
		style.Hover(style.Background(style.Palette.AccentHover)),
		style.Pressed(style.Background(style.Palette.AccentPressed), style.Scale(0.97)),
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
	)

	styleSwitchTrack = style.Of(
		style.Width(36),
		style.Height(20),
		style.Radius(10),
		style.Cursor(style.CursorPointer),
		style.Background(style.Palette.SurfacePressed),
		style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: colInsetTrack, Inset: true}),
		style.Hover(style.Background(style.Palette.BorderStrong)),
		ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
	)
	styleSwitchTrackOn = style.Of(
		style.Background(style.Palette.Accent),
		style.Hover(style.Background(style.Palette.AccentHover)),
	)

	stylePopoverShadow = style.Shadow(
		style.BoxShadow{Y: 10, Blur: 28, Color: colPopoverShadow},
		style.BoxShadow{Y: 2, Blur: 6, Color: colPopoverShadow2},
		style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
	)
	stylePopoverPanel = style.Of(
		style.Radius(radiusDialog),
		style.Background(colSurface2),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		stylePopoverShadow,
		style.Enter(style.Opacity(0), style.Y(-6)),
		style.Exit(style.Opacity(0), style.Y(-4)),
		ui.Animate(popoverAnim),
	)
	styleModalPanel = style.Of(
		style.Radius(radiusDialog),
		style.Background(colSurface2),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Shadow(
			style.BoxShadow{Y: 18, Blur: 44, Color: colModalShadow},
			style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
		),
		style.Enter(style.Opacity(0), style.Scale(0.97)),
		style.Exit(style.Opacity(0), style.Scale(0.97)),
		ui.Animate(modalAnim),
	)
	styleInputShell = style.Of(
		style.Padding(0, 10),
		style.Gap(6),
		style.Radius(radiusControl),
		style.Background(colLightChipBg),
		style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: colInsetTrack, Inset: true}),
		style.BorderWidth(1),
		style.BorderColor(style.Transparent),
		style.Align(style.Center),
		style.FocusWithin(style.Background(colSurface2), style.BorderColor(style.Palette.Focus)),
		ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
	)
	styleToastCard = style.Of(
		style.Padding(8, 12, 8, 14),
		style.Gap(10),
		style.Radius(radiusCard),
		style.Background(colSurface2),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Align(style.Center),
		style.Shadow(
			style.BoxShadow{Y: 8, Blur: 24, Color: colToastShadow},
			style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
		),
		style.Enter(style.Opacity(0), style.Y(10)),
		style.Exit(style.Opacity(0), style.Y(6)),
		ui.Animate(toastAnim),
	)
)

// paperSegmented 是无双框叠影的 macOS 现代分段控件：凹槽轨道 + 悬浮阴影胶囊滑块。
func paperSegmented[V ui.StringValue](selected *ui.Signal[int], onChange func(int), labels ...V) {
	ui.Row().Style(styleSegTrack).Children(func() {
		for i, label := range labels {
			i := i
			active := func() bool { return selected.Get() == i }
			b := ui.ButtonBase().Group().
				Style(styleSegItem, style.When(active, styleSegActive)).
				FocusRingOffset(-1).
				Label(label)
			b.Children(func() {
				ui.Text(label).Style(styleSegLabel, style.When(active, styleSegLabelActive))
			})
			b.OnClick(func() {
				if selected.Peek() == i {
					return
				}
				selected.Set(i)
				if onChange != nil {
					onChange(i)
				}
			})
		}
	})
}

// paperSwitch 是设置页里的 macOS 风格开关，带平滑颜色与带投影滑钮位置过渡。
func paperSwitch[V ui.StringValue](checked *ui.Signal[bool], label V, onToggle func(bool)) {
	knobX := ui.AnimateTo(func() float32 {
		if checked.Get() {
			return 18
		}
		return 2
	}, hoverAnim)

	b := ui.ButtonBase().
		Style(styleSwitchTrack, style.When(checked, styleSwitchTrackOn)).
		FocusRingOffset(-1).
		Role(ui.RoleSwitch).
		Checked(checked).
		Label(label)
	b.DrawOver(func(p *ui.Painter, r ui.Rect) {
		knob := ui.Rect{X: r.X + knobX.Peek(), Y: r.Y + 2, W: 16, H: 16}
		p.Shadow(knob, 8, 0, 1, 2.5, 0, colThumbShadow)
		p.Fill(knob, style.Palette.AccentText, 8)
	})
	ui.Effect(func() {
		knobX.Get()
		b.Repaint()
	})
	b.OnClick(func() {
		next := !checked.Peek()
		checked.Set(next)
		if onToggle != nil {
			onToggle(next)
		}
	})
}

// inputShell 为单行输入框提供无硬边凹槽面块与焦点描边。
func inputShell(w, h float32, body func()) ui.Element {
	return ui.Row().Style(style.Width(w), style.Height(h), styleInputShell).Children(body)
}

// emptyStateBlock 是全应用统一的克制空态排版：极细线框图标 + 主文案 + 可选副提示与操作按钮。
func emptyStateBlock[W style.NumberValue](width W, svg *ui.SVG, msg func() string, hint func() string, action func()) {
	ui.Column().Style(
		style.Width(width),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Gap(8),
	).Children(func() {
		if svg != nil {
			ui.Box().Style(
				style.Width(34), style.Height(34), style.Radius(17),
				style.Background(colLightChipBg),
				style.Align(style.Center), style.Justify(style.Center),
			).Children(func() {
				ui.Icon(svg).Style(style.Width(16), style.Height(16), style.TextColor(colFilterMutedIcon))
			})
		}
		ui.Text(msg).Style(
			style.Width(width),
			style.TextAlign(style.Center),
			style.FontSize(13.5),
			style.LineHeight(1.55),
			style.TextColor(style.Palette.TextMuted),
		).Role(ui.RoleStatus)
		if hint != nil {
			ui.Text(hint).Style(
				style.Width(width),
				style.TextAlign(style.Center),
				style.FontSize(sizeMeta),
				style.LineHeight(1.45),
				style.TextColor(colFilterMutedHint),
			)
		}
		if action != nil {
			ui.Box().Style(style.Padding(4, 0, 0, 0)).Children(action)
		}
	})
}

// installChromePolish 统一设置窗口提示框样式与自定义 Toast 视口，保证反馈语言与主界面一致。
func installChromePolish(c *ui.Context, texts *ui.Memo[text]) {
	if c == nil {
		return
	}
	c.SetTooltipStyle(style.Of(
		style.Radius(radiusControl),
		style.Padding(4, 9),
		style.FontSize(11),
		style.Background(colTooltipBg),
		style.TextColor(colTooltipText),
		style.Shadow(style.BoxShadow{Y: 4, Blur: 12, Color: colPopoverShadow}),
		style.Enter(style.Opacity(0)),
		style.Exit(style.Opacity(0)),
		ui.Animate(&ui.Transition{Opacity: true, Animation: hoverAnim}),
	))

	ui.ToastViewportBase(func(v ui.Element) {
		v.Style(
			style.Position(style.Absolute),
			style.Left(0), style.Right(0), style.Bottom(20),
			style.Align(style.Center),
			style.Gap(8),
		)
	}, func(tp ui.ToastParts) {
		tp.Root.Style(styleToastCard, style.MaxWidth(420))
		ui.Row().Style(style.Align(style.Center), style.Gap(10)).Children(func() {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(style.Palette.Accent))
			ui.Text(tp.Title).Style(style.FontSize(sizeSmall), style.FontWeight(500), style.TextColor(style.Palette.Text))
			if tp.Action != "" {
				tp.ActionButton().
					Style(style.Height(controlHit), style.Padding(0, 9), style.Radius(radiusPill), styleFilledButtonHover).
					FocusRingOffset(-1).
					Children(func() {
						ui.Text(tp.Action).Style(style.FontSize(sizeSmall), style.FontWeight(500), style.TextColor(style.Palette.Accent))
					})
			}
			tp.CloseButton().
				Style(style.Width(20), style.Height(20), styleIconBtn).
				FocusRingOffset(-1).
				Label(func() string { return texts.Get().dismiss }).
				Children(func() {
					ui.Icon(iconClose).Style(style.Width(11), style.Height(11), style.TextColor(style.Palette.TextMuted))
				})
		})
	})
}
