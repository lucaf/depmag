package report

import (
	"strings"
	"testing"
)

// TestSuggestionCarriesTheCaveatOnce: a block of suggested commands ends with
// CommandCaveat exactly once, however many commands it holds, and every
// command in it carries the result's context flags.
func TestSuggestionCarriesTheCaveatOnce(t *testing.T) {
	res := collectTarget(t, "sharedmodule", []string{"./cmd/app"})
	for _, specs := range [][]cmdSpec{
		{{"impact", nil, []string{"corp.example/a"}}},
		{{"who", []string{"--package"}, []string{"corp.example/a"}},
			{"who", []string{"--module"}, []string{"corp.example/a"}}},
	} {
		block := suggest(res, "  ", specs...)
		lines := strings.Split(block, "\n")
		if len(lines) != len(specs)+1 {
			t.Fatalf("%d lines for %d commands, want one per command and one caveat:\n%s",
				len(lines), len(specs), block)
		}
		if strings.Count(block, CommandCaveat) != 1 || lines[len(lines)-1] != "  "+CommandCaveat {
			t.Errorf("the caveat is not printed exactly once, last:\n%s", block)
		}
		for i := range specs {
			if !strings.HasPrefix(lines[i], "  depmag "+specs[i].name+" --goos=") {
				t.Errorf("line %d is not a command carrying the context:\n%s", i, block)
			}
		}
	}
}

// TestCommandLineQuotesForDisplay: the printed line is derived from the
// argument vector for display only, and quotes an argument a POSIX shell would
// split or expand, so pasting it passes the same vector.
func TestCommandLineQuotesForDisplay(t *testing.T) {
	for _, tc := range []struct {
		argv []string
		want string
	}{
		{[]string{"who", "--tests=exclude", "./cmd/app", "corp.example/y"},
			"depmag who --tests=exclude ./cmd/app corp.example/y"},
		{[]string{"who", "../with space/...", "x"}, "depmag who '../with space/...' x"},
		{[]string{"who", "it's", ""}, `depmag who 'it'\''s' ''`},
		{[]string{"who", "$HOME*"}, "depmag who '$HOME*'"},
	} {
		if got := CommandLine(tc.argv); got != tc.want {
			t.Errorf("CommandLine(%q) = %s, want %s", tc.argv, got, tc.want)
		}
	}
}
