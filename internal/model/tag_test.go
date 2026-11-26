package model

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestNormalizeTag(t *testing.T) {
	cases := []struct {
		in   string
		key  string
		name string
	}{
		{"work", "work", "work"},
		{" Work ", "work", "Work"},
		{"Work/Project-A", "work/project-a", "Work/Project-A"},
		{"WORK", "work", "WORK"},
		{"ＷＯＲＫ", "work", "WORK"},      // 全角经 NFKC 折叠
		{"#work", "work", "work"},     // 手写 # 不进入键
		{"a//b///", "a/b", "a/b"},     // 合并连续分隔符
		{`a\b`, "a/b", "a/b"},         // 反斜杠算分隔符
		{"工作 / 项目", "工作/项目", "工作/项目"}, // 段内空白折叠
		{"work/  project a ", "work/project a", "work/project a"},
		{"＃工作", "工作", "工作"}, // 全角井号先被 NFKC 折叠
	}
	for _, c := range cases {
		got, err := NormalizeTag(c.in)
		if err != nil {
			t.Errorf("NormalizeTag(%q) 失败: %v", c.in, err)
			continue
		}
		if got.Key != c.key || got.Name != c.name {
			t.Errorf("NormalizeTag(%q) = {%q, %q}，想要 {%q, %q}", c.in, got.Key, got.Name, c.key, c.name)
		}
	}
}

func TestNormalizeTagRejects(t *testing.T) {
	for _, in := range []string{"", "   ", "#", "///", "a" + strings.Repeat("x", MaxTagLen), "a\x00b", "a\x1fb"} {
		if _, err := NormalizeTag(in); !errors.Is(err, ErrInvalid) {
			t.Errorf("NormalizeTag(%q) 应当被拒绝，得到 %v", in, err)
		}
	}
}

func TestTagValidate(t *testing.T) {
	now := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	ok := Tag{ID: 1, Key: "work/project-a", Name: "Work/Project-A", CreatedAt: now}
	if err := ok.Validate(); err != nil {
		t.Fatalf("合法标签被拒: %v", err)
	}
	for name, tag := range map[string]Tag{
		"缺 key": {Name: "work", CreatedAt: now},
		"层级不一致": {Key: "work/project-a", Name: "Work", CreatedAt: now},
		"缺时间":   {Key: "work", Name: "work"},
	} {
		if err := tag.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: 应当被拒绝，得到 %v", name, err)
		}
	}
}
