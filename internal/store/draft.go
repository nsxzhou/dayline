package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/egoist/mygo/plugins/sqlite"

	"github.com/zhouzirui/dayline/internal/model"
)

// Draft 读取草稿；库里没有草稿时返回零值。
func (s *Store) Draft(ctx context.Context) (model.Draft, error) {
	rows, err := s.db.Query(ctx, `SELECT body, updated_at, tags FROM drafts WHERE id = 1`)
	if err != nil {
		return model.Draft{}, fmt.Errorf("store: 读取草稿: %w", err)
	}
	if len(rows.Values) == 0 {
		return model.Draft{}, nil
	}
	body, err := asString(rows.Values[0][0])
	if err != nil {
		return model.Draft{}, err
	}
	at, err := asMillis(rows.Values[0][1])
	if err != nil {
		return model.Draft{}, err
	}
	raw, err := asString(rows.Values[0][2])
	if err != nil {
		return model.Draft{}, err
	}
	var tags []string
	if raw != "" && raw != "null" {
		// 草稿是私人数据：坏掉的标签数组不该阻止启动，正文仍然保留。
		_ = json.Unmarshal([]byte(raw), &tags)
	}
	return model.Draft{Body: body, Tags: tags, UpdatedAt: at}, nil
}

// SaveDraft 覆盖唯一的一行草稿。
func (s *Store) SaveDraft(ctx context.Context, d model.Draft) error {
	if err := d.Validate(); err != nil {
		return err
	}
	tags, err := json.Marshal(d.Tags)
	if err != nil {
		return fmt.Errorf("store: 编码草稿标签: %w", err)
	}
	_, err = s.db.Transaction(ctx, []sqlite.Statement{{
		SQL: `INSERT INTO drafts (id, body, updated_at, tags) VALUES (1, ?, ?, ?)
			ON CONFLICT(id) DO UPDATE SET body = excluded.body,
				updated_at = excluded.updated_at, tags = excluded.tags`,
		Args: []any{d.Body, d.UpdatedAt.UnixMilli(), string(tags)},
	}})
	if err != nil {
		return fmt.Errorf("store: 保存草稿: %w", err)
	}
	return nil
}

// ClearDraft 删除草稿行；提交成功后调用。
func (s *Store) ClearDraft(ctx context.Context) error {
	_, err := s.db.Transaction(ctx, []sqlite.Statement{{SQL: `DELETE FROM drafts`}})
	if err != nil {
		return fmt.Errorf("store: 清空草稿: %w", err)
	}
	return nil
}
