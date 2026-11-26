package model

import (
	"testing"
	"time"
)

func TestDayOfMidnight(t *testing.T) {
	loc := time.FixedZone("UTC+8", 8*3600)
	late := time.Date(2026, 11, 26, 23, 59, 59, 0, loc)
	early := time.Date(2026, 11, 27, 0, 0, 1, 0, loc)

	if got := DayOf(late); got != "2026-11-26" {
		t.Errorf("23:59 属于 %s，想要 2026-11-26", got)
	}
	if got := DayOf(early); got != "2026-11-27" {
		t.Errorf("00:00 属于 %s，想要 2026-11-27", got)
	}
}

func TestDayOfSameInstantDifferentZones(t *testing.T) {
	// 同一时刻，在 UTC+8 是 26 日 01:30，在 UTC-5 是 25 日 12:30。
	instant := time.Date(2026, 11, 25, 17, 30, 0, 0, time.UTC)
	east := instant.In(time.FixedZone("UTC+8", 8*3600))
	west := instant.In(time.FixedZone("UTC-5", -5*3600))

	if got := DayOf(east); got != "2026-11-26" {
		t.Errorf("UTC+8 的 day = %s，想要 2026-11-26", got)
	}
	if got := DayOf(west); got != "2026-11-25" {
		t.Errorf("UTC-5 的 day = %s，想要 2026-11-25", got)
	}
}

func TestParseDay(t *testing.T) {
	for _, s := range []string{"2026-11-26", "2024-02-29"} {
		if _, err := ParseDay(s); err != nil {
			t.Errorf("ParseDay(%q) 失败: %v", s, err)
		}
	}
	for _, s := range []string{"", "2026-1-2", "2026-13-01", "2023-02-29", "2026/11/26"} {
		if _, err := ParseDay(s); err == nil {
			t.Errorf("ParseDay(%q) 应当失败", s)
		}
	}
}

func TestDayTime(t *testing.T) {
	d, err := ParseDay("2026-11-26")
	if err != nil {
		t.Fatal(err)
	}
	loc := time.FixedZone("UTC+8", 8*3600)
	got := d.Time(loc)
	if got.Hour() != 0 || got.Minute() != 0 || got.Day() != 26 {
		t.Errorf("Day.Time = %s，想要当地 00:00", got)
	}
}
