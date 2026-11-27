package store

import (
	"context"
	"fmt"
	"time"

	"github.com/nsxzhou/dayline/internal/model"
)

// 插件返回 [][]any，类型只有 nil、int64、float64、string、[]byte。
// 这里按列位置显式取值并检查类型，不做隐式转换。

func scanEntries(vals [][]any) ([]model.Entry, error) {
	out := make([]model.Entry, 0, len(vals))
	for _, v := range vals {
		e, err := scanEntry(v)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, nil
}

func scanEntry(v []any) (model.Entry, error) {
	if len(v) != 7 {
		return model.Entry{}, fmt.Errorf("store: 记录有 %d 列，想要 7", len(v))
	}
	id, err := asString(v[0])
	if err != nil {
		return model.Entry{}, err
	}
	created, err := asMillis(v[1])
	if err != nil {
		return model.Entry{}, err
	}
	day, err := asString(v[2])
	if err != nil {
		return model.Entry{}, err
	}
	tz, err := asInt64(v[3])
	if err != nil {
		return model.Entry{}, err
	}
	body, err := asString(v[4])
	if err != nil {
		return model.Entry{}, err
	}
	updated, err := asMillis(v[5])
	if err != nil {
		return model.Entry{}, err
	}
	deleted, hasDeleted, err := asOptMillis(v[6])
	if err != nil {
		return model.Entry{}, err
	}

	e := model.Entry{
		ID:          id,
		CreatedAt:   created,
		Day:         model.Day(day),
		TZOffsetMin: int(tz),
		Body:        body,
		UpdatedAt:   updated,
	}
	if hasDeleted {
		e.DeletedAt = &deleted
	}
	return e, nil
}

func scanTag(v []any) (model.Tag, error) {
	if len(v) != 4 {
		return model.Tag{}, fmt.Errorf("store: 标签有 %d 列，想要 4", len(v))
	}
	id, err := asInt64(v[0])
	if err != nil {
		return model.Tag{}, err
	}
	key, err := asString(v[1])
	if err != nil {
		return model.Tag{}, err
	}
	name, err := asString(v[2])
	if err != nil {
		return model.Tag{}, err
	}
	created, err := asMillis(v[3])
	if err != nil {
		return model.Tag{}, err
	}
	return model.Tag{ID: id, Key: key, Name: name, CreatedAt: created}, nil
}

func scanAttachment(v []any) (model.Attachment, error) {
	if len(v) != 9 {
		return model.Attachment{}, fmt.Errorf("store: 附件有 %d 列，想要 9", len(v))
	}
	entryID, err := asString(v[0])
	if err != nil {
		return model.Attachment{}, err
	}
	id, err := asString(v[1])
	if err != nil {
		return model.Attachment{}, err
	}
	kind, err := asString(v[2])
	if err != nil {
		return model.Attachment{}, err
	}
	rel, err := asString(v[3])
	if err != nil {
		return model.Attachment{}, err
	}
	name, err := asString(v[4])
	if err != nil {
		return model.Attachment{}, err
	}
	mime, err := asString(v[5])
	if err != nil {
		return model.Attachment{}, err
	}
	size, err := asInt64(v[6])
	if err != nil {
		return model.Attachment{}, err
	}
	sha, err := asOptString(v[7])
	if err != nil {
		return model.Attachment{}, err
	}
	created, err := asMillis(v[8])
	if err != nil {
		return model.Attachment{}, err
	}
	return model.Attachment{
		ID:           id,
		EntryID:      entryID,
		Kind:         model.Kind(kind),
		RelPath:      rel,
		OriginalName: name,
		MIME:         mime,
		SizeBytes:    size,
		SHA256:       sha,
		CreatedAt:    created,
	}, nil
}

func asString(v any) (string, error) {
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("store: 列值 %v (%T) 不是字符串", v, v)
	}
	return s, nil
}

func asOptString(v any) (string, error) {
	if v == nil {
		return "", nil
	}
	return asString(v)
}

func asInt64(v any) (int64, error) {
	n, ok := v.(int64)
	if !ok {
		return 0, fmt.Errorf("store: 列值 %v (%T) 不是整数", v, v)
	}
	return n, nil
}

func asMillis(v any) (time.Time, error) {
	n, err := asInt64(v)
	if err != nil {
		return time.Time{}, err
	}
	return time.UnixMilli(n).UTC(), nil
}

func asOptMillis(v any) (time.Time, bool, error) {
	if v == nil {
		return time.Time{}, false, nil
	}
	t, err := asMillis(v)
	return t, err == nil, err
}

func (s *Store) singleInt(ctx context.Context, sql string, args ...any) (int, error) {
	rows, err := s.db.Query(ctx, sql, args...)
	if err != nil {
		return 0, fmt.Errorf("store: %s: %w", sql, err)
	}
	if len(rows.Values) != 1 || len(rows.Values[0]) != 1 {
		return 0, fmt.Errorf("store: %s 返回 %d 行: %w", sql, len(rows.Values), ErrInvalidStore)
	}
	n, err := asInt64(rows.Values[0][0])
	if err != nil {
		return 0, err
	}
	return int(n), nil
}

func (s *Store) singleString(ctx context.Context, sql string) (string, error) {
	rows, err := s.db.Query(ctx, sql)
	if err != nil {
		return "", fmt.Errorf("store: %s: %w", sql, err)
	}
	if len(rows.Values) != 1 || len(rows.Values[0]) != 1 {
		return "", fmt.Errorf("store: %s 返回 %d 行: %w", sql, len(rows.Values), ErrInvalidStore)
	}
	return asString(rows.Values[0][0])
}
