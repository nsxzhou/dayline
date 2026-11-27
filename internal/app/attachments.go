package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/nsxzhou/dayline/internal/library"
	"github.com/nsxzhou/dayline/internal/model"
)

// Staged 是已经写进库目录、但还没有归属任何 Entry 的附件。
//
// 界面在用户选中或拖入文件时就调用 Stage，把复制与 fsync 放到后台；
// 提交时只把 Staged 写进事务，不再碰磁盘。中途放弃的 Staged 会成为
// 孤儿文件，这是 architecture.md 明确接受的代价。
type Staged struct {
	ID           string
	RelPath      string
	OriginalName string
	MIME         string
	SizeBytes    int64
	Kind         model.Kind
	StagedAt     time.Time
}

func stagedOf(s library.Staged, at time.Time) Staged {
	return Staged{
		ID:           s.ID,
		RelPath:      s.RelPath,
		OriginalName: s.OriginalName,
		MIME:         s.MIME,
		SizeBytes:    s.SizeBytes,
		Kind:         s.Kind,
		StagedAt:     at.UTC(),
	}
}

func (s Staged) attachment(entryID string) model.Attachment {
	return model.Attachment{
		ID:           s.ID,
		EntryID:      entryID,
		Kind:         s.Kind,
		RelPath:      s.RelPath,
		OriginalName: s.OriginalName,
		MIME:         s.MIME,
		SizeBytes:    s.SizeBytes,
		CreatedAt:    s.StagedAt.UTC(),
	}
}

// Stage 把用户选中的文件复制进库目录，返回可以写库的附件。
//
// 失败时之前已落盘的文件留在库中（孤儿），调用方不需要清理。
func (a *App) Stage(ctx context.Context, files []string) ([]Staged, error) {
	if len(files) == 0 {
		return nil, nil
	}
	now := a.now()
	out := make([]Staged, 0, len(files))
	for _, f := range files {
		s, err := a.lib.StageFile(f, now)
		if err != nil {
			return nil, fmt.Errorf("app: 暂存 %s: %w", filepath.Base(f), err)
		}
		out = append(out, stagedOf(s, now))
	}
	return out, nil
}

// StageAsync 在后台落盘附件。
func (a *App) StageAsync(ctx context.Context, files []string, done func([]Staged, error)) {
	async(a, ctx, func(ctx context.Context) ([]Staged, error) {
		return a.Stage(ctx, files)
	}, done)
}

// AttachmentPath 把库内相对路径解析成绝对路径；不检查文件是否存在。
func (a *App) AttachmentPath(att model.Attachment) (string, error) {
	return a.lib.Resolve(att.RelPath)
}

// AttachmentExistsAsync 检查附件文件是否还在库目录里。
//
// 缺失是允许的展示状态（用户可能在 Finder 里删了文件），不是错误。
func (a *App) AttachmentExistsAsync(ctx context.Context, att model.Attachment, done func(bool)) {
	async(a, ctx, func(ctx context.Context) (bool, error) {
		p, err := a.lib.Resolve(att.RelPath)
		if err != nil {
			return false, nil
		}
		_, err = os.Stat(p)
		return err == nil, nil
	}, func(exists bool, _ error) {
		if done != nil {
			done(exists)
		}
	})
}

// ThumbResult 是一次缩略图请求的结果。
//
// Data 是已经缩放到 maxEdge 的 PNG 字节；解码成位图由 UI 线程完成。
type ThumbResult struct {
	Data    []byte
	Missing bool
	Failed  bool
}

// Thumb 生成或读取缓存缩略图字节；只做文件 IO 与缩放，可安全在后台调用。
func (a *App) Thumb(att model.Attachment, maxEdge int) ThumbResult {
	p, err := a.lib.Thumb(att, maxEdge)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ThumbResult{Missing: true}
		}
		return ThumbResult{Failed: true}
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ThumbResult{Missing: true}
		}
		return ThumbResult{Failed: true}
	}
	return ThumbResult{Data: data}
}

// ThumbAsync 在后台生成（或读取缓存）缩略图。
//
// 大图解码在后台完成，不阻塞列表；Missing 与 Failed 是两种不同的
// 展示状态：前者文件不在了，后者文件在但解不开（例如损坏的 PNG）。
func (a *App) ThumbAsync(ctx context.Context, att model.Attachment, maxEdge int, done func(ThumbResult)) {
	async(a, ctx, func(context.Context) (ThumbResult, error) {
		return a.Thumb(att, maxEdge), nil
	}, func(r ThumbResult, err error) {
		if err != nil {
			r = ThumbResult{Failed: true}
		}
		if done != nil {
			done(r)
		}
	})
}
