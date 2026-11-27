package view

import "github.com/egoist/mygo/ui"

// paperSegmented 是现代 macOS 原生分段控件：柔和 Surface 轨道 + Paper 选中胶囊，
// 配合极细边框，干净克制。返回是否换了选项。
func paperSegmented(c *ui.Context, pal Palette, selected *int, labels ...string) bool {
	changed := false
	ui.Row(c).Grow(1).Height(controlButton + 2).Radius(radiusControl + 1).Padding(2).
		Background(pal.Surface).Border(1, pal.Border).Gap(2).Children(func() {
		for i, label := range labels {
			i := i
			b := ui.ButtonBase(c).Grow(1).Height(controlButton - 2).
				Radius(radiusPill).Label(label)
			active := i == *selected
			switch {
			case b.Pressed():
				b = b.Background(pal.SurfaceHover)
			case active:
				b = b.Background(pal.Paper).Border(1, pal.Border)
			case b.Hovered():
				b = b.Background(withAlpha(pal.Paper, 0.5))
			}
			if b.FocusVisible() {
				b = b.DrawOver(func(p *ui.Painter, r ui.Rect) {
					p.Stroke(inset(r, 1), pal.Focus, radiusPill, 2)
				})
			}
			b.Children(func() {
				color := pal.Muted
				weight := 400
				if active {
					color = pal.Ink
					weight = 500
				} else if b.Hovered() {
					color = pal.Ink
				}
				ui.Text(c, label).FontSize(sizeSmall).FontWeight(weight).TextColor(color)
			})
			if b.Clicked() {
				*selected = i
				changed = true
			}
		}
	})
	return changed
}

// paperHover 给按钮加轻柔 hover / pressed 底；active 为 false 时原样返回。
func paperHover(b ui.Element, pal Palette, active bool) ui.Element {
	if !active {
		return b
	}
	switch {
	case b.Pressed():
		return b.Background(pal.BorderStrong)
	case b.Hovered():
		return b.Background(pal.SurfaceHover)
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
