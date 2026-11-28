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
			bar := ui.Row(c).Width(width).MinHeight(40).Padding(8, 12).Gap(10).
				Background(pal.Surface2).Border(1, pal.Danger).Radius(radiusCard).
				AlignItems(ui.Center)
			popoverShadow(bar, pal).Children(func() {
				ui.Text(c, e.message).Grow(1).FontSize(sizeSmall).LineHeight(1.4).
					TextColor(pal.Danger).Role(ui.RoleStatus)
				if e.retry != nil {
					b := ui.ButtonBase(c).Height(controlHit).Padding(0, 8).Radius(radiusSmall).Label(t.retry)
					b = paperHover(b, pal, true)
					b.Children(func() {
						ui.Text(c, t.retry).FontSize(sizeSmall).FontWeight(600).TextColor(pal.Ink)
					})
					if b.Clicked() {
						s.errBar = nil
						e.retry()
					}
				}
				x := iconButtonSized(c, pal, iconClose, t.dismiss, t.dismiss, controlHit, 12)
				if x.Clicked() {
					s.errBar = nil
					c.Invalidate()
				}
			})
		})
	})
}
