package view

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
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

	signals *settingsSignals
}

type settingsSignals struct {
	theme          *ui.Signal[ThemeMode]
	langIdx        *ui.Signal[int]
	timeIdx        *ui.Signal[int]
	openAtLogin    *ui.Signal[bool]
	library        *ui.Signal[string]
	lastExport     *ui.Signal[time.Time]
	unexportedDays *ui.Signal[int]
	busy           *ui.Signal[string]
	busyMode       *ui.Signal[string]
	progress       *ui.Signal[string]
	hasCancel      *ui.Signal[bool]
	cancel         func()
	err            *ui.Signal[string]
	loginErr       *ui.Signal[string]
	exportErr      *ui.Signal[string]
	notice         *ui.Signal[string]
	exportDir      *ui.Signal[string]
	oldRoot        *ui.Signal[string]
}

func (s *SettingsState) sig() *settingsSignals {
	if s.signals != nil {
		return s.signals
	}
	langIdx := 0
	switch s.Locale {
	case "zh-Hans":
		langIdx = 1
	case "en":
		langIdx = 2
	}
	timeIdx := 0
	if s.Clock != nil && s.Clock.Peek() == TimeFormat12 {
		timeIdx = 1
	}
	s.signals = &settingsSignals{
		theme:          ui.NewSignal(s.Theme),
		langIdx:        ui.NewSignal(langIdx),
		timeIdx:        ui.NewSignal(timeIdx),
		openAtLogin:    ui.NewSignal(s.OpenAtLogin),
		library:        ui.NewSignal(s.Library),
		lastExport:     ui.NewSignal(s.LastExport),
		unexportedDays: ui.NewSignal(s.UnexportedDays),
		busy:           ui.NewSignal(""),
		busyMode:       ui.NewSignal(""),
		progress:       ui.NewSignal(""),
		hasCancel:      ui.NewSignal(false),
		err:            ui.NewSignal(""),
		loginErr:       ui.NewSignal(""),
		exportErr:      ui.NewSignal(""),
		notice:         ui.NewSignal(""),
		exportDir:      ui.NewSignal(""),
		oldRoot:        ui.NewSignal(""),
	}
	return s.signals
}

// SetTheme 更新设置窗口主题模式。
func (s *SettingsState) SetTheme(mode ThemeMode) {
	s.Theme = mode
	if s.signals != nil {
		s.signals.theme.Set(mode)
	}
}

// SetExportDone 更新设置窗口的最近导出时间与未导出天数。
func (s *SettingsState) SetExportDone(at time.Time, unexported int) {
	s.LastExport = at
	s.UnexportedDays = unexported
	if s.signals != nil {
		s.signals.lastExport.Set(at)
		s.signals.unexportedDays.Set(unexported)
	}
}

// SetUnexportedDays 更新设置窗口的未导出天数。
func (s *SettingsState) SetUnexportedDays(n int) {
	s.UnexportedDays = n
	if s.signals != nil {
		s.signals.unexportedDays.Set(n)
	}
}

// SetLibraryInfo 在切换数据库后更新设置窗口展示的路径与导出摘要。
func (s *SettingsState) SetLibraryInfo(lib string, unexported int, lastExport time.Time) {
	s.Library = lib
	s.UnexportedDays = unexported
	s.LastExport = lastExport
	if s.signals != nil {
		s.signals.library.Set(lib)
		s.signals.unexportedDays.Set(unexported)
		s.signals.lastExport.Set(lastExport)
	}
}

const settingsLabelW = float32(132)

// View 画设置窗口。
func (s *SettingsState) View() {
	c := ui.Current()
	sig := s.sig()
	applyWindowTheme(c, sig.theme)
	texts := textsMemoForLocale(c, nil)
	installChromePolish(c, texts)

	innerW := ui.NewMemo(func() float32 {
		w := c.Size().Get().Width
		if w <= 0 {
			w = 520
		}
		inner := w - 40
		if inner < 400 {
			return 400
		}
		return inner
	})

	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(colSettingsCanvas)).Children(func() {
		ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(20)).Children(func() {
			s.section(innerW, func() string { return texts.Get().general }, func() {
				s.languageRow(texts, innerW)
				s.rowDivider(innerW)
				s.timeRow(texts, innerW)
				s.rowDivider(innerW)
				s.loginRow(texts, innerW)
			})
			s.section(innerW, func() string { return texts.Get().librarySection }, func() {
				s.libraryRows(texts, innerW)
			})
			s.section(innerW, func() string { return texts.Get().exportSection }, func() {
				s.exportRows(c, texts, innerW)
			})
			s.section(innerW, func() string { return texts.Get().about }, func() {
				ui.Row().Style(style.Width(innerW), style.Padding(11, 14), style.Align(style.Center)).Children(func() {
					ui.Text(func() string { return texts.Get().versionLabel }).
						Style(style.Width(settingsLabelW), style.FontSize(13), style.TextColor(style.Palette.Text))
					ui.Text(s.Version).
						Style(styleMonoNum, style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
				})
			})
		})
	})
}

func (s *SettingsState) section(width *ui.Memo[float32], title func() string, body func()) {
	ui.Column().Style(style.Width(width), style.Padding(0, 0, 16, 0)).Children(func() {
		ui.Text(title).Style(style.Padding(0, 0, 6, 4), style.FontSize(sizeMeta), style.FontWeight(style.Medium), style.TextColor(style.Palette.TextMuted)).Role(ui.RoleHeading)
		ui.Column().Style(
			style.Width(width),
			style.Radius(radiusCard),
			style.Background(colSettingsCard),
			style.BorderWidth(1),
			style.BorderColor(style.Palette.Border),
			style.Shadow(
				style.BoxShadow{Y: 1, Blur: 4, Color: colCardShadow},
				style.BoxShadow{Y: 1, Blur: 0, Color: colTopHighlight, Inset: true},
			),
		).Children(body)
	})
}

func (s *SettingsState) rowDivider(width *ui.Memo[float32]) {
	ui.Box().Style(style.Width(width), style.Padding(0, 14)).Children(func() {
		ui.Box().Style(style.Width(func() float32 { return width.Get() - 28 }), style.Height(1), style.Background(style.Palette.Border))
	})
}

func (s *SettingsState) languageRow(texts *ui.Memo[text], width *ui.Memo[float32]) {
	sig := s.sig()
	ui.Row().Style(style.Width(width), style.Padding(10, 14), style.Align(style.Center)).Children(func() {
		ui.Text(func() string { return texts.Get().language }).
			Style(style.Width(settingsLabelW), style.FontSize(13), style.TextColor(style.Palette.Text))
		paperSegmented(sig.langIdx, func(idx int) {
			tag := []string{"", "zh-Hans", "en"}[idx]
			s.Locale = tag
			if s.Actions != nil {
				if err := s.Actions.SetLocale(tag); err != nil {
					sig.err.Set(texts.Peek().settingsLoadFailed)
				}
			}
		},
			func() string { return texts.Get().systemLanguage },
			func() string { return texts.Get().simplifiedChinese },
			func() string { return texts.Get().english },
		)
	})
}

func (s *SettingsState) timeRow(texts *ui.Memo[text], width *ui.Memo[float32]) {
	sig := s.sig()
	ui.Row().Style(style.Width(width), style.Padding(10, 14), style.Align(style.Center)).Children(func() {
		ui.Text(func() string { return texts.Get().timeFormat }).
			Style(style.Width(settingsLabelW), style.FontSize(13), style.TextColor(style.Palette.Text))
		paperSegmented(sig.timeIdx, func(idx int) {
			f := TimeFormat24
			if idx == 1 {
				f = TimeFormat12
			}
			if s.Clock != nil {
				s.Clock.Set(f)
			}
			if s.Actions != nil {
				if err := s.Actions.SetTimeFormat(f); err != nil {
					sig.err.Set(texts.Peek().settingsLoadFailed)
				}
			}
		},
			func() string { return texts.Get().hour24 },
			func() string { return texts.Get().hour12 },
		)
	})
}

func (s *SettingsState) loginRow(texts *ui.Memo[text], width *ui.Memo[float32]) {
	sig := s.sig()
	ui.Column().Style(style.Width(width), style.Padding(10, 14)).Children(func() {
		ui.Row().Style(style.Width(func() float32 { return width.Get() - 28 }), style.Align(style.Center)).Children(func() {
			ui.Text(func() string { return texts.Get().openAtLogin }).
				Style(style.Width(settingsLabelW), style.FontSize(13), style.TextColor(style.Palette.Text)).AccessHidden(true)
			paperSwitch(sig.openAtLogin, func() string { return texts.Get().openAtLogin }, func(on bool) {
				s.OpenAtLogin = on
				if s.Actions == nil {
					return
				}
				sig.loginErr.Set("")
				if err := s.Actions.SetOpenAtLogin(on); err != nil {
					s.OpenAtLogin = !on
					sig.openAtLogin.Set(!on)
					sig.loginErr.Set(texts.Peek().openAtLoginFailed)
				}
			})
		})
		ui.Show(func() bool { return sig.loginErr.Get() != "" }, func() {
			ui.Text(sig.loginErr).Style(
				style.Width(func() float32 { return width.Get() - 28 }),
				style.Padding(6, 0, 0, settingsLabelW),
				style.FontSize(sizeMeta), style.LineHeight(1.4),
				style.TextColor(style.Palette.Danger),
			)
		})
	})
}

func (s *SettingsState) libraryRows(texts *ui.Memo[text], width *ui.Memo[float32]) {
	sig := s.sig()
	innerW := func() float32 { return width.Get() - 28 }
	valW := func() float32 { return innerW() - settingsLabelW }

	ui.Column().Style(style.Width(width), style.Padding(11, 14)).Children(func() {
		ui.Row().Style(style.Width(innerW), style.Align(style.Start)).Children(func() {
			ui.Text(func() string { return texts.Get().libraryLocation }).
				Style(style.Width(settingsLabelW), style.Padding(2, 0, 0, 0), style.FontSize(13), style.TextColor(style.Palette.Text))
			ui.Column().Style(style.Width(valW), style.Gap(8)).Children(func() {
				ui.Text(sig.library).Style(style.Width(valW), style.Font(fontMono), style.FontSize(sizeMeta), style.LineHeight(1.45), style.TextColor(style.Palette.TextMuted))
				ui.Row().Style(style.Width(valW), style.Align(style.Center)).Children(func() {
					s.plainLink(func() string { return texts.Get().showInFinder }, func() { revealPath(sig.library.Peek()) })
					ui.Box().Style(style.Grow(1))
					ui.Show(func() bool { return sig.busy.Get() == "" }, func() {
						s.linkButton(func() string { return texts.Get().change }, func() {
							if s.Actions == nil {
								return
							}
							t := texts.Peek()
							s.Actions.PickFolder(t.chooseLibraryFolder, "", func(path string, err error) {
								if err != nil || path == "" {
									return
								}
								s.startLibraryChange(path)
							})
						})
					})
				})
			})
		})

		ui.Show(func() bool { return sig.busyMode.Get() == "copy" }, func() {
			s.progressRow(texts, innerW)
		})

		ui.Show(func() bool { return sig.err.Get() != "" }, func() {
			ui.Text(sig.err).Style(
				style.Width(innerW), style.Padding(8, 0, 0, settingsLabelW),
				style.FontSize(sizeMeta), style.LineHeight(1.4), style.TextColor(style.Palette.Danger),
			)
		})

		ui.Show(func() bool { return sig.oldRoot.Get() != "" }, func() {
			ui.Column().Style(style.Width(innerW), style.Padding(10, 0, 0, settingsLabelW), style.Gap(4)).Children(func() {
				ui.Text(func() string { return texts.Get().oldLibraryRemains(sig.oldRoot.Get()) }).
					Style(style.Width(valW), style.Font(fontMono), style.FontSize(sizeMeta), style.LineHeight(1.4), style.TextColor(style.Palette.TextMuted))
				s.plainLink(func() string { return texts.Get().showInFinder }, func() { revealPath(sig.oldRoot.Peek()) })
			})
		})
	})
}

func (s *SettingsState) exportRows(c *ui.Context, texts *ui.Memo[text], width *ui.Memo[float32]) {
	sig := s.sig()
	innerW := func() float32 { return width.Get() - 28 }

	ui.Column().Style(style.Width(width), style.Padding(10, 14)).Children(func() {
		ui.Row().Style(style.Width(innerW), style.Align(style.Center)).Children(func() {
			ui.Text(func() string { return texts.Get().lastExport }).
				Style(style.Width(settingsLabelW), style.FontSize(13), style.TextColor(style.Palette.Text))

			ui.Text(func() string {
				t := texts.Get()
				lastAt := sig.lastExport.Get()
				if lastAt.IsZero() {
					return t.never
				}
				lang := string(t.lang)
				if loc := c.Locale(); loc != "" {
					lang = loc
				}
				f := TimeFormat24
				if s.Clock != nil {
					if cur := s.Clock.Get(); cur != "" {
						f = cur
					}
				}
				return i18n.FormatDate(lang, lastAt, i18n.DateOptions{Skeleton: "yMMMd"}) +
					" " + formatClock(lastAt, f, lang)
			}).Style(styleMonoNum, style.Grow(1), style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))

			ui.Show(func() bool { return sig.busy.Get() == "" }, func() {
				s.linkButton(func() string { return texts.Get().exportAction }, func() {
					if s.Actions == nil {
						return
					}
					t := texts.Peek()
					s.Actions.PickFolder(t.chooseExportFolder, t.exportNote, func(path string, err error) {
						if err != nil || path == "" {
							return
						}
						s.startExport(path)
					})
				})
			})
		})

		ui.Show(func() bool { return sig.busyMode.Get() == "export" }, func() {
			s.progressRow(texts, innerW)
		})

		ui.Show(func() bool { return sig.unexportedDays.Get() > 0 && sig.busy.Get() == "" }, func() {
			ui.Row().Style(style.Width(innerW), style.Padding(8, 0, 0, settingsLabelW)).Children(func() {
				ui.Box().Style(style.Padding(3, 8), style.Radius(radiusPill), style.Background(colWarnBg)).Children(func() {
					ui.Text(func() string {
						return texts.Get().unexportedDays(sig.unexportedDays.Get())
					}).Style(styleTabularNum, style.FontSize(sizeMeta), style.FontWeight(style.Medium), style.TextColor(style.Palette.Warning))
				})
			})
		})

		ui.Show(func() bool { return sig.notice.Get() != "" }, func() {
			ui.Row().Style(style.Width(innerW), style.Align(style.Center), style.Gap(12), style.Padding(8, 0, 0, settingsLabelW)).Children(func() {
				ui.Text(sig.notice).Style(style.Grow(1), style.FontSize(sizeMeta), style.LineHeight(1.4), style.TextColor(style.Palette.TextMuted))
				ui.Show(func() bool { return sig.exportDir.Get() != "" }, func() {
					s.linkButton(func() string { return texts.Get().showInFinder }, func() { revealPath(sig.exportDir.Peek()) })
				})
			})
		})

		ui.Show(func() bool { return sig.exportErr.Get() != "" }, func() {
			ui.Text(sig.exportErr).Style(
				style.Width(innerW), style.Padding(8, 0, 0, settingsLabelW),
				style.FontSize(sizeMeta), style.LineHeight(1.4), style.TextColor(style.Palette.Danger),
			)
		})
	})
}

// progressRow 是复制/导出的进度与取消。
func (s *SettingsState) progressRow(texts *ui.Memo[text], width func() float32) {
	sig := s.sig()
	ui.Row().Style(style.Width(width), style.Align(style.Center), style.Padding(8, 0, 0, settingsLabelW), style.Gap(8)).Children(func() {
		ui.Text(sig.busy).Style(style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
		ui.Show(func() bool { return sig.progress.Get() != "" }, func() {
			ui.Text(sig.progress).Style(style.Font(fontMono), style.FontSize(sizeMeta), style.TextColor(style.Palette.TextMuted))
		})
		ui.Show(sig.hasCancel, func() {
			s.linkButton(func() string { return texts.Get().cancel }, func() {
				if sig.cancel != nil {
					sig.cancel()
					sig.cancel = nil
				}
				sig.hasCancel.Set(false)
			})
		})
	})
}

// plainLink 是设置页里的轻量可点动作按钮，统一与主界面一致的胶囊手势与微底色提示。
func (s *SettingsState) plainLink[V ui.StringValue](label V, fn func()) ui.Element {
	return textButton(label, label).OnClick(fn)
}

// linkButton 是设置页里的柔和圆角按钮。
func (s *SettingsState) linkButton[V ui.StringValue](label V, fn func()) {
	ui.ButtonBase().
		Style(style.Height(controlButton), style.Padding(0, 12), style.Radius(radiusControl), styleFilledButtonHover).
		FocusRingOffset(-1).
		Label(label).
		OnClick(fn).
		Children(func() {
			ui.Text(label).Style(style.FontSize(sizeSmall), style.FontWeight(style.Medium), style.TextColor(style.Palette.Text))
		})
}

func (s *SettingsState) startExport(parent string) {
	sig := s.sig()
	if s.Actions == nil || sig.busy.Peek() != "" {
		return
	}
	sig.busy.Set(s.textFor().exportAction)
	sig.busyMode.Set("export")
	sig.exportErr.Set("")
	sig.notice.Set("")
	sig.progress.Set("")
	sig.cancel = s.Actions.Export(parent, func(d, total int) {
		sig.progress.Set(fmt.Sprintf("%d / %d", d, total))
	}, func(res app.ExportResult, err error) {
		sig.busy.Set("")
		sig.busyMode.Set("")
		sig.cancel = nil
		sig.hasCancel.Set(false)
		sig.progress.Set("")
		if err != nil {
			if !errors.Is(err, context.Canceled) {
				sig.exportErr.Set(s.textFor().exportFailed)
			}
			return
		}
		s.SetExportDone(time.Now(), 0)
		sig.exportDir.Set(res.Dir)
		sig.notice.Set(s.textFor().exportSuccess(res.Days, res.Entries))
	})
	sig.hasCancel.Set(sig.cancel != nil)
}

func (s *SettingsState) startLibraryChange(target string) {
	sig := s.sig()
	if s.Actions == nil || sig.busy.Peek() != "" {
		return
	}
	sig.busy.Set(s.textFor().copyingLibrary)
	sig.busyMode.Set("copy")
	sig.err.Set("")
	sig.notice.Set("")
	sig.oldRoot.Set("")
	sig.progress.Set("")
	sig.cancel = s.Actions.ChangeLibrary(target, func(copied, total int64) {
		sig.progress.Set(sizeLabel(copied) + " / " + sizeLabel(total))
	}, func(res LibraryChange, err error) {
		sig.busy.Set("")
		sig.busyMode.Set("")
		sig.cancel = nil
		sig.hasCancel.Set(false)
		sig.progress.Set("")
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return
			}
			sig.err.Set(s.copyError(err))
			return
		}
		s.Library = target
		sig.library.Set(target)
		if res.OldRoot != "" {
			sig.oldRoot.Set(res.OldRoot)
		}
	})
	sig.hasCancel.Set(sig.cancel != nil)
}

func (s *SettingsState) copyError(err error) string {
	t := s.textFor()
	switch {
	case errors.Is(err, app.ErrUnsafeLocation):
		return t.unsafePath
	case errors.Is(err, app.ErrTargetNotEmpty):
		return t.folderNotEmpty
	}
	return t.libraryCopyGeneric
}

func (s *SettingsState) textFor() text {
	if c := ui.Current(); c != nil {
		if loc := c.Locale(); loc != "" {
			return textFor(Lang(loc))
		}
	}
	return textFor(Lang(i18n.Locale()))
}

func revealPath(path string) {
	c := ui.Current()
	if path == "" || c == nil {
		return
	}
	c.OpenURL((&url.URL{Scheme: "file", Path: path}).String())
}
