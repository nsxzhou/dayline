// Command shots 把视图渲染成 PNG，供视觉评审使用，不启动真实窗口。
//
//	go run ./devtools/shots -out /tmp/dayline-shots
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/model"
	"github.com/nsxzhou/dayline/internal/view"
)

var bodies = []struct {
	body string
	tags []string
}{
	{"把评审意见整理成了三条，明天逐条过。", []string{"dayline", "design"}},
	{"下午剩下三件事：\n\n- [ ] 把吸顶标题的遮罩补完\n- [x] 给跨天补一个视图测试\n- [ ] 把导出格式的文档过一遍", []string{"dayline"}},
	{"翻到上个月在山里的照片。那天雾压得很低，旗子一直在响。", []string{"life"}},
	{"> 写作不是把想到的东西记下来，而是把没想清楚的东西想清楚。\n\n— 摘抄，11月19日", []string{"reading"}},
	{"路上想到一个主意：把「现在」做成时间槽里的一条刻度，而不是一个悬浮按钮。", []string{"design"}},
}

func main() {
	out := flag.String("out", filepath.Join(os.TempDir(), "dayline-shots"), "输出目录")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}

	now := time.Date(2026, 11, 27, 9, 24, 0, 0, time.Local)
	for _, dark := range []bool{false, true} {
		base := fixture(now, dark)
		suffix := "light"
		if dark {
			suffix = "dark"
		}
		render(base.View, 760, 820, filepath.Join(*out, "main-"+suffix+".png"))
		render(base.View, 480, 600, filepath.Join(*out, "narrow-"+suffix+".png"))
		scroll := ui.NewTester(base.View, 760, 820)
		scroll.Scroll(ui.Point{X: 380, Y: 500}, 0, 600)
		scroll.Frame()
		saveImage(scroll.Image(), filepath.Join(*out, "main-scrolled-"+suffix+".png"))
		wheel := ui.NewTester(base.View, 760, 820)
		wheel.Wheel(ui.Point{X: 380, Y: 500}, 0, 600, false, 0)
		wheel.Frame()
		saveImage(wheel.Image(), filepath.Join(*out, "main-wheel-"+suffix+".png"))
		keys := ui.NewTester(base.View, 760, 820)
		for i := 0; i < 14; i++ {
			keys.Key(0, ui.KeyDown)
		}
		keys.Frame()
		saveImage(keys.Image(), filepath.Join(*out, "main-keys-"+suffix+".png"))

		cal := fixture(now, dark)
		cal.Actions = shotsActions{days: []model.Day{
			model.Day(now.Format("2006-01-02")),
			model.Day(now.AddDate(0, 0, -1).Format("2006-01-02")),
			model.Day(now.AddDate(0, 0, -2).Format("2006-01-02")),
			model.Day(now.AddDate(0, 0, -6).Format("2006-01-02")),
		}}
		calT := ui.NewTester(cal.View, 760, 820)
		calT.Key(ui.Cmd, ui.KeyK)
		calT.Advance(250 * time.Millisecond)
		calT.Frame()
		saveImage(calT.Image(), filepath.Join(*out, "calendar-"+suffix+".png"))

		// 收起态草稿徽标与展开输入区
		draftState := fixture(now, dark)
		draftState.Actions = shotsActions{}
		draftState.Draft = "正在整理视觉层级与细节打磨："
		draftT := ui.NewTester(draftState.View, 760, 820)
		draftT.Frame()
		saveImage(draftT.Image(), filepath.Join(*out, "composer-draft-"+suffix+".png"))

		compT := ui.NewTester(draftState.View, 760, 820)
		compT.ClickAt(ui.Point{X: 240, Y: 128})
		compT.Advance(250 * time.Millisecond)
		compT.Frame()
		saveImage(compT.Image(), filepath.Join(*out, "composer-expanded-"+suffix+".png"))

		// 悬停条目浮层操作条 & 进入编辑态
		hovState := fixture(now, dark)
		hovT := ui.NewTester(hovState.View, 760, 820)
		hovT.Frame()
		if r, ok := hovT.Find(bodies[0].body); ok {
			hovT.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		} else {
			hovT.MoveTo(ui.Point{X: 260, Y: 205})
		}
		hovT.Advance(250 * time.Millisecond)
		hovT.Frame()
		saveImage(hovT.Image(), filepath.Join(*out, "entry-hover-"+suffix+".png"))
		_ = hovT.Click("编辑")
		hovT.Advance(250 * time.Millisecond)
		hovT.Frame()
		saveImage(hovT.Image(), filepath.Join(*out, "entry-edit-"+suffix+".png"))

		// 搜索有结果 / 无结果
		srState := fixture(now, dark)
		srState.Actions = shotsActions{searchHits: srState.Entries[:2]}
		srT := ui.NewTester(srState.View, 760, 820)
		srT.Key(ui.Cmd, ui.KeyF)
		srT.Type("dayline")
		srT.Advance(200 * time.Millisecond)
		srT.Frame()
		saveImage(srT.Image(), filepath.Join(*out, "search-active-"+suffix+".png"))

		seState := fixture(now, dark)
		seState.Actions = shotsActions{}
		seT := ui.NewTester(seState.View, 760, 820)
		seT.Key(ui.Cmd, ui.KeyF)
		seT.Type("nonexistent-query")
		seT.Advance(200 * time.Millisecond)
		seT.Frame()
		saveImage(seT.Image(), filepath.Join(*out, "search-empty-"+suffix+".png"))

		// 今日为空状态
		emptyToday := &view.State{
			Now: now, Lang: view.LangZh, Theme: cal.Theme,
			Clock: &view.ClockPrefs{Format: view.TimeFormat24},
			Entries: cal.Entries[3:],
		}
		render(emptyToday.View, 760, 820, filepath.Join(*out, "empty-today-"+suffix+".png"))

		tagPop := fixture(now, dark)
		tagPop.Actions = shotsActions{tags: []app.TagOverview{
			{Tag: model.Tag{ID: 1, Key: "dayline", Name: "dayline"}, AliveEntries: 5},
			{Tag: model.Tag{ID: 2, Key: "design", Name: "design"}, AliveEntries: 3},
			{Tag: model.Tag{ID: 3, Key: "design/ui", Name: "design/ui"}, AliveEntries: 2},
			{Tag: model.Tag{ID: 4, Key: "life", Name: "life"}, AliveEntries: 1},
			{Tag: model.Tag{ID: 5, Key: "archive", Name: "archive"}, AliveEntries: 0, TrashedEntries: 1},
			{Tag: model.Tag{ID: 6, Key: "draft-old", Name: "draft-old"}, AliveEntries: 0, TrashedEntries: 0},
		}}
		tagT := ui.NewTester(tagPop.View, 760, 820)
		_ = tagT.Click("按标签筛选")
		tagT.Advance(250 * time.Millisecond)
		tagT.Frame()
		saveImage(tagT.Image(), filepath.Join(*out, "tag-popover-"+suffix+".png"))

		tagRenT := ui.NewTester(tagPop.View, 760, 820)
		_ = tagRenT.Click("按标签筛选")
		tagRenT.Advance(250 * time.Millisecond)
		tagRenT.Frame()
		if r, ok := tagRenT.Find("#design"); ok {
			tagRenT.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			tagRenT.Advance(200 * time.Millisecond)
			tagRenT.Frame()
		}
		_ = tagRenT.Click("更多操作 #design")
		_ = tagRenT.ChooseMenuItem("重命名")
		tagRenT.Advance(250 * time.Millisecond)
		tagRenT.Frame()
		saveImage(tagRenT.Image(), filepath.Join(*out, "tag-rename-"+suffix+".png"))

		tagEmpty := &view.State{Now: now, Lang: view.LangZh, Theme: tagPop.Theme, Actions: shotsActions{}}
		tagEmptyT := ui.NewTester(tagEmpty.View, 760, 820)
		_ = tagEmptyT.Click("按标签筛选")
		tagEmptyT.Advance(250 * time.Millisecond)
		tagEmptyT.Frame()
		saveImage(tagEmptyT.Image(), filepath.Join(*out, "tag-popover-empty-"+suffix+".png"))

		morePop := fixture(now, dark)
		moreT := ui.NewTester(morePop.View, 760, 820)
		_ = moreT.Click("更多")
		moreT.Frame()
		saveImage(moreT.Image(), filepath.Join(*out, "more-menu-"+suffix+".png"))

		edge := view.NewEdgeState(base)
		render(edge.PanelView, view.EdgePanelW, 800, filepath.Join(*out, "panel-"+suffix+".png"))
		render(edge.RailView, view.EdgeRailW, view.EdgeRailH, filepath.Join(*out, "rail-"+suffix+".png"))
		prevT := ui.NewTester(edge.PreviewView, float32(view.EdgePreviewW), float32(edge.PreviewHeight()))
		prevT.Frame()
		saveImage(prevT.Image(), filepath.Join(*out, "preview-"+suffix+".png"))

		// 带图片与文件附件的悬停预览
		attBase := fixture(now, dark)
		attBase.Actions = shotsActions{}
		attBase.Entries[0].Attachments = []model.Attachment{
			{ID: "img-1", EntryID: attBase.Entries[0].Entry.ID, Kind: model.KindImage, OriginalName: "scenic.png", MIME: "image/png", SizeBytes: 245000},
			{ID: "file-1", EntryID: attBase.Entries[0].Entry.ID, Kind: model.KindFile, OriginalName: "Q4-architecture-notes.pdf", MIME: "application/pdf", SizeBytes: 1_450_000},
		}
		attEdge := view.NewEdgeState(attBase)
		attPrevT := ui.NewTester(attEdge.PreviewView, float32(view.EdgePreviewW), float32(attEdge.PreviewHeight()))
		attPrevT.Frame()
		saveImage(attPrevT.Image(), filepath.Join(*out, "preview-attachments-"+suffix+".png"))

		// 图片灯箱预览
		lbState := fixture(now, dark)
		lbState.Actions = shotsActions{}
		lbState.Entries[0].Attachments = []model.Attachment{
			{ID: "img-1", EntryID: lbState.Entries[0].Entry.ID, Kind: model.KindImage, OriginalName: "scenic.png", MIME: "image/png", SizeBytes: 245000},
			{ID: "img-2", EntryID: lbState.Entries[0].Entry.ID, Kind: model.KindImage, OriginalName: "detail.png", MIME: "image/png", SizeBytes: 125000},
		}
		lbT := ui.NewTester(lbState.View, 760, 820)
		lbT.Frame()
		_ = lbT.Click("预览图片，scenic.png")
		lbT.Advance(250 * time.Millisecond)
		lbT.Frame()
		saveImage(lbT.Image(), filepath.Join(*out, "lightbox-"+suffix+".png"))

		// 导出进度弹窗
		expState := fixture(now, dark)
		expState.Actions = shotsActions{deferExport: true}
		expT := ui.NewTester(expState.View, 760, 820)
		_ = expT.Click("更多")
		_ = expT.ChooseMenuItem("导出…")
		expT.Advance(250 * time.Millisecond)
		expT.Frame()
		saveImage(expT.Image(), filepath.Join(*out, "export-"+suffix+".png"))

		// 底部错误条（窄窗）
		errState := fixture(now, dark)
		errState.Actions = shotsActions{failSearch: true}
		errT := ui.NewTester(errState.View, 480, 600)
		errT.Key(ui.Cmd, ui.KeyF)
		errT.Type("fail")
		errT.Advance(200 * time.Millisecond)
		errT.Frame()
		saveImage(errT.Image(), filepath.Join(*out, "error-bar-"+suffix+".png"))

		// 回收站
		delAt := now.Add(-40 * 24 * time.Hour)
		trashEntry := attBase.Entries[0]
		trashEntry.Entry.DeletedAt = &delAt
		trashState := fixture(now, dark)
		trashState.Actions = shotsActions{trash: []app.EntryView{trashEntry}}
		trashT := ui.NewTester(trashState.View, 760, 820)
		_ = trashT.Click("更多")
		_ = trashT.ChooseMenuItem("回收站")
		trashT.Frame()
		saveImage(trashT.Image(), filepath.Join(*out, "trash-"+suffix+".png"))

		if r, ok := trashT.Find(trashEntry.Entry.Body); ok {
			trashT.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			trashT.Advance(250 * time.Millisecond)
			trashT.Frame()
			saveImage(trashT.Image(), filepath.Join(*out, "trash-hover-"+suffix+".png"))
		}

		emptyTrashState := fixture(now, dark)
		emptyTrashState.Actions = shotsActions{trash: []app.EntryView{}}
		emptyTrashT := ui.NewTester(emptyTrashState.View, 760, 820)
		_ = emptyTrashT.Click("更多")
		_ = emptyTrashT.ChooseMenuItem("回收站")
		emptyTrashT.Frame()
		saveImage(emptyTrashT.Image(), filepath.Join(*out, "trash-empty-"+suffix+".png"))

		clock := &view.ClockPrefs{Format: view.TimeFormat24}
		theme := view.ThemeLight
		if dark {
			theme = view.ThemeDark
		}
		settings := &view.SettingsState{
			Clock: clock, Library: "/Users/me/Documents/Dayline",
			LastExport: now.Add(-24 * time.Hour), UnexportedDays: 2,
			Version: "0.1.0", Locale: "zh-Hans",
			Theme: theme,
		}
		render(settings.View, 520, 484, filepath.Join(*out, "settings-"+suffix+".png"))
	}
	fmt.Println("wrote", *out)
}

func fixture(now time.Time, dark bool) *view.State {
	theme := view.ThemeLight
	if dark {
		theme = view.ThemeDark
	}
	clock := &view.ClockPrefs{Format: view.TimeFormat24}
	s := &view.State{
		Now: now, Lang: view.LangZh, Theme: theme, Clock: clock, Live: false,
	}
	for d := 0; d < 3; d++ {
		for i := 0; i < 3; i++ {
			at := now.AddDate(0, 0, -d).Add(-time.Duration(i*97+20) * time.Minute)
			sample := bodies[(d+i)%len(bodies)]
			e, err := model.NewEntry(fmt.Sprintf("e-%d-%d", d, i), at, sample.body)
			if err != nil {
				log.Fatal(err)
			}
			ev := app.EntryView{Entry: e}
			for ti, name := range sample.tags {
				k, err := model.NormalizeTag(name)
				if err != nil {
					log.Fatal(err)
				}
				ev.Tags = append(ev.Tags, model.Tag{ID: int64(ti + 1), Key: k.Key, Name: k.Name, CreatedAt: at})
			}
			s.Entries = append(s.Entries, ev)
			s.Tags = append(s.Tags, ev.Tags...)
		}
	}
	return s
}

func render(v func(), w, h int, path string) {
	tt := ui.NewTester(v, float32(w), float32(h))
	saveImage(tt.Image(), path)
}

func saveImage(img *image.RGBA, path string) {
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	fmt.Println(path)
}

type shotsActions struct {
	tags        []app.TagOverview
	trash       []app.EntryView
	days        []model.Day
	searchHits  []app.EntryView
	deferExport bool
	failSearch  bool
}

func (shotsActions) Capture(string, []string, []app.Staged, func(app.EntryView, error)) {}
func (shotsActions) SaveDraft(string, []string, func(error))                            {}
func (shotsActions) ToggleTask(string, int, bool, func(app.EntryView, error))           {}
func (shotsActions) Edit(string, string, []string, []app.Staged, []string, func(app.EntryView, error)) {
}
func (shotsActions) Copy(string, func(app.CopyResult, error))               {}
func (shotsActions) Delete(string, func(error))                             {}
func (shotsActions) Restore(string, func(error))                            {}
func (shotsActions) More(app.TimelineCursor, func(app.TimelinePage, error)) {}
func (shotsActions) FirstPage(func(app.TimelinePage, error))                {}
func (shotsActions) TimelineUpto(model.Day, func(app.TimelinePage, error))  {}
func (a shotsActions) Days(done func([]model.Day, error)) {
	done(a.days, nil)
}
func (a shotsActions) Search(_ string, _ string, _ *app.TimelineCursor, done func(app.SearchPage, error)) {
	if a.failSearch {
		done(app.SearchPage{}, fmt.Errorf("mock search failure"))
		return
	}
	done(app.SearchPage{Entries: a.searchHits, Total: len(a.searchHits)}, nil)
}
func (shotsActions) TagUsages(func([]model.TagUsage, error)) {}
func (a shotsActions) AllTagUsages(done func([]app.TagOverview, error)) {
	done(a.tags, nil)
}
func (shotsActions) RenameTag(int64, string, string, string, string, string, func(app.TagRenameResult, bool, error)) {
}
func (shotsActions) MergeTag(int64, int64, string, string, string, string, func(model.Tag, bool, error)) {
}
func (shotsActions) DeleteTag(int64, string, string, string, string, func(bool, error)) {}
func (shotsActions) CleanUnusedTags(func(int, error))                                   {}
func (a shotsActions) Trash(done func([]app.EntryView, error)) {
	done(a.trash, nil)
}
func (shotsActions) Purge(string, string, string, string, string, func(bool, error)) {}
func (shotsActions) PurgeOld(time.Time, string, string, string, string, func(int, error)) {
}
func (shotsActions) OpenSettings() {}
func (shotsActions) PickFolder(_, _ string, done func(string, error)) {
	done("/tmp/exports", nil)
}
func (a shotsActions) Export(_ string, progress func(int, int), done func(app.ExportResult, error)) func() {
	if a.deferExport {
		progress(3, 8)
		return func() {}
	}
	done(app.ExportResult{}, nil)
	return func() {}
}
func (shotsActions) UnexportedDays(func(int, error))           {}
func (shotsActions) Stage([]string, func([]app.Staged, error)) {}
func (shotsActions) PickFiles(func([]string))                  {}
func (shotsActions) Thumb(_ model.Attachment, _ int, done func(view.ImageResult)) {
	img := image.NewRGBA(image.Rect(0, 0, 320, 200))
	for y := 0; y < 200; y++ {
		for x := 0; x < 320; x++ {
			img.Set(x, y, color.RGBA{
				R: uint8(110 + x*90/320),
				G: uint8(120 + y*80/200),
				B: uint8(150 + (x+y)*40/520),
				A: 255,
			})
		}
	}
	done(view.ImageResult{Bitmap: ui.NewBitmap(img)})
}
func (shotsActions) Exists(model.Attachment, func(bool))             {}
func (shotsActions) AttachmentPath(model.Attachment) (string, error) { return "", nil }
