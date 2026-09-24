package report

import "testing"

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
