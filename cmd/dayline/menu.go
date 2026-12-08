package main

import (
	"github.com/egoist/mygo"

	"github.com/nsxzhou/dayline/internal/view"
	"github.com/nsxzhou/dayline/locales"
)

// installMenu 注册原生 macOS 应用菜单栏，并在切换语言时重建。
func installMenu() {
	mygo.App.SetMenu(buildAppMenu())
}

func buildAppMenu() *mygo.Menu {
	return mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "Dayline",
			Submenu: []*mygo.MenuItem{
				{
					Label: locales.AboutDayline(),
					Click: func(*mygo.MenuItem, *mygo.Window) {
						mygo.App.ShowAboutPanel(mygo.AboutPanelOptions{
							ApplicationName:    "Dayline",
							ApplicationVersion: mygo.App.Version(),
						})
					},
				},
				mygo.Separator(),
				{
					Label:       locales.SettingsAction(),
					Accelerator: "CmdOrCtrl+,",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						openSettingsWindow()
					},
				},
				mygo.Separator(),
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				mygo.Separator(),
				{Role: mygo.RoleQuit},
			},
		},
		{
			Label: locales.MenuFile(),
			Submenu: []*mygo.MenuItem{
				{
					Label:       locales.ExportLibraryMenu(),
					Accelerator: "CmdOrCtrl+Shift+E",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						triggerMainMenuAction(view.MenuExport)
					},
				},
				mygo.Separator(),
				{Role: mygo.RoleClose},
			},
		},
		{
			Label: locales.MenuEdit(),
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleUndo},
				{Role: mygo.RoleRedo},
				mygo.Separator(),
				{Role: mygo.RoleCut},
				{Role: mygo.RoleCopy},
				{Role: mygo.RolePaste},
				{Role: mygo.RoleSelectAll},
				mygo.Separator(),
				{
					Label:       locales.Search() + "…",
					Accelerator: "CmdOrCtrl+F",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						triggerMainMenuAction(view.MenuSearch)
					},
				},
			},
		},
		{
			Label: locales.MenuView(),
			Submenu: []*mygo.MenuItem{
				{
					Label:       locales.JumpToDate() + "…",
					Accelerator: "CmdOrCtrl+K",
					Click: func(*mygo.MenuItem, *mygo.Window) {
						triggerMainMenuAction(view.MenuCalendar)
					},
				},
				{
					Label: locales.FilterByTag(),
					Click: func(*mygo.MenuItem, *mygo.Window) {
						triggerMainMenuAction(view.MenuFilter)
					},
				},
				{
					Label: locales.RecycleBin(),
					Click: func(*mygo.MenuItem, *mygo.Window) {
						triggerMainMenuAction(view.MenuTrash)
					},
				},
				mygo.Separator(),
				{
					Label: locales.ToggleEdgePanel(),
					Click: func(*mygo.MenuItem, *mygo.Window) {
						if edge != nil {
							edge.togglePanel()
						}
					},
				},
			},
		},
		{
			Label: locales.MenuWindow(),
			Role:  mygo.RoleWindowMenu,
		},
	})
}

func triggerMainMenuAction(action view.MenuAction) {
	if sess == nil {
		return
	}
	if edge != nil {
		edge.showMain()
	} else {
		if mainWindow == nil {
			mainWindow = newMainWindow(sess)
		}
		mainWindow.Show()
		mainWindow.Focus()
	}
	if mainWindow != nil {
		mainWindow.Update(func() {
			sess.state.QueueMenuAction(action)
		})
	} else {
		sess.state.QueueMenuAction(action)
	}
}
