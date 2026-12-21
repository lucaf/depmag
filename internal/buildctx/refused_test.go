package buildctx

import (
	"errors"
	"strings"
	"testing"
)

// theTen are the GOFLAGS entries the owner ruled refused at any value on
// 2026-12-20 (DEFECTS.md D43).
var theTen = []string{"race", "msan", "asan", "compiler", "cover", "coverpkg", "covermode", "buildmode", "ldflags", "linkshared"}

// refusedNames is the list a D43 refusal names, or nil and false for any
// other outcome: the text between "GOFLAGS sets " and ", which DepMag
// refuses", split at ", ".
func refusedNames(err error) ([]string, bool) {
	if err == nil {
		return nil, false
	}
	rest, ok := strings.CutPrefix(err.Error(), "GOFLAGS sets ")
	if !ok {
		return nil, false
	}
	list, _, ok := strings.Cut(rest, ", which DepMag refuses at any value")
	if !ok {
		return nil, false
	}
	return strings.Split(list, ", "), true
}

// DEFECTS.md D43, the owner's ruling of 2026-12-20: each of the ten is
// refused at any value, one dash or two, bare, empty or with a value, and the
// refusal names exactly that flag, with one dash, and never its value. At
// 6cd25c4 each was admitted and dropped.
func TestTheTenRefusedGoflagsEntriesAreRefused(t *testing.T) {
	for _, name := range theTen {
		value := "zqv" + name
		for _, entry := range []string{
			"-" + name, "--" + name, "-" + name + "=", "--" + name + "=",
			"-" + name + "=" + value, "--" + name + "=" + value,
		} {
			_, err := Resolve(Flags{}, Observed{GOFLAGS: "-trimpath " + entry})
			names, ok := refusedNames(err)
			if !ok || len(names) != 1 || names[0] != "-"+name {
				t.Errorf("GOFLAGS entry %q: error %v; want a refusal naming exactly -%s", entry, err, name)
				continue
			}
			if msg := err.Error(); strings.Contains(msg, value) || strings.Contains(msg, "--"+name) {
				t.Errorf("GOFLAGS entry %q: the refusal %q echoes the value or the dashes as written", entry, msg)
			}
		}
	}
	for _, tc := range []struct{ entry, name string }{
		{"-race=false", "-race"}, {"-buildmode=exe", "-buildmode"}, {"-compiler=gc", "-compiler"}, {"-ldflags=-s", "-ldflags"},
	} {
		names, ok := refusedNames(func() error { _, err := Resolve(Flags{}, Observed{GOFLAGS: tc.entry}); return err }())
		if !ok || len(names) != 1 || names[0] != tc.name {
			t.Errorf("GOFLAGS=%q: named %q (%v); want exactly %s", tc.entry, names, ok, tc.name)
		}
	}
}

// The owner's answer of 2026-12-20: several of the ten are each named, once,
// in the order GOFLAGS first sets them, which here is not the order of the
// ruling's list; one only begun like another (-cover, not -coverpkg) is not
// named.
func TestSeveralRefusedEntriesAreEachNamedOnce(t *testing.T) {
	_, err := Resolve(Flags{}, Observed{GOFLAGS: "-ldflags=-s -trimpath -cover -race --race -cover=1"})
	names, ok := refusedNames(err)
	want := []string{"-ldflags", "-cover", "-race"}
	if !ok || strings.Join(names, " ") != strings.Join(want, " ") {
		t.Errorf("named %q (%v), want %q; error %v", names, ok, want, err)
	}
}

// The nearest entries that are not refused (DEFECTS.md D43's scope): the
// thirteen passed on, which still reach GoFlags; and -pgo (ADR-0006), a name
// that only begins like one of the ten, -e, -work, -toolexec and a -tags or
// -gcflags value naming race, none of which is refused, and of which only
// -tags reaches the Go command, as the resolved tags.
func TestTheNearestEntriesAreNotRefused(t *testing.T) {
	preservedEntries := []string{"-a", "-asmflags=-I=x", "-buildvcs=false", "-gccgoflags=-O2", "-gcflags=-N",
		"-installsuffix=zz", "-modcacherw", "-n", "-p=2", "-pkgdir=out", "-trimpath", "-v", "-x"}
	if len(preservedEntries) != len(preserved) {
		t.Fatalf("%d preserved entries here, %d in preserved", len(preservedEntries), len(preserved))
	}
	for _, e := range preservedEntries {
		o := Observed{GOFLAGS: e}
		c, err := Resolve(Flags{}, o)
		if err != nil {
			t.Errorf("GOFLAGS=%q: %v, want it admitted", e, err)
			continue
		}
		got, err := c.GoFlags(o)
		if err != nil || len(got) != 2 || got[0] != e {
			t.Errorf("GOFLAGS=%q: GoFlags = %q, %v; want it passed on", e, got, err)
		}
	}
	for _, e := range []string{"-pgo", "-pgo=off", "-coverprofile=x", "-racex", "-compilerx=1", "-covermodes=set",
		"-e", "-work", "-toolexec=w", "-tags=race", "-gcflags=-race"} {
		o := Observed{GOFLAGS: e}
		c, err := Resolve(Flags{}, o)
		if err != nil {
			t.Errorf("GOFLAGS=%q: %v, want it admitted", e, err)
			continue
		}
		got, err := c.GoFlags(o)
		want := []string{"-mod=readonly"}
		if e == "-gcflags=-race" {
			want = []string{e, "-mod=readonly"}
		}
		if err != nil || strings.Join(got, " ") != strings.Join(want, " ") {
			t.Errorf("GOFLAGS=%q: GoFlags = %q, %v; want %q", e, got, err, want)
		}
	}
}

// The owner's order of 2026-12-20: GOFLAGS validation (D45, D47) and every
// §2.2.1 conflict come before the D43 refusal, and so does every other check
// Resolve makes before it; -race is written first, so each pair shows the
// order by itself. Then the D43 refusal comes before an unreadable -modfile
// or -overlay (the owner's answer of the same day).
func TestTheRefusalComesAfterValidationAndConflicts(t *testing.T) {
	isConflict := func(setting string) func(error) bool {
		return func(err error) bool {
			var c *ConflictError
			return errors.As(err, &c) && c.Setting == setting
		}
	}
	says := func(s string) func(error) bool {
		return func(err error) bool { return err != nil && strings.Contains(err.Error(), s) }
	}
	for _, tc := range []struct {
		name string
		f    Flags
		o    Observed
		want func(error) bool
	}{
		{"a quoted entry", Flags{}, Observed{GOFLAGS: "-race '-x'"}, says("contains a quote")},
		{"a non-flag entry", Flags{}, Observed{GOFLAGS: "-race stray"}, says("is not a flag")},
		{"an invisible character", Flags{}, Observed{GOFLAGS: "-race -trimpath\v-x"}, says("invisible character")},
		{"a vertical tab in a flag name", Flags{}, Observed{GOFLAGS: "-race -a\vb"}, says("invisible character")},
		{"a byte that is not UTF-8 in a flag name", Flags{}, Observed{GOFLAGS: "-race -a\xffb"}, says("not UTF-8")},
		{"U+FFFD in a flag name", Flags{}, Observed{GOFLAGS: "-race -a\ufffdb"}, says("U+FFFD")},
		{"a bare -modfile", Flags{}, Observed{GOFLAGS: "-race -modfile"}, says("needs a value")},
		{"two -mod values", Flags{}, Observed{GOFLAGS: "-race -mod=readonly -mod=vendor"}, isConflict("-mod")},
		{"GOOS", Flags{GOOS: "linux"}, Observed{GOFLAGS: "-race", ExplicitGOOS: "darwin"}, isConflict("GOOS")},
		{"an unknown test policy", Flags{Tests: "bogus"}, Observed{GOFLAGS: "-race"}, says("unknown test policy")},
		{"build tags", Flags{Tags: "x"}, Observed{GOFLAGS: "-race -tags=y"}, isConflict("build tags")},
		{"an unknown module mode", Flags{}, Observed{GOFLAGS: "-race -mod=bogus"}, says("unknown module mode")},
		{"module mode", Flags{}, Observed{GOFLAGS: "-race -mod=mod", VendorPresent: true}, isConflict("module mode")},
		{"workspace mode", Flags{}, Observed{GOFLAGS: "-race -overlay=ov.json", GOWORK: "/w/go.work"}, isConflict("workspace mode")},
		{"an invalid --cgo", Flags{CGO: "2"}, Observed{GOFLAGS: "-race"}, says("invalid --cgo value")},
		{"CGO_ENABLED", Flags{CGO: "1"}, Observed{GOFLAGS: "-race", ExplicitCGOEnabled: "0"}, isConflict("CGO_ENABLED")},
	} {
		_, err := Resolve(tc.f, tc.o)
		if !tc.want(err) {
			t.Errorf("%s beside -race: error %v, want the existing diagnostic, not the D43 refusal", tc.name, err)
		}
	}
	root := t.TempDir()
	for _, gf := range []string{"-race -modfile=missing.mod", "-race -overlay=missing.json"} {
		_, err := Resolve(Flags{}, Observed{GOFLAGS: gf, Root: root, Dir: root})
		if names, ok := refusedNames(err); !ok || names[0] != "-race" {
			t.Errorf("GOFLAGS=%q: error %v, want the D43 refusal before the file is read", gf, err)
		}
	}
}
