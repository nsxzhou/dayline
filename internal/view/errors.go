package view

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// errorBar 是主窗口底部的就地面板；操作失败时替代 Toast。
type errorBar struct {
	message string
	retry   func()
}

func (s *State) showError(message string, retry func()) {
	s.sig().errBar.Set(&errorBar{message: message, retry: retry})
}

func addToast(c *ui.Context, t ui.Toast) {
	if cur := ui.Current(); cur != nil {
		cur.AddToast(t)
		return
	}
	if c != nil {
		c.Post(func() {
			c.AddToast(t)
		})
	}
}

// errorBarLayer 画在内容之上、对话框之下。
func (s *State) errorBarLayer(texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	ui.Show(func() bool {
		return sig.errBar.Get() != nil && !sig.previewOpen.Get() && !sig.exportActive.Get()
	}, func() {
		ui.Overlay(func() {
			ui.Row().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Bottom(20), style.Justify(style.Center)).Children(func() {
				ui.Row().Style(
					style.Width(func() float32 {
						w := g.Get().contentW - 32
						if w < 280 {
							return 280
						}
						return w
					}),
					style.MinHeight(40), style.Padding(8, 12), style.Gap(10),
					style.Background(colSurface2), style.BorderWidth(1), style.BorderColor(style.Palette.Danger),
					style.Radius(radiusCard), style.Align(style.Center),
					stylePopoverShadow,
				).Children(func() {
					ui.Text(func() string {
						if e := sig.errBar.Get(); e != nil {
							return e.message
						}
						return ""
					}).Style(style.Grow(1), style.FontSize(sizeSmall), style.LineHeight(1.4), style.TextColor(style.Palette.Danger)).Role(ui.RoleStatus)

					ui.Show(func() bool {
						e := sig.errBar.Get()
						return e != nil && e.retry != nil
					}, func() {
						ui.ButtonBase().
							Style(style.Height(controlHit), style.Padding(0, 8), style.Radius(radiusSmall), stylePaperHover).
							Label(func() string { return texts.Get().retry }).
							OnClick(func() {
								e := sig.errBar.Peek()
								sig.errBar.Set(nil)
								if e != nil && e.retry != nil {
									e.retry()
								}
							}).
							Children(func() {
								ui.Text(func() string { return texts.Get().retry }).
									Style(style.FontSize(sizeSmall), style.FontWeight(600), style.TextColor(style.Palette.Text))
							})
					})

					iconButtonSized(
						iconClose,
						func() string { return texts.Get().dismiss },
						func() string { return texts.Get().dismiss },
						controlHit, 12,
					).OnClick(func() {
						sig.errBar.Set(nil)
					})
				})
			})
		})
	})
}
