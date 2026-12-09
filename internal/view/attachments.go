package view

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
)

// ImageResult 是缩略图回到主线程后的结果。
type ImageResult struct {
	Bitmap  *ui.Bitmap
	Missing bool
	Failed  bool
}

// 缩略图的两档：托盘/网格用小的，预览层用大的。
const (
	trayEdge    = 128
	inlineEdge  = 1024
	previewEdge = 2048
)

// attachmentDraft 是还没有归属 Entry 的附件：先占位，落盘完成后换成 Staged。
type attachmentDraft struct {
	path   string // 暂存中的源路径；已暂存后为空
	name   string
	staged *app.Staged
}

type previewState struct {
	atts  []model.Attachment
	index int
}

// fetchSignal 统一处理「可在构建期同步完成，也可异步回到 UI 线程」的缓存信号；
// 同步完成时把初值放进 ui.NewSignal，避免在视图构建阶段写入信号。
func fetchSignal[T comparable](cache map[string]*ui.Signal[T], key string, fetch func(done func(T))) *ui.Signal[T] {
	if sig, ok := cache[key]; ok {
		return sig
	}
	var mu sync.Mutex
	var syncVal *T
	var sig *ui.Signal[T]
	ready := false
	c := ui.Current()
	fetch(func(v T) {
		mu.Lock()
		if !ready {
			cp := v
			syncVal = &cp
			mu.Unlock()
			return
		}
		target := sig
		mu.Unlock()
		if cur := ui.Current(); cur != nil {
			target.Set(v)
		} else if c != nil {
			c.Post(func() { target.Set(v) })
		} else {
			target.Set(v)
		}
	})
	mu.Lock()
	var init T
	if syncVal != nil {
		init = *syncVal
	}
	sig = ui.NewSignal(init)
	cache[key] = sig
	ready = true
	mu.Unlock()
	return sig
}

// imageForSig 取一张图的响应信号，必要时向用例层请求缩略图。
func (s *State) imageForSig(att model.Attachment, maxEdge int) *ui.Signal[ImageResult] {
	key := fmt.Sprintf("%s:%d", att.ID, maxEdge)
	cache := s.sig().images
	return fetchSignal(cache, key, func(done func(ImageResult)) {
		if s.Actions == nil {
			done(ImageResult{Failed: true})
			return
		}
		s.Actions.Thumb(att, maxEdge, done)
	})
}

func stagedAttachment(st app.Staged) model.Attachment {
	return model.Attachment{
		ID:           st.ID,
		Kind:         st.Kind,
		RelPath:      st.RelPath,
		OriginalName: st.OriginalName,
		MIME:         st.MIME,
		SizeBytes:    st.SizeBytes,
		CreatedAt:    st.StagedAt,
	}
}

func stagedAttachments(list []attachmentDraft) []app.Staged {
	out := make([]app.Staged, 0, len(list))
	for _, d := range list {
		if d.staged != nil {
			out = append(out, *d.staged)
		}
	}
	return out
}

func pendingStaged(list []attachmentDraft) int {
	n := 0
	for _, d := range list {
		if d.staged != nil {
			n++
		}
	}
	return n
}

func pendingStaging(list []attachmentDraft) bool {
	for _, d := range list {
		if d.staged == nil {
			return true
		}
	}
	return false
}

// addPendingFiles 先把选中的文件放进托盘占位，再在后台落盘。
func (s *State) addPendingFiles(files []string, target *ui.Signal[[]attachmentDraft]) {
	if s.Actions == nil || len(files) == 0 {
		return
	}
	paths := append([]string(nil), files...)
	cur := target.Peek()
	next := make([]attachmentDraft, len(cur)+len(paths))
	copy(next, cur)
	for i, p := range paths {
		next[len(cur)+i] = attachmentDraft{path: p, name: filepath.Base(p)}
	}
	target.Set(next)

	s.Actions.Stage(paths, func(list []app.Staged, err error) {
		after := dropPendingPaths(target.Peek(), paths)
		if err != nil {
			target.Set(after)
			s.showError(s.text().attachFailed, nil)
			return
		}
		for i := range list {
			st := list[i]
			after = append(after, attachmentDraft{staged: &st})
		}
		target.Set(after)
	})
}

// dropPendingPaths 去掉仍处于暂存中的这一批占位；已完成的保留（返回新切片）。
func dropPendingPaths(list []attachmentDraft, paths []string) []attachmentDraft {
	want := make(map[string]int, len(paths))
	for _, p := range paths {
		want[p]++
	}
	out := make([]attachmentDraft, 0, len(list))
	for _, d := range list {
		if d.staged == nil && want[d.path] > 0 {
			want[d.path]--
			continue
		}
		out = append(out, d)
	}
	return out
}

// removePendingDraft 按「暂存中的源路径」或「已暂存的附件 id」移除一项（返回新切片）。
func removePendingDraft(list []attachmentDraft, key string) []attachmentDraft {
	out := make([]attachmentDraft, 0, len(list))
	for _, d := range list {
		k := d.path
		if d.staged != nil {
			k = d.staged.ID
		}
		if k == key {
			continue
		}
		out = append(out, d)
	}
	return out
}

func pendingKey(d attachmentDraft) string {
	if d.staged != nil {
		return d.staged.ID
	}
	return d.path
}

func (s *State) editAttachmentCount() int {
	sig := s.sig()
	if sig.editingID.Peek() == "" {
		return 0
	}
	n := pendingStaged(sig.editPending.Peek())
	for _, a := range sig.editExisting {
		if !sig.editRemoved[a.ID] {
			n++
		}
	}
	return n
}

type trayItem struct {
	name    string
	kind    model.Kind
	att     *model.Attachment
	staging bool
	remove  func()
}

// composerTray 画速记行尚未提交的附件。
func (s *State) composerTray(texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	ui.Dynamic(func() {
		pending := sig.composerPending.Get()
		if len(pending) == 0 {
			return
		}
		items := make([]trayItem, 0, len(pending))
		for i := range pending {
			d := pending[i]
			key := pendingKey(d)
			remove := func() {
				sig.composerPending.Set(removePendingDraft(sig.composerPending.Peek(), key))
			}
			if d.staged == nil {
				items = append(items, trayItem{name: d.name, staging: true, remove: remove})
				continue
			}
			att := stagedAttachment(*d.staged)
			items = append(items, trayItem{
				name: d.staged.OriginalName, kind: d.staged.Kind, att: &att, remove: remove,
			})
		}
		trayW := func() float32 {
			curG := g.Get()
			if curG.panel {
				return curG.bandW() - 24
			}
			return curG.bandW() - 36
		}
		s.tray(texts, trayW, items)
	})
}

// editTray 画编辑器里的已有附件与新增附件；移除只删引用，不删文件。
func (s *State) editTray(texts *ui.Memo[text], g *ui.Memo[geometry]) {
	sig := s.sig()
	ui.Dynamic(func() {
		if sig.editingID.Get() == "" {
			return
		}
		_ = sig.editRemovedVer.Get()
		pending := sig.editPending.Get()
		items := make([]trayItem, 0, len(sig.editExisting)+len(pending))
		for _, a := range sig.editExisting {
			if sig.editRemoved[a.ID] {
				continue
			}
			att := a
			id := a.ID
			items = append(items, trayItem{
				name: a.OriginalName, kind: a.Kind, att: &att,
				remove: func() {
					sig.editRemoved[id] = true
					sig.editRemovedVer.Update(func(v int) int { return v + 1 })
				},
			})
		}
		for i := range pending {
			d := pending[i]
			key := pendingKey(d)
			remove := func() {
				sig.editPending.Set(removePendingDraft(sig.editPending.Peek(), key))
			}
			if d.staged == nil {
				items = append(items, trayItem{name: d.name, staging: true, remove: remove})
				continue
			}
			att := stagedAttachment(*d.staged)
			items = append(items, trayItem{
				name: d.staged.OriginalName, kind: d.staged.Kind, att: &att, remove: remove,
			})
		}
		s.tray(texts, func() float32 { return g.Get().bodyW - 26 }, items)
	})
}

func (s *State) pickFiles(apply func([]string)) {
	if s.Actions == nil {
		return
	}
	s.Actions.PickFiles(func(paths []string) {
		if len(paths) > 0 {
			apply(paths)
		}
	})
}

// attachButton 是操作行里的回形针。
func (s *State) attachButton(label func() string, onPick func()) {
	iconButtonSized(iconPaperclip, label, label, controlIcon, 16).OnClick(onPick)
}

// drawDropHint 在写作带/编辑器上盖一条「松开以添加附件」。
func (s *State) drawDropHint(p *ui.Painter, box ui.Rect, drag bool, t text, fromX float32) {
	if !drag {
		return
	}
	layout := p.ShapeText(t.dropToAdd, style.Of(style.FontSize(12)), box.W)
	if layout.Width <= 0 {
		return
	}
	start := box.X + fromX
	x := start + (box.W-fromX-layout.Width)/2
	p.Text(layout, x, box.Y+(box.H-layout.Height)/2, style.Palette.TextMuted)
}

// tray 是写作行与编辑器的附件托盘。
func (s *State) tray[W style.NumberValue](texts *ui.Memo[text], width W, items []trayItem) {
	if len(items) == 0 {
		return
	}
	ui.Row().Style(style.Width(width), style.Wrap(true), style.GapX(8), style.GapY(6), style.Align(style.Start)).Children(func() {
		for i := range items {
			it := items[i]
			ui.Row().Style(style.Align(style.Start), style.Gap(2)).Children(func() {
				s.trayCell(texts, it)
				if it.staging {
					return
				}
				iconButtonSized(
					iconClose,
					func() string { return texts.Get().removeAttachment(it.name) },
					func() string { return texts.Get().removeAttachment(it.name) },
					20, 12,
				).OnClick(it.remove)
			})
		}
	})
}

func (s *State) trayCell(texts *ui.Memo[text], it trayItem) {
	box := ui.Box().Style(
		style.Width(48), style.Height(48), style.Radius(radiusControl),
		style.Background(style.Palette.Surface),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border),
		style.Overflow(style.Clip),
	)
	box.Children(func() {
		switch {
		case it.staging:
			ui.Column().Style(style.Width(48), style.Height(48), style.Align(style.Center), style.Justify(style.Center), style.Gap(2)).Children(func() {
				ui.Text("…").Style(style.FontSize(sizeSmall), style.TextColor(style.Palette.TextMuted))
				ui.Text(extLabel(it.name)).Style(style.Font(fontMono), style.FontSize(8), style.TextColor(style.Palette.TextMuted))
			})
		case it.kind == model.KindImage && it.att != nil:
			imgSig := s.imageForSig(*it.att, trayEdge)
			ui.Dynamic(func() {
				st := imgSig.Get()
				switch {
				case st.Bitmap != nil:
					ui.Image(st.Bitmap).Fit(ui.Cover).Style(style.Width(48), style.Height(48), style.AspectRatio(1))
				case st.Missing:
					ui.Column().Style(style.Width(48), style.Height(48), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text(func() string { return texts.Get().fileMissing }).Style(style.FontSize(9), style.TextColor(style.Palette.TextMuted))
					})
				case st.Failed:
					ui.Column().Style(style.Width(48), style.Height(48), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text(func() string { return texts.Get().imageFailed }).Style(style.FontSize(9), style.TextColor(style.Palette.TextMuted))
					})
				default:
					ui.Column().Style(style.Width(48), style.Height(48), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						ui.Text("…").Style(style.FontSize(sizeSmall), style.TextColor(style.Palette.TextMuted))
					})
				}
			})
		default:
			ui.Column().Style(style.Width(48), style.Height(48), style.Align(style.Center), style.Justify(style.Center), style.Gap(2)).Children(func() {
				fileGlyph()
				ui.Text(extLabel(it.name)).Style(style.Font(fontMono), style.FontSize(8), style.TextColor(style.Palette.TextMuted))
			})
		}
	})
}

// entryAttachments 画正文下方的图片与文件行。
func (s *State) entryAttachments(ev app.EntryView, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	var imgs, files []model.Attachment
	for _, a := range ev.Attachments {
		if a.IsImage() {
			imgs = append(imgs, a)
		} else {
			files = append(files, a)
		}
	}
	if len(imgs) > 0 {
		s.imageGrid(imgs, texts, g)
	}
	for _, a := range files {
		s.fileRow(a, texts, g)
	}
}

func (s *State) imageGrid(imgs []model.Attachment, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	if len(imgs) == 1 {
		s.singleImage(imgs, texts, g)
		return
	}
	shown := len(imgs)
	if shown > 4 {
		shown = 4
	}
	ui.Row().Style(style.Width(func() float32 { return g.Get().bodyW }), style.Wrap(true), style.Gap(8)).Children(func() {
		for i := 0; i < shown; i++ {
			i := i
			att := imgs[i]
			imgSig := s.imageForSig(att, inlineEdge)
			cellW := func() float32 { return (g.Get().bodyW - 8) / 2 }
			cellH := func() float32 {
				if g.Get().preview {
					return 108
				}
				return 200
			}
			renderCell := func() {
				ui.Dynamic(func() {
					t := texts.Get()
					st := imgSig.Get()
					cw, ch := cellW(), cellH()
					if st.Missing || st.Failed {
						msg := t.fileMissing
						if st.Failed {
							msg = t.imageFailed
						}
						s.imagePlaceholder(msg, cw, ch)
						return
					}
					if st.Bitmap != nil {
						ui.Image(st.Bitmap).Fit(ui.Cover).Style(style.Width(cw), style.Height(ch), style.AspectRatio(cw/ch))
					} else {
						s.imagePlaceholder(t.loading, cw, ch)
					}
					if i == 3 && len(imgs) > 4 {
						ui.Column().Style(
							style.Position(style.Absolute),
							style.Width(cw), style.Height(ch),
							style.Background(colScrim),
							style.Align(style.Center), style.Justify(style.Center),
						).Children(func() {
							ui.Textf("+%d", len(imgs)-3).Style(style.FontSize(20), style.FontWeight(600), style.TextColor(style.Palette.AccentText))
						})
					}
				})
			}

			if g.Peek().preview {
				ui.Box().Style(
					style.Width(cellW), style.Height(cellH), style.Radius(radiusControl),
					style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip),
				).Children(renderCell)
				continue
			}

			ui.ButtonBase().
				Style(
					style.Width(cellW), style.Height(cellH), style.Radius(radiusControl),
					style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip),
					style.Cursor(style.CursorPointer),
					style.Hover(style.BorderColor(style.Palette.BorderStrong)),
					ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
				).
				Label(func() string { return texts.Get().previewImage(att.OriginalName) }).
				OnClick(func() { s.openPreview(imgs, i) }).
				Children(renderCell)
		}
	})
}

func (s *State) singleImage(imgs []model.Attachment, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	att := imgs[0]
	imgSig := s.imageForSig(att, inlineEdge)
	isPreview := g.Peek().preview

	ui.Dynamic(func() {
		t := texts.Get()
		curG := g.Get()
		st := imgSig.Get()
		placeholderH := float32(120)
		loadingH := float32(160)
		maxH := float32(320)
		if curG.preview {
			placeholderH = 84
			loadingH = 110
			maxH = 160
		}
		switch {
		case st.Missing:
			s.imagePlaceholder(t.fileMissing, curG.bodyW, placeholderH)
			return
		case st.Failed:
			s.imagePlaceholder(t.imageFailed, curG.bodyW, placeholderH)
			return
		case st.Bitmap == nil:
			s.imagePlaceholder(t.loading, curG.bodyW, loadingH)
			return
		}
		nw, nh := ui.ImageSize(st.Bitmap)
		w, h := fitImage(nw, nh, curG.bodyW, maxH)
		if w <= 0 || h <= 0 {
			s.imagePlaceholder(t.imageFailed, curG.bodyW, placeholderH)
			return
		}
		if isPreview {
			ui.Box().Style(
				style.Width(w), style.Height(h), style.Radius(radiusControl),
				style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip),
			).Children(func() {
				ui.Image(st.Bitmap).Fit(ui.Contain).Style(style.Width(w), style.Height(h))
			})
			return
		}
		ui.ButtonBase().
			Style(
				style.Width(w), style.Height(h), style.Radius(radiusControl),
				style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip),
				style.Cursor(style.CursorPointer),
				style.Hover(style.BorderColor(style.Palette.BorderStrong)),
				ui.Animate(&ui.Transition{Colors: true, Animation: hoverAnim}),
			).
			Label(t.previewImage(att.OriginalName)).
			OnClick(func() { s.openPreview(imgs, 0) }).
			Children(func() {
				ui.Image(st.Bitmap).Fit(ui.Contain).Style(style.Width(w), style.Height(h))
			})
	})
}

func (s *State) imagePlaceholder(msg string, w, h float32) {
	ui.Row().Style(
		style.Width(w), style.Height(h), style.Radius(radiusControl),
		style.Background(colLightChipBg),
		style.Align(style.Center), style.Justify(style.Center),
	).Children(func() {
		ui.Text(msg).Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
	})
}

func fitImage(w, h, maxW, maxH float32) (float32, float32) {
	if w <= 0 || h <= 0 {
		return 0, 0
	}
	if w > maxW {
		h = h * maxW / w
		w = maxW
	}
	if h > maxH {
		w = w * maxH / h
		h = maxH
	}
	return w, h
}

func (s *State) fileRow(att model.Attachment, texts *ui.Memo[text], g *ui.Memo[geometry]) {
	missingSig := s.probeMissingSig(att)
	isPreview := g.Peek().preview
	rowH := float32(40)
	if isPreview {
		rowH = 36
	}
	bodyW := func() float32 { return g.Get().bodyW }

	ui.Show(missingSig, func() {
		ui.Row().Style(
			style.Width(bodyW), style.Height(rowH), style.Padding(0, 12), style.Gap(8),
			style.Radius(radiusControl), style.Background(colLightChipBg),
			style.Align(style.Center),
		).Children(func() {
			fileGlyph()
			ui.Text(att.OriginalName).Style(style.Grow(1), style.FontSize(13), style.TextColor(style.Palette.TextMuted), style.SingleLine(true)).TruncateMiddle()
			ui.Text(func() string { return texts.Get().fileMissing }).Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
		})
	}, func() {
		if isPreview {
			ui.Row().Style(
				style.Width(bodyW), style.Height(rowH), style.Padding(0, 10), style.Gap(8),
				style.Radius(radiusControl), style.Background(colLightChipBg),
				style.Align(style.Center),
			).Children(func() {
				fileGlyph()
				ui.Text(att.OriginalName).Style(style.Grow(1), style.FontSize(12.5), style.TextColor(style.Palette.Text), style.SingleLine(true)).TruncateMiddle()
				ui.Text(sizeLabel(att.SizeBytes)).Style(styleMonoNum, style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
			})
			return
		}
		ui.ButtonBase().
			Style(style.Width(bodyW), style.Height(rowH), style.Padding(0, 12), style.Gap(8), style.Radius(radiusControl), style.Align(style.Center), styleFilledButtonHover).
			FocusRingOffset(-1).
			Label(func() string { return texts.Get().openFile(att.OriginalName) }).
			OnClick(func() { s.openAttachment(att) }).
			Children(func() {
				fileGlyph()
				ui.Text(att.OriginalName).Style(style.Grow(1), style.FontSize(13), style.TextColor(style.Palette.Text), style.SingleLine(true)).TruncateMiddle()
				ui.Text(sizeLabel(att.SizeBytes)).Style(styleMonoNum, style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
			})
	})
}

// probeMissingSig 异步检查文件行对应的文件是否还在；结果回来前按存在处理。
func (s *State) probeMissingSig(att model.Attachment) *ui.Signal[bool] {
	cache := s.sig().missingFiles
	return fetchSignal(cache, att.ID, func(done func(bool)) {
		if s.Actions == nil {
			return
		}
		s.Actions.Exists(att, done)
	})
}

func (s *State) openAttachment(att model.Attachment) {
	c := ui.Current()
	if s.Actions == nil {
		return
	}
	path, err := s.Actions.AttachmentPath(att)
	if err != nil {
		s.showError(s.text().openFailed, nil)
		return
	}
	if c != nil {
		c.OpenURL((&url.URL{Scheme: "file", Path: path}).String())
	}
}

func fileGlyph() {
	ui.Box().Style(style.Width(14), style.Height(18)).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Border(r, style.Palette.TextMuted, 1, 2)
		for i := 0; i < 3; i++ {
			y := r.Y + 5 + float32(i)*3
			p.Fill(ui.Rect{X: r.X + 4, Y: y, W: 6, H: 1}, style.Palette.TextMuted, 0)
		}
	})
}

func extLabel(name string) string {
	ext := strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	if ext == "" {
		return "·"
	}
	if len(ext) > 4 {
		ext = ext[:4]
	}
	return strings.ToUpper(ext)
}

func sizeLabel(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.0f KB", float64(n)/1024)
	case n < 1024*1024*1024:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
	return fmt.Sprintf("%.1f GB", float64(n)/(1024*1024*1024))
}

func (s *State) openPreview(atts []model.Attachment, index int) {
	if len(atts) == 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= len(atts) {
		index = len(atts) - 1
	}
	sig := s.sig()
	sig.previewAtts.Set(append([]model.Attachment(nil), atts...))
	sig.previewIndex.Set(index)
	sig.previewOpen.Set(true)
}

// previewLayer 是窗口内的沉浸式灯箱：深邃背板、大画幅图片、悬浮页码与图标翻页胶囊。
func (s *State) previewLayer(texts *ui.Memo[text]) {
	c := ui.Current()
	sig := s.sig()

	ui.DialogBase(sig.previewOpen, func(backdrop, panel ui.Element) {
		ui.Shortcut(0, ui.KeyLeft, func() {
			if sig.previewIndex.Peek() > 0 {
				sig.previewIndex.Update(func(i int) int { return i - 1 })
			}
		})
		ui.Shortcut(0, ui.KeyRight, func() {
			if sig.previewIndex.Peek() < len(sig.previewAtts.Peek())-1 {
				sig.previewIndex.Update(func(i int) int { return i + 1 })
			}
		})

		type previewDims struct {
			maxW, innerW, imageH float32
		}
		dims := ui.NewMemo(func() previewDims {
			sz := c.Size().Get()
			w, h := sz.Width, sz.Height
			if w <= 0 {
				w = 760
			}
			if h <= 0 {
				h = 820
			}
			maxW := w - 48
			if maxW > 980 {
				maxW = 980
			}
			if maxW < 320 {
				maxW = 320
			}
			return previewDims{
				maxW:   maxW,
				innerW: maxW - 32,
				imageH: max(float32(220), h-190),
			}
		})
		maxWFn := func() float32 { return dims.Get().maxW }
		innerWFn := func() float32 { return dims.Get().innerW }

		backdrop.Style(style.Background(colScrimStrong))
		panel.Style(styleModalPanel, style.Width(maxWFn), style.Padding(16), style.Gap(12)).
			Label(func() string { return texts.Get().imagePreview }).
			Children(func() {
				ui.Row().Style(style.Width(innerWFn), style.Align(style.Center), style.Gap(8)).Children(func() {
					ui.Text(func() string {
						atts := sig.previewAtts.Get()
						idx := sig.previewIndex.Get()
						if idx < 0 || idx >= len(atts) {
							return ""
						}
						return atts[idx].OriginalName
					}).Style(style.Grow(1), style.FontSize(sizeSmall), style.FontWeight(style.Medium), style.TextColor(style.Palette.Text), style.SingleLine(true)).TruncateMiddle()

					ui.Box().Style(style.Padding(2, 8), style.Radius(radiusPill), style.Background(colLightChipBg)).Children(func() {
						ui.Text(func() string {
							return fmt.Sprintf("%d / %d", sig.previewIndex.Get()+1, len(sig.previewAtts.Get()))
						}).Style(styleMonoNum, style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
					})

					iconButtonSized(
						iconClose,
						func() string { return texts.Get().closePreview },
						func() string { return texts.Get().closePreview },
						controlIcon, 13,
					).OnClick(func() {
						sig.previewOpen.Set(false)
					})
				})

				ui.Dynamic(func() {
					t := texts.Get()
					atts := sig.previewAtts.Get()
					idx := sig.previewIndex.Get()
					if idx < 0 || idx >= len(atts) {
						return
					}
					d := dims.Get()
					att := atts[idx]
					imgSig := s.imageForSig(att, previewEdge)
					st := imgSig.Get()
					areaH := float32(260)
					var dw, dh float32
					if st.Bitmap != nil {
						nw, nh := ui.ImageSize(st.Bitmap)
						dw, dh = fitImage(nw, nh, d.innerW, d.imageH)
						areaH = dh
					}
					ui.Column().Style(
						style.Width(d.innerW), style.Height(areaH),
						style.Align(style.Center), style.Justify(style.Center),
						style.Radius(radiusControl), style.Overflow(style.Clip),
					).Children(func() {
						switch {
						case st.Bitmap != nil:
							ui.Image(st.Bitmap).Fit(ui.Contain).Style(style.Width(dw), style.Height(dh))
						case st.Missing:
							emptyStateBlock(d.innerW, iconAlert, func() string { return t.fileMissing }, nil, nil)
						case st.Failed:
							emptyStateBlock(d.innerW, iconAlert, func() string { return t.imageFailed }, nil, nil)
						default:
							ui.Row().Style(style.Align(style.Center), style.Gap(8)).Children(func() {
								ui.Spinner().Style(style.Width(14), style.Height(14)).Label(t.loading)
								ui.Text(t.loading).Style(style.FontSize(sizeSmall), style.TextColor(style.Palette.TextMuted))
							})
						}
					})
				})

				ui.Row().Style(style.Width(innerWFn), style.Justify(style.Center), style.Align(style.Center), style.Gap(10)).Children(func() {
					prevDisabled := func() bool { return sig.previewIndex.Get() <= 0 }
					nextDisabled := func() bool { return sig.previewIndex.Get() >= len(sig.previewAtts.Get())-1 }

					ui.ButtonBase().
						Style(
							style.Height(controlButton), style.Padding(0, 12, 0, 10), style.Radius(radiusControl),
							style.When(func() bool { return !prevDisabled() }, styleFilledButtonHover),
							style.When(prevDisabled, style.Background(colLightChipBg)),
						).
						FocusRingOffset(-1).
						Label(func() string { return texts.Get().prevImage }).
						Disabled(prevDisabled).
						OnClick(func() {
							if sig.previewIndex.Peek() > 0 {
								sig.previewIndex.Update(func(i int) int { return i - 1 })
							}
						}).
						Children(func() {
							ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
								ui.Icon(iconChevronL).Style(style.Width(13), style.Height(13), style.TextColor(func() style.Color {
									if prevDisabled() {
										return colDisabledArrow2
									}
									return style.Palette.Text
								}))
								ui.Text(func() string { return texts.Get().prevImage }).
									Style(
										style.FontSize(sizeSmall), style.FontWeight(style.Medium),
										style.TextColor(func() style.Color {
											if prevDisabled() {
												return colDisabledArrow2
											}
											return style.Palette.Text
										}),
									)
							})
						})

					ui.ButtonBase().
						Style(
							style.Height(controlButton), style.Padding(0, 10, 0, 12), style.Radius(radiusControl),
							style.When(func() bool { return !nextDisabled() }, styleFilledButtonHover),
							style.When(nextDisabled, style.Background(colLightChipBg)),
						).
						FocusRingOffset(-1).
						Label(func() string { return texts.Get().nextImage }).
						Disabled(nextDisabled).
						OnClick(func() {
							if sig.previewIndex.Peek() < len(sig.previewAtts.Peek())-1 {
								sig.previewIndex.Update(func(i int) int { return i + 1 })
							}
						}).
						Children(func() {
							ui.Row().Style(style.Align(style.Center), style.Gap(4)).Children(func() {
								ui.Text(func() string { return texts.Get().nextImage }).
									Style(
										style.FontSize(sizeSmall), style.FontWeight(style.Medium),
										style.TextColor(func() style.Color {
											if nextDisabled() {
												return colDisabledArrow2
											}
											return style.Palette.Text
										}),
									)
								ui.Icon(iconChevronR).Style(style.Width(13), style.Height(13), style.TextColor(func() style.Color {
									if nextDisabled() {
										return colDisabledArrow2
									}
									return style.Palette.Text
								}))
							})
						})
				})
			})
	})
}
