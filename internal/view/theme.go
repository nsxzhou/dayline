package view

import "github.com/egoist/mygo/ui"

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

// Palette 是 v3「现代极简 / macOS 原生」的颜色与主题。
//
// 98% 纯净中性黑白灰精确分层 + 2% 跟随系统 Accent 的克制状态点。
type Palette struct {
	Paper          ui.Color
	Surface        ui.Color
	Surface2       ui.Color
	RowHover       ui.Color
	SurfaceHover   ui.Color
	SurfacePressed ui.Color
	Selection      ui.Color
	Ink            ui.Color
	Muted          ui.Color
	Border         ui.Color
	BorderStrong   ui.Color
	Accent         ui.Color
	AccentHover    ui.Color
	Seal           ui.Color
	SealText       ui.Color
	SealFrame      ui.Color
	SealFaint      ui.Color
	Focus          ui.Color
	AccentLine     ui.Color
	Checkbox       ui.Color
	Danger         ui.Color
	Warning        ui.Color
	Success        ui.Color
	Scrim          ui.Color
	ScrimStrong    ui.Color
	Dark           bool
}

// PaletteFor 返回浅色或深色的调色板。
func PaletteFor(dark bool) Palette {
	if dark {
		accent := ui.DarkTheme().Accent
		if accent.A == 0 {
			accent = ui.Hex("#0A84FF")
		}
		return Palette{
			Paper:          ui.Hex("#161618"),
			Surface:        ui.Hex("#202024"),
			Surface2:       ui.Hex("#26262B"),
			RowHover:       ui.Hex("#1E1E22"),
			SurfaceHover:   ui.Hex("#2E2E35"),
			SurfacePressed: ui.Hex("#383841"),
			Selection:      withAlpha(accent, 0.20),
			Ink:            ui.Hex("#F5F5F7"),
			Muted:          ui.Hex("#98989D"),
			Border:         ui.RGBA(255, 255, 255, 0.09),
			BorderStrong:   ui.RGBA(255, 255, 255, 0.18),
			Accent:         accent,
			AccentHover:    withAlpha(accent, 0.86),
			Seal:           accent,
			SealText:       ui.Hex("#FFFFFF"),
			SealFrame:      ui.RGBA(255, 255, 255, 0.20),
			SealFaint:      withAlpha(accent, 0.24),
			Focus:          withAlpha(accent, 0.55),
			AccentLine:     withAlpha(accent, 0.26),
			Checkbox:       ui.Hex("#8E8E93"),
			Danger:         ui.Hex("#FF453A"),
			Warning:        ui.Hex("#FF9F0A"),
			Success:        ui.Hex("#30D158"),
			Scrim:          ui.RGBA(0, 0, 0, 0.45),
			ScrimStrong:    ui.RGBA(0, 0, 0, 0.72),
			Dark:           true,
		}
	}
	accent := ui.LightTheme().Accent
	if accent.A == 0 {
		accent = ui.Hex("#007AFF")
	}
	return Palette{
		Paper:          ui.Hex("#FFFFFF"),
		Surface:        ui.Hex("#F5F5F7"),
		Surface2:       ui.Hex("#F8F8FA"),
		RowHover:       ui.Hex("#F5F5F7"),
		SurfaceHover:   ui.Hex("#EAEAEF"),
		SurfacePressed: ui.Hex("#DFDFE6"),
		Selection:      withAlpha(accent, 0.12),
		Ink:            ui.Hex("#1D1D1F"),
		Muted:          ui.Hex("#6E6E73"),
		Border:         ui.RGBA(0, 0, 0, 0.08),
		BorderStrong:   ui.RGBA(0, 0, 0, 0.16),
		Accent:         accent,
		AccentHover:    withAlpha(accent, 0.88),
		Seal:           accent,
		SealText:       ui.Hex("#FFFFFF"),
		SealFrame:      ui.RGBA(255, 255, 255, 0.24),
		SealFaint:      withAlpha(accent, 0.18),
		Focus:          withAlpha(accent, 0.45),
		AccentLine:     withAlpha(accent, 0.20),
		Checkbox:       ui.Hex("#8E8E93"),
		Danger:         ui.Hex("#D70015"),
		Warning:        ui.Hex("#B45309"),
		Success:        ui.Hex("#248A3D"),
		Scrim:          ui.RGBA(0, 0, 0, 0.36),
		ScrimStrong:    ui.RGBA(0, 0, 0, 0.68),
	}
}

// withAlpha 保留颜色的 RGB，换一个不透明度。
func withAlpha(c ui.Color, a float32) ui.Color { return ui.RGBA(c.R, c.G, c.B, a) }

// Theme 把调色板变成 MyGo 的主题。
//
// 颜色与字号都从这里取，控件里不硬编码色值；这也是换主题的唯一入口。
func (p Palette) Theme() *ui.Theme {
	var t *ui.Theme
	if p.Dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	t.Background = p.Paper
	t.Surface = p.Surface
	t.SurfacePressed = p.SurfaceHover
	t.Border = p.Border
	t.Text = p.Ink
	t.TextMuted = p.Muted
	t.Accent = p.Accent
	t.AccentText = p.SealText
	t.InactiveAccent = p.Muted
	t.Danger = p.Danger
	t.Warning = p.Warning
	t.Success = p.Success
	t.Selection = p.Selection
	t.Radius = radiusControl
	t.Spacing = spaceXS
	t.FontSize = sizeBody
	return t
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
