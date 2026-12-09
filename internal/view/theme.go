package view

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 视觉 token（v4 静谧精工 · 原生通透极简）。
// 字号、间距、圆角、阴影与颜色全部收敛在此，view 内其余文件禁止硬编码色值（由 daylint 守护）。
const (
	fontMono = "SF Mono, Menlo, monospace"

	sizeMicro = 10   // 键帽、微徽标
	sizeMeta  = 11.5 // 时间槽、次要信息、标签输入
	sizeSmall = 12   // 次要按钮、弹层文本
	sizeBody  = 15   // 主窗口正文（黄金阅读字号）
	sizeTitle = 20   // 日期头主标题

	lineBody = 1.62

	spaceXS = 4
	spaceS  = 8
	spaceM  = 12
	spaceL  = 16
	spaceXL = 24

	radiusSmall   = 5
	radiusPill    = 6
	radiusControl = 7
	radiusCard    = 11
	radiusDialog  = 13
	radiusWindow  = 14

	controlIcon   = 26 // 顶栏图标按钮
	controlButton = 28 // 主动作、分段、设置按钮
	controlHit    = 24 // 轻量可点区域最小高度

	EdgeRailW      = 30
	EdgeRailH      = 68
	EdgeRailRadius = 15
	EdgePreviewW   = 340
	EdgePanelW     = 340
)

// Dayline 语义配色与派生透明色（所有颜色统一在 theme.go 定义，随窗口 Theme 自动解析）。
var (
	colSurface2       = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#222227"))
	colRowHover       = style.LightDark(style.RGBA(15, 23, 42, 0.036), style.RGBA(255, 255, 255, 0.042))
	colCheckbox       = style.Hex("#8E8E93")
	colScrim          = style.LightDark(style.RGBA(15, 23, 42, 0.28), style.RGBA(0, 0, 0, 0.52))
	colScrimStrong    = style.LightDark(style.RGBA(15, 23, 42, 0.72), style.RGBA(0, 0, 0, 0.80))
	colPopoverShadow  = style.LightDark(style.RGBA(15, 23, 42, 0.12), style.RGBA(0, 0, 0, 0.48))
	colPopoverShadow2 = style.LightDark(style.RGBA(15, 23, 42, 0.05), style.RGBA(0, 0, 0, 0.24))
	colModalShadow    = style.LightDark(style.RGBA(15, 23, 42, 0.20), style.RGBA(0, 0, 0, 0.62))
	colToastShadow    = style.LightDark(style.RGBA(15, 23, 42, 0.14), style.RGBA(0, 0, 0, 0.50))
	colCardShadow     = style.LightDark(style.RGBA(15, 23, 42, 0.06), style.RGBA(0, 0, 0, 0.28))
	colThumbShadow    = style.LightDark(style.RGBA(15, 23, 42, 0.12), style.RGBA(0, 0, 0, 0.36))
	colTopHighlight   = style.LightDark(style.RGBA(255, 255, 255, 0.85), style.RGBA(255, 255, 255, 0.07))
	colInsetTrack     = style.LightDark(style.RGBA(15, 23, 42, 0.045), style.RGBA(0, 0, 0, 0.26))
	colSegTrack       = style.LightDark(style.Hex("#ECEEF2"), style.Hex("#17171B"))
	colSegActive      = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#2B2B32"))
	colSegActiveHover = style.LightDark(style.RGBA(255, 255, 255, 0.55), style.RGBA(255, 255, 255, 0.05))
	colSettingsCanvas = style.LightDark(style.Hex("#F5F6F8"), style.Hex("#121214"))
	colSettingsCard   = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#1C1C21"))

	colPlaceholder     = style.Palette.TextMuted.Alpha(0.62)
	colTagPlaceholder  = style.Palette.TextMuted.Alpha(0.60)
	colFilterMutedIcon = style.Palette.TextMuted.Alpha(0.55)
	colFilterMutedHint = style.Palette.TextMuted.Alpha(0.78)
	colInlineCodeBg    = style.Palette.Text.Alpha(0.055)
	colAccentBorder    = style.Palette.Accent.Alpha(0.24)
	colKeyboardBg      = style.Palette.Accent.Alpha(0.065)
	colKeyboardRing    = style.Palette.Accent.Alpha(0.45)
	colPinActiveBg     = style.Palette.Accent.Alpha(0.14)
	colDisabledBtnBg   = style.LightDark(style.RGBA(15, 23, 42, 0.06), style.RGBA(255, 255, 255, 0.08))
	colDisabledArrow   = style.Palette.TextMuted.Alpha(0.38)
	colDisabledDay     = style.LightDark(style.RGBA(29, 29, 31, 0.28), style.RGBA(245, 245, 247, 0.38))
	colDisabledArrow2  = style.Palette.TextMuted.Alpha(0.32)
	colEdgeInkMuted    = style.Palette.Text.Alpha(0.82)
	colKeycapBg        = style.LightDark(style.RGBA(15, 23, 42, 0.05), style.RGBA(255, 255, 255, 0.08))
	colWarnBg          = style.LightDark(style.RGBA(180, 83, 9, 0.10), style.RGBA(255, 159, 10, 0.16))
	colDangerHoverBg   = style.LightDark(style.RGBA(215, 0, 21, 0.09), style.RGBA(255, 69, 58, 0.14))
	colRailBg          = style.LightDark(style.Hex("#F3F4F6"), style.Hex("#202026"))
	colRailHoverBg     = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#2B2B33"))
	colRailGlassBg     = style.LightDark(style.RGBA(255, 255, 255, 0.72), style.RGBA(34, 34, 40, 0.72))
	colRailGlassHover  = style.LightDark(style.RGBA(255, 255, 255, 0.88), style.RGBA(46, 46, 54, 0.86))
	colPanelGlassBg    = style.LightDark(style.RGBA(252, 252, 253, 0.78), style.RGBA(22, 22, 26, 0.78))
	colPreviewGlassBg  = style.LightDark(style.RGBA(252, 252, 253, 0.82), style.RGBA(24, 24, 29, 0.82))
	colRailInk         = style.Palette.Text.Alpha(0.80)
	colRailDot         = style.Palette.Accent.Alpha(0.85)
	colTopbarGlass     = style.LightDark(style.RGBA(252, 252, 253, 0.88), style.RGBA(18, 18, 20, 0.88))
	colLightboxBtnBg   = style.LightDark(style.RGBA(255, 255, 255, 0.88), style.RGBA(38, 38, 45, 0.88))
	colLightChipBg     = style.LightDark(style.RGBA(15, 23, 42, 0.045), style.RGBA(255, 255, 255, 0.07))
	colLightChipHover  = style.LightDark(style.RGBA(15, 23, 42, 0.08), style.RGBA(255, 255, 255, 0.12))
	colTooltipBg       = style.LightDark(style.Hex("#1F2024"), style.Hex("#2C2C34"))
	colTooltipText     = style.Hex("#F5F5F7")

	stickyFadeLight = ui.LinearGradient{
		From:  style.Hex("#FCFCFD").Alpha(0.92),
		To:    style.Hex("#FCFCFD").Alpha(0),
		Angle: 180,
	}
	stickyFadeDark = ui.LinearGradient{
		From:  style.Hex("#121214").Alpha(0.92),
		To:    style.Hex("#121214").Alpha(0),
		Angle: 180,
	}
)

func stickyFadeGradient(dark bool) ui.LinearGradient {
	if dark {
		return stickyFadeDark
	}
	return stickyFadeLight
}

// vibrancyBg 在真实原生毛玻璃可用且系统未开启「降低透明度」时返回半透明叠加底色，
// 在无头截图测试或关闭透明效果时回退为高对比实体底色。
func vibrancyBg(c *ui.Context, solid, translucent style.Color) style.Color {
	if c != nil && c.Vibrancy().Get() && !c.Preferences().ReduceTransparency {
		return translucent
	}
	return solid
}

// applyVibrancyRoot 让根容器在窗口启用原生 Vibrancy 时保持透明，使桌面材质透出。
func applyVibrancyRoot(c *ui.Context) {
	if c == nil {
		return
	}
	vibrant := c.Vibrancy()
	c.Root().Style(style.Dynamic(func() style.Attr {
		if vibrant.Get() && !c.Preferences().ReduceTransparency {
			return style.Background(style.Transparent)
		}
		return style.Attr{}
	}))
}

// Palette 是 v4「静谧精工 / macOS 原生通透」的实体色板，供构造 *ui.Theme 与测试比对使用。
type Palette struct {
	Paper          style.Color
	Surface        style.Color
	Surface2       style.Color
	RowHover       style.Color
	SurfaceHover   style.Color
	SurfacePressed style.Color
	Selection      style.Color
	Ink            style.Color
	Muted          style.Color
	Border         style.Color
	BorderStrong   style.Color
	Accent         style.Color
	AccentHover    style.Color
	Seal           style.Color
	SealText       style.Color
	SealFrame      style.Color
	SealFaint      style.Color
	Focus          style.Color
	AccentLine     style.Color
	Checkbox       style.Color
	Danger         style.Color
	Warning        style.Color
	Success        style.Color
	Scrim          style.Color
	ScrimStrong    style.Color
	Dark           bool
}

// PaletteFor 返回浅色或深色的调色板。
func PaletteFor(dark bool) Palette {
	return paletteWithAccent(dark, style.Color{})
}

func paletteWithAccent(dark bool, prefAccent style.Color) Palette {
	if dark {
		accent := prefAccent
		if !accent.IsSet() {
			accent = ui.DarkTheme().Accent
		}
		if !accent.IsSet() {
			accent = style.Hex("#0A84FF")
		}
		return Palette{
			Paper:          style.Hex("#121214"),
			Surface:        style.Hex("#1B1B1F"),
			Surface2:       style.Hex("#222227"),
			RowHover:       style.Hex("#19191D"),
			SurfaceHover:   style.Hex("#2A2A31"),
			SurfacePressed: style.Hex("#34343D"),
			Selection:      accent.Alpha(0.18),
			Ink:            style.Hex("#F5F5F7"),
			Muted:          style.Hex("#9898A0"),
			Border:         style.RGBA(255, 255, 255, 0.075),
			BorderStrong:   style.RGBA(255, 255, 255, 0.15),
			Accent:         accent,
			AccentHover:    accent.Alpha(0.88),
			Seal:           accent,
			SealText:       style.Hex("#FFFFFF"),
			SealFrame:      style.RGBA(255, 255, 255, 0.18),
			SealFaint:      accent.Alpha(0.22),
			Focus:          accent.Alpha(0.55),
			AccentLine:     accent.Alpha(0.26),
			Checkbox:       style.Hex("#8E8E93"),
			Danger:         style.Hex("#FF453A"),
			Warning:        style.Hex("#FF9F0A"),
			Success:        style.Hex("#30D158"),
			Scrim:          style.RGBA(0, 0, 0, 0.52),
			ScrimStrong:    style.RGBA(0, 0, 0, 0.80),
			Dark:           true,
		}
	}
	accent := prefAccent
	if !accent.IsSet() {
		accent = ui.LightTheme().Accent
	}
	if !accent.IsSet() {
		accent = style.Hex("#007AFF")
	}
	return Palette{
		Paper:          style.Hex("#FCFCFD"),
		Surface:        style.Hex("#F3F4F6"),
		Surface2:       style.Hex("#FFFFFF"),
		RowHover:       style.Hex("#F5F6F8"),
		SurfaceHover:   style.Hex("#EAECEF"),
		SurfacePressed: style.Hex("#E1E3E8"),
		Selection:      accent.Alpha(0.11),
		Ink:            style.Hex("#18181B"),
		Muted:          style.Hex("#6E6E76"),
		Border:         style.RGBA(15, 23, 42, 0.07),
		BorderStrong:   style.RGBA(15, 23, 42, 0.14),
		Accent:         accent,
		AccentHover:    accent.Alpha(0.88),
		Seal:           accent,
		SealText:       style.Hex("#FFFFFF"),
		SealFrame:      style.RGBA(255, 255, 255, 0.24),
		SealFaint:      accent.Alpha(0.16),
		Focus:          accent.Alpha(0.42),
		AccentLine:     accent.Alpha(0.20),
		Checkbox:       style.Hex("#8E8E93"),
		Danger:         style.Hex("#D70015"),
		Warning:        style.Hex("#B45309"),
		Success:        style.Hex("#248A3D"),
		Scrim:          style.RGBA(15, 23, 42, 0.28),
		ScrimStrong:    style.RGBA(15, 23, 42, 0.72),
	}
}

// Theme 把调色板变成 MyGo 的主题。
func (p Palette) Theme() *ui.Theme {
	var t *ui.Theme
	if p.Dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	t.Background = p.Paper
	t.Surface = p.Surface
	t.SurfaceHover = p.SurfaceHover
	t.SurfacePressed = p.SurfacePressed
	t.Border = p.Border
	t.BorderStrong = p.BorderStrong
	t.Text = p.Ink
	t.TextMuted = p.Muted
	t.Accent = p.Accent
	t.AccentHover = p.AccentHover
	t.AccentPressed = p.Accent.Alpha(0.78)
	t.AccentText = p.SealText
	t.InactiveAccent = p.Muted
	t.Danger = p.Danger
	t.Warning = p.Warning
	t.Success = p.Success
	t.Selection = p.Selection
	t.Focus = p.Focus
	t.FocusRingWidth = 2
	t.FocusRingOffset = -1
	t.Radius = radiusControl
	t.Spacing = spaceXS
	t.FontSize = sizeBody
	t.ScrollbarStyle = ui.ScrollbarStyle{
		TrackWidth: 10,
		ThumbWidth: 4,
		Radius:     2,
		MinLength:  28,
		Thumb:      p.Ink.Alpha(0.16),
		Hover:      p.Ink.Alpha(0.32),
		Active:     p.Ink.Alpha(0.46),
	}
	return t
}

// applyWindowTheme 在视图挂载时绑定 ThemeMode 与系统无障碍偏好，随系统自动或强制切换主题。
func applyWindowTheme(c *ui.Context, mode *ui.Signal[ThemeMode]) {
	apply := func(m ThemeMode, pref ui.Preferences) {
		light := paletteWithAccent(false, pref.Accent).Theme().WithPreferences(pref)
		dark := paletteWithAccent(true, pref.Accent).Theme().WithPreferences(pref)
		switch m {
		case ThemeLight:
			c.SetTheme(light)
		case ThemeDark:
			c.SetTheme(dark)
		default:
			c.SetThemes(light, dark)
		}
	}
	ui.Effect(func() {
		apply(mode.Get(), c.Preferences())
	})
}

type Host int

const (
	HostMain Host = iota
	HostEdge
)

type geometry struct {
	contentW  float32
	bandStart float32
	bandWidth float32
	timePadL  float32 // 左侧安全边距与时间槽起点
	timeSlot  float32
	spineX    float32
	bodyX     float32
	bodyW     float32
	headerH   float32
	pastHdrH  float32
	rowPadY   float32
	composerH float32
	titleSize float32
	subSize   float32
	bodySize  float32
	bodyLH    float32
	narrow    bool
	panel     bool
	preview   bool
}

func (g geometry) bodyLineH() float32 { return g.bodySize * g.bodyLH }

// bodyEnd 是正文右缘；rightGutter 是正文到内容列右缘的留白。
func (g geometry) bodyEnd() float32     { return g.bodyX + g.bodyW }
func (g geometry) rightGutter() float32 { return g.contentW - g.bodyEnd() }

// geometryFor 为主窗口提供统一的「左时间槽 + 动态微脊线 + 右正文」单轴几何。
func geometryFor(w float32, _ TimeFormat) geometry {
	if w >= 624 {
		// 宽屏 656px：时间槽 [8..48]，速记卡左缘 52，脊线 x=62，正文 [74..636]（562px 黄金阅读宽），右侧留白 20px。
		return geometry{
			contentW: 656, bandStart: 52, bandWidth: 584,
			timePadL: 8, timeSlot: 40, spineX: 62, bodyX: 74, bodyW: 562,
			headerH: 56, pastHdrH: 48, rowPadY: 11,
			composerH: 46, titleSize: sizeTitle, subSize: 12,
			bodySize: sizeBody, bodyLH: lineBody,
		}
	}
	content := w
	if content < 320 {
		content = 320
	}
	timePadL := float32(10)
	timeSlot := float32(38)
	bandStart := float32(52)
	spineX := float32(62)
	bodyX := float32(74)
	rightPad := float32(16)
	bodyW := content - bodyX - rightPad
	if bodyW < 200 {
		bodyW = 200
	}
	bandW := content - bandStart - rightPad
	if bandW < 220 {
		bandW = 220
	}
	return geometry{
		contentW: content, bandStart: bandStart, bandWidth: bandW,
		timePadL: timePadL, timeSlot: timeSlot, spineX: spineX, bodyX: bodyX, bodyW: bodyW,
		headerH: 50, pastHdrH: 44, rowPadY: 10,
		composerH: 44, titleSize: 18, subSize: 11.5,
		bodySize: 14.5, bodyLH: 1.58, narrow: true,
	}
}

// panelGeometry 是 340px 边缘面板的几何：左侧留足 16px 安全边距，
// 时间槽 16..54，动态微脊线 64，正文 76..324（宽 248），右侧留白 16px。
func panelGeometry() geometry {
	return geometry{
		contentW: 340, bandStart: 16, bandWidth: 308,
		timePadL: 16, timeSlot: 38, spineX: 64, bodyX: 76, bodyW: 248,
		headerH: 44, pastHdrH: 40, rowPadY: 10,
		composerH: 42, titleSize: 16, subSize: 11,
		bodySize: 13.5, bodyLH: 1.56, narrow: true, panel: true,
	}
}

// previewGeometry 是 340px 悬停预览卡的几何：与边缘面板对齐，左侧 16px 安全边距 + 38px 时间槽。
func previewGeometry() geometry {
	g := panelGeometry()
	g.headerH = 38
	g.pastHdrH = 38
	g.rowPadY = 8
	g.preview = true
	return g
}

// bandW 是速记输入卡与内容带的统一宽度。
func (g geometry) bandW() float32 {
	if g.bandWidth > 0 {
		return g.bandWidth
	}
	if g.panel {
		return g.contentW - 32
	}
	return g.bodyW
}

// bandX 是速记输入卡与内容带的统一左缘。
func (g geometry) bandX() float32 {
	if g.bandStart > 0 {
		return g.bandStart
	}
	if g.panel {
		return 16
	}
	return g.bodyX
}

// headerX 返回日期标题在左缘的对齐坐标：宽/窄主窗对齐正文轴线 bodyX，窄侧边缘面板保留 16px 左边距。
func (g geometry) headerX() float32 {
	if g.panel {
		return 16
	}
	return g.bodyX
}

// rowHighlightRect 是条目悬停与键盘焦点的统一底框，保持与时间脊线和滚动条之间的呼吸间距。
func rowHighlightRect(box ui.Rect, g geometry) ui.Rect {
	if g.panel {
		return ui.Rect{X: box.X + 8, Y: box.Y + 2, W: box.W - 16, H: box.H - 4}
	}
	if !g.narrow {
		return ui.Rect{X: box.X + 4, Y: box.Y + 2, W: box.W - 18, H: box.H - 4}
	}
	return ui.Rect{X: box.X + 6, Y: box.Y + 2, W: box.W - 18, H: box.H - 4}
}
