package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/zhouzirui/dayline/internal/model"
)

func TestPurgeEntryRemovesRowsOnly(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	e := mustEntry(t, "e1", at, "带附件")
	a := mustAttachment(t, "a1", "e1")
	if err := s.CreateEntry(ctx, e, []model.TagKey{mustTag(t, "work")}, []model.Attachment{a}); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteEntry(ctx, "e1", at.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.PurgeEntry(ctx, "e1"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Entry(ctx, "e1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("条目仍在: %v", err)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM attachments WHERE entry_id = 'e1'`); n != 0 {
		t.Errorf("附件行还在: %d", n)
	}
	if n := count(t, s, `SELECT COUNT(*) FROM entry_tags WHERE entry_id = 'e1'`); n != 0 {
		t.Errorf("标签关联还在: %d", n)
	}
}

func TestPurgeRejectsLiveEntry(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	e := mustEntry(t, "e1", time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC), "还活着")
	if err := s.CreateEntry(ctx, e, nil, nil); err != nil {
		t.Fatal(err)
	}
	if err := s.PurgeEntry(ctx, "e1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("活着的记录被删了: %v", err)
	}
	if _, err := s.Entry(ctx, "e1"); err != nil {
		t.Errorf("记录不在了: %v", err)
	}
}

func TestPurgeTrashBefore(t *testing.T) {
	s := openTemp(t)
	ctx := context.Background()
	at := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	for _, id := range []string{"old", "new"} {
		e := mustEntry(t, id, at, id)
		if err := s.CreateEntry(ctx, e, nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteEntry(ctx, "old", at.Add(-40*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteEntry(ctx, "new", at.Add(-5*24*time.Hour)); err != nil {
		t.Fatal(err)
	}
	n, err := s.PurgeTrashBefore(ctx, at.Add(-30*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Errorf("清理条数 = %d", n)
	}
	if _, err := s.Entry(ctx, "old"); !errors.Is(err, ErrNotFound) {
		t.Errorf("旧条目仍在: %v", err)
	}
	if _, err := s.Entry(ctx, "new"); err != nil {
		t.Errorf("新条目被误删: %v", err)
	}
}
