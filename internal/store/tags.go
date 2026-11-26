package store

import (
	"context"
	"fmt"

	"github.com/zhouzirui/dayline/internal/model"
)

// Tags 返回库里全部标签，按 key 排序；标签补全用它。
func (s *Store) Tags(ctx context.Context) ([]model.Tag, error) {
	rows, err := s.db.Query(ctx, `SELECT id, key, name, created_at FROM tags ORDER BY key`)
	if err != nil {
		return nil, fmt.Errorf("store: 读取标签: %w", err)
	}
	out := make([]model.Tag, 0, len(rows.Values))
	for _, v := range rows.Values {
		t, err := scanTag(v)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}
