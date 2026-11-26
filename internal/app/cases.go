package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zhouzirui/dayline/internal/model"
	"github.com/zhouzirui/dayline/internal/store"
)

// CaptureCmd 是一次速记。
type CaptureCmd struct {
	Body   string
	Tags   []string // 用户原始输入，用例里归一化
	Files  []string // 待落盘的绝对路径；调用方没提前 Stage 时使用
	Staged []Staged // 已经落盘、等待归属本条的附件
}

// EntryView 是用例返回给视图的一条记录及其关联。
type EntryView struct {
	Entry       model.Entry
	Tags        []model.Tag
	Attachments []model.Attachment
}

// Capture 先落盘附件、再一个语句批写库，最后清掉草稿。
//
// 任何一步失败都不会留下引用不存在文件的记录；已经落盘的附件成为孤儿，
// 这是有意接受的（见 architecture.md）。
func (a *App) Capture(ctx context.Context, cmd CaptureCmd) (EntryView, error) {
	if strings.TrimSpace(cmd.Body) == "" && len(cmd.Files) == 0 && len(cmd.Staged) == 0 {
		return EntryView{}, ErrEmpty
	}
	keys, err := normalize(cmd.Tags)
	if err != nil {
		return EntryView{}, err
	}
	entryID, err := a.newID()
	if err != nil {
		return EntryView{}, err
	}
	now := a.now()
	e, err := model.NewEntry(entryID, now, cmd.Body)
	if err != nil {
		return EntryView{}, err
	}

	atts := make([]model.Attachment, 0, len(cmd.Files)+len(cmd.Staged))
	for _, s := range cmd.Staged {
		atts = append(atts, s.attachment(entryID))
	}
	for _, f := range cmd.Files {
		staged, err := a.lib.StageFile(f, now)
		if err != nil {
			return EntryView{}, fmt.Errorf("app: 暂存 %s: %w", filepath.Base(f), err)
		}
		atts = append(atts, staged.Attachment(entryID, now))
	}

	if err := a.store.CreateEntry(ctx, e, keys, atts); err != nil {
		return EntryView{}, err
	}
	// 草稿清理失败不回滚已提交的记录：数据已经安全，草稿下次输入会覆盖。
	// 与后台草稿保存串行，并让更早发起的保存作废，避免它在清空之后
	// 把刚提交的正文又写回草稿。
	a.draftMu.Lock()
	a.draftGen++
	_ = a.store.ClearDraft(ctx)
	a.draftMu.Unlock()
	return a.view(ctx, e)
}

// CaptureAsync 在后台执行 Capture，结果由 done 在 UI 线程收到。
func (a *App) CaptureAsync(ctx context.Context, cmd CaptureCmd, done func(EntryView, error)) {
	async(a, ctx, func(ctx context.Context) (EntryView, error) {
		return a.Capture(ctx, cmd)
	}, done)
}

// EditCmd 是一次编辑。附件只能增删，不能改内容。
type EditCmd struct {
	ID                string
	Body              string
	Tags              []string
	AddFiles          []string
	AddStaged         []Staged
	RemoveAttachments []string
}

// Edit 修改正文与标签，增删附件；创建时间与 Day 不变。
func (a *App) Edit(ctx context.Context, cmd EditCmd) (EntryView, error) {
	e, err := a.store.Entry(ctx, cmd.ID)
	if err != nil {
		return EntryView{}, err
	}
	if !e.Alive() {
		return EntryView{}, fmt.Errorf("app: 记录 %s 在回收站里: %w", cmd.ID, store.ErrNotFound)
	}
	keys, err := normalize(cmd.Tags)
	if err != nil {
		return EntryView{}, err
	}
	now := a.now()
	edited, err := e.WithBody(cmd.Body, now)
	if err != nil {
		return EntryView{}, err
	}

	add := make([]model.Attachment, 0, len(cmd.AddFiles)+len(cmd.AddStaged))
	for _, s := range cmd.AddStaged {
		add = append(add, s.attachment(cmd.ID))
	}
	for _, f := range cmd.AddFiles {
		staged, err := a.lib.StageFile(f, now)
		if err != nil {
			return EntryView{}, fmt.Errorf("app: 暂存 %s: %w", filepath.Base(f), err)
		}
		add = append(add, staged.Attachment(cmd.ID, now))
	}
	if err := a.store.UpdateEntry(ctx, edited, keys, add, cmd.RemoveAttachments); err != nil {
		return EntryView{}, err
	}
	return a.view(ctx, edited)
}

// EditAsync 在后台执行 Edit。
func (a *App) EditAsync(ctx context.Context, cmd EditCmd, done func(EntryView, error)) {
	async(a, ctx, func(ctx context.Context) (EntryView, error) {
		return a.Edit(ctx, cmd)
	}, done)
}

// ToggleTask 勾选或取消正文里的一个任务。
//
// line 是 Markdown 源里的行号，从 1 开始（与 ui/markdown 的 OnTask 一致）。
// 只改正文与 updated_at，标签与附件不动。
func (a *App) ToggleTask(ctx context.Context, id string, line int, checked bool) (EntryView, error) {
	e, err := a.store.Entry(ctx, id)
	if err != nil {
		return EntryView{}, err
	}
	if !e.Alive() {
		return EntryView{}, fmt.Errorf("app: 记录 %s 在回收站里: %w", id, store.ErrNotFound)
	}
	body, err := toggleTaskLine(e.Body, line, checked)
	if err != nil {
		return EntryView{}, err
	}
	edited, err := e.WithBody(body, a.now())
	if err != nil {
		return EntryView{}, err
	}
	if err := a.store.UpdateBody(ctx, edited); err != nil {
		return EntryView{}, err
	}
	return a.view(ctx, edited)
}

// ToggleTaskAsync 在后台执行 ToggleTask。
func (a *App) ToggleTaskAsync(ctx context.Context, id string, line int, checked bool, done func(EntryView, error)) {
	async(a, ctx, func(ctx context.Context) (EntryView, error) {
		return a.ToggleTask(ctx, id, line, checked)
	}, done)
}

// toggleTaskLine 把第 line（从 1 起）行的任务标记改成 checked 的样子。
func toggleTaskLine(body string, line int, checked bool) (string, error) {
	lines := strings.SplitAfter(body, "\n")
	if line < 1 || line > len(lines) {
		return "", fmt.Errorf("app: 第 %d 行不存在: %w", line, model.ErrInvalid)
	}
	text := lines[line-1]
	old, next := "[ ]", "[x]"
	if !checked {
		old, next = "[x]", "[ ]"
	}
	i := strings.Index(text, old)
	if i < 0 && !checked {
		i = strings.Index(text, "[X]")
	}
	if i < 0 {
		return "", fmt.Errorf("app: 第 %d 行不是任务: %w", line, model.ErrInvalid)
	}
	lines[line-1] = text[:i] + next + text[i+3:]
	return strings.Join(lines, ""), nil
}

// CopyResult 包含复制结果；Skipped 是原文件缺失、没能复制的附件名。
type CopyResult struct {
	EntryView
	Skipped []string
}

// Copy 复制一条记录：新的 id 与当下时间，标签与附件各复制一份。
//
// 附件文件缺失时跳过该附件而不是让整次复制失败——缺文件本来就是一个
// 可以显示的降级状态，不该阻断用户。
func (a *App) Copy(ctx context.Context, id string) (CopyResult, error) {
	src, err := a.store.Entry(ctx, id)
	if err != nil {
		return CopyResult{}, err
	}
	if !src.Alive() {
		return CopyResult{}, fmt.Errorf("app: 记录 %s 在回收站里: %w", id, store.ErrNotFound)
	}
	tags, err := a.store.TagsOf(ctx, []string{id})
	if err != nil {
		return CopyResult{}, err
	}
	atts, err := a.store.AttachmentsOf(ctx, []string{id})
	if err != nil {
		return CopyResult{}, err
	}

	entryID, err := a.newID()
	if err != nil {
		return CopyResult{}, err
	}
	now := a.now()
	e, err := model.NewEntry(entryID, now, src.Body)
	if err != nil {
		return CopyResult{}, err
	}
	keys := make([]model.TagKey, 0, len(tags[id]))
	for _, t := range tags[id] {
		keys = append(keys, model.TagKey{Key: t.Key, Name: t.Name})
	}

	var (
		staged  []model.Attachment
		skipped []string
	)
	for _, att := range atts[id] {
		s, err := a.lib.StageCopy(att.RelPath, att.OriginalName, now)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				skipped = append(skipped, att.OriginalName)
				continue
			}
			return CopyResult{}, fmt.Errorf("app: 复制附件 %s: %w", att.OriginalName, err)
		}
		staged = append(staged, s.Attachment(entryID, now))
	}
	if err := a.store.CreateEntry(ctx, e, keys, staged); err != nil {
		return CopyResult{}, err
	}
	view, err := a.view(ctx, e)
	if err != nil {
		return CopyResult{}, err
	}
	return CopyResult{EntryView: view, Skipped: skipped}, nil
}

// CopyAsync 在后台执行 Copy。
func (a *App) CopyAsync(ctx context.Context, id string, done func(CopyResult, error)) {
	async(a, ctx, func(ctx context.Context) (CopyResult, error) {
		return a.Copy(ctx, id)
	}, done)
}

// Delete 把记录放进回收站；附件不陪葬。
func (a *App) Delete(ctx context.Context, id string) error {
	return a.store.DeleteEntry(ctx, id, a.now())
}

// DeleteAsync 在后台执行 Delete。
func (a *App) DeleteAsync(ctx context.Context, id string, done func(error)) {
	async(a, ctx, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, a.Delete(ctx, id)
	}, func(_ struct{}, err error) {
		if done != nil {
			done(err)
		}
	})
}

// Restore 把记录移出回收站。
func (a *App) Restore(ctx context.Context, id string) error {
	return a.store.RestoreEntry(ctx, id)
}

// RestoreAsync 在后台执行 Restore。
func (a *App) RestoreAsync(ctx context.Context, id string, done func(error)) {
	async(a, ctx, func(ctx context.Context) (struct{}, error) {
		return struct{}{}, a.Restore(ctx, id)
	}, func(_ struct{}, err error) {
		if done != nil {
			done(err)
		}
	})
}

// SaveDraft 落盘草稿正文；只含空白且没有标签等于清空草稿。
func (a *App) SaveDraft(ctx context.Context, body string) error {
	return a.SaveDraftWithTags(ctx, body, nil)
}

// SaveDraftWithTags 落盘正文与尚未提交的标签。
func (a *App) SaveDraftWithTags(ctx context.Context, body string, tags []string) error {
	if strings.TrimSpace(body) == "" && len(tags) == 0 {
		return a.store.ClearDraft(ctx)
	}
	return a.store.SaveDraft(ctx, model.Draft{Body: body, Tags: tags, UpdatedAt: a.now().UTC()})
}

// Draft 读回草稿正文。
func (a *App) Draft(ctx context.Context) (string, error) {
	d, err := a.DraftState(ctx)
	if err != nil {
		return "", err
	}
	return d.Body, nil
}

// DraftState 读回完整草稿，包括尚未提交的标签。
func (a *App) DraftState(ctx context.Context) (model.Draft, error) {
	return a.store.Draft(ctx)
}

// Tags 返回全部标签，用于补全。
func (a *App) Tags(ctx context.Context) ([]model.Tag, error) {
	return a.store.Tags(ctx)
}

// ClearDraft 清空草稿。
func (a *App) ClearDraft(ctx context.Context) error {
	return a.store.ClearDraft(ctx)
}

// SaveDraftAsync 在后台保存草稿。
//
// 较新的保存会让较旧的作废，提交清空草稿也会让尚未执行的保存作废；
// 这样快速输入或提交时，草稿不会被乱序覆盖。
func (a *App) SaveDraftAsync(ctx context.Context, body string, tags []string, done func(error)) {
	a.draftMu.Lock()
	gen := a.draftGen
	a.draftReq++
	req := a.draftReq
	a.draftMu.Unlock()

	async(a, ctx, func(ctx context.Context) (struct{}, error) {
		a.draftMu.Lock()
		defer a.draftMu.Unlock()
		if a.draftGen != gen || a.draftReq != req {
			return struct{}{}, nil
		}
		return struct{}{}, a.SaveDraftWithTags(ctx, body, tags)
	}, func(_ struct{}, err error) {
		if done != nil {
			done(err)
		}
	})
}

// view 重新读取一条记录及其标签、附件。
func (a *App) view(ctx context.Context, e model.Entry) (EntryView, error) {
	tags, err := a.store.TagsOf(ctx, []string{e.ID})
	if err != nil {
		return EntryView{}, err
	}
	atts, err := a.store.AttachmentsOf(ctx, []string{e.ID})
	if err != nil {
		return EntryView{}, err
	}
	return EntryView{Entry: e, Tags: tags[e.ID], Attachments: atts[e.ID]}, nil
}
