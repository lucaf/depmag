package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// DEFECTS.md D47 through the command: a malformed GOFLAGS entry exits 2 with
// no document, and the diagnostic names the entry quoted and escaped, so a
// vertical tab reads as `\v` and a no-break space as ` ` rather than
// printing raw. An admitted entry reaches the record: `-tags=enterprise<U+00A0>b`
// is one tag, which activates nothing on the tags fixture, where
// `-tags=enterprise` reaches net/http/httptest; `-mod=` is read as unset.
// Membership of the surface's packages is asserted, not a count.
func TestAMalformedGoflagsEntryIsRefusedOnTheCommandLine(t *testing.T) {
	t.Chdir(fixtureDir(t, "tags"))
	args := []string{"surface", "--json", "./cmd/t"}
	for _, tc := range []struct{ goflags, entry, reason string }{
		{"-trimpath\v-overlay=ov.json", "-trimpath\v-overlay=ov.json", "invisible character"},
		{"-trimpath -overlay=ov.json", "-trimpath -overlay=ov.json", "invisible character"},
		{"---overlay=ov.json", "---overlay=ov.json", "is not a flag"},
		{"---trimpath", "---trimpath", "is not a flag"},
		{"-overlay=ov.json stray", "stray", "is not a flag"},
		{"-trimpath -modfile", "-modfile", "needs a value"},
		{"-mod", "-mod", "needs a value"},
	} {
		t.Setenv("GOFLAGS", tc.goflags)
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != exitError {
			t.Errorf("GOFLAGS=%q: exit %d, want %d\nstderr: %s", tc.goflags, got, exitError, errb.String())
		}
		if out.Len() != 0 {
			t.Errorf("GOFLAGS=%q: a refused run wrote a document:\n%s", tc.goflags, out.String())
		}
		msg := errb.String()
		if want := "depmag: GOFLAGS entry " + strconv.Quote(tc.entry); !strings.HasPrefix(msg, want) || !strings.Contains(msg, tc.reason) {
			t.Errorf("GOFLAGS=%q: stderr %q, want it to begin %q and say %q", tc.goflags, msg, want, tc.reason)
		}
		if i := strings.IndexFunc(msg, func(r rune) bool { return r != ' ' && r != '\n' && (unicode.IsSpace(r) || !unicode.IsPrint(r)) }); i >= 0 {
			t.Errorf("GOFLAGS=%q: stderr prints an invisible character raw at byte %d: %q", tc.goflags, i, msg)
		}
	}

	const tagged = "net/http/httptest"
	for _, tc := range []struct {
		goflags string
		tags    []string
		mode    string
		reaches bool
	}{
		{"-tags=enterprise", []string{"enterprise"}, "readonly", true},
		{"-tags=enterprise b", []string{"enterprise b"}, "readonly", false},
		{"-mod=", nil, "readonly", false},
	} {
		t.Setenv("GOFLAGS", tc.goflags)
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != exitOK {
			t.Fatalf("GOFLAGS=%q: exit %d, want %d\nstderr: %s", tc.goflags, got, exitOK, errb.String())
		}
		var doc struct {
			Context struct {
				Tags       []string `json:"tags"`
				ModuleMode string   `json:"module_mode"`
			} `json:"effective_context"`
			Surface struct {
				Packages []struct {
					Path string `json:"path"`
				} `json:"packages"`
			} `json:"surface"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatalf("GOFLAGS=%q: stdout is not a JSON document: %v", tc.goflags, err)
		}
		if !slices.Equal(doc.Context.Tags, tc.tags) || doc.Context.ModuleMode != tc.mode {
			t.Errorf("GOFLAGS=%q: recorded tags %q, mode %q; want %q, %q", tc.goflags, doc.Context.Tags, doc.Context.ModuleMode, tc.tags, tc.mode)
		}
		var has bool
		for _, p := range doc.Surface.Packages {
			has = has || p.Path == tagged
		}
		if has != tc.reaches {
			t.Errorf("GOFLAGS=%q: %s in the surface: %v, want %v", tc.goflags, tagged, has, tc.reaches)
		}
	}
}
