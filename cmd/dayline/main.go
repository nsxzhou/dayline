package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

var mainWindow *mygo.Window

func main() {
	// 第二个实例只把命令行转给第一个，自己不启动。
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	ctx := context.Background()
	cfgPath, cfgErr := configPath()

	var (
		sess    *session
		bootErr error
	)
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
		mainWindow = mygo.NewWindow(mygo.WindowOptions{
			Title:     "Dayline",
			Width:     760,
			Height:    820,
			MinWidth:  480,
			MinHeight: 600,
			StateKey:  "main",
			Content:   ui.View(sess.state.View),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
	if sess != nil {
		if err := sess.store.Close(); err != nil {
			log.Printf("dayline: 关闭库: %v", err)
		}
	}
}

// configPath 返回用户数据目录下的设置文件。
func configPath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", fmt.Errorf("定位设置目录: %w", err)
	}
	return filepath.Join(dir, "config.json"), nil
}
