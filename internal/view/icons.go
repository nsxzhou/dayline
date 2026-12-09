package view

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
	iconExport    = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M12 4v10M8.5 7.5 12 4l3.5 3.5" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"/><path d="M5 14v4a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2v-4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
	iconEntryDoc  = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M6 4.5h9l3.5 3.5V19.5H6z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/><path d="M14.5 4.5V8.5H18.5M9 12h6M9 15.5h4" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round"/></svg>`)
	iconAlert     = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="8.5" fill="none" stroke="currentColor" stroke-width="1.5"/><path d="M12 8.2v4.6M12 16h.01" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round"/></svg>`)
	iconEdit      = parseIcon(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path d="M4.5 19.5h4.2l10-10a1.5 1.5 0 0 0 0-2.1l-2.1-2.1a1.5 1.5 0 0 0-2.1 0l-10 10v4.2z" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"/><path d="M13 6.8l4.2 4.2" fill="none" stroke="currentColor" stroke-width="1.5"/></svg>`)
)

func parseIcon(s string) *ui.SVG { return ui.MustParseSVG([]byte(s)) }

var (
	styleIconBtn = style.Of(
		style.Radius(radiusControl),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Cursor(style.CursorPointer),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.97)),
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
	)
	styleIconGlyph = style.Of(
		style.GroupHover(style.TextColor(style.Palette.Text)),
		ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
	)
	styleTextBtn = style.Of(
		style.Height(controlHit),
		style.Padding(0, 8),
		style.Radius(radiusPill),
		style.Cursor(style.CursorPointer),
		style.Align(style.Center),
		style.Background(colLightChipBg),
		style.Hover(style.Background(colLightChipHover)),
		style.Pressed(style.Background(style.Palette.SurfacePressed), style.Scale(0.97)),
		ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: hoverAnim}),
	)
	styleTextBtnLabel = style.Of(
		style.FontSize(sizeSmall),
		style.FontWeight(style.Medium),
		style.TextColor(style.Palette.TextMuted),
		style.GroupHover(style.TextColor(style.Palette.Text)),
		style.GroupFocusWithin(style.TextColor(style.Palette.Text)),
		ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
	)
)

// iconButton 是纸面图标按钮：26px，hover 出 SurfaceHover 底并把图标提到墨色，
// 按下时用 SurfacePressed 底，键盘焦点画 2px Focus 环。label 与 tooltip 必填。
func iconButton[L, T ui.StringValue](svg *ui.SVG, label L, tooltip T) ui.Element {
	return iconButtonSized(svg, label, tooltip, controlIcon, 15)
}

// iconButtonSized 给行菜单、关闭、翻页这些更小或更大的位置用。
func iconButtonSized[L, T ui.StringValue](svg *ui.SVG, label L, tooltip T, size, glyph float32) ui.Element {
	return iconButtonTint(svg, label, tooltip, size, glyph, style.Palette.TextMuted)
}

// iconButtonTint 是 iconButtonSized 的着色版，带 110ms 悬停渐变、按压缩放与手型指针。
func iconButtonTint[L, T ui.StringValue, C style.ColorValue](svg *ui.SVG, label L, tooltip T, size, glyph float32, tint C) ui.Element {
	b := ui.ButtonBase().Group().
		Style(style.Width(size), style.Height(size), styleIconBtn).
		FocusRingOffset(-2).
		Label(label)
	if s, ok := any(tooltip).(string); !ok || s != "" {
		b.Tooltip(tooltip)
	}
	b.Children(func() {
		ui.Icon(svg).Style(style.Width(glyph), style.Height(glyph), style.TextColor(tint), styleIconGlyph)
	})
	return b
}

// textButton 是轻量胶囊文字动作按钮：带柔和微底色与悬停提亮，让可点链接一眼可辨。
func textButton[L, T ui.StringValue](label L, text T) ui.Element {
	b := ui.ButtonBase().Group().Style(styleTextBtn).FocusRingOffset(-1).Label(label)
	b.Children(func() {
		ui.Text(text).Style(styleTextBtnLabel)
	})
	return b
}
