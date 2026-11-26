// Package app 编排用例：把 library 的落盘与 store 的事务串起来。
//
// 视图不直接碰 store 与 library：它只通过这里暴露的用例取数据、发命令。
// 任何可能超过 1ms 的工作都提供 xxxAsync 版本：干活在 goroutine，
// 结果通过 Post 回到 UI 线程。app 不认识 MyGo，Post 由调用方注入。
package app

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/zhouzirui/dayline/internal/id"
	"github.com/zhouzirui/dayline/internal/library"
	"github.com/zhouzirui/dayline/internal/model"
	"github.com/zhouzirui/dayline/internal/store"
)

// ErrEmpty 表示没有正文也没有附件，等于什么都没记。
var ErrEmpty = errors.New("app: 没有可记录的内容")

// Options 注入时钟、id 与主线程调度，测试里可以全部替换。
type Options struct {
	// Now 返回带时区的当前时间；nil 用 time.Now。
	Now func() time.Time
	// NewID 生成 UUIDv7；nil 用 internal/id。
	NewID func() (string, error)
	// Post 把一个函数送回 UI 线程执行；nil 时直接调用（仅测试）。
	Post func(func())
}

// App 是用例层。它可被多个 goroutine 同时调用。
type App struct {
	store *store.Store
	lib   *library.Library
	now   func() time.Time
	newID func() (string, error)
	post  func(func())
	wg    sync.WaitGroup

	// 草稿写入是后台任务，可能与提交交错。draftGen 在提交清空草稿时递增，
	// 让更早发起的保存作废；draftReq 让较新的保存淘汰较旧的保存，
	// 避免它们乱序覆盖。
	draftMu  sync.Mutex
	draftGen uint64
	draftReq uint64
}

// New 装配用例层。
func New(st *store.Store, lib *library.Library, opts Options) *App {
	a := &App{store: st, lib: lib, now: opts.Now, newID: opts.NewID, post: opts.Post}
	if a.now == nil {
		a.now = time.Now
	}
	if a.newID == nil {
		a.newID = id.New
	}
	if a.post == nil {
		a.post = func(f func()) { f() }
	}
	return a
}

// Store 暴露只读查询给视图。写入一律走用例，不要直接调。
func (a *App) Store() *store.Store { return a.store }

// Library 暴露资源解析给视图（图片、缩略图路径）。
func (a *App) Library() *library.Library { return a.lib }

// Wait 等后台用例结束；不保证 Post 的回调已经执行。
func (a *App) Wait() { a.wg.Wait() }

// normalize 把用户输入的标签变成归一化键，并报出第一个非法标签。
func normalize(tags []string) ([]model.TagKey, error) {
	out := make([]model.TagKey, 0, len(tags))
	for _, raw := range tags {
		k, err := model.NormalizeTag(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, nil
}

// async 在 goroutine 里跑用例，再用 Post 回到 UI 线程。
func async[T any](a *App, ctx context.Context, fn func(context.Context) (T, error), done func(T, error)) {
	a.wg.Add(1)
	go func() {
		defer a.wg.Done()
		res, err := fn(ctx)
		a.post(func() { done(res, err) })
	}()
}
