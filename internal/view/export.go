package view

import (
	"context"
	"errors"
	"net/url"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
)

// chooseExport 先选父目录，再开始导出。
func (s *State) chooseExport() {
	if s.Actions == nil || s.sig().exportActive.Peek() {
		return
	}
	t := s.text()
	s.Actions.PickFolder(t.chooseExportFolder, t.exportNote, func(path string, err error) {
		if err != nil || path == "" {
			return
		}
		s.startExport(path)
	})
}

func (s *State) startExport(parent string) {
	c := ui.Current()
	sig := s.sig()
	if s.Actions == nil || sig.exportActive.Peek() {
		return
	}
	sig.exportParent = parent
	sig.exportDone.Set(0)
	sig.exportTotal.Set(0)
	sig.exportCanceled.Set(false)
	sig.exportCancelFn = nil
	sig.exportActive.Set(true)

	sig.exportCancelFn = s.Actions.Export(parent, func(done, total int) {
		if !sig.exportActive.Peek() || sig.exportParent != parent {
			return
		}
		sig.exportDone.Set(done)
		sig.exportTotal.Set(total)
	}, func(res app.ExportResult, err error) {
		if !sig.exportActive.Peek() || sig.exportParent != parent {
			return
		}
		canceled := sig.exportCanceled.Peek()
		sig.exportActive.Set(false)
		sig.exportCancelFn = nil
		t := s.text()
		if err != nil {
			if canceled || errors.Is(err, context.Canceled) {
				return
			}
			s.showError(t.exportFailed, func() {
				sig.errBar.Set(nil)
				s.startExport(parent)
			})
			return
		}
		dir := res.Dir
		s.SetUnexportedDays(0)
		if s.OnExported != nil {
			s.OnExported(time.Now())
		}
		addToast(c, ui.Toast{
			ID:      "export-done",
			Title:   t.exportSuccess(res.Days, res.Entries),
			Action:  t.showInFinder,
			Timeout: 6 * time.Second,
			OnAction: func() {
				if c != nil {
					c.OpenURL((&url.URL{Scheme: "file", Path: dir}).String())
				}
			},
		})
	})
}

func (s *State) cancelExport() {
	sig := s.sig()
	if !sig.exportActive.Peek() || sig.exportCanceled.Peek() {
		return
	}
	sig.exportCanceled.Set(true)
	if sig.exportCancelFn != nil {
		sig.exportCancelFn()
	}
}

// exportLayer 是导出中的模态进度层；取消后等后台清理完再关闭。
func (s *State) exportLayer(texts *ui.Memo[text]) {
	sig := s.sig()
	dialogOpen := ui.NewSignal(sig.exportActive.Peek())
	ui.Watch(sig.exportActive.Get, func(active, _ bool) {
		dialogOpen.Set(active)
	})
	ui.Watch(dialogOpen.Get, func(open, prev bool) {
		if prev && !open && sig.exportActive.Peek() {
			s.cancelExport()
			if sig.exportActive.Peek() {
				dialogOpen.Set(true)
			}
		}
	})

	ui.DialogBase(dialogOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(style.Background(colScrim))
		panel.Style(styleModalPanel, style.Width(372), style.Padding(20, 22), style.Gap(14)).
			Label(func() string { return texts.Get().exporting }).
			Children(func() {
				ui.Row().Style(style.Width(328), style.Align(style.Center), style.Gap(10)).Children(func() {
					ui.Box().Style(
						style.Width(30), style.Height(30), style.Radius(15),
						style.Background(style.Palette.Selection),
						style.NoShrink(true),
						style.Align(style.Center), style.Justify(style.Center),
					).Children(func() {
						ui.Icon(iconExport).Style(style.Width(14), style.Height(14), style.TextColor(style.Palette.Accent))
					})
					ui.Column().Style(style.Grow(1), style.Gap(2)).Children(func() {
						ui.Text(func() string { return texts.Get().exporting }).
							Style(style.FontSize(14.5), style.FontWeight(style.Semibold), style.TextColor(style.Palette.Text))
						ui.Show(sig.exportCanceled, func() {
							ui.Text(func() string { return texts.Get().exportCanceling }).
								Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
						}, func() {
							ui.Text(func() string { return texts.Get().exportNote }).
								Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).TruncateMiddle()
						})
					})
				})

				ui.Row().Style(
					style.Width(328), style.Height(6), style.Radius(3),
					style.Background(colSegTrack),
					style.Shadow(style.BoxShadow{Y: 1, Blur: 2, Color: colInsetTrack, Inset: true}),
					style.Overflow(style.Clip),
				).Children(func() {
					ui.Box().Style(
						style.Height(6),
						style.Radius(3),
						style.Background(style.Palette.Accent),
						style.Width(func() float32 {
							total := sig.exportTotal.Get()
							if total <= 0 {
								return 0
							}
							done := sig.exportDone.Get()
							if done <= 0 {
								return 0
							}
							if done >= total {
								return 328
							}
							return 328 * float32(done) / float32(total)
						}),
						ui.Animate(&ui.Transition{Width: true, Animation: hoverAnim}),
					)
				})

				ui.Row().Style(style.Width(328), style.Align(style.Center)).Children(func() {
					ui.Textf("%d / %d", sig.exportDone, sig.exportTotal).
						Style(styleMonoNum, style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
					ui.Box().Style(style.Grow(1))
					ui.Show(func() bool { return !sig.exportCanceled.Get() }, func() {
						ui.ButtonBase().
							Style(style.Height(controlButton), style.Padding(0, 12), style.Radius(radiusControl), styleFilledButtonHover).
							FocusRingOffset(-1).
							Label(func() string { return texts.Get().cancel }).
							OnClick(s.cancelExport).
							Children(func() {
								ui.Text(func() string { return texts.Get().cancel }).
									Style(style.FontSize(sizeSmall), style.FontWeight(style.Medium), style.TextColor(style.Palette.Text))
							})
					})
				})
			})
	})
}
