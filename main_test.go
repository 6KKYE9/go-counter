package main

import (
	"strings"
	"testing"
)

func TestCountText(t *testing.T) {
	cases := []struct {
		name        string
		in          string
		wantLines   int
		wantWords   int
		wantChars   int
	}{
		{"空输入", "", 0, 0, 0},
		{"单行无空格", "hello", 1, 1, 5},
		{"多词一行", "foo bar baz", 1, 3, 11},
		{"多行", "a bb\nccc dddd\n", 2, 4, 12},
		{"空行不算词", "x\n\ny z", 3, 3, 4},
		{"中文按 rune 计", "你好 world", 1, 2, 8},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l, w, ch, err := countText(strings.NewReader(c.in))
			if err != nil {
				t.Fatalf("countText(%q) 返回错误: %v", c.in, err)
			}
			if l != c.wantLines || w != c.wantWords || ch != c.wantChars {
				t.Fatalf("countText(%q) = (%d,%d,%d), want (%d,%d,%d)",
					c.in, l, w, ch, c.wantLines, c.wantWords, c.wantChars)
			}
		})
	}
}
