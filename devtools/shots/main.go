// Command shots 把视图渲染成 PNG，供视觉评审使用，不启动真实窗口。
//
//	go run ./devtools/shots -out /tmp/dayline-shots
package main

import (
	"flag"
	"fmt"
	"image"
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
		scroll.Scroll(380, 500, 0, 600)
		scroll.Frame()
		saveImage(scroll.Image(), filepath.Join(*out, "main-scrolled-"+suffix+".png"))
		wheel := ui.NewTester(base.View, 760, 820)
		wheel.Wheel(380, 500, 0, -600)
		wheel.Frame()
		saveImage(wheel.Image(), filepath.Join(*out, "main-wheel-"+suffix+".png"))
		keys := ui.NewTester(base.View, 760, 820)
		for i := 0; i < 14; i++ {
			keys.Key(0, ui.KeyDown)
		}
		keys.Frame()
		saveImage(keys.Image(), filepath.Join(*out, "main-keys-"+suffix+".png"))

		cal := fixture(now, dark)
		calT := ui.NewTester(cal.View, 760, 820)
		calT.Key(ui.Cmd, ui.KeyK)
		calT.Frame()
		saveImage(calT.Image(), filepath.Join(*out, "calendar-"+suffix+".png"))

		edge := view.NewEdgeState(base)
		render(edge.PanelView, 340, 800, filepath.Join(*out, "panel-"+suffix+".png"))
		render(edge.RailView, 36, 124, filepath.Join(*out, "rail-"+suffix+".png"))
		render(edge.PreviewView, 300, edge.PreviewHeight(), filepath.Join(*out, "preview-"+suffix+".png"))

		clock := &view.ClockPrefs{Format: view.TimeFormat24}
		theme := view.ThemeLight
		if dark {
			theme = view.ThemeDark
		}
		settings := &view.SettingsState{
			Clock: clock, Library: "/Users/me/Documents/Dayline",
			LastExport: now.Add(-24 * time.Hour), Version: "0.1.0", Locale: "zh-Hans",
			Theme: theme,
		}
		render(settings.View, 520, 560, filepath.Join(*out, "settings-"+suffix+".png"))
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

func render(v func(*ui.Context), w, h int, path string) {
	tt := ui.NewTester(v, w, h)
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
