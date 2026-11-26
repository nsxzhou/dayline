package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/zhouzirui/dayline/internal/config"
	"github.com/zhouzirui/dayline/internal/view"
)

var (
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
	mygo.RunOnMain(f)
}

func main() {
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

	// 第二次启动时把已有窗口叫到前台；M3 会改成显示边缘面板。
	mygo.App.OnSecondInstance(func([]string, string) {
		if mainWindow != nil {
			mainWindow.Show()
			mainWindow.Focus()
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
		mainWindow = newMainWindow(sess)
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	if sess != nil {
		// 退出前把最后一刻的草稿也落盘，并等后台写入结束再关库。
		sess.app.SaveDraftAsync(context.Background(), sess.state.Draft, sess.state.DraftTags(), nil)
		sess.app.Wait()
		if err := sess.store.Close(); err != nil {
			log.Printf("dayline: 关闭库: %v", err)
		}
	}
}

// newMainWindow 用会话状态建主窗口。换库时也走这里。
func newMainWindow(st *session) *mygo.Window {
	return mygo.NewWindow(mygo.WindowOptions{
		Title:     "Dayline",
		Width:     760,
		Height:    820,
		MinWidth:  480,
		MinHeight: 600,
		StateKey:  "main",
		// 44px 自绘顶栏：红绿灯嵌在顶栏左侧，内容从顶栏下方开始。
		TitleBarStyle: mygo.TitleBarHiddenInset,
		Content:       ui.View(st.state.View),
	})
}

// configPath 返回用户数据目录下的设置文件。
func configPath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", fmt.Errorf("定位设置目录: %w", err)
	}
	return filepath.Join(dir, "config.json"), nil
}
