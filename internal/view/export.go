package view

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
)

type exportState struct {
	parent   string
	done     int
	total    int
	cancel   func()
	canceled bool
}

// chooseExport 先选父目录，再开始导出。
func (s *State) chooseExport(c *ui.Context) {
	if s.Actions == nil || s.export != nil {
		return
	}
	t := s.text()
	s.Actions.PickFolder(t.chooseExportFolder, t.exportNote, func(path string, err error) {
		if err != nil || path == "" {
			return
		}
		s.startExport(c, path)
	})
}

func (s *State) startExport(c *ui.Context, parent string) {
	if s.Actions == nil || s.export != nil {
		return
	}
	st := &exportState{parent: parent}
	s.export = st
	st.cancel = s.Actions.Export(parent, func(done, total int) {
		if s.export != st {
			return
		}
		st.done = done
		st.total = total
		c.Invalidate()
	}, func(res app.ExportResult, err error) {
		if s.export != st {
			return
		}
		s.export = nil
		t := s.text()
		if err != nil {
			if st.canceled || errors.Is(err, context.Canceled) {
				c.Invalidate()
				return
			}
			s.showError(t.exportFailed, func() { s.errBar = nil; s.startExport(c, st.parent) })
			c.Invalidate()
			return
		}
		dir := res.Dir
		s.UnexportedDays = 0
		if s.OnExported != nil {
			s.OnExported(time.Now())
		}
		s.pendingToast = &toastRequest{
			id: "export-done", title: t.exportSuccess(res.Days, res.Entries),
			action: t.showInFinder, timeout: 6 * time.Second,
			onAction: func() {
				c.OpenURL((&url.URL{Scheme: "file", Path: dir}).String())
			},
		}
		c.Invalidate()
	})
	c.Invalidate()
}

func (s *State) cancelExport(c *ui.Context) {
	if s.export == nil || s.export.canceled {
		return
	}
	s.export.canceled = true
	if s.export.cancel != nil {
		s.export.cancel()
	}
	c.Invalidate()
}

// exportLayer 是导出中的模态进度层；取消后等后台清理完再关闭。
func (s *State) exportLayer(c *ui.Context, t text, pal Palette) {
	st := s.export
	if st == nil {
		return
	}
	open := true
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.Scrim)
		modalPanel(panel, pal).Width(360).Padding(20).Gap(12).
			Label(t.exporting).Children(func() {
			ui.Text(c, t.exporting).FontSize(15).FontWeight(600).TextColor(pal.Ink)
			if st.canceled {
				ui.Text(c, t.exportCanceling).FontSize(sizeMeta).TextColor(pal.Muted)
			}
			ratio := float32(0)
			if st.total > 0 {
				ratio = float32(st.done) / float32(st.total)
			}
			ui.Box(c).Width(320).Height(6).Draw(func(p *ui.Painter, box ui.Rect) {
				p.Fill(box, pal.SurfaceHover, 3)
				if ratio > 0 {
					p.Fill(ui.Rect{X: box.X, Y: box.Y, W: box.W * ratio, H: box.H}, pal.Accent, 3)
				}
			})
			ui.Row(c).Width(320).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%d / %d", st.done, st.total)).
					Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
				ui.Box(c).Grow(1)
				if !st.canceled {
					b := ui.ButtonBase(c).Height(controlButton).Padding(0, 12).Radius(radiusControl).Label(t.cancel)
					b = filledButtonHover(b, pal, true)
					b = paperFocus(b, pal)
					b.Children(func() {
						ui.Text(c, t.cancel).FontSize(sizeSmall).FontWeight(500).TextColor(pal.Ink)
					})
					if b.Clicked() {
						s.cancelExport(c)
					}
				}
			})
		})
	})
	if !open && !st.canceled {
		s.cancelExport(c)
	}
}
