package view

import (
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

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

type imageState struct {
	bitmap  *ui.Bitmap
	missing bool
	failed  bool
	touched int64
}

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

// imageFor 取一张图的缓存位图，必要时向用例层请求。
//
// 解码与缩放都在后台完成；这里只等结果并重绘。缓存按「附件 + 边长」
// 区分，同一张图在托盘和正文里各用各的尺寸。
func (s *State) imageFor(c *ui.Context, att model.Attachment, maxEdge int) *imageState {
	if s.images == nil {
		s.images = make(map[string]*imageState)
	}
	key := att.ID + ":" + strconv.Itoa(maxEdge)
	st := s.images[key]
	if st == nil {
		st = &imageState{}
		s.images[key] = st
		if s.Actions != nil {
			s.Actions.Thumb(att, maxEdge, func(r ImageResult) {
				st.bitmap = r.Bitmap
				st.missing = r.Missing
				st.failed = r.Failed
				c.Invalidate()
			})
		} else {
			st.failed = true
		}
	}
	s.imageTick++
	st.touched = s.imageTick
	return st
}

// trimImages 释放长时间没被画到的位图。位图仍可从缓存数据恢复，
// 磁盘上的缩略图也还在；这里只是不把整库照片都常驻内存。
func (s *State) trimImages() {
	const keep = 48
	if len(s.images) <= keep*2 {
		return
	}
	type entry struct {
		key string
		at  int64
	}
	all := make([]entry, 0, len(s.images))
	for k, st := range s.images {
		all = append(all, entry{k, st.touched})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].at < all[j].at })
	for i := 0; i < len(all)-keep; i++ {
		st := s.images[all[i].key]
		// 最近两帧还画到的不要动，避免下一帧又请求一遍。
		if st == nil || st.touched >= s.imageTick-2 {
			continue
		}
		if st.bitmap != nil {
			st.bitmap.ReleasePixels()
		}
		delete(s.images, all[i].key)
	}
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

func (s *State) pendingStaging(list []attachmentDraft) bool {
	for _, d := range list {
		if d.staged == nil {
			return true
		}
	}
	return false
}

// addPendingFiles 先把选中的文件放进托盘占位，再在后台落盘。
func (s *State) addPendingFiles(c *ui.Context, files []string, target *[]attachmentDraft) {
	if s.Actions == nil || len(files) == 0 {
		return
	}
	paths := append([]string(nil), files...)
	for _, p := range paths {
		*target = append(*target, attachmentDraft{path: p, name: filepath.Base(p)})
	}
	c.Invalidate()
	s.Actions.Stage(paths, func(list []app.Staged, err error) {
		// 占位可能已经被用户移除；只清掉这一批还在的。
		*target = dropPendingPaths(*target, paths)
		if err != nil {
			s.showError(s.text().attachFailed, nil)
			c.Invalidate()
			return
		}
		for i := range list {
			st := list[i]
			*target = append(*target, attachmentDraft{staged: &st})
		}
		c.Invalidate()
	})
}

// dropPendingPaths 去掉仍处于暂存中的这一批占位；已完成的保留。
func dropPendingPaths(list []attachmentDraft, paths []string) []attachmentDraft {
	want := make(map[string]int, len(paths))
	for _, p := range paths {
		want[p]++
	}
	out := list[:0]
	for _, d := range list {
		if d.staged == nil && want[d.path] > 0 {
			want[d.path]--
			continue
		}
		out = append(out, d)
	}
	return out
}

// removePendingDraft 按「暂存中的源路径」或「已暂存的附件 id」移除一项。
func removePendingDraft(list []attachmentDraft, key string) []attachmentDraft {
	out := list[:0]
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

func editAttachmentCount(e *editState) int {
	if e == nil {
		return 0
	}
	n := pendingStaged(e.pending)
	for _, a := range e.existing {
		if !e.removed[a.ID] {
			n++
		}
	}
	return n
}

// composerTray 画速记行尚未提交的附件。
func (s *State) composerTray(c *ui.Context, t text, pal Palette, g geometry) {
	if len(s.composer.pending) == 0 {
		return
	}
	items := make([]trayItem, 0, len(s.composer.pending))
	for i := range s.composer.pending {
		d := s.composer.pending[i]
		key := pendingKey(d)
		remove := func() { s.composer.pending = removePendingDraft(s.composer.pending, key) }
		if d.staged == nil {
			items = append(items, trayItem{name: d.name, staging: true, remove: remove})
			continue
		}
		att := stagedAttachment(*d.staged)
		items = append(items, trayItem{
			name: d.staged.OriginalName, kind: d.staged.Kind, att: &att, remove: remove,
		})
	}
	s.tray(c, t, pal, g.bodyW, items)
}

// editTray 画编辑器里的已有附件与新增附件；移除只删引用，不删文件。
func (s *State) editTray(c *ui.Context, t text, pal Palette, g geometry) {
	e := s.edit
	if e == nil {
		return
	}
	items := make([]trayItem, 0, len(e.existing)+len(e.pending))
	for _, a := range e.existing {
		if e.removed[a.ID] {
			continue
		}
		att := a
		id := a.ID
		items = append(items, trayItem{
			name: a.OriginalName, kind: a.Kind, att: &att,
			remove: func() { e.removed[id] = true },
		})
	}
	for i := range e.pending {
		d := e.pending[i]
		key := pendingKey(d)
		remove := func() { e.pending = removePendingDraft(e.pending, key) }
		if d.staged == nil {
			items = append(items, trayItem{name: d.name, staging: true, remove: remove})
			continue
		}
		att := stagedAttachment(*d.staged)
		items = append(items, trayItem{
			name: d.staged.OriginalName, kind: d.staged.Kind, att: &att, remove: remove,
		})
	}
	s.tray(c, t, pal, g.bodyW-24, items)
}

func (s *State) pickFiles(c *ui.Context, apply func([]string)) {
	if s.Actions == nil {
		return
	}
	s.Actions.PickFiles(func(paths []string) {
		if len(paths) > 0 {
			apply(paths)
			c.Invalidate()
		}
	})
}

// attachButton 是操作行里的回形针。
func (s *State) attachButton(c *ui.Context, t text, pal Palette, label string, onPick func()) {
	b := iconButtonSized(c, pal, iconPaperclip, label, label, controlIcon, 16)
	if b.Clicked() {
		onPick()
	}
}

// drawDropHint 在写作带/编辑器上盖一条「松开以添加附件」。
//
// 拖入时整块显示虚线边框与 Surface 底；虚线由元素样式给出，文案在
// 绘制时读取状态，所以和拖入同帧出现。
func (s *State) drawDropHint(p *ui.Painter, box ui.Rect, drag bool, t text, pal Palette, fromX float32) {
	if !drag {
		return
	}
	span := ui.Span{Text: t.dropToAdd, Size: 12, Color: pal.Muted}
	w, h := p.MeasureText(box.W, span)
	if w <= 0 {
		return
	}
	start := box.X + fromX
	x := start + (box.W-fromX-w)/2
	p.RichText(x, box.Y+(box.H-h)/2, box.W, span)
}

// tray 是写作行与编辑器的附件托盘。
func (s *State) tray(c *ui.Context, t text, pal Palette, width float32, items []trayItem) {
	if len(items) == 0 {
		return
	}
	ui.Row(c).Width(width).Wrap().GapX(8).GapY(6).AlignItems(ui.Start).Children(func() {
		for i := range items {
			it := items[i]
			ui.Row(c).AlignItems(ui.Start).Gap(2).Children(func() {
				s.trayCell(c, t, pal, it)
				// 暂存中的格子先不给移除：复制还在后台跑，移除后结果回来
				// 又会把附件追加进去。
				if it.staging {
					return
				}
				x := iconButtonSized(c, pal, iconClose, t.removeAttachment(it.name),
					t.removeAttachment(it.name), 20, 12)
				if x.Clicked() {
					it.remove()
					c.Invalidate()
				}
			})
		}
	})
}

type trayItem struct {
	name    string
	kind    model.Kind
	att     *model.Attachment
	staging bool
	remove  func()
}

func (s *State) trayCell(c *ui.Context, t text, pal Palette, it trayItem) {
	box := ui.Box(c).Width(48).Height(48).Radius(4).Background(pal.Surface).
		Border(1, pal.Border).Clip()
	box.Children(func() {
		switch {
		case it.staging:
			ui.Column(c).Width(48).Height(48).AlignItems(ui.Center).Justify(ui.Center).Gap(2).Children(func() {
				ui.Text(c, "…").FontSize(sizeSmall).TextColor(pal.Muted)
				ui.Text(c, extLabel(it.name)).Font(fontMono).FontSize(8).TextColor(pal.Muted)
			})
		case it.kind == model.KindImage && it.att != nil:
			st := s.imageFor(c, *it.att, trayEdge)
			switch {
			case st.bitmap != nil:
				ui.Image(c, st.bitmap).Width(48).Height(48).AspectRatio(1).Fit(ui.Cover)
			case st.missing:
				ui.Column(c).Width(48).Height(48).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, t.fileMissing).FontSize(9).TextColor(pal.Muted)
				})
			case st.failed:
				ui.Column(c).Width(48).Height(48).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, t.imageFailed).FontSize(9).TextColor(pal.Muted)
				})
			default:
				ui.Column(c).Width(48).Height(48).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
					ui.Text(c, "…").FontSize(sizeSmall).TextColor(pal.Muted)
				})
			}
		default:
			ui.Column(c).Width(48).Height(48).AlignItems(ui.Center).Justify(ui.Center).Gap(2).Children(func() {
				fileGlyph(c, pal)
				ui.Text(c, extLabel(it.name)).Font(fontMono).FontSize(8).TextColor(pal.Muted)
			})
		}
	})
}

// entryAttachments 画正文下方的图片与文件行。
func (s *State) entryAttachments(c *ui.Context, ev app.EntryView, t text, pal Palette, g geometry) {
	var imgs, files []model.Attachment
	for _, a := range ev.Attachments {
		if a.IsImage() {
			imgs = append(imgs, a)
		} else {
			files = append(files, a)
		}
	}
	if len(imgs) > 0 {
		s.imageGrid(c, imgs, t, pal, g)
	}
	for _, a := range files {
		s.fileRow(c, a, t, pal, g)
	}
}

func (s *State) imageGrid(c *ui.Context, imgs []model.Attachment, t text, pal Palette, g geometry) {
	if len(imgs) == 1 {
		s.singleImage(c, imgs, t, pal, g)
		return
	}
	cellW := (g.bodyW - 8) / 2
	cellH := float32(200)
	if g.preview {
		cellH = 108
	}
	shown := len(imgs)
	if shown > 4 {
		shown = 4
	}
	ui.Row(c).Width(g.bodyW).Wrap().Gap(8).Children(func() {
		for i := 0; i < shown; i++ {
			i := i
			att := imgs[i]
			st := s.imageFor(c, att, inlineEdge)
			if st.missing || st.failed {
				msg := t.fileMissing
				if st.failed {
					msg = t.imageFailed
				}
				s.imagePlaceholder(c, msg, pal, cellW, cellH)
				continue
			}
			renderCell := func() {
				if st.bitmap != nil {
					ui.Image(c, st.bitmap).Width(cellW).Height(cellH).AspectRatio(cellW / cellH).Fit(ui.Cover)
				} else {
					s.imagePlaceholder(c, t.loadingImage, pal, cellW, cellH)
				}
				if i == 3 && len(imgs) > 4 {
					ui.Column(c).Absolute().Width(cellW).Height(cellH).
						Background(pal.Scrim).
						AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						ui.Text(c, fmt.Sprintf("+%d", len(imgs)-3)).FontSize(20).FontWeight(600).
							TextColor(pal.SealText)
					})
				}
			}
			if g.preview {
				ui.Box(c).Width(cellW).Height(cellH).Radius(radiusSmall).Border(1, pal.Border).Clip().Children(renderCell)
				continue
			}
			cell := ui.ButtonBase(c).Width(cellW).Height(cellH).Radius(radiusSmall).
				Border(1, pal.Border).Clip().Cursor(ui.CursorPointer).Label(t.previewImage(att.OriginalName))
			cell.Children(renderCell)
			if cell.Clicked() {
				s.openPreview(c, imgs, i)
			}
		}
	})
}

func (s *State) singleImage(c *ui.Context, imgs []model.Attachment, t text, pal Palette, g geometry) {
	att := imgs[0]
	st := s.imageFor(c, att, inlineEdge)
	placeholderH := float32(120)
	loadingH := float32(160)
	maxH := float32(320)
	if g.preview {
		placeholderH = 84
		loadingH = 110
		maxH = 160
	}
	switch {
	case st.missing:
		s.imagePlaceholder(c, t.fileMissing, pal, g.bodyW, placeholderH)
		return
	case st.failed:
		s.imagePlaceholder(c, t.imageFailed, pal, g.bodyW, placeholderH)
		return
	case st.bitmap == nil:
		s.imagePlaceholder(c, t.loadingImage, pal, g.bodyW, loadingH)
		return
	}
	nw, nh := ui.ImageSize(st.bitmap)
	w, h := fitImage(nw, nh, g.bodyW, maxH)
	if w <= 0 || h <= 0 {
		s.imagePlaceholder(c, t.imageFailed, pal, g.bodyW, placeholderH)
		return
	}
	if g.preview {
		ui.Box(c).Width(w).Height(h).Radius(radiusSmall).Border(1, pal.Border).Clip().Children(func() {
			ui.Image(c, st.bitmap).Width(w).Height(h).Fit(ui.Contain)
		})
		return
	}
	b := ui.ButtonBase(c).Width(w).Height(h).Radius(radiusSmall).Border(1, pal.Border).
		Clip().Cursor(ui.CursorPointer).Label(t.previewImage(att.OriginalName))
	b.Children(func() {
		ui.Image(c, st.bitmap).Width(w).Height(h).Fit(ui.Contain)
	})
	if b.Clicked() {
		s.openPreview(c, imgs, 0)
	}
}

func (s *State) imagePlaceholder(c *ui.Context, msg string, pal Palette, w, h float32) {
	ui.Row(c).Width(w).Height(h).Radius(4).Background(pal.Surface2).
		Border(1, pal.Border).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Text(c, msg).FontSize(sizeMeta).TextColor(pal.Muted)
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

func (s *State) fileRow(c *ui.Context, att model.Attachment, t text, pal Palette, g geometry) {
	missing := s.probeMissing(c, att)
	rowH := float32(40)
	if g.preview {
		rowH = 36
	}
	if missing {
		ui.Row(c).Width(g.bodyW).Height(rowH).Padding(0, 10).Gap(8).
			Radius(radiusControl).Background(pal.Surface2).Border(1, pal.Border).
			AlignItems(ui.Center).Children(func() {
			fileGlyph(c, pal)
			ui.Text(c, att.OriginalName).Grow(1).FontSize(13).TextColor(pal.Muted).
				SingleLine().TruncateMiddle()
			ui.Text(c, t.fileMissing).FontSize(sizeMeta).TextColor(pal.Muted)
		})
		return
	}
	if g.preview {
		ui.Row(c).Width(g.bodyW).Height(rowH).Padding(0, 10).Gap(8).
			Radius(radiusControl).Background(pal.Surface).Border(1, pal.Border).
			AlignItems(ui.Center).Children(func() {
			fileGlyph(c, pal)
			ui.Text(c, att.OriginalName).Grow(1).FontSize(12.5).TextColor(pal.Ink).
				SingleLine().TruncateMiddle()
			ui.Text(c, sizeLabel(att.SizeBytes)).Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
		})
		return
	}
	b := ui.ButtonBase(c).Width(g.bodyW).Height(rowH).Padding(0, 10).Gap(8).
		Radius(radiusControl).AlignItems(ui.Center).Label(t.openFile(att.OriginalName))
	b = filledButtonHover(b, pal, true)
	b.Children(func() {
		fileGlyph(c, pal)
		ui.Text(c, att.OriginalName).Grow(1).FontSize(13).TextColor(pal.Ink).
			SingleLine().TruncateMiddle()
		ui.Text(c, sizeLabel(att.SizeBytes)).Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
	})
	if b.Clicked() {
		s.openAttachment(c, att)
	}
}

// probeMissing 异步检查文件行对应的文件是否还在；结果回来前按存在处理。
func (s *State) probeMissing(c *ui.Context, att model.Attachment) bool {
	if s.missingFiles == nil {
		s.missingFiles = make(map[string]bool)
		s.probedFiles = make(map[string]bool)
	}
	if missing, ok := s.missingFiles[att.ID]; ok {
		return missing
	}
	if s.probedFiles[att.ID] {
		return false
	}
	s.probedFiles[att.ID] = true
	if s.Actions != nil {
		s.Actions.Exists(att, func(missing bool) {
			s.missingFiles[att.ID] = missing
			c.Invalidate()
		})
	}
	return false
}

func (s *State) openAttachment(c *ui.Context, att model.Attachment) {
	if s.Actions == nil {
		return
	}
	path, err := s.Actions.AttachmentPath(att)
	if err != nil {
		s.showError(s.text().openFailed, nil)
		c.Invalidate()
		return
	}
	c.OpenURL((&url.URL{Scheme: "file", Path: path}).String())
}

func fileGlyph(c *ui.Context, pal Palette) {
	ui.Box(c).Width(14).Height(18).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Stroke(r, pal.Muted, 2, 1)
		for i := 0; i < 3; i++ {
			y := r.Y + 5 + float32(i)*3
			p.Fill(ui.Rect{X: r.X + 4, Y: y, W: 6, H: 1}, pal.Muted, 0)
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

func (s *State) openPreview(c *ui.Context, atts []model.Attachment, index int) {
	if len(atts) == 0 {
		return
	}
	if index < 0 {
		index = 0
	}
	if index >= len(atts) {
		index = len(atts) - 1
	}
	s.preview = &previewState{atts: atts, index: index}
	c.Invalidate()
}

// previewLayer 是窗口内的灯箱：深色背板、居中图片、上一张/下一张。
func (s *State) previewLayer(c *ui.Context, t text, pal Palette, w, h float32) {
	p := s.preview
	if p == nil {
		return
	}
	maxW := w - 64
	if maxW > 960 {
		maxW = 960
	}
	if maxW < 320 {
		maxW = 320
	}
	innerW := maxW - 32
	imageH := h - 220
	if imageH < 200 {
		imageH = 200
	}
	open := true
	dlg := ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.ScrimStrong)
		modalPanel(panel, pal).Width(maxW).Padding(16).Gap(10).
			Label(t.imagePreview).Children(func() {
			att := p.atts[p.index]
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, att.OriginalName).Grow(1).FontSize(sizeSmall).TextColor(pal.Muted).
					SingleLine().TruncateMiddle()
				ui.Text(c, fmt.Sprintf("%d / %d", p.index+1, len(p.atts))).
					Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
				close := iconButtonSized(c, pal, iconClose, t.closePreview, t.closePreview, controlHit, 12)
				if close.Clicked() {
					open = false
				}
			})
			st := s.imageFor(c, att, previewEdge)
			areaH := float32(240)
			var dw, dh float32
			if st.bitmap != nil {
				nw, nh := ui.ImageSize(st.bitmap)
				dw, dh = fitImage(nw, nh, innerW, imageH)
				areaH = dh
			}
			ui.Column(c).Width(innerW).Height(areaH).AlignItems(ui.Center).
				Justify(ui.Center).Children(func() {
				switch {
				case st.bitmap != nil:
					ui.Image(c, st.bitmap).Width(dw).Height(dh).Fit(ui.Contain)
				case st.missing:
					ui.Text(c, t.fileMissing).FontSize(sizeSmall).TextColor(pal.Muted)
				case st.failed:
					ui.Text(c, t.imageFailed).FontSize(sizeSmall).TextColor(pal.Muted)
				default:
					ui.Text(c, t.loadingImage).FontSize(sizeSmall).TextColor(pal.Muted)
				}
			})
			ui.Row(c).Width(innerW).Justify(ui.Center).AlignItems(ui.Center).Gap(12).Children(func() {
				canPrev := p.index > 0
				prev := ui.ButtonBase(c).Height(controlButton).Padding(0, 12).Radius(radiusControl).Label(t.prevImage)
				prevFg := pal.Ink
				if !canPrev {
					prev = prev.Disabled(true)
					prevFg = withAlpha(pal.Muted, 0.38)
				} else {
					prev = paperHover(prev, pal, true)
				}
				prev.Children(func() {
					ui.Text(c, t.prevImage).FontSize(sizeSmall).FontWeight(500).TextColor(prevFg)
				})
				if prev.Clicked() && canPrev {
					p.index--
					c.Invalidate()
				}
				canNext := p.index < len(p.atts)-1
				next := ui.ButtonBase(c).Height(controlButton).Padding(0, 12).Radius(radiusControl).Label(t.nextImage)
				nextFg := pal.Ink
				if !canNext {
					next = next.Disabled(true)
					nextFg = withAlpha(pal.Muted, 0.38)
				} else {
					next = paperHover(next, pal, true)
				}
				next.Children(func() {
					ui.Text(c, t.nextImage).FontSize(sizeSmall).FontWeight(500).TextColor(nextFg)
				})
				if next.Clicked() && canNext {
					p.index++
					c.Invalidate()
				}
			})
		})
	})
	if dlg.OverlayShortcut(0, ui.KeyLeft) && p.index > 0 {
		p.index--
		c.Invalidate()
	}
	if dlg.OverlayShortcut(0, ui.KeyRight) && p.index < len(p.atts)-1 {
		p.index++
		c.Invalidate()
	}
	if dlg.Dismissed() || !open {
		s.preview = nil
	}
}
