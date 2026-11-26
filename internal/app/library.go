package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/zhouzirui/dayline/internal/library"
	"github.com/zhouzirui/dayline/internal/store"
)

var (
	// ErrUnsafeLocation 表示目标在 iCloud 或云同步目录里。
	ErrUnsafeLocation = errors.New("app: 库位置会损坏数据库")
	// ErrTargetNotEmpty 表示目标不是空文件夹。
	ErrTargetNotEmpty = errors.New("app: 目标文件夹不是空的")
)

// CopyLibraryTo 把当前库复制到空文件夹并校验副本。
//
// 先 checkpoint，再复制数据库与附件；校验失败会删掉这次写进目标的文件。
func (a *App) CopyLibraryTo(ctx context.Context, target string, progress func(copied, total int64)) error {
	if library.UnsafeLocation(target) {
		return ErrUnsafeLocation
	}
	state, err := library.InspectDir(target)
	if err != nil {
		return err
	}
	if state != library.DirEmpty {
		return ErrTargetNotEmpty
	}
	if err := a.store.Checkpoint(ctx); err != nil {
		return err
	}
	if err := library.CopyLibrary(ctx, a.lib.Root(), target, progress); err != nil {
		return err
	}
	if err := store.CheckReadable(ctx, filepath.Join(target, "dayline.db")); err != nil {
		library.RemoveCopy(target)
		return fmt.Errorf("app: 校验复制出的副本: %w", err)
	}
	return nil
}

// ValidateLibrary 只校验一个已有库能否被本程序读取。
func ValidateLibrary(ctx context.Context, target string) error {
	return store.CheckReadable(ctx, filepath.Join(target, "dayline.db"))
}
