package gotool

import (
	"slices"
	"strings"
	"testing"
)

// parseToolTags takes one list, in any order and with a tag repeated, and one
// line for each member of a workspace where they are equal. Anything else is
// an error that quotes what was printed, never a shorter list.
func TestParseToolTags(t *testing.T) {
	for _, tc := range []struct {
		out  string
		want []string
	}{
		{"[amd64.v1 goexperiment.regabi]\n", []string{"amd64.v1", "goexperiment.regabi"}},
		{"[b a b]\n", []string{"a", "b"}},
		{"[b a]\n[b a]\n[b a]\n", []string{"a", "b"}},
		{"[arm64.v8.0]", []string{"arm64.v8.0"}},
		{"[]\n", []string{}},
		{"[]\n[]\n", []string{}},
	} {
		got, err := parseToolTags(tc.out)
		if err != nil || got == nil || !slices.Equal(got, tc.want) {
			t.Errorf("parseToolTags(%q) = %#v, %v; want %#v", tc.out, got, err, tc.want)
		}
	}
	for _, tc := range []struct{ out, says string }{
		{"", `printed "", which is not a list`},
		{"\n", `printed "", which is not a list`},
		{"a b\n", `printed "a b", which`},
		{"[a b\n", `printed "[a b", which`},
		{"a b]\n", `printed "a b]", which`},
		{"[a  b]\n", `printed "[a  b]", which`},
		{"[ ]\n", `printed "[ ]", which`},
		{"[a] [b]\n", `printed "[a] [b]", which`},
		{"[a,b]\n", `printed "[a,b]", which`},
		{"[a]\n\n", `printed "", which`},
		{"go: a warning\n[a]\n", `printed "go: a warning", which`},
		{"[a]\n[b]\n", "different lists of tool tags, [a] and [b]"},
		{"[a b]\n[a b]\n[a]\n", "different lists of tool tags, [a b] and [a]"},
		{"[a]\n[]\n", "different lists of tool tags, [a] and []"},
	} {
		if got, err := parseToolTags(tc.out); err == nil || got != nil || !strings.Contains(err.Error(), tc.says) {
			t.Errorf("parseToolTags(%q) = %q, %v; want an error holding %q", tc.out, got, err, tc.says)
		}
	}
}
