package id

import (
	"testing"

	"github.com/google/uuid"
)

func TestNewIsUUIDv7(t *testing.T) {
	s, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if !Valid(s) {
		t.Fatalf("New 返回的不是 UUIDv7: %s", s)
	}
}

func TestNewIsUnique(t *testing.T) {
	seen := make(map[string]bool, 1000)
	for i := 0; i < 1000; i++ {
		s, err := New()
		if err != nil {
			t.Fatal(err)
		}
		if seen[s] {
			t.Fatalf("重复的 id: %s", s)
		}
		seen[s] = true
	}
}

func TestValidRejectsOtherVersions(t *testing.T) {
	v4 := uuid.New().String() // google/uuid 的 New 是 v4
	if Valid(v4) {
		t.Errorf("v4 被当成有效 id: %s", v4)
	}
	if Valid("not-a-uuid") || Valid("") {
		t.Error("非法字符串被判为有效")
	}
}
