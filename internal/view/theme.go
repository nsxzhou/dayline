package view

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 视觉 token（v3 现代极简 / macOS 原生精致感）。
// 字号、间距、圆角与控件尺寸只从这里取，绘制代码里不再散落魔法数字。
const (
	fontMono  = "SF Mono, Menlo, monospace"
	fontSerif = "New York, Charter, Songti SC, serif"

	sizeMicro = 10   // 书签月份、⌘↩
	sizeMeta  = 11.5 // 时间、标签、次要信息
	sizeSmall = 12   // 次要按钮、辅助说明
	sizeBody  = 15   // 主窗口正文（现代工具黄金字号）
	sizeTitle = 20   // 日期头主标题

	lineBody = 1.6

	spaceXS = 4
	spaceS  = 8
	spaceM  = 12
	spaceL  = 16
	spaceXL = 24

	radiusSmall   = 4
	radiusPill    = 5
	radiusControl = 6
	radiusCard    = 10
	radiusDialog  = 12
	radiusWindow  = 14

	controlIcon   = 26 // 顶栏图标按钮
	controlButton = 28 // 记录、分段、设置按钮
	controlHit    = 24 // 可点区域的最小高度

	EdgeRailW      = 30
	EdgeRailH      = 68
	EdgeRailRadius = 15
	EdgePreviewW   = 340
	EdgePanelW     = 340
)

// Dayline 语义配色与派生透明色（所有颜色统一在 theme.go 定义，随窗口 Theme 自动解析）。
var (
	colSurface2       = style.LightDark(style.Hex("#F8F8FA"), style.Hex("#26262B"))
	colRowHover       = style.LightDark(style.Hex("#F5F5F7"), style.Hex("#1E1E22"))
	colSealFrame      = style.LightDark(style.RGBA(255, 255, 255, 0.24), style.RGBA(255, 255, 255, 0.20))
	colCheckbox       = style.Hex("#8E8E93")
	colScrim          = style.LightDark(style.RGBA(0, 0, 0, 0.36), style.RGBA(0, 0, 0, 0.45))
	colScrimStrong    = style.LightDark(style.RGBA(0, 0, 0, 0.68), style.RGBA(0, 0, 0, 0.72))
	colPopoverShadow  = style.LightDark(style.RGBA(0, 0, 0, 0.14), style.RGBA(0, 0, 0, 0.45))
	colModalShadow    = style.LightDark(style.RGBA(0, 0, 0, 0.22), style.RGBA(0, 0, 0, 0.56))
	colSegTrack       = style.LightDark(style.Hex("#F5F5F7"), style.Hex("#161618"))
	colSegActive      = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#26262B"))
	colSegActiveHover = style.LightDark(style.RGBA(255, 255, 255, 0.65), style.RGBA(38, 38, 43, 0.65))
	colSettingsCanvas = colSegTrack
	colSettingsCard   = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#202024"))

	colPlaceholder     = style.Palette.TextMuted.Alpha(0.65)
	colTagPlaceholder  = style.Palette.TextMuted.Alpha(0.62)
	colFilterMutedIcon = style.Palette.TextMuted.Alpha(0.55)
	colFilterMutedHint = style.Palette.TextMuted.Alpha(0.78)
	colInlineCodeBg    = style.Palette.Text.Alpha(0.06)
	colAccentBorder    = style.Palette.Accent.Alpha(0.25)
	colAccentLine      = style.Palette.Accent.Alpha(0.22)
	colSealFaint       = style.Palette.Accent.Alpha(0.20)
	colKeyboardRing    = style.Palette.Accent.Alpha(0.45)
	colDisabledArrow   = style.Palette.TextMuted.Alpha(0.38)
	colDisabledDay     = style.Palette.TextMuted.Alpha(0.35)
	colDisabledArrow2  = style.Palette.TextMuted.Alpha(0.30)
	colEdgeInkMuted    = style.Palette.Text.Alpha(0.78)
	colRailBg          = style.LightDark(style.Hex("#F5F5F7"), style.Hex("#26262B"))
	colRailHoverBg     = style.LightDark(style.Hex("#FFFFFF"), style.Hex("#2E2E35"))
	colRailInk         = style.Palette.Text.Alpha(0.72)
	colRailDot         = style.Palette.Accent.Alpha(0.78)
)

// Palette 是 v3「现代极简 / macOS 原生」的实体色板，供构造 *ui.Theme 与测试比对使用。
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
			Paper:          style.Hex("#161618"),
			Surface:        style.Hex("#202024"),
			Surface2:       style.Hex("#26262B"),
			RowHover:       style.Hex("#1E1E22"),
			SurfaceHover:   style.Hex("#2E2E35"),
			SurfacePressed: style.Hex("#383841"),
			Selection:      accent.Alpha(0.20),
			Ink:            style.Hex("#F5F5F7"),
			Muted:          style.Hex("#98989D"),
			Border:         style.RGBA(255, 255, 255, 0.09),
			BorderStrong:   style.RGBA(255, 255, 255, 0.18),
			Accent:         accent,
			AccentHover:    accent.Alpha(0.86),
			Seal:           accent,
			SealText:       style.Hex("#FFFFFF"),
			SealFrame:      style.RGBA(255, 255, 255, 0.20),
			SealFaint:      accent.Alpha(0.24),
			Focus:          accent.Alpha(0.55),
			AccentLine:     accent.Alpha(0.26),
			Checkbox:       style.Hex("#8E8E93"),
			Danger:         style.Hex("#FF453A"),
			Warning:        style.Hex("#FF9F0A"),
			Success:        style.Hex("#30D158"),
			Scrim:          style.RGBA(0, 0, 0, 0.45),
			ScrimStrong:    style.RGBA(0, 0, 0, 0.72),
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
		Paper:          style.Hex("#FFFFFF"),
		Surface:        style.Hex("#F5F5F7"),
		Surface2:       style.Hex("#F8F8FA"),
		RowHover:       style.Hex("#F5F5F7"),
		SurfaceHover:   style.Hex("#EAEAEF"),
		SurfacePressed: style.Hex("#DFDFE6"),
		Selection:      accent.Alpha(0.12),
		Ink:            style.Hex("#1D1D1F"),
		Muted:          style.Hex("#6E6E73"),
		Border:         style.RGBA(0, 0, 0, 0.08),
		BorderStrong:   style.RGBA(0, 0, 0, 0.16),
		Accent:         accent,
		AccentHover:    accent.Alpha(0.88),
		Seal:           accent,
		SealText:       style.Hex("#FFFFFF"),
		SealFrame:      style.RGBA(255, 255, 255, 0.24),
		SealFaint:      accent.Alpha(0.18),
		Focus:          accent.Alpha(0.45),
		AccentLine:     accent.Alpha(0.20),
		Checkbox:       style.Hex("#8E8E93"),
		Danger:         style.Hex("#D70015"),
		Warning:        style.Hex("#B45309"),
		Success:        style.Hex("#248A3D"),
		Scrim:          style.RGBA(0, 0, 0, 0.36),
		ScrimStrong:    style.RGBA(0, 0, 0, 0.68),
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

const (
	wideContentW   = 680
	narrowContentW = 440
)

type Host int

const (
	HostMain Host = iota
	HostEdge
)

type geometry struct {
	contentW  float32
	bandStart float32
	bandWidth float32
	timePadL  float32 // 左侧安全边距，防止面板时间贴边裁切
	timeSlot  float32
	spineX    float32
	bodyX     float32
	bodyW     float32
	headerH   float32
	pastHdrH  float32
	sealSize  float32
	pastSeal  float32
	rowPadY   float32
	nowH      float32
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

func geometryFor(w float32, f TimeFormat) geometry {
	if w >= 624 {
		return geometry{
			contentW: 624, bandStart: 12, bandWidth: 588,
			spineX: 29, bodyX: 42, bodyW: 558,
			headerH: 58, pastHdrH: 50, rowPadY: 11,
			composerH: 48, titleSize: sizeTitle, subSize: 12,
			bodySize: sizeBody, bodyLH: lineBody,
		}
	}
	content := w
	if content < 320 {
		content = 320
	}
	bandW := content - 32
	bodyW := (content - 16) - 42
	if bodyW < 200 {
		bodyW = 200
	}
	return geometry{
		contentW: content, bandStart: 16, bandWidth: bandW,
		spineX: 31, bodyX: 42, bodyW: bodyW,
		headerH: 52, pastHdrH: 46, rowPadY: 10,
		composerH: 46, titleSize: 18, subSize: 11.5,
		bodySize: 14.5, bodyLH: lineBody, narrow: true,
	}
}

// panelGeometry 是 340px 边缘面板的几何：左侧留足 16px 安全边距，
// 时间槽 16..54，动态微脊线 64，正文 76..324（宽 248），右侧留白 16px。
func panelGeometry() geometry {
	return geometry{
		contentW: 340, bandStart: 16, bandWidth: 308,
		timePadL: 16, timeSlot: 38, spineX: 64, bodyX: 76, bodyW: 248,
		headerH: 46, pastHdrH: 42, rowPadY: 10,
		composerH: 44, titleSize: 16, subSize: 11,
		bodySize: 13.5, bodyLH: 1.55, narrow: true, panel: true,
	}
}

// previewGeometry 是 340px 悬停预览卡的几何：与边缘面板对齐，左侧 16px 安全边距 + 38px 时间槽。
func previewGeometry() geometry {
	g := panelGeometry()
	g.headerH = 36
	g.pastHdrH = 36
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

// rowHighlightRect 是条目悬停与键盘焦点的统一底框；主窗口右侧留出滚动条间隙。
func rowHighlightRect(box ui.Rect, g geometry) ui.Rect {
	if g.panel {
		return ui.Rect{X: box.X + 8, Y: box.Y + 2, W: box.W - 16, H: box.H - 4}
	}
	if !g.narrow {
		return ui.Rect{X: box.X, Y: box.Y + 2, W: box.W - 12, H: box.H - 4}
	}
	return ui.Rect{X: box.X + 4, Y: box.Y + 2, W: box.W - 16, H: box.H - 4}
}
