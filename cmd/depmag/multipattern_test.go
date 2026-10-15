package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
)

// TestSurfaceTakesAMultiPatternTarget is ADR-0003's required fixtures 2 and 3,
// driven through run() rather than through Collect: DEFECTS.md D17 measured
// that the collection layer took several patterns while the CLI refused any
// second one. `surface` now passes every argument as a pattern.
//
// workoutside/app is a workspace member whose go.work also uses
// ../outsider; typed from app, ./... and ../sib/... resolve into two
// different modules and never reach the outside member.
//
// target is the ruled order (owner's ruling of 2026-10-15, PENDING-DECISIONS.md
// O13): each pattern rendered by §9.4 against the analysis root, one level up,
// then sorted in byte order with repeats removed. matched_packages is in
// canonical package order (§8) and first_party_modules in module-path order
// (§8.4). The first spelling is typed in the reverse of all three orders, so
// an implementation that kept argument order in any of them would fail; its
// reversal and a repeat must then write the same document byte for byte,
// since they are one analysis with one identity.
func TestSurfaceTakesAMultiPatternTarget(t *testing.T) {
	t.Chdir(fixtureDir(t, "workoutside/app"))
	both := []string{"example.com/wo/app", "example.com/wo/sib"}
	surface := func(t *testing.T, patterns []string) []byte {
		t.Helper()
		var out, errb bytes.Buffer
		if got := run(append([]string{"surface", "--json"}, patterns...), &out, &errb); got != exitOK {
			t.Fatalf("%v: exit %d, want %d\nstderr: %s", patterns, got, exitOK, errb.String())
		}
		return out.Bytes()
	}
	for _, c := range []struct {
		name     string
		patterns [][]string // spellings of one analysis; the first is the reference
		target   []string
	}{
		// Fixture 2: "two patterns into different modules; union,
		// deduplicated, ordered". Reversed, with a repeat, and with ../app/...
		// and ./... typed apart, which differ as typed and both render
		// ./app/... against the analysis root workoutside, it is the same analysis.
		{"two patterns into different modules", [][]string{
			{"../sib/...", "./..."},
			{"./...", "../sib/..."},
			{"../sib/...", "./...", "./...", "../sib/..."},
			{"../app/...", "../sib/...", "./..."},
		}, []string{"./app/...", "./sib/..."}},
		// Fixture 3: "intersecting resolutions appear once". ../sib and
		// ../sib/... both resolve to example.com/wo/sib, which must appear
		// once in each set; as patterns they differ, and both stay in target.
		{"overlapping patterns", [][]string{
			{"../sib", "./...", "../sib/..."},
		}, []string{"./app/...", "./sib", "./sib/..."}},
	} {
		t.Run(c.name, func(t *testing.T) {
			ref := surface(t, c.patterns[0])
			var doc struct {
				Target            []string `json:"target"`
				MatchedPackages   []string `json:"matched_packages"`
				FirstPartyModules []string `json:"first_party_modules"`
			}
			if err := json.Unmarshal(ref, &doc); err != nil {
				t.Fatalf("stdout is not a JSON document: %v\n%s", err, ref)
			}
			for _, f := range []struct {
				name      string
				got, want []string
			}{
				{"target", doc.Target, c.target},
				{"matched_packages", doc.MatchedPackages, both},
				{"first_party_modules", doc.FirstPartyModules, both},
			} {
				if !slices.Equal(f.got, f.want) {
					t.Errorf("%s = %q, want %q", f.name, f.got, f.want)
				}
			}
			for _, p := range c.patterns[1:] {
				if got := surface(t, p); !bytes.Equal(got, ref) {
					t.Errorf("%v wrote a different document from %v:\n%s\nwant:\n%s", p, c.patterns[0], got, ref)
				}
			}
		})
	}
}

// TestImpactAndWhoKeepTheirExactArity: D17's repair covers `surface` only.
// `impact` and `who` still take one TARGET pattern and one subject, since
// telling several patterns apart from a subject is a §6.1 choice left open.
// Two patterns and a subject are refused as before, on the arity, without
// collecting anything.
func TestImpactAndWhoKeepTheirExactArity(t *testing.T) {
	t.Chdir(fixtureDir(t, "workoutside/app"))
	for _, args := range [][]string{
		{"impact", "./...", "../sib/...", "example.com/x"},
		{"who", "./...", "../sib/...", "example.com/x"},
	} {
		t.Run(args[0], func(t *testing.T) {
			var out, errb bytes.Buffer
			if got := run(args, &out, &errb); got != exitError {
				t.Errorf("exit %d, want %d\nstderr: %s", got, exitError, errb.String())
			}
			if want := "depmag: " + args[0] + " takes exactly 2 argument(s)"; !strings.HasPrefix(errb.String(), want) {
				t.Errorf("stderr does not start with %q:\n%s", want, errb.String())
			}
			if out.Len() != 0 {
				t.Errorf("a refused invocation must print no result: %q", out.String())
			}
		})
	}
}

// TestARejectedSpellingAnywhereInTheTargetIsRefused is §2.1's "It applies
// when a rejected spelling appears anywhere in the argument list, not only as
// the sole pattern" (spec/depmag_spec.md:115–117). While the CLI took one
// pattern that sentence could not be reached from the command line. Each case
// puts the rejected spelling beside ./..., which resolves, in a different
// position: the run exits 2, names the spelling, does not call it a pattern
// that matches nothing, and writes no document.
func TestARejectedSpellingAnywhereInTheTargetIsRefused(t *testing.T) {
	t.Chdir(fixtureDir(t, "workoutside/app"))
	for _, c := range []struct {
		patterns []string
		err      error
		spelling string
	}{
		{[]string{"./...", "all"}, collect.ErrReservedTarget, "all"},
		{[]string{"std", "./..."}, collect.ErrReservedTarget, "std"},
		{[]string{"./...", "work", "../sib/..."}, collect.ErrReservedTarget, "work"},
		{[]string{"./...", "...", "../sib/..."}, collect.ErrUnanchoredTarget, "..."},
	} {
		t.Run(strings.Join(c.patterns, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			args := append([]string{"surface", "--json"}, c.patterns...)
			if got := run(args, &out, &errb); got != exitError {
				t.Errorf("exit %d, want %d\nstderr: %s", got, exitError, errb.String())
			}
			if want := "depmag: " + c.err.Error() + ": " + c.spelling + "\n"; errb.String() != want {
				t.Errorf("stderr = %q, want %q", errb.String(), want)
			}
			if strings.Contains(errb.String(), collect.ErrNoMatch.Error()) {
				t.Errorf("stderr %q reports a pattern as matching nothing", errb.String())
			}
			if out.Len() != 0 {
				t.Errorf("a refused target must write no document: %q", out.String())
			}
		})
	}
}
