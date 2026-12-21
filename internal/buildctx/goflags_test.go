package buildctx

import (
	"os/exec"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// DEFECTS.md D47: GOFLAGS is split as the Go command splits it, on ASCII
// space, tab, newline and carriage return and on nothing else, so a no-break
// space, a vertical tab or a form feed stays inside an entry. These are the
// lexical expectations alone, on the complete ordered list, before any entry
// is validated, interpreted, passed on or dropped: a malformed entry has a
// well-defined place in the list and is refused afterwards (the next test),
// and a quoted one is split here on the separators and refused afterwards
// too, naming the first entry holding a quote.
func TestGoflagsAreSplitAsTheGoCommandSplitsThem(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []string
	}{
		{"", nil},
		{" ", nil},
		{"  -trimpath  ", []string{"-trimpath"}},
		{"\t-trimpath\t\t-v", []string{"-trimpath", "-v"}},
		{"\n-trimpath\n", []string{"-trimpath"}},
		{"\r-trimpath\r", []string{"-trimpath"}},
		{" \t\r\n-tags=x\n\r\t -v\r\n", []string{"-tags=x", "-v"}},
		{"-trimpath -tags=x,y -mod=vendor -v=false --modcacherw -race -p=4",
			[]string{"-trimpath", "-tags=x,y", "-mod=vendor", "-v=false", "--modcacherw", "-race", "-p=4"}},
		{"-tags=a\u00a0b", []string{"-tags=a\u00a0b"}},
		{"-trimpath\v-overlay=ov.json", []string{"-trimpath\v-overlay=ov.json"}},
		{"-v\f-x", []string{"-v\f-x"}},
		{"-v\u2003-x -tags=a\u3000", []string{"-v\u2003-x", "-tags=a\u3000"}},
		{"\u0085-v", []string{"\u0085-v"}},
		{"-overlay=ov.json stray", []string{"-overlay=ov.json", "stray"}},
		{"---trimpath", []string{"---trimpath"}},
		{"-trimpath -modfile", []string{"-trimpath", "-modfile"}},
		{"-mod", []string{"-mod"}},
		{"-mod=", []string{"-mod="}},
		{"'-overlay=ov.json'", []string{"'-overlay=ov.json'"}},
		{`-trimpath "-tags=a b"`, []string{"-trimpath", `"-tags=a`, `b"`}},
	} {
		if got := splitGoflags(tc.in); !sameEntries(got, tc.want) {
			t.Errorf("GOFLAGS=%q: split %q, want %q", tc.in, got, tc.want)
		}
	}
	for _, in := range []string{"'-overlay=ov.json'", `-trimpath "-tags=a b"`, `-ldflags='-s'`} {
		_, err := goflagsEntries(in)
		if err == nil || !strings.Contains(err.Error(), "contains a quote") {
			t.Errorf("GOFLAGS=%q: error %v, want the quoted entry refused", in, err)
		}
	}
}

// The Go command names the first entry it refuses, and refuses them in
// order: a non-flag by its spelling, an unknown flag by its name. So for an
// input whose entries DepMag splits as listed, the entry the Go command names
// follows from the list, and an input it splits otherwise names another. `go
// version` loads no package, reads no module and writes nothing, and parses
// GOFLAGS as every command but `go env` and `go bug` does (InitGOFLAGS in
// cmd/go/internal/base/goflags.go); it is the toolchain on the path, under
// GOTOOLCHAIN=local, that is measured. GOENV is off, since the Go command
// reads an empty GOFLAGS from a `go env -w` file where one is persisted, and
// the empty and blank cases are this tokenizer's, not that lookup's.
func TestTheSplitIsTheGoCommandsOnTheToolchainOnThePath(t *testing.T) {
	for _, tc := range []struct {
		in    string
		split []string
		named string // what the Go command's diagnostic names; "" where it exits 0
	}{
		{"-tags=a\u00a0b stray", []string{"-tags=a\u00a0b", "stray"}, `non-flag "stray"`},
		{"-trimpath\v-overlay=ov.json stray", []string{"-trimpath\v-overlay=ov.json", "stray"}, "unknown flag -trimpath\v-overlay"},
		{"-v\f-x stray", []string{"-v\f-x", "stray"}, "unknown flag -v\f-x"},
		{"-v\u2003-x stray", []string{"-v\u2003-x", "stray"}, "unknown flag -v\u2003-x"},
		{"\u0085-v", []string{"\u0085-v"}, `non-flag "\u0085-v"`},
		{" \t\r\n-tags=x\n\r\t -v\r\n stray", []string{"-tags=x", "-v", "stray"}, `non-flag "stray"`},
		{"---trimpath", []string{"---trimpath"}, `non-flag "---trimpath"`},
		{"-= --= - --", []string{"-=", "--=", "-", "--"}, `non-flag "-="`},
		{"-trimpath -modfile -mod -mod= -tags= --v", []string{"-trimpath", "-modfile", "-mod", "-mod=", "-tags=", "--v"}, ""},
		{"", nil, ""},
		{" ", nil, ""},
	} {
		if got := splitGoflags(tc.in); !sameEntries(got, tc.split) {
			t.Errorf("GOFLAGS=%q: split %q, want %q", tc.in, got, tc.split)
		}
		cmd := exec.Command("go", "version")
		cmd.Env = append(cmd.Environ(), "GOFLAGS="+tc.in, "GOTOOLCHAIN=local", "GOENV=off")
		out, err := cmd.CombinedOutput()
		switch {
		case tc.named == "" && err != nil:
			t.Errorf("GOFLAGS=%q: go version failed: %v\n%s", tc.in, err, out)
		case tc.named != "" && (err == nil || !strings.Contains(string(out), "parsing $GOFLAGS: "+tc.named)):
			t.Errorf("GOFLAGS=%q: go version exited %v with %q, want it to name %q", tc.in, err, out, tc.named)
		}
	}
}

// DEFECTS.md D47: every entry is held to the Go command's shape, whether
// DepMag interprets, passes on or drops it, and the four it interprets must
// carry a value. The refused entry is named in its quoted, escaped form, so
// that a control character or a no-break space is visible in the diagnostic
// rather than printed raw. The name rule has two halves, white space and a
// character that does not print: U+200B (a format character, not a space)
// and the escape character pin the second, and fail if it is dropped. A name
// holding a byte that is not UTF-8, or U+FFFD, is refused too (the owner's
// ruling of 2026-12-21): such a byte decodes as U+FFFD, which prints, and
// go env -json, which DepMag reads GOFLAGS from, prints it as U+FFFD, so the
// two cannot be told apart; the Go command knows neither name.
func TestMalformedGoflagsEntriesAreRefused(t *testing.T) {
	for _, tc := range []struct {
		goflags, entry, reason string
	}{
		{"-trimpath\v-overlay=ov.json", "-trimpath\v-overlay=ov.json", "invisible character"},
		{"-v\f-x", "-v\f-x", "invisible character"},
		{"-trimpath\u00a0-overlay=ov.json", "-trimpath\u00a0-overlay=ov.json", "invisible character"},
		{"-trimpath\u200b-overlay=ov.json", "-trimpath\u200b-overlay=ov.json", "invisible character"},
		{"-x\x1b[2J", "-x\x1b[2J", "invisible character"},
		// A byte that is not UTF-8, alone and inside an entry whose visible
		// parts read as two entries, by the owner's ruling of 2026-12-21;
		// admitted, and dropped, until then.
		{"-a\xffb", "-a\xffb", "not UTF-8"},
		{"-trimpath\xff-overlay=ov.json", "-trimpath\xff-overlay=ov.json", "not UTF-8"},
		{"-a\ufffdb", "-a\ufffdb", "U+FFFD"},
		{"---overlay=ov.json", "---overlay=ov.json", "is not a flag"},
		{"---trimpath", "---trimpath", "is not a flag"},
		{"-overlay=ov.json stray", "stray", "is not a flag"},
		{"stray -trimpath", "stray", "is not a flag"},
		{"-", "-", "is not a flag"},
		{"--", "--", "is not a flag"},
		{"-=", "-=", "is not a flag"},
		{"-=x", "-=x", "is not a flag"},
		{"--=x", "--=x", "is not a flag"},
		{"\u0085-v", "\u0085-v", "is not a flag"},
		{"-trimpath -modfile", "-modfile", "needs a value"},
		{"-mod", "-mod", "needs a value"},
		{"--mod", "--mod", "needs a value"},
		{"-tags", "-tags", "needs a value"},
		{"-overlay -trimpath", "-overlay", "needs a value"},
	} {
		_, err := Resolve(Flags{}, Observed{GOFLAGS: tc.goflags})
		if err == nil {
			t.Errorf("GOFLAGS=%q: accepted, want %q refused", tc.goflags, tc.entry)
			continue
		}
		msg := err.Error()
		if !strings.HasPrefix(msg, "GOFLAGS entry "+strconv.Quote(tc.entry)) || !strings.Contains(msg, tc.reason) {
			t.Errorf("GOFLAGS=%q: error %q, want it to name %s and say %q", tc.goflags, msg, strconv.Quote(tc.entry), tc.reason)
		}
		if i := strings.IndexFunc(msg, func(r rune) bool { return r != ' ' && (unicode.IsSpace(r) || !unicode.IsPrint(r)) }); i >= 0 {
			t.Errorf("GOFLAGS=%q: the diagnostic prints an invisible character raw at byte %d: %q", tc.goflags, i, msg)
		}
		if _, err := Resolve(Flags{}, Observed{GOFLAGS: tc.goflags, VendorPresent: true}); err == nil || err.Error() != msg {
			t.Errorf("GOFLAGS=%q in a vendor context: error %v, want the same refusal", tc.goflags, err)
		}
	}
}

// sameEntries compares two entry lists, zero entries however represented.
func sameEntries(got, want []string) bool {
	return len(got) == 0 && len(want) == 0 || reflect.DeepEqual(got, want)
}

// What the shape check admits: boolean entries with and without a value,
// double-dash entries, an empty value on each interpreted flag, and an entry
// DepMag drops or passes on whose value only the Go command judges.
func TestWellFormedGoflagsEntriesAreAdmitted(t *testing.T) {
	for _, tc := range []struct {
		goflags string
		vendor  bool
		mode    ModuleMode
		tags    []string
	}{
		{"-mod=", false, ModeReadonly, nil},
		{"-mod=", true, ModeVendor, nil},
		{"-mod=vendor", true, ModeVendor, nil},
		{"--mod=readonly", false, ModeReadonly, nil},
		{"-tags=", false, ModeReadonly, nil},
		{"-tags=a\u00a0b", false, ModeReadonly, []string{"a\u00a0b"}},
		{"-tags=a,b\v", false, ModeReadonly, []string{"a", "b\v"}},
		{"-trimpath --trimpath -v=false --v=true -modcacherw", false, ModeReadonly, nil},
		// A bare value-taking entry DepMag does not interpret is admitted; it
		// was a bare -ldflags beside -race until the owner ruled both refused
		// (DEFECTS.md D43, TestTheTenRefusedGoflagsEntriesAreRefused).
		{"-e -bogus -gcflags -p -p=maybe -x=notabool", false, ModeReadonly, nil},
		{"-modfile= -overlay=", false, ModeReadonly, nil},
	} {
		got, err := Resolve(Flags{}, Observed{GOFLAGS: tc.goflags, VendorPresent: tc.vendor})
		if err != nil {
			t.Errorf("GOFLAGS=%q: %v, want it admitted", tc.goflags, err)
			continue
		}
		if got.Mode != tc.mode || !reflect.DeepEqual(got.Tags, tc.tags) || got.ModFile != nil || got.Overlay != nil {
			t.Errorf("GOFLAGS=%q: mode %q tags %q modfile %v overlay %v, want %q %q and no files",
				tc.goflags, got.Mode, got.Tags, got.ModFile, got.Overlay, tc.mode, tc.tags)
		}
	}
}

// DEFECTS.md D47: what reaches the Go command is the preserved entries as
// split, bytes and order intact, then the resolved context, -mod in GOFLAGS
// and the tags as one command-line argument (DEFECTS.md D57). A no-break
// space inside a preserved entry's value stays there, and one inside a tag
// stays in the one tag it is part of; the Go command, not DepMag, judges a
// preserved entry's value. Not the raw string, and not the complete list:
// the dropped and the interpreted entries are transformed by design
// (TestGoFlagsKeepsOnlyThePreservedInheritedEntries).
func TestGoFlagsForwardsThePreservedEntriesAsSplit(t *testing.T) {
	o := Observed{GOFLAGS: " \t-v=false\n--modcacherw\r\n-tags=a\u00a0b -pkgdir=out\u00a0dir -mod=readonly\t-trimpath -x=notabool\n"}
	c, err := Resolve(Flags{}, o)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.Tags, []string{"a\u00a0b"}) {
		t.Errorf("tags %q, want the one tag a\\u00a0b", c.Tags)
	}
	got, err := c.GoFlags(o)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"-v=false", "--modcacherw", "-pkgdir=out\u00a0dir", "-trimpath", "-x=notabool", "-mod=readonly"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GoFlags = %q, want %q", got, want)
	}
	if args := c.ListArgs(); !reflect.DeepEqual(args, []string{"-tags=a\u00a0b"}) {
		t.Errorf("ListArgs = %q, want the one tag as one argument", args)
	}
	for _, f := range got {
		if strings.ContainsFunc(f, isGoflagsSeparator) {
			t.Errorf("%q would split when the Go command reads it back", f)
		}
	}
}

// DEFECTS.md D57: a tag typed on the command line can hold a GOFLAGS
// separator, and rendered into GOFLAGS it ended the -tags entry and began
// another, an -overlay never recorded or a -mod=mod that wrote go.mod. The
// tags now travel as one argument of each `go list`, so the rendered GOFLAGS
// holds no entry a tag can supply and the argument is one element whatever
// the tag holds; the Go command reads it as the one tag typed. A tag holding
// a single quote is refused, since the Go command would read the value with
// quoting (resolveTags). The comma and space list, and the conflict with an
// inherited -tags, are as before. Of the reconstructed fields only the tags
// come from the command line: -mod is a fixed word, and -modfile and
// -overlay are one admitted GOFLAGS entry's value or a path derived from
// it, none of which can hold a separator.
func TestACommandLineTagAddsNoGoflagsEntry(t *testing.T) {
	for _, payload := range []string{"enterprise\t-overlay=ov.json", "enterprise\n-overlay=ov.json", "enterprise\r-overlay=ov.json", "x\t-mod=mod"} {
		c, err := Resolve(Flags{Tags: payload}, Observed{})
		if err != nil {
			t.Fatalf("--tags=%q: %v", payload, err)
		}
		if !reflect.DeepEqual(c.Tags, []string{payload}) || c.Overlay != nil || c.Mode != ModeReadonly {
			t.Errorf("--tags=%q: recorded tags %q, overlay %v, mode %q; want the one tag, no overlay, readonly", payload, c.Tags, c.Overlay, c.Mode)
		}
		goflags, err := c.GoFlags(Observed{})
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(goflags, []string{"-mod=readonly"}) {
			t.Errorf("--tags=%q: GOFLAGS %q, want only -mod=readonly", payload, goflags)
		}
		for _, entry := range splitGoflags(strings.Join(goflags, " ")) {
			if name := goflagName(entry); name == "overlay" || name == "tags" || entry == "-mod=mod" {
				t.Errorf("--tags=%q: the tag added the GOFLAGS entry %q", payload, entry)
			}
		}
		if args := c.ListArgs(); !reflect.DeepEqual(args, []string{"-tags=" + payload}) {
			t.Errorf("--tags=%q: ListArgs %q, want the tag as one argument", payload, args)
		}
	}
	for _, tc := range []struct {
		tags string
		want []string
	}{
		{"enterprise", []string{"enterprise"}},
		{"b,a c", []string{"a", "b", "c"}},
		{"a\"b", []string{"a\"b"}},
	} {
		c, err := Resolve(Flags{Tags: tc.tags}, Observed{})
		if err != nil || !reflect.DeepEqual(c.Tags, tc.want) {
			t.Errorf("--tags=%q: tags %q, %v; want %q", tc.tags, c.Tags, err, tc.want)
		}
	}
	if _, err := Resolve(Flags{Tags: "a'b,c"}, Observed{}); err == nil || !strings.HasPrefix(err.Error(), `build tag "a'b" holds a quote`) {
		t.Errorf("--tags=a'b,c: error %v, want the quoted tag refused", err)
	}
	if _, err := Resolve(Flags{Tags: "enterprise\t-overlay=ov.json"}, Observed{GOFLAGS: "-tags=enterprise"}); err == nil {
		t.Error("a command-line tag disagreeing with an inherited one must still conflict")
	}
}
