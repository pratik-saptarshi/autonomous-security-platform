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
		{"develop to main", []string{"promotion", "main", "develop"}, "", 0},
		{"feature to main", []string{"promotion", "main", "feat/x"}, "", 1},
		{"feature to develop", []string{"promotion", "develop", "feat/x"}, "", 0},
		{"promotion missing head", []string{"promotion", "main"}, "", 2},
	}
	for _, c := range cases {
		if got := run(c.args, strings.NewReader(c.in), io.Discard); got != c.want {
			t.Errorf("%s: got exit %d, want %d", c.name, got, c.want)
		}
	}
}
