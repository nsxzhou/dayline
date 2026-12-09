package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/config"
	"github.com/nsxzhou/dayline/internal/view"
)

var (
	quitting bool

	mainWindow     *mygo.Window
	settingsWindow *mygo.Window
	settingsState  *view.SettingsState

	sess       *session
	appCfg     config.Config
	cfgFile    string
	clockPrefs = &view.ClockPrefs{}
)

// postToMain 把用例的后台结果送回 UI 线程并重绘。
//
// 窗口已经建好后走 Window.Update；理论上不会在它之前有后台任务。
func postToMain(f func()) {
	if mainWindow != nil {
		mainWindow.Update(f)
		return
	}
	if edge != nil {
		if edge.panel != nil {
			edge.panel.Update(f)
			return
		}
		if edge.rail != nil {
			edge.rail.Update(f)
			return
		}
	}
	mygo.RunOnMain(f)
}

func main() {
	if dir, ok := parseImportFlag(os.Args[1:]); ok {
		if err := runImportObsidian(dir); err != nil {
			log.Fatal(err)
		}
		return
	}

	// 开发时先结束上一次遗留的实例，否则下面只会把命令行转交给它然后退出。
	quitStaleDevInstance()

	// 第二个实例只把命令行转给第一个，自己不启动。
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	ctx := context.Background()
	cfgPath, cfgErr := configPath()

	var bootErr error
	if cfgErr != nil {
		bootErr = cfgErr
	} else {
		sess, bootErr = boot(ctx, cfgPath)
	}

	// 第二次启动切换边缘面板；关闭的主窗口保持静默，仅由托盘、边缘入口或菜单按需打开。
	mygo.App.OnSecondInstance(func([]string, string) {
		if edge != nil {
			edge.togglePanel()
		}
	})

	mygo.App.WhenReady(func() {
		if bootErr != nil {
			mygo.Dialog.Error("Dayline 无法启动", startupMessage(bootErr))
			mygo.App.Quit()
			return
		}
		if appCfg.Language != "" {
			mygo.App.SetLocale(appCfg.Language)
		}
		installMenu()
		edge = startEdge(sess)
		edge.startTray()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	if sess != nil {
		// 退出前把最后一刻的草稿也落盘；两个宿主取较新的那一份。
		body, tags := sess.state.Draft, sess.state.DraftTags()
		if edge != nil && edge.state.DraftTouched().After(sess.state.DraftTouched()) {
			body, tags = edge.state.Draft, edge.state.DraftTags()
		}
		sess.app.SaveDraftAsync(context.Background(), body, tags, nil)
		sess.app.Wait()
		if err := sess.store.Close(); err != nil {
			log.Printf("dayline: 关闭库: %v", err)
		}
	}
}

// newMainWindow 用会话状态建主窗口。换库时也走这里。
func newMainWindow(st *session) *mygo.Window {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "Dayline",
		Width:           760,
		Height:          820,
		MinWidth:        480,
		MinHeight:       600,
		StateKey:        "main",
		BackgroundColor: "light-dark(#FCFCFD, #121214)",
		// 44px 自绘顶栏：红绿灯嵌在顶栏左侧，内容从顶栏下方开始。
		TitleBarStyle: mygo.TitleBarHiddenInset,
		Content:       ui.View(st.state.View),
	})
	// 关闭主窗口时真正销毁并置空，避免残留隐藏窗口或随 ⌘Tab 重新弹出；再次打开时按需重建。
	win.OnClosed(func() {
		clearMainWindow(win)
	})
	win.OnFocus(func() {
		if edge != nil {
			edge.reloadMain()
		}
	})
	return win
}

func clearMainWindow(win *mygo.Window) {
	if mainWindow == win {
		mainWindow = nil
	}
}

// configPath 返回用户数据目录下的设置文件。
func configPath() (string, error) {
	// 开发与截图时用一套临时库，不碰真实数据。
	if p := os.Getenv("DAYLINE_CONFIG"); p != "" {
		return p, nil
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", fmt.Errorf("定位设置目录: %w", err)
	}
	return filepath.Join(dir, "config.json"), nil
}

func parseImportFlag(args []string) (string, bool) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--import-obsidian" {
			if i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				return args[i+1], true
			}
			return "", true
		}
		if v, ok := strings.CutPrefix(a, "--import-obsidian="); ok {
			return v, true
		}
	}
	return "", false
}

func runImportObsidian(dir string) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("请提供 Obsidian Timeline 目录路径，例如 --import-obsidian \"/Users/zhouzirui/Documents/Obsidian Vault/Timeline\"")
	}
	ctx := context.Background()
	cfgPath, err := configPath()
	if err != nil {
		return err
	}
	s, err := boot(ctx, cfgPath)
	if err != nil {
		return err
	}
	defer s.store.Close()

	res, err := s.app.ImportObsidianTimeline(ctx, dir)
	if err != nil {
		return err
	}
	fmt.Printf("导入完成：扫描 %d 个文件，新增 %d 条，更新 %d 条，跳过未变化 %d 条\n", res.Files, res.Imported, res.Updated, res.Skipped)
	return nil
}
