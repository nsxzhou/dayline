package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/nsxzhou/dayline/internal/app"
	"github.com/nsxzhou/dayline/internal/config"
	"github.com/nsxzhou/dayline/internal/library"
	"github.com/nsxzhou/dayline/internal/model"
	"github.com/nsxzhou/dayline/internal/store"
	"github.com/nsxzhou/dayline/internal/view"
)

// session 是启动完成后交给窗口的全部依赖。
type session struct {
	store *store.Store
	app   *app.App
	state view.State
}

// boot 读设置、定库位置，然后打开它。
//
// 启动顺序固定：配置 → 开库 → 迁移 → 草稿 → 时间线 → 窗口。
// 任何一步失败都返回错误，由调用方在 app 线程里弹对话框而不是进界面。
func boot(ctx context.Context, cfgPath string) (*session, error) {
	cfgFile = cfgPath
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	if cfg.Library == "" {
		root, err := library.DefaultRoot()
		if err != nil {
			return nil, err
		}
		cfg.Library = root
		if err := cfg.Save(cfgPath); err != nil {
			return nil, err
		}
	}
	appCfg = cfg
	if cfg.TimeFormat == string(view.TimeFormat12) {
		clockPrefs.Format = view.TimeFormat12
	} else {
		clockPrefs.Format = view.TimeFormat24
	}
	return openSession(ctx, cfg)
}

// openSession 打开库并取好首屏数据；它不碰界面，测试可以直接调用。
func openSession(ctx context.Context, cfg config.Config) (*session, error) {
	if cfg.TimeFormat == string(view.TimeFormat12) {
		clockPrefs.Format = view.TimeFormat12
	} else {
		clockPrefs.Format = view.TimeFormat24
	}
	if cfg.Library == "" {
		return nil, fmt.Errorf("启动: 没有库位置: %w", config.ErrNoLibrary)
	}
	lib, err := library.Open(cfg.Library)
	if err != nil {
		return nil, err
	}
	st, err := store.Open(ctx, lib.DBPath())
	if err != nil {
		return nil, err
	}
	if err := st.Migrate(ctx); err != nil {
		st.Close()
		return nil, err
	}
	a := app.New(st, lib, app.Options{Post: postToMain})

	draft, err := a.DraftState(ctx)
	if err != nil {
		st.Close()
		return nil, err
	}
	tags, err := a.Tags(ctx)
	if err != nil {
		st.Close()
		return nil, err
	}
	now := time.Now()
	page, err := a.Timeline(ctx, model.DayOf(now), nil, app.TimelinePageSize)
	if err != nil {
		st.Close()
		return nil, err
	}
	var lastExp time.Time
	if cfg.LastExportUnix > 0 {
		lastExp = time.UnixMilli(cfg.LastExportUnix)
	}
	unexported, err := a.UnexportedDays(ctx, lastExp)
	if err != nil {
		st.Close()
		return nil, err
	}
	return &session{
		store: st,
		app:   a,
		state: view.State{
			Entries:        page.Entries,
			Next:           page.Next,
			Draft:          draft.Body,
			ComposerTags:   view.TagsFromNames(draft.Tags),
			Tags:           tags,
			Now:            now,
			Theme:          view.ThemeAuto,
			Live:           true,
			Clock:          clockPrefs,
			UnexportedDays: unexported,
			Actions:        viewActions{a},
		},
	}, nil
}

// viewActions 把视图的提交与草稿回调接到用例层。
type viewActions struct{ app *app.App }

func (v viewActions) Capture(body string, tags []string, staged []app.Staged, done func(app.EntryView, error)) {
	v.app.CaptureAsync(context.Background(), app.CaptureCmd{Body: body, Tags: tags, Staged: staged}, done)
}

func (v viewActions) SaveDraft(body string, tags []string, done func(error)) {
	v.app.SaveDraftAsync(context.Background(), body, tags, done)
}

func (v viewActions) ToggleTask(id string, line int, checked bool, done func(app.EntryView, error)) {
	v.app.ToggleTaskAsync(context.Background(), id, line, checked, done)
}

func (v viewActions) Edit(id, body string, tags []string, add []app.Staged, remove []string, done func(app.EntryView, error)) {
	v.app.EditAsync(context.Background(), app.EditCmd{
		ID: id, Body: body, Tags: tags, AddStaged: add, RemoveAttachments: remove,
	}, done)
}

func (v viewActions) Copy(id string, done func(app.CopyResult, error)) {
	v.app.CopyAsync(context.Background(), id, done)
}

func (v viewActions) Delete(id string, done func(error)) {
	v.app.DeleteAsync(context.Background(), id, done)
}

func (v viewActions) Restore(id string, done func(error)) {
	v.app.RestoreAsync(context.Background(), id, done)
}

func (v viewActions) More(after app.TimelineCursor, done func(app.TimelinePage, error)) {
	v.app.TimelineAfterAsync(context.Background(), after, done)
}

func (v viewActions) FirstPage(done func(app.TimelinePage, error)) {
	v.app.FirstPageAsync(context.Background(), done)
}

func (v viewActions) TimelineUpto(upto model.Day, done func(app.TimelinePage, error)) {
	v.app.TimelineFromAsync(context.Background(), upto, done)
}

func (v viewActions) Days(done func([]model.Day, error)) {
	v.app.DaysAsync(context.Background(), done)
}

func (v viewActions) Search(query, tagKey string, after *app.TimelineCursor, done func(app.SearchPage, error)) {
	v.app.SearchAsync(context.Background(), query, tagKey, after, done)
}

func (v viewActions) TagUsages(done func([]model.TagUsage, error)) {
	v.app.TagUsagesAsync(context.Background(), done)
}

func (v viewActions) AllTagUsages(done func([]app.TagOverview, error)) {
	v.app.AllTagUsagesAsync(context.Background(), done)
}

func (v viewActions) RenameTag(id int64, newName, confirmTitle, confirmFmt, confirmBtn, cancelBtn string, done func(app.TagRenameResult, bool, error)) {
	go func() {
		ctx := context.Background()
		prev, err := v.app.PreviewRenameTag(ctx, id, newName)
		if err != nil {
			postToMain(func() { done(app.TagRenameResult{}, false, err) })
			return
		}
		if prev.WillMerge {
			target := prev.TargetName
			if len(prev.Collisions) > 0 {
				target = prev.Collisions[0]
			}
			res, err := mygo.Dialog.Message(mygo.MessageOptions{
				Parent: mainWindow, Type: mygo.MessageQuestion,
				Title: confirmTitle, Message: fmt.Sprintf(confirmFmt, target),
				Buttons: []string{confirmBtn, cancelBtn}, DefaultButton: 0, CancelButton: 1,
			})
			if err != nil || res.Button != 0 {
				postToMain(func() { done(app.TagRenameResult{}, false, err) })
				return
			}
		}
		out, err := v.app.RenameTag(ctx, id, newName)
		postToMain(func() { done(out, err == nil, err) })
	}()
}

func (v viewActions) MergeTag(fromID, toID int64, title, message, confirmBtn, cancelBtn string, done func(model.Tag, bool, error)) {
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: mainWindow, Type: mygo.MessageQuestion,
			Title: title, Message: message,
			Buttons: []string{confirmBtn, cancelBtn}, DefaultButton: 0, CancelButton: 1,
		})
		if err != nil || res.Button != 0 {
			postToMain(func() { done(model.Tag{}, false, err) })
			return
		}
		dst, err := v.app.MergeTag(context.Background(), fromID, toID)
		postToMain(func() { done(dst, err == nil, err) })
	}()
}

func (v viewActions) DeleteTag(id int64, title, message, confirmBtn, cancelBtn string, done func(bool, error)) {
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: mainWindow, Type: mygo.MessageWarning,
			Title: title, Message: message,
			Buttons: []string{confirmBtn, cancelBtn}, DefaultButton: 0, CancelButton: 1,
			DestructiveButtons: []int{0},
		})
		if err != nil || res.Button != 0 {
			postToMain(func() { done(false, err) })
			return
		}
		v.app.DeleteTagAsync(context.Background(), id, func(err error) { done(err == nil, err) })
	}()
}

func (v viewActions) CleanUnusedTags(done func(int, error)) {
	v.app.CleanUnusedTagsAsync(context.Background(), done)
}

func (v viewActions) UnexportedDays(done func(int, error)) {
	var last time.Time
	if appCfg.LastExportUnix > 0 {
		last = time.UnixMilli(appCfg.LastExportUnix)
	}
	v.app.UnexportedDaysAsync(context.Background(), last, done)
}

func (v viewActions) Trash(done func([]app.EntryView, error)) {
	v.app.TrashAsync(context.Background(), done)
}

// Purge 与 PurgeOld 先弹原生确认，再调用例；Dialog 会阻塞，放到后台等。
func (v viewActions) Purge(id, title, message, confirm, cancel string, done func(bool, error)) {
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: mainWindow, Type: mygo.MessageWarning,
			Title: title, Message: message,
			Buttons: []string{confirm, cancel}, DefaultButton: 0, CancelButton: 1,
			DestructiveButtons: []int{0},
		})
		if err != nil || res.Button != 0 {
			postToMain(func() { done(false, err) })
			return
		}
		v.app.PurgeAsync(context.Background(), id, func(err error) { done(err == nil, err) })
	}()
}

func (v viewActions) PurgeOld(before time.Time, title, message, confirm, cancel string, done func(int, error)) {
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: mainWindow, Type: mygo.MessageWarning,
			Title: title, Message: message,
			Buttons: []string{confirm, cancel}, DefaultButton: 0, CancelButton: 1,
			DestructiveButtons: []int{0},
		})
		if err != nil || res.Button != 0 {
			postToMain(func() { done(0, err) })
			return
		}
		v.app.PurgeOldAsync(context.Background(), before, done)
	}()
}

func (v viewActions) Stage(files []string, done func([]app.Staged, error)) {
	v.app.StageAsync(context.Background(), files, done)
}

// PickFiles 打开系统的文件选择器；Dialog.Open 会阻塞，放到后台等，
// 结果再送回 UI 线程。取消时 paths 为空。
//
// 从未钉住的边缘面板触发时，必须暂时抑制 OnBlur 自动收起并在选完后恢复面板焦点。
func (v viewActions) PickFiles(done func([]string)) {
	fromEdge := edge != nil && edge.panelOpen && (mainWindow == nil || !mainWindow.IsFocused())
	var parent *mygo.Window
	if fromEdge {
		edge.beginModal()
	} else if mainWindow != nil && mainWindow.IsVisible() {
		parent = mainWindow
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:   parent,
			Title:    "添加附件",
			Multiple: true,
		})
		if err != nil {
			paths = nil
		}
		mygo.RunOnMain(func() {
			if fromEdge && edge != nil {
				edge.endModal(true)
			}
			done(paths)
			if fromEdge && edge != nil && edge.panel != nil {
				edge.panel.Update(func() {})
			} else if mainWindow != nil {
				mainWindow.Update(func() {})
			}
		})
	}()
}

func (v viewActions) Thumb(att model.Attachment, maxEdge int, done func(view.ImageResult)) {
	go func() {
		r := v.app.Thumb(att, maxEdge)
		var out view.ImageResult
		switch {
		case r.Missing:
			out = view.ImageResult{Missing: true}
		case r.Failed, len(r.Data) == 0:
			out = view.ImageResult{Failed: true}
		default:
			bm, err := ui.DecodeBitmapScaled(r.Data, maxEdge)
			if err != nil {
				out = view.ImageResult{Failed: true}
			} else {
				out = view.ImageResult{Bitmap: bm}
			}
		}
		postToMain(func() { done(out) })
	}()
}

func (v viewActions) Exists(att model.Attachment, done func(bool)) {
	v.app.AttachmentExistsAsync(context.Background(), att, done)
}

func (v viewActions) AttachmentPath(att model.Attachment) (string, error) {
	return v.app.AttachmentPath(att)
}

// startupMessage 把启动错误翻成用户能看懂、能行动的话。
func startupMessage(err error) string {
	switch {
	case errors.Is(err, store.ErrSchemaTooNew):
		return "这个库由更新版本的 Dayline 创建，当前版本打不开。\n\n" +
			"请升级 Dayline 后重试。原库没有被修改。"
	case errors.Is(err, store.ErrInvalidStore):
		return "库文件无法读取，可能已经损坏。\n\n" +
			"原文件保留在原处。建议从时间机器或最近一次 Markdown 导出恢复。"
	case errors.Is(err, store.ErrMigration):
		return "无法升级库。升级过程中出错，原库未被修改。\n\n" +
			"请检查磁盘空间与文件夹权限后重试；原库仍保留在原处。"
	case errors.Is(err, config.ErrNoLibrary):
		return "设置里没有库位置。\n\n请检查设置文件，或删掉它让 Dayline 重新使用默认位置。"
	}
	return "启动时出错。原库没有被修改。\n\n请检查库文件夹是否可读写，或从最近的备份恢复。"
}
