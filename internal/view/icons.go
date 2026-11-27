package view

import "github.com/egoist/mygo/ui"

// 线性图标：24 的 viewBox、1.5px 描边、currentColor。
//
// 图标本身不决定大小与颜色；尺寸和 tint 由调用方给，颜色从 Palette 取。
var (
	iconMore      = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="5" cy="12" r="1.4" fill="currentColor"/><circle cx="12" cy="12" r="1.4" fill="currentColor"/><circle cx="19" cy="12" r="1.4" fill="currentColor"/></svg>`)
	iconClose     = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M6 6l12 12M18 6L6 18" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
	iconSearch    = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="10.5" cy="10.5" r="6.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M15.4 15.4 21 21" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
	iconFilter    = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 7h16M7 12h10M10 17h4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
	iconPaperclip = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M21.44 11.05l-9.19 9.19a6 6 0 0 1-8.49-8.49l9.19-9.19a4 4 0 0 1 5.66 5.66l-9.2 9.19a2 2 0 0 1-2.83-2.83l8.49-8.48" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`)
	iconPlus      = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M12 5v14M5 12h14" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
	iconPin       = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M9.5 4h5l-1 5 3.5 3.5V14h-10v-1.5L10.5 9l-1-5z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/><path d="M12 14v6" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
	iconOpen      = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M14 5h5v5M19 5l-7 7" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/><path d="M19 14v4a2 2 0 0 1-2 2H6a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
	iconChevronL  = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M15 5l-7 7 7 7" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`)
	iconChevronR  = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M9 5l7 7-7 7" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`)
	iconCheck     = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M5 12.5l4.5 4.5L19 7.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`)
	iconTrash     = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4 7h16M10 4h4M6.5 7l1 13h9l1-13M10 11v5M14 11v5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/></svg>`)
	iconCalendar  = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><rect x="3.5" y="5" width="17" height="15.5" rx="2.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M8 3.5V6.5M16 3.5V6.5M3.5 9.5h17" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
)

func parseIcon(s string) *ui.SVG { return ui.MustParseSVG([]byte(s)) }

// iconButton 是纸面图标按钮：26px，hover 80ms 出 SurfaceHover 底并把图标提到墨色，
// 按下时用 Border 底，键盘焦点画 2px Focus 环。label 与 tooltip 必填。
func iconButton(c *ui.Context, pal Palette, svg *ui.SVG, label, tooltip string) ui.Element {
	return iconButtonSized(c, pal, svg, label, tooltip, controlIcon, 15)
}

// iconButtonSized 给行菜单、关闭、翻页这些更小或更大的位置用。
func iconButtonSized(c *ui.Context, pal Palette, svg *ui.SVG, label, tooltip string, size, glyph float32) ui.Element {
	return iconButtonTint(c, pal, svg, label, tooltip, size, glyph, pal.Muted)
}

// iconButtonTint 是 iconButtonSized 的着色版，带 110ms 悬停渐变、按压缩放与手型指针。
func iconButtonTint(c *ui.Context, pal Palette, svg *ui.SVG, label, tooltip string, size, glyph float32, tint ui.Color) ui.Element {
	b := ui.ButtonBase(c).Width(size).Height(size).Radius(radiusControl).
		AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).Label(label)
	if tooltip != "" {
		b = b.Tooltip(tooltip)
	}
	hover := b.Hovered()
	pressed := b.Pressed()
	focus := b.FocusVisible()

	targetBg := ui.Color{}
	switch {
	case pressed:
		targetBg = pal.SurfacePressed
	case hover:
		targetBg = pal.SurfaceHover
	}
	bg := b.AnimateColor("ib-bg", targetBg, hoverAnim)
	if bg.A > 0 {
		b = b.Background(bg)
	}
	b = pressFeedback(b)
	if focus {
		b = b.DrawOver(func(p *ui.Painter, r ui.Rect) {
			p.Stroke(inset(r, 2), pal.Focus, radiusSmall, 2)
		})
	}
	b.Children(func() {
		targetColor := tint
		if hover || pressed {
			targetColor = pal.Ink
		}
		color := b.AnimateColor("ib-fg", targetColor, hoverAnim)
		ui.Icon(c, svg).Size(glyph, glyph).TextColor(color)
	})
	return b
}

// textButton 是纸面上的文字按钮：没有底色，hover 平滑过渡到墨色并出现下划线。
func textButton(c *ui.Context, pal Palette, label, text string) ui.Element {
	b := ui.ButtonBase(c).Height(controlHit).Padding(0, 4).Radius(radiusSmall).
		Cursor(ui.CursorPointer).Label(label)
	hover := b.Hovered() || b.Focused()
	targetColor := pal.Muted
	if hover {
		targetColor = pal.Ink
	}
	color := b.AnimateColor("tb-fg", targetColor, hoverAnim)
	b = pressFeedback(b)
	b.Children(func() {
		t := ui.Text(c, text).FontSize(sizeSmall).TextColor(color)
		if hover {
			t.Underline()
		}
	})
	return b
}
