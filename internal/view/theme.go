package view

import "github.com/egoist/mygo/ui"

// Palette 是 v2「刻度纸」的颜色与主题。
//
// 色值来自 ADR-0007 与 docs/ui-design.md §3.3；深色不是简单反色，
// 纸面与底盘的明度差、朱红降一档都是单独标定的。
type Palette struct {
	Paper     ui.Color
	Surface   ui.Color
	Ink       ui.Color
	Muted     ui.Color
	Border    ui.Color
	Seal      ui.Color
	SealFaint ui.Color
	Danger    ui.Color
	Dark      bool
}

// PaletteFor 返回浅色或深色的调色板。
func PaletteFor(dark bool) Palette {
	if dark {
		return Palette{
			Paper:     ui.Hex("#1C1812"),
			Surface:   ui.Hex("#211C15"),
			Ink:       ui.Hex("#EFE7D9"),
			Muted:     ui.Hex("#B5A896"),
			Border:    ui.Hex("#3A3227"),
			Seal:      ui.Hex("#B8402A"),
			SealFaint: ui.Hex("#8A4A3C"),
			Danger:    ui.Hex("#D65C4B"),
			Dark:      true,
		}
	}
	return Palette{
		Paper:     ui.Hex("#FAF7F1"),
		Surface:   ui.Hex("#FFFFFF"),
		Ink:       ui.Hex("#1E1B16"),
		Muted:     ui.Hex("#6E6457"),
		Border:    ui.Hex("#E4DCCD"),
		Seal:      ui.Hex("#B8402A"),
		SealFaint: ui.Hex("#DDB4A8"),
		Danger:    ui.Hex("#A83226"),
	}
}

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
	t.Accent = p.Seal
	t.AccentText = p.Paper
	t.InactiveAccent = p.Seal
	t.Danger = p.Danger
	t.Selection = ui.RGBA(184, 64, 42, 0.14)
	t.Radius = 4
	t.FontSize = 16
	return t
}

// 几何常量来自 docs/ui-design.md §2.3 的「≥560px 宽」一档。
const (
	contentMaxW = 680
	timeSlot    = 48
	spineX      = 56
	bodyX       = 88
	bodyW       = 520
	headerH     = 84
	sealSize    = 44
	rowPadY     = 16
)
