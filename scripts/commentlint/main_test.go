package main

import (
	"strings"
	"testing"
)

func TestCompareRatchetsBothWays(t *testing.T) {
	got := compare(map[string]int{"a.go": 3, "b.go": 1, "new.go": 1}, map[string]int{"a.go": 3, "b.go": 2})
	var grew, stale int
	for _, p := range got {
		if p.grew {
			grew++
		} else {
			stale++
		}
	}
	if grew != 1 || stale != 1 {
		t.Fatalf("want one new-comment and one stale-baseline problem: %+v", got)
	}
}

func TestShellCommentsIgnoreQuotesShebangAndDirectives(t *testing.T) {
	src := "#!/usr/bin/env bash\n# full line\nx 'has#heading' \"a # b\" $# # trailing\n# shellcheck disable=SC2086\necho done\n"
	n, err := countShell(strings.NewReader(src))
	if err != nil || n != 2 {
		t.Fatalf("got %d %v, want 2", n, err)
	}
}
