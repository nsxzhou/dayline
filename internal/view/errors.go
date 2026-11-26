package view

import "github.com/egoist/mygo/ui"

// errorBar 是主窗口底部的就地面板；操作失败时替代 Toast。
type errorBar struct {
	message string
	retry   func()
}

func (s *State) showError(message string, retry func()) {
	s.errBar = &errorBar{message: message, retry: retry}
}

// errorBarLayer 画在内容之上、对话框之下。
func (s *State) errorBarLayer(c *ui.Context, t text, pal Palette, g geometry) {
	e := s.errBar
	if e == nil || s.preview != nil || s.export != nil {
		return
	}
	width := g.contentW - 32
	if width < 280 {
		width = 280
	}
	ui.Overlay(c, func() {
		ui.Row(c).Absolute().Left(0).Right(0).Bottom(20).Justify(ui.Center).Children(func() {
			ui.Row(c).Width(width).Height(40).Padding(0, 10).Gap(10).
				Background(pal.Surface2).Border(1, pal.Danger).Radius(4).
				AlignItems(ui.Center).Children(func() {
				ui.Text(c, e.message).Grow(1).FontSize(12).LineHeight(1.4).
					TextColor(pal.Danger).Role(ui.RoleStatus)
				if e.retry != nil {
					b := ui.ButtonBase(c).Padding(0, 4).Label(t.retry)
					b.Children(func() {
						ui.Text(c, t.retry).FontSize(12).FontWeight(600).TextColor(pal.Ink)
					})
					if b.Clicked() {
						s.errBar = nil
						e.retry()
					}
				}
				x := ui.ButtonBase(c).Width(20).Height(20).Padding(0).Label(t.dismiss)
				x.Children(func() {
					ui.Text(c, "×").FontSize(13).TextColor(pal.Muted)
				})
				if x.Clicked() {
					s.errBar = nil
					c.Invalidate()
				}
			})
		})
	})
}
