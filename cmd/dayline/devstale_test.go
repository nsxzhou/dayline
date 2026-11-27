package main

import (
	"reflect"
	"testing"
)

func TestOtherPIDs(t *testing.T) {
	cases := []struct {
		name string
		in   string
		self int
		want []int
	}{
		{"去掉自己", "101\n102\n", 101, []int{102}},
		{"多空白", " 7  8 \n\n9\n", 0, []int{7, 8, 9}},
		{"空输出", "", 5, nil},
		{"忽略非数字和自己", "abc\n12\n", 12, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := otherPIDs(c.in, c.self); !reflect.DeepEqual(got, c.want) {
				t.Errorf("otherPIDs(%q, %d) = %v, want %v", c.in, c.self, got, c.want)
			}
		})
	}
}
