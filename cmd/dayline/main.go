package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	ctx := context.Background()
	lib, err := openS0Lib(ctx, filepath.Join(os.TempDir(), "dayline-s0-lib"))
	if err != nil {
		log.Fatal(err)
	}
	icon := "resources/icon.png"
	if _, err := os.Stat(icon); err != nil {
		icon = ""
	}
	if err := lib.seed(ctx, icon); err != nil {
		log.Fatal(err)
	}
	entry, err := lib.latest(ctx)
	if err != nil {
		log.Fatal(err)
	}

	a := &app{entry: entry, dark: os.Getenv("DAYLINE_DARK") != ""}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "Dayline",
			Width:     760,
			Height:    820,
			MinWidth:  480,
			MinHeight: 600,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// S0：只验证 v2 的几何与自绘三件套，以及"从库里读出一条记录"。
// M0 会换成真实状态。
type app struct {
	dark  bool
	entry s0Entry
}

type palette struct {
	paper     ui.Color
	surface   ui.Color
	ink       ui.Color
	muted     ui.Color
	border    ui.Color
	seal      ui.Color
	sealFaint ui.Color
	danger    ui.Color
	dark      bool
}

func colors(dark bool) palette {
	if dark {
		return palette{
			paper:     ui.Hex("#1C1812"),
			surface:   ui.Hex("#211C15"),
			ink:       ui.Hex("#EFE7D9"),
			muted:     ui.Hex("#B5A896"),
			border:    ui.Hex("#3A3227"),
			seal:      ui.Hex("#B8402A"),
			sealFaint: ui.Hex("#8A4A3C"),
			danger:    ui.Hex("#D65C4B"),
			dark:      true,
		}
	}
	return palette{
		paper:     ui.Hex("#FAF7F1"),
		surface:   ui.Hex("#FFFFFF"),
		ink:       ui.Hex("#1E1B16"),
		muted:     ui.Hex("#6E6457"),
		border:    ui.Hex("#E4DCCD"),
		seal:      ui.Hex("#B8402A"),
		sealFaint: ui.Hex("#DDB4A8"),
		danger:    ui.Hex("#A83226"),
	}
}

func (p palette) theme() *ui.Theme {
	var t *ui.Theme
	if p.dark {
		t = ui.DarkTheme()
	} else {
		t = ui.LightTheme()
	}
	t.Background = p.paper
	t.Surface = p.surface
	t.SurfaceHover = p.paper
	t.SurfacePressed = p.border
	t.Border = p.border
	t.Text = p.ink
	t.TextMuted = p.muted
	t.Accent = p.seal
	t.AccentText = p.paper
	t.InactiveAccent = p.seal
	t.Danger = p.danger
	t.Selection = ui.RGBA(184, 64, 42, 0.14)
	t.Radius = 4
	t.FontSize = 16
	return t
}

const (
	timeSlot = 48 // 时间槽：0–48
	spineX   = 56 // 脊线压在这条线上
	bodyX    = 88 // 正文起点
	bodyW    = 520
	nowY     = 300
)

func (a *app) view(c *ui.Context) {
	pal := colors(a.dark)
	c.SetTheme(pal.theme())

	ui.Box(c).Fill().Background(pal.paper).Draw(func(p *ui.Painter, r ui.Rect) {
		paintPaper(p, r, pal, a.sealText())
	}).Children(func() {
		ui.Column(c).Fill().Padding(320, 0, 0, 0).AlignItems(ui.Start).Children(func() {
			ui.Row(c).Children(func() {
				ui.Text(c, a.timeText()).Width(timeSlot).TextAlign(ui.End).
					Font("SF Mono").FontSize(11).TextColor(pal.muted)
				// 脊线占位：48 → 88，线画在 56。
				ui.Box(c).Width(bodyX - timeSlot)
				ui.Column(c).Width(bodyW).Gap(10).Children(func() {
					ui.Text(c, a.bodyText()).FontSize(16).LineHeight(1.7).TextColor(pal.ink)
					ui.Row(c).Gap(12).Children(func() {
						ui.Text(c, a.metaText()).Font("SF Mono").FontSize(11).TextColor(pal.muted)
					})
				})
			}).Gap(0).AlignItems(ui.Start)

			ui.Row(c).Padding(28, 0, 0, 0).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Width(timeSlot)
				ui.Box(c).Width(bodyX - timeSlot)
				ui.Row(c).Gap(12).AlignItems(ui.Start).Children(func() {
					ui.Column(c).Width(1).Height(44).Background(pal.border)
					ui.Column(c).Width(bodyW - 13).Children(func() {
						ui.Text(c, "时间是一条穿过纸面的刻度线。").
							Font("Songti SC").FontSize(15).LineHeight(1.7).TextColor(pal.ink)
						ui.Text(c, "—— 设计说明 §3.1").Padding(6, 0, 0, 0).
							FontSize(11).TextColor(pal.muted)
					})
				})
			})
		})
	})
}

func (a *app) sealText() string {
	if a.entry.When.IsZero() {
		return "--"
	}
	return fmt.Sprintf("%02d", a.entry.When.Day())
}

func (a *app) timeText() string {
	if a.entry.When.IsZero() {
		return "--:--"
	}
	return a.entry.When.Format("15:04")
}

func (a *app) bodyText() string {
	if a.entry.Body == "" {
		return "还没有记录。"
	}
	return a.entry.Body
}

func (a *app) metaText() string {
	if len(a.entry.Tags) == 0 {
		return ""
	}
	out := ""
	for i, t := range a.entry.Tags {
		if i > 0 {
			out += "  "
		}
		out += "#" + t
	}
	if a.entry.Attachments > 0 {
		out += fmt.Sprintf("   · %d 个附件", a.entry.Attachments)
	}
	return out
}

func paintPaper(p *ui.Painter, r ui.Rect, pal palette, sealText string) {
	// 历史：1px 灰；今天：2px 朱红。
	p.Fill(ui.Rect{X: spineX - 0.5, Y: 0, W: 1, H: nowY}, pal.border, 0)
	p.Fill(ui.Rect{X: spineX - 1, Y: nowY, W: 2, H: r.H - nowY}, pal.seal, 0)

	// 日期印章：44px 方块，压在脊线上；3px 内缩的 1px 骨白细框。
	seal := ui.Rect{X: 34, Y: 64, W: 44, H: 44}
	p.Fill(seal, pal.seal, 4)
	p.Stroke(ui.Rect{X: 37, Y: 67, W: 38, H: 38}, pal.paper, 3, 1)
	num := ui.Span{Text: sealText, Font: "New York", Size: 22, Color: pal.paper}
	if w, h := p.MeasureText(seal.W, num); w > 0 {
		p.RichText(seal.X+(seal.W-w)/2, seal.Y+(seal.H-h)/2, seal.W, num)
	} else {
		p.Text(seal.X+10, seal.Y+30, "23", 22, pal.paper)
	}

	// 现在：时间槽里的淡线 + 脊线上的 6px 点。
	p.Line(bodyX, nowY, bodyX+bodyW, nowY, 1, pal.sealFaint)
	p.Fill(ui.Rect{X: spineX - 3, Y: nowY - 3, W: 6, H: 6}, pal.seal, 3)
	now := ui.Span{Text: "现在", Font: "SF Mono", Size: 10, Color: pal.seal}
	if w, h := p.MeasureText(timeSlot, now); w > 0 {
		p.RichText(timeSlot-w-8, nowY-h-6, timeSlot, now)
	}
}
