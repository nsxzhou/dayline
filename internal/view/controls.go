package view

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	// hoverAnim 用于全应用的悬停/离开颜色过渡：灵敏跟手、无拖沓感。
	hoverAnim = ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	// rowHoverAnim 用于列表行与卡片大面积底色过渡。
	rowHoverAnim = ui.Animation{Duration: 130 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}

	styleSegTrack = style.Of(
		style.Grow(1),
		style.Height(controlButton+2),
		style.Radius(radiusControl+1),
		style.Padding(2),
		style.Background(colSegTrack),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Gap(2),
	)
	styleSegItem = style.Of(
		style.Grow(1),
		style.Height(controlButton-2),
		style.Radius(radiusPill),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(colSegActiveHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed)),
		ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
	)
	styleSegActive = style.Of(
		style.Background(colSegActive),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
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
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(style.Palette.SurfaceHover), style.BorderColor(style.Palette.BorderStrong)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.BorderColor(style.Palette.BorderStrong), style.Scale(0.97)),
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
	)
	stylePrimaryHover = style.Of(
		style.Cursor(style.CursorPointer),
		style.Background(style.Palette.Accent),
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
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Hover(style.Background(style.Palette.BorderStrong)),
		ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
	)
	styleSwitchTrackOn = style.Of(
		style.Background(style.Palette.Accent),
		style.Hover(style.Background(style.Palette.AccentHover)),
	)

	stylePopoverShadow = style.Shadow(style.BoxShadow{Y: 8, Blur: 24, Color: colPopoverShadow})
	stylePopoverPanel  = style.Of(
		style.Radius(radiusDialog),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		stylePopoverShadow,
	)
	styleModalPanel = style.Of(
		style.Radius(radiusDialog),
		style.Background(style.Palette.Background),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Shadow(style.BoxShadow{Y: 16, Blur: 40, Color: colModalShadow}),
	)
	styleInputShell = style.Of(
		style.Padding(0, 10),
		style.Gap(6),
		style.Radius(radiusControl),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
		style.Align(style.Center),
		style.FocusWithin(style.BorderColor(style.Palette.Focus)),
	)
)

// paperSegmented 是现代 macOS 原生分段控件：柔和 Surface 轨道 + Paper 选中胶囊，
// 配合流畅悬停与手型指针。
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

// paperSwitch 是设置页里的 macOS 风格开关，带平滑颜色与拇指位置过渡。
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
		p.Fill(ui.Rect{X: r.X + knobX.Peek(), Y: r.Y + 2, W: 16, H: 16}, style.Palette.AccentText, 8)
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

// inputShell 为单行输入框提供内边距、微灰底色与焦点描边，避免文字贴边。
func inputShell(w, h float32, body func()) ui.Element {
	return ui.Row().Style(style.Width(w), style.Height(h), styleInputShell).Children(body)
}
