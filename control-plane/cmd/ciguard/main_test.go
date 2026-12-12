package main

import (
	"io"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	cases := []struct {
		name string
		args []string
		in   string
		want int
	}{
		{"valid subject", []string{"subjects"}, "feat(kernel): x\nfix: y\n", 0},
		{"invalid subject", []string{"subjects"}, "feat: x\nUpdate stuff\n", 1},
		{"empty input fails closed", []string{"subjects"}, "", 2},
		{"no args", nil, "", 2},
		{"unknown command", []string{"nope"}, "", 2},
		{"develop to main", []string{"promotion", "main", "develop", "o/r", "o/r"}, "", 0},
		{"feature to main", []string{"promotion", "main", "feat/x", "o/r", "o/r"}, "", 1},
		{"feature to develop", []string{"promotion", "develop", "feat/x", "o/r", "o/r"}, "", 0},
		{"fork develop to main", []string{"promotion", "main", "develop", "o/r", "evil/r"}, "", 1},
		{"empty head repo", []string{"promotion", "main", "develop", "o/r", ""}, "", 2},
		{"missing repos", []string{"promotion", "main", "develop"}, "", 2},
	}
	for _, c := range cases {
		if got := run(c.args, strings.NewReader(c.in), io.Discard); got != c.want {
			t.Errorf("%s: got exit %d, want %d", c.name, got, c.want)
		}
	}
}
