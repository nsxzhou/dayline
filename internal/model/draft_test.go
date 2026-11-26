package model

import (
	"errors"
	"testing"
	"time"
)

func TestDraftEmpty(t *testing.T) {
	for _, body := range []string{"", "   ", "\n\t"} {
		if !(Draft{Body: body}).Empty() {
			t.Errorf("Draft{%q} 应当视为空", body)
		}
	}
	if (Draft{Body: "x"}).Empty() {
		t.Error("有内容的草稿被判为空")
	}
}

func TestDraftValidate(t *testing.T) {
	if err := (Draft{Body: "x"}).Validate(); !errors.Is(err, ErrInvalid) {
		t.Errorf("缺更新时间应当被拒绝，得到 %v", err)
	}
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	if err := (Draft{Body: "x", UpdatedAt: now}).Validate(); err != nil {
		t.Errorf("合法草稿被拒: %v", err)
	}
}
