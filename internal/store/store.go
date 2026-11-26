// Package store 是 SQLite 的唯一入口：打开、迁移、读写与查询。
//
// 它只对外暴露 model 的值与标准库类型，不泄漏 sqlite.Rows。
// 事务模型见 ADR-0008：语句批在调用前算好，批内不能读。
package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/egoist/mygo/plugins/sqlite"
)

var (
	// ErrNotFound 表示按主键查找没有命中。
	ErrNotFound = errors.New("store: 找不到记录")
	// ErrSchemaTooNew 表示库的版本高于本程序支持的版本。
	ErrSchemaTooNew = errors.New("store: 库的版本高于程序支持的版本")
	// ErrMigration 表示升级库时失败；原库由 SQLite 事务回滚。
	ErrMigration = errors.New("store: 迁移失败")
)

// Store 持有一个数据库连接。它可跨 goroutine，操作在连接上串行。
type Store struct {
	db   *sqlite.DB
	path string
}

// Open 打开 path，并断言连接参数。库不存在时创建空文件。
//
// 打开成功不等于可用：库损坏会在设置 PRAGMA 时暴露，见 configure。
func Open(ctx context.Context, path string) (*Store, error) {
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		return nil, fmt.Errorf("store: 打开 %s: %w", path, err)
	}
	s := &Store{db: db, path: path}
	if err := s.configure(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close 关闭连接。
func (s *Store) Close() error {
	if s.db == nil {
		return nil
	}
	err := s.db.Close()
	s.db = nil
	return err
}

// Path 返回库文件的路径。
func (s *Store) Path() string { return s.path }

// configure 设置并断言耐久性参数。任何一条不成立都拒绝继续。
func (s *Store) configure(ctx context.Context) error {
	if _, err := s.db.Execute(ctx, `PRAGMA journal_mode=WAL`); err != nil {
		return fmt.Errorf("store: 设置 WAL: %w", err)
	}
	mode, err := s.singleString(ctx, `PRAGMA journal_mode`)
	if err != nil {
		return err
	}
	if mode != "wal" {
		return fmt.Errorf("store: journal_mode = %q，想要 wal（库可能位于不支持的磁盘）: %w", mode, ErrInvalidStore)
	}

	if _, err := s.db.Execute(ctx, `PRAGMA synchronous=NORMAL`); err != nil {
		return fmt.Errorf("store: 设置 synchronous: %w", err)
	}
	sync, err := s.singleInt(ctx, `PRAGMA synchronous`)
	if err != nil {
		return err
	}
	if sync != 1 {
		return fmt.Errorf("store: synchronous = %d，想要 1 (NORMAL): %w", sync, ErrInvalidStore)
	}

	if _, err := s.db.Execute(ctx, `PRAGMA foreign_keys=ON`); err != nil {
		return fmt.Errorf("store: 打开外键: %w", err)
	}
	fk, err := s.singleInt(ctx, `PRAGMA foreign_keys`)
	if err != nil {
		return err
	}
	if fk != 1 {
		return fmt.Errorf("store: foreign_keys = %d，想要 1: %w", fk, ErrInvalidStore)
	}
	return nil
}

// ErrInvalidStore 表示库本身不可用（损坏、位于不支持的磁盘等）。
var ErrInvalidStore = errors.New("store: 库不可用")

// Checkpoint 把 WAL 合并回主库，供复制库前调用。
func (s *Store) Checkpoint(ctx context.Context) error {
	if _, err := s.db.Execute(ctx, `PRAGMA wal_checkpoint(TRUNCATE)`); err != nil {
		return fmt.Errorf("store: checkpoint: %w", err)
	}
	return nil
}

// CheckReadable 打开数据库并确认版本不高于本程序；不写、不迁移。
//
// 换库前用它校验复制下来的文件；失败时调用方保持当前库不变。
func CheckReadable(ctx context.Context, path string) error {
	db, err := sqlite.Open(ctx, path, sqlite.OpenOptions{})
	if err != nil {
		return fmt.Errorf("store: 打开 %s: %w", path, err)
	}
	defer db.Close()
	rows, err := db.Query(ctx, `PRAGMA user_version`)
	if err != nil {
		return fmt.Errorf("store: 读取 %s 的版本: %w", path, err)
	}
	if len(rows.Values) == 0 {
		return fmt.Errorf("store: %s 没有版本号", path)
	}
	v, err := asInt64(rows.Values[0][0])
	if err != nil {
		return err
	}
	if int(v) > latestVersion() {
		return ErrSchemaTooNew
	}
	return nil
}
