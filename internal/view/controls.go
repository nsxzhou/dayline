package view

import (
	"time"

	"github.com/egoist/mygo/ui"
)

var (
	// hoverAnim 用于全应用的悬停/离开颜色过渡：灵敏跟手、无拖沓感。
	hoverAnim = ui.Animation{Duration: 110 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
	// rowHoverAnim 用于列表行与卡片大面积底色过渡。
	rowHoverAnim = ui.Animation{Duration: 130 * time.Millisecond, Ease: ui.EaseOut, NonMotion: true}
)

// paperSegmented 是现代 macOS 原生分段控件：柔和 Surface 轨道 + Paper 选中胶囊，
// 配合流畅悬停与手型指针。返回是否换了选项。
func paperSegmented(c *ui.Context, pal Palette, selected *int, labels ...string) bool {
	changed := false
	ui.Row(c).Grow(1).Height(controlButton + 2).Radius(radiusControl + 1).Padding(2).
		Background(pal.Surface).Border(1, pal.Border).Gap(2).Children(func() {
		for i, label := range labels {
			i := i
			b := ui.ButtonBase(c).Grow(1).Height(controlButton - 2).
				Radius(radiusPill).Cursor(ui.CursorPointer).Label(label)
			active := i == *selected
			hovered := b.Hovered()
			pressed := b.Pressed()
			targetBg := ui.Color{}
			switch {
			case pressed:
				targetBg = pal.SurfacePressed
			case active:
				targetBg = pal.Paper
			case hovered:
				targetBg = withAlpha(pal.Paper, 0.65)
			}
			bg := b.AnimateColor("seg-bg", targetBg, hoverAnim)
			if bg.A > 0 {
				b = b.Background(bg)
			}
			if active {
				b = b.Border(1, pal.Border)
			}
			if b.FocusVisible() {
				b = b.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Stroke(inset(r, 1), pal.Focus, radiusPill, 2)
				})
			}
			b.Children(func() {
				targetFg := pal.Muted
				weight := 400
				if active {
					targetFg = pal.Ink
					weight = 500
				} else if hovered {
					targetFg = pal.Ink
				}
				fg := b.AnimateColor("seg-fg", targetFg, hoverAnim)
				ui.Text(c, label).FontSize(sizeSmall).FontWeight(weight).TextColor(fg)
			})
			if b.Clicked() {
				*selected = i
				changed = true
			}
		}
	})
	return changed
}

// paperHover 给无底边框按钮加顺滑 hover / pressed 过渡与指针手型；active 为 false 时原样返回。
func paperHover(b ui.Element, pal Palette, active bool) ui.Element {
	if !active {
		return b
	}
	b = b.Cursor(ui.CursorPointer)
	targetBg := ui.Color{}
	switch {
	case b.Pressed():
		targetBg = pal.SurfacePressed
	case b.Hovered():
		targetBg = pal.SurfaceHover
	}
	bg := b.AnimateColor("bg", targetBg, hoverAnim)
	if bg.A > 0 {
		b = b.Background(bg)
	}
	return pressFeedback(b)
}

// filledButtonHover 给带底色与边框的次要按钮（设置、回到今天等）提供清晰的悬停提亮与按压回弹。
func filledButtonHover(b ui.Element, pal Palette, active bool) ui.Element {
	if !active {
		return b
	}
	b = b.Cursor(ui.CursorPointer)
	targetBg := pal.Surface
	targetBorder := pal.Border
	switch {
	case b.Pressed():
		targetBg = pal.SurfacePressed
		targetBorder = pal.BorderStrong
	case b.Hovered():
		targetBg = pal.SurfaceHover
		targetBorder = pal.BorderStrong
	}
	bg := b.AnimateColor("fbg", targetBg, hoverAnim)
	bd := b.AnimateColor("fbd", targetBorder, hoverAnim)
	return pressFeedback(b.Background(bg).Border(1, bd))
}

// primaryHover 给主题强调色主按钮提供悬停微变与按压缩放。
func primaryHover(b ui.Element, pal Palette, active bool) ui.Element {
	if !active {
		return b
	}
	b = b.Cursor(ui.CursorPointer)
	targetBg := pal.Accent
	if b.Pressed() {
		targetBg = withAlpha(pal.Accent, 0.78)
	} else if b.Hovered() {
		targetBg = pal.AccentHover
	}
	return pressFeedback(b.Background(b.AnimateColor("pbg", targetBg, hoverAnim)))
}

// pressFeedback 给可点控件加极克制的按压微缩（0.97 -> 1），让点击有物理回弹。
func pressFeedback(b ui.Element) ui.Element {
	target := float32(1)
	if b.Pressed() {
		target = 0.97
	}
	s := b.AnimateTo("press", target, ui.Snappy)
	if s != 1 {
		b = b.Scale(s, s)
	}
	return b
}

// paperFocus 给自绘按钮画 2px 键盘焦点环。
func paperFocus(b ui.Element, pal Palette) ui.Element {
	if b.FocusVisible() {
		return b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(inset(r, 1), pal.Focus, radiusControl, 2)
		})
	}
	return b
}

// paperSwitch 是设置页里的 macOS 风格开关，带平滑颜色与拇指位置过渡。
func paperSwitch(c *ui.Context, pal Palette, checked *bool, label string) bool {
	on := *checked
	b := ui.ButtonBase(c).Width(36).Height(20).Radius(10).
		Role(ui.RoleSwitch).Checked(on).Label(label).Cursor(ui.CursorPointer)
	trackTarget := pal.SurfacePressed
	if on {
		trackTarget = pal.Accent
		if b.Hovered() {
			trackTarget = pal.AccentHover
		}
	} else if b.Hovered() {
		trackTarget = pal.BorderStrong
	}
	track := b.AnimateColor("sw-track", trackTarget, hoverAnim)
	knobXTarget := float32(2)
	if on {
		knobXTarget = 18
	}
	knobX := b.AnimateTo("sw-knob", knobXTarget, hoverAnim)
	b = b.Background(track).Border(1, pal.Border).
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + knobX, Y: r.Y + 2, W: 16, H: 16}, pal.SealText, 8)
		})
	b = paperFocus(b, pal)
	if b.Clicked() {
		*checked = !on
		return true
	}
	return false
}
