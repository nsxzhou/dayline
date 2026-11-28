package view

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
)

// SettingsActions 是设置窗口发起的操作；实现放在 cmd/dayline。
type SettingsActions interface {
	SetLocale(tag string) error
	SetTimeFormat(f TimeFormat) error
	SetOpenAtLogin(open bool) error
	// PickFolder 打开文件夹选择器；message 说明这个文件夹用来做什么。
	PickFolder(title, message string, done func(string, error))
	// Export 开始导出；返回取消函数。
	Export(parent string, progress func(done, total int), done func(app.ExportResult, error)) func()
	// ChangeLibrary 检查目标、必要时复制当前库并切换；返回取消函数。
	ChangeLibrary(target string, progress func(copied, total int64), done func(LibraryChange, error)) func()
}

// LibraryChange 是换库结果。
type LibraryChange struct {
	// OpenedExisting 表示目标本来就是一个 Dayline 库，没有复制。
	OpenedExisting bool
	// OldRoot 是复制换库后保留的旧库路径。
	OldRoot string
}

// SettingsState 是设置窗口的状态。
type SettingsState struct {
	Clock          *ClockPrefs
	Library        string
	LastExport     time.Time
	UnexportedDays int
	OpenAtLogin    bool
	Version        string
	Locale         string // 空表示跟随系统
	Theme          ThemeMode
	Actions        SettingsActions

	langIdx   int
	timeIdx   int
	inited    bool
	busy      string
	busyMode  string
	progress  string
	cancel    func()
	err       string
	loginErr  string
	exportErr string
	notice    string
	exportDir string
	oldRoot   string
	exported  string
}

const settingsLabelW = float32(132)

// Settings 画设置窗口。
func (s *SettingsState) View(c *ui.Context) {
	if !s.inited {
		s.inited = true
		switch s.Locale {
		case "zh-Hans":
			s.langIdx = 1
		case "en":
			s.langIdx = 2
		default:
			s.langIdx = 0
		}
		if s.Clock != nil && s.Clock.Format == TimeFormat12 {
			s.timeIdx = 1
		}
	}
	dark := s.Theme == ThemeDark || (s.Theme == ThemeAuto && c.Theme().Dark)
	pal := PaletteFor(dark)
	c.SetTheme(pal.Theme())
	t := textFor(Lang(c.Locale()))
	w, _ := c.Size()
	if w <= 0 {
		w = 520
	}
	inner := w - 40
	if inner < 400 {
		inner = 400
	}

	canvasBg := pal.Surface
	cardBg := pal.Paper
	if pal.Dark {
		canvasBg = pal.Paper
		cardBg = pal.Surface
	}

	ui.Column(c).Fill().Background(canvasBg).Children(func() {
		ui.Scroll(c).Fill().Padding(20).Children(func() {
			s.section(c, pal, inner, t.general, cardBg, func() {
				s.languageRow(c, t, pal, inner)
				s.rowDivider(c, pal, inner)
				s.timeRow(c, t, pal, inner)
				s.rowDivider(c, pal, inner)
				s.loginRow(c, t, pal, inner)
			})
			s.section(c, pal, inner, t.librarySection, cardBg, func() {
				s.libraryRows(c, t, pal, inner)
			})
			s.section(c, pal, inner, t.exportSection, cardBg, func() {
				s.exportRows(c, t, pal, inner)
			})
			s.section(c, pal, inner, t.about, cardBg, func() {
				ui.Row(c).Width(inner).Padding(11, 14).AlignItems(ui.Center).Children(func() {
					ui.Text(c, t.versionLabel).Width(settingsLabelW).FontSize(13).TextColor(pal.Ink)
					ui.Text(c, s.Version).Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
				})
			})
		})
	})
}

func (s *SettingsState) section(c *ui.Context, pal Palette, width float32, title string, cardBg ui.Color, body func()) {
	ui.Column(c).Width(width).Padding(0, 0, 16, 0).Children(func() {
		ui.Text(c, title).Padding(0, 0, 6, 4).
			FontSize(sizeMeta).FontWeight(500).TextColor(pal.Muted).Role(ui.RoleHeading)
		ui.Column(c).Width(width).Radius(radiusCard).Background(cardBg).Border(1, pal.Border).Children(body)
	})
}

func (s *SettingsState) rowDivider(c *ui.Context, pal Palette, width float32) {
	ui.Box(c).Width(width).Padding(0, 14).Children(func() {
		ui.Box(c).Width(width - 28).Height(1).Background(pal.Border)
	})
}

func (s *SettingsState) languageRow(c *ui.Context, t text, pal Palette, width float32) {
	ui.Row(c).Width(width).Padding(10, 14).AlignItems(ui.Center).Children(func() {
		ui.Text(c, t.language).Width(settingsLabelW).FontSize(13).TextColor(pal.Ink)
		if paperSegmented(c, pal, &s.langIdx, t.systemLanguage, t.simplifiedChinese, t.english) {
			tag := []string{"", "zh-Hans", "en"}[s.langIdx]
			s.Locale = tag
			if err := s.Actions.SetLocale(tag); err != nil {
				s.err = t.settingsLoadFailed
			}
		}
	})
}

func (s *SettingsState) timeRow(c *ui.Context, t text, pal Palette, width float32) {
	ui.Row(c).Width(width).Padding(10, 14).AlignItems(ui.Center).Children(func() {
		ui.Text(c, t.timeFormat).Width(settingsLabelW).FontSize(13).TextColor(pal.Ink)
		if paperSegmented(c, pal, &s.timeIdx, t.hour24, t.hour12) {
			f := TimeFormat24
			if s.timeIdx == 1 {
				f = TimeFormat12
			}
			if s.Clock != nil {
				s.Clock.Format = f
			}
			if err := s.Actions.SetTimeFormat(f); err != nil {
				s.err = t.settingsLoadFailed
			}
		}
	})
}

func (s *SettingsState) loginRow(c *ui.Context, t text, pal Palette, width float32) {
	ui.Column(c).Width(width).Padding(10, 14).Children(func() {
		ui.Row(c).Width(width - 28).AlignItems(ui.Center).Children(func() {
			ui.Text(c, t.openAtLogin).Width(settingsLabelW).FontSize(13).TextColor(pal.Ink).AccessHidden(true)
			if paperSwitch(c, pal, &s.OpenAtLogin, t.openAtLogin) && s.Actions != nil {
				s.loginErr = ""
				if err := s.Actions.SetOpenAtLogin(s.OpenAtLogin); err != nil {
					s.OpenAtLogin = !s.OpenAtLogin
					s.loginErr = t.openAtLoginFailed
				}
			}
		})
		if s.loginErr != "" {
			ui.Text(c, s.loginErr).Width(width - 28).Padding(6, 0, 0, settingsLabelW).FontSize(sizeMeta).
				LineHeight(1.4).TextColor(pal.Danger)
		}
	})
}

func (s *SettingsState) libraryRows(c *ui.Context, t text, pal Palette, width float32) {
	innerW := width - 28
	valW := innerW - settingsLabelW
	ui.Column(c).Width(width).Padding(11, 14).Children(func() {
		ui.Row(c).Width(innerW).AlignItems(ui.Start).Children(func() {
			ui.Text(c, t.libraryLocation).Width(settingsLabelW).Padding(2, 0, 0, 0).FontSize(13).TextColor(pal.Ink)
			ui.Column(c).Width(valW).Gap(8).Children(func() {
				ui.Text(c, s.Library).Width(valW).Font(fontMono).FontSize(sizeMeta).
					LineHeight(1.45).TextColor(pal.Muted)
				ui.Row(c).Width(valW).AlignItems(ui.Center).Children(func() {
					s.plainLink(c, t.showInFinder, pal, func() { revealPath(c, s.Library) })
					ui.Box(c).Grow(1)
					if s.busy == "" {
						s.linkButton(c, t.change, pal, func() {
							s.Actions.PickFolder(t.chooseLibraryFolder, "", func(path string, err error) {
								if err != nil || path == "" {
									return
								}
								s.startLibraryChange(c, path)
							})
						})
					}
				})
			})
		})
		if s.busyMode == "copy" {
			s.progressRow(c, t, pal, innerW)
		}
		if s.err != "" {
			ui.Text(c, s.err).Width(innerW).Padding(8, 0, 0, settingsLabelW).FontSize(sizeMeta).
				LineHeight(1.4).TextColor(pal.Danger)
		}
		if s.oldRoot != "" {
			ui.Column(c).Width(innerW).Padding(10, 0, 0, settingsLabelW).Gap(4).Children(func() {
				ui.Text(c, t.oldLibraryRemains(s.oldRoot)).Width(valW).Font(fontMono).
					FontSize(sizeMeta).LineHeight(1.4).TextColor(pal.Muted)
				s.plainLink(c, t.showInFinder, pal, func() { revealPath(c, s.oldRoot) })
			})
		}
	})
}

func (s *SettingsState) exportRows(c *ui.Context, t text, pal Palette, width float32) {
	innerW := width - 28
	ui.Column(c).Width(width).Padding(10, 14).Children(func() {
		ui.Row(c).Width(innerW).AlignItems(ui.Center).Children(func() {
			ui.Text(c, t.lastExport).Width(settingsLabelW).FontSize(13).TextColor(pal.Ink)
			last := t.never
			if !s.LastExport.IsZero() {
				lang := string(Lang(c.Locale()))
				f := TimeFormat24
				if s.Clock != nil && s.Clock.Format != "" {
					f = s.Clock.Format
				}
				last = i18n.FormatDate(lang, s.LastExport, i18n.DateOptions{Skeleton: "yMMMd"}) +
					" " + formatClock(s.LastExport, f, lang)
			}
			ui.Text(c, last).Grow(1).Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
			if s.busy == "" {
				s.linkButton(c, t.exportAction, pal, func() {
					s.Actions.PickFolder(t.chooseExportFolder, t.exportNote, func(path string, err error) {
						if err != nil || path == "" {
							return
						}
						s.startExport(c, path)
					})
				})
			}
		})
		if s.busyMode == "export" {
			s.progressRow(c, t, pal, innerW)
		}
		if s.UnexportedDays > 0 && s.busy == "" {
			ui.Text(c, t.unexportedDays(s.UnexportedDays)).Width(innerW).Padding(6, 0, 0, settingsLabelW).
				FontSize(sizeMeta).TextColor(pal.Muted)
		}
		if s.notice != "" {
			ui.Row(c).Width(innerW).AlignItems(ui.Center).Gap(12).Padding(8, 0, 0, settingsLabelW).Children(func() {
				ui.Text(c, s.notice).Grow(1).FontSize(sizeMeta).LineHeight(1.4).TextColor(pal.Muted)
				if s.exportDir != "" {
					s.linkButton(c, t.showInFinder, pal, func() { revealPath(c, s.exportDir) })
				}
			})
		}
		if s.exportErr != "" {
			ui.Text(c, s.exportErr).Width(innerW).Padding(8, 0, 0, settingsLabelW).FontSize(sizeMeta).
				LineHeight(1.4).TextColor(pal.Danger)
		}
	})
}

// progressRow 是复制/导出的进度与取消。
func (s *SettingsState) progressRow(c *ui.Context, t text, pal Palette, width float32) {
	ui.Row(c).Width(width).AlignItems(ui.Center).Padding(8, 0, 0, settingsLabelW).Gap(8).Children(func() {
		ui.Text(c, s.busy).FontSize(sizeMeta).TextColor(pal.Muted)
		if s.progress != "" {
			ui.Text(c, s.progress).Font(fontMono).FontSize(sizeMeta).TextColor(pal.Muted)
		}
		if s.cancel != nil {
			s.linkButton(c, t.cancel, pal, func() {
				s.cancel()
				s.cancel = nil
			})
		}
	})
}

// plainLink 是设置页里的文字链接：没有边框，hover 时清晰高亮并下划线。
func (s *SettingsState) plainLink(c *ui.Context, label string, pal Palette, fn func()) ui.Element {
	b := ui.ButtonBase(c).Height(controlHit).Padding(0, 2).Label(label).Cursor(ui.CursorPointer)
	hover := b.Hovered()
	pressed := b.Pressed()
	targetColor := pal.Muted
	if pressed {
		targetColor = pal.Accent
	} else if hover {
		targetColor = pal.Ink
	}
	color := b.AnimateColor("plain-link", targetColor, hoverAnim)
	b = pressFeedback(b)
	b.Children(func() {
		txt := ui.Text(c, label).FontSize(sizeSmall).TextColor(color)
		if hover || pressed {
			txt.Underline()
		}
	})
	if b.Clicked() {
		fn()
	}
	return b
}

// linkButton 是设置页里的柔和圆角按钮。
func (s *SettingsState) linkButton(c *ui.Context, label string, pal Palette, fn func()) {
	b := ui.ButtonBase(c).Height(controlButton).Padding(0, 12).Radius(radiusControl).
		Label(label)
	b = filledButtonHover(b, pal, true)
	b = paperFocus(b, pal)
	b.Children(func() {
		ui.Text(c, label).FontSize(sizeSmall).FontWeight(500).TextColor(pal.Ink)
	})
	if b.Clicked() {
		fn()
	}
}

func (s *SettingsState) startExport(c *ui.Context, parent string) {
	if s.Actions == nil || s.busy != "" {
		return
	}
	s.busy = s.textFor(c).exportAction
	s.busyMode = "export"
	s.exportErr = ""
	s.notice = ""
	s.progress = ""
	s.cancel = s.Actions.Export(parent, func(d, total int) {
		s.progress = fmt.Sprintf("%d / %d", d, total)
		c.Invalidate()
	}, func(res app.ExportResult, err error) {
		s.busy = ""
		s.busyMode = ""
		s.cancel = nil
		s.progress = ""
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				s.exportErr = s.textFor(c).exportFailed
			}
			c.Invalidate()
			return
		}
		s.LastExport = time.Now()
		s.UnexportedDays = 0
		s.exportDir = res.Dir
		s.notice = s.textFor(c).exportSuccess(res.Days, res.Entries)
		c.Invalidate()
	})
}

func (s *SettingsState) startLibraryChange(c *ui.Context, target string) {
	if s.Actions == nil || s.busy != "" {
		return
	}
	s.busy = s.textFor(c).copyingLibrary
	s.busyMode = "copy"
	s.err = ""
	s.notice = ""
	s.oldRoot = ""
	s.progress = ""
	s.cancel = s.Actions.ChangeLibrary(target, func(copied, total int64) {
		s.progress = sizeLabel(copied) + " / " + sizeLabel(total)
		c.Invalidate()
	}, func(res LibraryChange, err error) {
		s.busy = ""
		s.busyMode = ""
		s.cancel = nil
		s.progress = ""
		if err != nil {
			if errors.Is(err, context.Canceled) {
				c.Invalidate()
				return
			}
			s.err = s.copyError(c, err)
			c.Invalidate()
			return
		}
		s.Library = target
		if res.OldRoot != "" {
			s.oldRoot = res.OldRoot
		}
		c.Invalidate()
	})
}

func (s *SettingsState) copyError(c *ui.Context, err error) string {
	t := s.textFor(c)
	switch {
	case errors.Is(err, app.ErrUnsafeLocation):
		return t.unsafePath
	case errors.Is(err, app.ErrTargetNotEmpty):
		return t.folderNotEmpty
	}
	return t.libraryCopyGeneric
}

func (s *SettingsState) textFor(c *ui.Context) text { return textFor(Lang(c.Locale())) }

func revealPath(c *ui.Context, path string) {
	if path == "" {
		return
	}
	c.OpenURL((&url.URL{Scheme: "file", Path: path}).String())
}
