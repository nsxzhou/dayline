package store

import (
	"context"
	"testing"
	"time"

	"github.com/zhouzirui/dayline/internal/model"
)

func seedSearch(t *testing.T, st *Store) {
	t.Helper()
	ctx := context.Background()
	at := time.Date(2026, 11, 26, 9, 0, 0, 0, time.UTC)
	add := func(id, body string, tags ...string) {
		e, err := model.NewEntry(id, at, body)
		if err != nil {
			t.Fatal(err)
		}
		keys := make([]model.TagKey, 0, len(tags))
		for _, raw := range tags {
			k, err := model.NormalizeTag(raw)
			if err != nil {
				t.Fatal(err)
			}
			keys = append(keys, k)
		}
		if err := st.CreateEntry(ctx, e, keys, nil); err != nil {
			t.Fatal(err)
		}
		at = at.Add(time.Minute)
	}
	add("e1", "把评审意见整理成三条", "work")
	add("e2", "Work/项目A 的会议记录", "Work/项目A")
	add("e3", "周末去买咖啡", "life")
	add("e4", "百分之百 100% 完成", "misc")
}

func TestSearchBodyTagAndCount(t *testing.T) {
	st := openTemp(t)
	ctx := context.Background()
	seedSearch(t, st)

	cases := []struct {
		name  string
		query string
		tag   string
		want  []string
	}{
		{"中文正文", "评审", "", []string{"e1"}},
		{"标签显示名", "项目a", "", []string{"e2"}},
		{"父标签含子标签", "", "work", []string{"e2", "e1"}},
		{"正文与标签组合", "会议", "work", []string{"e2"}},
		{"百分号按字面", "%", "", []string{"e4"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := st.Search(ctx, c.query, c.tag, nil, 100)
			if err != nil {
				t.Fatal(err)
			}
			ids := make([]string, len(got))
			for i, e := range got {
				ids[i] = e.ID
			}
			if len(ids) != len(c.want) {
				t.Fatalf("结果 = %v，想要 %v", ids, c.want)
			}
			for i := range ids {
				if ids[i] != c.want[i] {
					t.Fatalf("结果 = %v，想要 %v", ids, c.want)
				}
			}
			n, err := st.SearchCount(ctx, c.query, c.tag)
			if err != nil {
				t.Fatal(err)
			}
			if n != len(c.want) {
				t.Errorf("计数 = %d，想要 %d", n, len(c.want))
			}
		})
	}
}

func TestSearchPaging(t *testing.T) {
	st := openTemp(t)
	ctx := context.Background()
	seedSearch(t, st)

	first, err := st.Search(ctx, "", "work", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 || first[0].ID != "e2" {
		t.Fatalf("第一页 = %+v", first)
	}
	last := first[0]
	next, err := st.Search(ctx, "", "work", &TimelineCursor{
		Day: last.Day, CreatedAt: last.CreatedAt, ID: last.ID,
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(next) != 1 || next[0].ID != "e1" {
		t.Fatalf("第二页 = %+v", next)
	}
}

func TestTagUsages(t *testing.T) {
	st := openTemp(t)
	ctx := context.Background()
	seedSearch(t, st)

	usages, err := st.TagUsages(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(usages) != 4 {
		t.Fatalf("标签使用 = %+v", usages)
	}
	for _, u := range usages {
		if u.Tag.Key == "work" && u.Entries != 1 {
			t.Errorf("work 使用 = %+v", u)
		}
	}
}
