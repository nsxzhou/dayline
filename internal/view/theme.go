package view

import "github.com/egoist/mygo/ui"

// Palette 是 v2「刻度纸」的颜色与主题。
//
// 色值来自 ADR-0007 与 docs/ui-design.md §3.3；深色不是简单反色，
// 纸面与底盘的明度差、朱红降一档都是单独标定的。
type Palette struct {
	Paper        ui.Color
	Surface      ui.Color
	Surface2     ui.Color
	SurfaceHover ui.Color
	Selection    ui.Color
	Ink          ui.Color
	Muted        ui.Color
	Border       ui.Color
	BorderStrong ui.Color
	Accent       ui.Color
	Seal         ui.Color
	SealFaint    ui.Color
	Focus        ui.Color
	AccentLine   ui.Color
	Checkbox     ui.Color
	Danger       ui.Color
	Dark         bool
}

// PaletteFor 返回浅色或深色的调色板。
func PaletteFor(dark bool) Palette {
	if dark {
		return Palette{
			Paper:        ui.Hex("#1C1812"),
			Surface:      ui.Hex("#211C15"),
			Surface2:     ui.Hex("#221D16"),
			SurfaceHover: ui.Hex("#2B241B"),
			Selection:    ui.RGBA(208, 106, 84, 0.22),
			Ink:          ui.Hex("#EFE7D9"),
			Muted:        ui.Hex("#B5A896"),
			Border:       ui.Hex("#3E3529"),
			BorderStrong: ui.Hex("#5A4E3D"),
			Accent:       ui.Hex("#D06A54"),
			Seal:         ui.Hex("#B8402A"),
			SealFaint:    ui.Hex("#8A4A3C"),
			Focus:        ui.RGBA(208, 106, 84, 0.6),
			AccentLine:   ui.RGBA(208, 106, 84, 0.28),
			Checkbox:     ui.Hex("#6E6457"),
			Danger:       ui.Hex("#D65C4B"),
			Dark:         true,
		}
	}
	return Palette{
		Paper:        ui.Hex("#FAF7F1"),
		Surface:      ui.Hex("#F2ECE1"),
		Surface2:     ui.Hex("#F6F1E7"),
		SurfaceHover: ui.Hex("#F3EDE1"),
		Selection:    ui.RGBA(184, 64, 42, 0.14),
		Ink:          ui.Hex("#1E1B16"),
		Muted:        ui.Hex("#6E6457"),
		Border:       ui.Hex("#E4DCCD"),
		BorderStrong: ui.Hex("#D0C5B1"),
		Accent:       ui.Hex("#B8402A"),
		Seal:         ui.Hex("#B8402A"),
		SealFaint:    ui.Hex("#DDB4A8"),
		Focus:        ui.RGBA(184, 64, 42, 0.55),
		AccentLine:   ui.RGBA(184, 64, 42, 0.28),
		Checkbox:     ui.Hex("#6E6457"),
		Danger:       ui.Hex("#A83226"),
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
	t.SurfacePressed = p.Border
	t.Border = p.Border
	t.Text = p.Ink
	t.TextMuted = p.Muted
	t.Accent = p.Accent
	t.AccentText = p.Paper
	t.InactiveAccent = p.Seal
	t.Danger = p.Danger
	t.Selection = p.Selection
	t.Radius = 4
	t.FontSize = 16
	return t
}

// 几何来自 docs/ui-design.md §2.3。
//
// 设计稿把界面的宽窄分界定在 560px，但宽档的正文列需要 88+520+72=680px
// 才不溢出；按实际几何取 680，窄档从 480（窗口最小宽）到 679。
const (
	wideContentW   = 680
	narrowContentW = 440
)

type geometry struct {
	contentW  float32
	timeSlot  float32
	spineX    float32
	bodyX     float32
	bodyW     float32
	headerH   float32
	sealSize  float32 // 今天的印章；过去是 pastSeal
	pastSeal  float32
	rowPadY   float32
	nowH      float32
	composerH float32
	titleSize float32
	subSize   float32
	narrow    bool
}

func geometryFor(w float32, f TimeFormat) geometry {
	if w >= wideContentW {
		timeSlot, spineX, bodyX, bodyW := float32(48), float32(56), float32(88), float32(520)
		if f == TimeFormat12 {
			timeSlot, spineX, bodyX, bodyW = 60, 72, 104, 504
		}
		return geometry{
			contentW: wideContentW, timeSlot: timeSlot, spineX: spineX, bodyX: bodyX, bodyW: bodyW,
			headerH: 84, sealSize: 44, pastSeal: 36, rowPadY: 16,
			nowH: 44, composerH: 56, titleSize: 17, subSize: 11,
		}
	}
	content := w
	if content > narrowContentW {
		content = narrowContentW
	}
	if f == TimeFormat12 {
		bodyW := content - 96 - 20
		if bodyW < 200 {
			bodyW = 200
		}
		return geometry{
			contentW: content, timeSlot: 56, spineX: 64, bodyX: 96, bodyW: bodyW,
			headerH: 72, sealSize: 36, pastSeal: 36, rowPadY: 14,
			nowH: 40, composerH: 52, titleSize: 15, subSize: 11, narrow: true,
		}
	}
	return geometry{
		contentW: content, timeSlot: 40, spineX: 48, bodyX: 72, bodyW: 348,
		headerH: 72, sealSize: 36, pastSeal: 36, rowPadY: 14,
		nowH: 40, composerH: 52, titleSize: 15, subSize: 11, narrow: true,
	}
}

// bandW 是写作带从正文 x 到内容列右缘的宽度。
func (g geometry) bandW() float32 { return g.contentW - g.bodyX }
