package store

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/plugins/sqlite"
)

// PurgeEntry 彻底删除一条回收站里的记录。附件行随外键级联删除，
// 磁盘文件保留；调用前对象必须已经在回收站。
func (s *Store) PurgeEntry(ctx context.Context, id string) error {
	results, err := s.db.Transaction(ctx, []sqlite.Statement{{
		SQL:  `DELETE FROM entries WHERE id = ? AND deleted_at IS NOT NULL`,
		Args: []any{id},
	}})
	if err != nil {
		return fmt.Errorf("store: 彻底删除记录 %s: %w", id, err)
	}
	if results[0].Changes == 0 {
		return fmt.Errorf("store: 彻底删除记录 %s: %w", id, ErrNotFound)
	}
	return nil
}

// PurgeTrashBefore 彻底删除在 before 之前删除的记录，返回条数。
//
// 只删数据库行；附件文件保留，见 docs/data-model.md。
func (s *Store) PurgeTrashBefore(ctx context.Context, before time.Time) (int, error) {
	results, err := s.db.Transaction(ctx, []sqlite.Statement{{
		SQL:  `DELETE FROM entries WHERE deleted_at IS NOT NULL AND deleted_at < ?`,
		Args: []any{before.UTC().UnixMilli()},
	}})
	if err != nil {
		return 0, fmt.Errorf("store: 清理回收站: %w", err)
	}
	return int(results[0].Changes), nil
}
