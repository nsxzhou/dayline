package model

import (
	"errors"
	"testing"
	"time"
)

func TestNewEntryAtNightKeepsDay(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	now := time.Date(2026, 11, 26, 23, 59, 0, 0, loc)

	e, err := NewEntry("e1", now, "夜里记一句")
	if err != nil {
		t.Fatal(err)
	}
	if e.Day != "2026-11-26" {
		t.Errorf("day = %s，想要 2026-11-26", e.Day)
	}
	if e.TZOffsetMin != 8*60 {
		t.Errorf("tz offset = %d 分钟，想要 480", e.TZOffsetMin)
	}
	if e.CreatedAt.Location() != time.UTC {
		t.Errorf("CreatedAt 应存 UTC，实际 %s", e.CreatedAt.Location())
	}
	if !e.Alive() {
		t.Error("新记录不该在回收站")
	}
}

func TestEntryDaySurvivesZoneChange(t *testing.T) {
	// 在 UTC+8 的 01:30 创建（UTC-5 仍是前一天）；之后在任何时区回看，day 都不改写。
	loc := time.FixedZone("UTC+8", 8*3600)
	now := time.Date(2026, 11, 26, 1, 30, 0, 0, loc)
	e, err := NewEntry("e1", now, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := DayOf(e.CreatedAt.In(time.FixedZone("UTC-5", -5*3600))); got == e.Day {
		t.Fatal("测试前提不成立：该时刻在 UTC-5 仍是同一天")
	}
	if err := e.Validate(); err != nil {
		t.Errorf("按存下来的偏移校验应通过: %v", err)
	}
}

func TestEditKeepsCreationTimeAndDay(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, loc)
	e, err := NewEntry("e1", now, "初稿")
	if err != nil {
		t.Fatal(err)
	}
	edited, err := e.WithBody("改过的正文", now.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if edited.Day != e.Day || !edited.CreatedAt.Equal(e.CreatedAt) {
		t.Error("编辑改动了创建时间或 day")
	}
	if !edited.UpdatedAt.After(e.UpdatedAt) {
		t.Error("编辑没有推进 UpdatedAt")
	}
}

func TestDeleteAndRestore(t *testing.T) {
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	e, err := NewEntry("e1", now, "正文")
	if err != nil {
		t.Fatal(err)
	}
	del := e.Deleted(now.Add(time.Minute))
	if del.Alive() {
		t.Fatal("删除后仍在时间线")
	}
	if e.Alive() != true {
		t.Fatal("Deleted 修改了原值")
	}
	back := del.Restored()
	if !back.Alive() {
		t.Fatal("恢复失败")
	}
	if !back.UpdatedAt.Equal(e.UpdatedAt) {
		t.Error("删除/恢复不该推进 UpdatedAt")
	}
}

func TestEntryValidation(t *testing.T) {
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	if _, err := NewEntry("", now, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("空 id 应当被拒绝，得到 %v", err)
	}
	if _, err := NewEntry("e1", time.Time{}, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("零时间应当被拒绝，得到 %v", err)
	}

	e, err := NewEntry("e1", now, "")
	if err != nil {
		t.Fatal(err)
	}
	bad := e
	bad.Day = "2026-11-25"
	if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("day 与时间不符应当被拒绝，得到 %v", err)
	}
	bad = e
	bad.TZOffsetMin = 15 * 60
	if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("偏移越界应当被拒绝，得到 %v", err)
	}
	bad = e
	bad.UpdatedAt = e.CreatedAt.Add(-time.Second)
	if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("更新时间早于创建时间应当被拒绝，得到 %v", err)
	}
	if _, err := e.WithBody("x", e.CreatedAt.Add(-time.Hour)); !errors.Is(err, ErrInvalid) {
		t.Errorf("把更新时间改到过去应当被拒绝，得到 %v", err)
	}
}
