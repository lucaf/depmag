package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/report"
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

// TestImpactAndWhoTakeAtLeastTwoArguments is §6.1's minimum: "For `impact`
// and `who`, at least two positional arguments are required". With none or
// one there is no TARGET pattern and subject to tell apart, so the run is
// refused on the arity before anything is collected: from a directory with no
// module, where collecting would fail differently, the arity diagnostic is the
// whole first line, and nothing is written to standard output. Flags alone do
// not count as arguments.
func TestImpactAndWhoTakeAtLeastTwoArguments(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, c := range []struct {
		args []string
		got  int
	}{
		{[]string{"impact"}, 0},
		{[]string{"impact", "./..."}, 1},
		{[]string{"impact", "--json", "corp.example/a"}, 1},
		{[]string{"who"}, 0},
		{[]string{"who", "--module"}, 0},
		{[]string{"who", "./..."}, 1},
		{[]string{"who", "--package", "corp.example/a"}, 1},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			if got := run(c.args, &out, &errb); got != exitError {
				t.Errorf("exit %d, want %d\nstderr: %s", got, exitError, errb.String())
			}
			subject := map[string]string{"impact": "DIRECT_ROOT", "who": "MODULE_OR_PACKAGE"}[c.args[0]]
			want := fmt.Sprintf("depmag: %s takes one or more target patterns and then %s, "+
				"at least 2 arguments, TARGET %s; got %d\n", c.args[0], subject, subject, c.got)
			if first, _, _ := strings.Cut(errb.String(), "\n"); first+"\n" != want {
				t.Errorf("first line of stderr = %q, want %q", first, want)
			}
			if !strings.Contains(errb.String(), "TARGET is one or more patterns, and the last argument is "+subject+".") {
				t.Errorf("the usage printed with the refusal does not state the grammar:\n%s", errb.String())
			}
			if out.Len() != 0 {
				t.Errorf("a refused invocation must print no result: %q", out.String())
			}
		})
	}
}

// impactWhoDir is the fixture of the multi-pattern impact/who tests below.
// onlyownerless is a workspace of three members, app, tools and tt; from app,
// `./... ../tools/...` matches packages of app and tools, and §9.4 renders
// them against the workspace root as ./app/... and ./tools/.... Under
// --tests=include, tools imports corp.example/e, a direct root, and lib_test
// reaches corp.example/t only through tt, a `local` member, so t is reachable
// and not a direct root (TestImpactSuggestsTheTypedMultiPatternTarget asserts
// that for the target it uses). Both are a package and a module of one path.
const impactWhoDir = "onlyownerless/app"

// TestImpactAndWhoTakeAMultiPatternTarget is §6.1's grammar through run():
// "the last is the subject and all preceding arguments are patterns of
// `TARGET`". Every argument before the last reaches Collect - the document's
// target holds both rendered patterns - and the last never does: it is the
// subject the document answers for, and it is not in target. The reversed
// and repeated spellings are the same analysis and write the same document
// byte for byte, for each command. --module and --package still select the
// subject's kind, as with a single pattern. A valid two-positional invocation
// of each command answers as it did, with a one-entry target.
func TestImpactAndWhoTakeAMultiPatternTarget(t *testing.T) {
	t.Chdir(fixtureDir(t, impactWhoDir))
	both := []string{"./app/...", "./tools/..."}
	spellings := [][]string{
		{"./...", "../tools/..."},
		{"../tools/...", "./..."},
		{"../tools/...", "./...", "../tools/...", "./..."},
	}
	document := func(t *testing.T, args []string) []byte {
		t.Helper()
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != exitOK {
			t.Fatalf("%v: exit %d, want %d\nstderr: %s", args, got, exitOK, errb.String())
		}
		return out.Bytes()
	}
	type doc struct {
		Target []string `json:"target"`
		Who    struct {
			Subject     string `json:"subject"`
			SubjectKind string `json:"subject_kind"`
		} `json:"who"`
		Impact struct {
			Root string `json:"root"`
		} `json:"impact"`
	}
	read := func(t *testing.T, b []byte) doc {
		t.Helper()
		var d doc
		if err := json.Unmarshal(b, &d); err != nil {
			t.Fatalf("stdout is not a JSON document: %v\n%s", err, b)
		}
		return d
	}
	for _, c := range []struct {
		name  string
		flags []string
		kind  string // the subject kind the `who` document must report; "" for impact
	}{
		{"impact", nil, ""},
		{"who", []string{"--module"}, "module"},
		{"who", []string{"--package"}, "package"},
	} {
		t.Run(strings.Join(append([]string{c.name}, c.flags...), " "), func(t *testing.T) {
			var ref []byte
			for i, patterns := range spellings {
				args := append(append(append([]string{c.name, "--json", "--tests=include"}, c.flags...), patterns...), "corp.example/e")
				got := document(t, args)
				if i == 0 {
					ref = got
					d := read(t, got)
					if !slices.Equal(d.Target, both) {
						t.Errorf("target = %q, want %q: every argument but the last is a pattern", d.Target, both)
					}
					if slices.Contains(d.Target, "corp.example/e") {
						t.Errorf("the subject reached the target: %q", d.Target)
					}
					if c.kind != "" && (d.Who.Subject != "corp.example/e" || d.Who.SubjectKind != c.kind) {
						t.Errorf("subject = %q (%q), want corp.example/e (%s)", d.Who.Subject, d.Who.SubjectKind, c.kind)
					}
					if c.kind == "" && d.Impact.Root != "corp.example/e" {
						t.Errorf("root = %q, want corp.example/e", d.Impact.Root)
					}
					continue
				}
				if !bytes.Equal(got, ref) {
					t.Errorf("%v wrote a different document from %v:\n%s\nwant:\n%s", patterns, spellings[0], got, ref)
				}
			}
			args := append(append([]string{c.name, "--json", "--tests=include"}, c.flags...), "./...", "corp.example/e")
			if d := read(t, document(t, args)); !slices.Equal(d.Target, []string{"./app/..."}) {
				t.Errorf("two positional arguments: target = %q, want [./app/...]", d.Target)
			}
		})
	}
}

// TestImpactAndWhoKeepTheirOptionHandling is this change's compatibility
// requirement for flags, which §6.1's grammar does not state: options are
// parsed as before, so a flag must precede the positional arguments, and one
// typed among them is refused by name rather than read as a pattern or as the
// subject. A leading `--` ends the flags as Go's flag package defines, and the
// arguments after it keep their roles. `impact -- -x corp.example/a` is the
// refusal docs/implementation/CARRIED-FINDINGS.md records under "D17 leading
// dash diagnostic"; it is kept here as it was, not repaired.
func TestImpactAndWhoKeepTheirOptionHandling(t *testing.T) {
	t.Chdir(fixtureDir(t, impactWhoDir))
	for _, c := range []struct {
		args []string
		flag string // the argument refused as a misplaced flag; "" for a run that answers
	}{
		{[]string{"who", "--tests=include", "./...", "../tools/...", "--module", "corp.example/e"}, "--module"},
		{[]string{"who", "--tests=include", "./...", "--module", "../tools/...", "corp.example/e"}, "--module"},
		{[]string{"impact", "./...", "../tools/...", "corp.example/e", "--tests=include"}, "--tests=include"},
		{[]string{"who", "--tests=include", "--", "./...", "../tools/...", "--module", "corp.example/e"}, "--module"},
		{[]string{"impact", "--", "-x", "corp.example/a"}, "-x"},
		{[]string{"who", "--tests=include", "--module", "--", "./...", "../tools/...", "corp.example/e"}, ""},
		{[]string{"impact", "--tests=include", "--", "./...", "../tools/...", "corp.example/e"}, ""},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			got := run(c.args, &out, &errb)
			if c.flag == "" {
				if got != exitOK {
					t.Fatalf("exit %d, want %d\nstderr: %s", got, exitOK, errb.String())
				}
				return
			}
			if got != exitError {
				t.Errorf("exit %d, want %d", got, exitError)
			}
			subject := map[string]string{"impact": "DIRECT_ROOT", "who": "MODULE_OR_PACKAGE"}[c.args[0]]
			want := fmt.Sprintf("depmag: %q looks like a flag but follows the arguments; "+
				"flags must precede TARGET %s\n", c.flag, subject)
			if errb.String() != want {
				t.Errorf("stderr = %q, want %q", errb.String(), want)
			}
			if out.Len() != 0 {
				t.Errorf("a refused invocation must print no result: %q", out.String())
			}
		})
	}
}

// TestImpactAndWhoRefuseARejectedSpellingInATargetPosition is §2.1's refusal
// in the positions §6.1 gives to TARGET: "It applies to a rejected spelling in
// any `TARGET` pattern position, not only as the sole pattern". A reserved or
// unanchored spelling before the subject is refused as such, alone or beside a
// valid pattern in either order, and the run writes nothing. The subject
// corp.example/e is one `who --module` answers, so the refusal is the
// pattern's.
func TestImpactAndWhoRefuseARejectedSpellingInATargetPosition(t *testing.T) {
	t.Chdir(fixtureDir(t, impactWhoDir))
	for _, name := range []string{"impact", "who"} {
		for _, c := range []struct {
			patterns []string
			err      error
			spelling string
		}{
			{[]string{"all"}, collect.ErrReservedTarget, "all"},
			{[]string{"./...", "all"}, collect.ErrReservedTarget, "all"},
			{[]string{"tool", "./..."}, collect.ErrReservedTarget, "tool"},
			{[]string{"./...", "std", "../tools/..."}, collect.ErrReservedTarget, "std"},
			{[]string{"...", "./..."}, collect.ErrUnanchoredTarget, "..."},
		} {
			args := append(append([]string{name, "--tests=include"}, c.patterns...), "corp.example/e")
			if name == "who" {
				args = append(append([]string{name, "--tests=include", "--module"}, c.patterns...), "corp.example/e")
			}
			t.Run(strings.Join(args, " "), func(t *testing.T) {
				var out, errb bytes.Buffer
				if got := run(args, &out, &errb); got != exitError {
					t.Errorf("exit %d, want %d\nstderr: %s", got, exitError, errb.String())
				}
				if want := "depmag: " + c.err.Error() + ": " + c.spelling + "\n"; errb.String() != want {
					t.Errorf("stderr = %q, want %q", errb.String(), want)
				}
				if out.Len() != 0 {
					t.Errorf("a refused target must print no result: %q", out.String())
				}
			})
		}
	}
}

// TestAReservedSpellingIsAnsweredAsTheSubject is §2.1's other half: the
// refusal applies "not to the subject of `impact` or `who` (§6.1)". The
// fixture toolsubject is one module whose path is `tool`, with no package at
// its root: package tool/x, and the commands ./cmd/app and ./cmd/b, both of
// which import tool/x. Typed from the module root, ./cmd/app and ./cmd/b match
// packages of module tool, so the module is the target's own and is
// reachable. As the subject of `who --module`, the reserved spelling `tool` is
// answered, exit 0, as a reachable first-party module (§6.4, O4); as a
// pattern, the same spelling is refused. `--package tool/x` asks about the
// package tool/x, a separate question; no package `tool` exists here.
func TestAReservedSpellingIsAnsweredAsTheSubject(t *testing.T) {
	t.Chdir(fixtureDir(t, "toolsubject"))
	for _, c := range []struct {
		args []string
		want []string
	}{
		{[]string{"who", "--module", "./cmd/app", "./cmd/b", "tool"},
			[]string{"DepMag who — tool", "  module tool\n", "Yes, tool is reachable from ./cmd/app ./cmd/b",
				"classified `first-party`"}},
		{[]string{"who", "--module", "./cmd/app", "tool"},
			[]string{"DepMag who — tool", "  module tool\n", "Yes, tool is reachable from ./cmd/app"}},
		{[]string{"who", "--package", "./cmd/app", "./cmd/b", "tool/x"},
			[]string{"DepMag who — tool/x", "  package tool/x\n"}},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			if got := run(c.args, &out, &errb); got != exitOK {
				t.Fatalf("exit %d, want %d\nstderr: %s", got, exitOK, errb.String())
			}
			for _, w := range c.want {
				if !strings.Contains(out.String(), w) {
					t.Errorf("stdout missing %q:\n%s", w, out.String())
				}
			}
		})
	}
	for _, args := range [][]string{
		{"who", "--module", "./cmd/app", "tool", "tool"},
		{"surface", "./cmd/app", "tool"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			if got := run(args, &out, &errb); got != exitError {
				t.Errorf("exit %d, want %d", got, exitError)
			}
			if want := "depmag: " + collect.ErrReservedTarget.Error() + ": tool\n"; errb.String() != want {
				t.Errorf("stderr = %q, want %q", errb.String(), want)
			}
		})
	}
}

// TestASubjectSpelledAsAPathIsNamedAsTheSubject is the note impact and who add
// to a subject diagnostic when the subject is spelled as a filesystem path:
// `.` or `..`, below either, or absolute. It says the argument is the subject
// and what a subject is, prints no command, and does not say an argument was
// forgotten; the run still exits 2 on stderr with no document. Spellings that
// are not paths do not get it, `...` alone and an import path containing
// `...` among them, and neither does a run refused earlier: a target error is
// reported in place of any subject diagnostic.
func TestASubjectSpelledAsAPathIsNamedAsTheSubject(t *testing.T) {
	dir := fixtureDir(t, "toolsubject")
	t.Chdir(dir)
	note := map[string]string{
		"impact": "is the last argument, the subject, where a direct root's module path\nis required.",
		"who":    "is the last argument, the subject, where a module or package import path\nis required.",
	}
	const spelled = "It is spelled as a filesystem path, the way a target pattern\nis spelled."
	// impactNoted is the whole of impact's stderr for a subject spelled as a
	// path on this fixture, which reaches no external package: the existing
	// default-branch diagnostic, then the note, then nothing else.
	impactNoted := func(subject string) string {
		return "depmag: " + subject + " is not a direct root of ./cmd/app.\n" +
			"It is not among the external packages or modules that target reaches, and\n" +
			"`impact` accepts direct roots only.\n\n" +
			"Checked: this target's direct roots, the modules of every class it reaches,\n" +
			"and the 0 external package(s) in 0 external module(s) of its reachable\n" +
			"set. First-party packages, packages of unclassified `local` modules and\n" +
			"standard-library packages are in none of those sets and were not checked,\n" +
			"so this does not say the subject is absent from the graph.\n\n" +
			"The analysis itself completed.\n\n" +
			subject + " " + note["impact"] + " " + spelled + "\n"
	}
	for _, c := range []struct {
		args []string
		hint bool
	}{
		{[]string{"who", "./cmd/app", "./cmd/b"}, true},
		{[]string{"who", "--json", "./cmd/app", "./cmd/b"}, true},
		{[]string{"who", "--module", "./cmd/app", "."}, true},
		{[]string{"who", "./cmd/app", ".."}, true},
		{[]string{"who", "--package", "./cmd/app", "../toolsubject/cmd/b"}, true},
		{[]string{"who", "./cmd/app", filepath.Join(dir, "cmd", "b")}, true},
		{[]string{"impact", "./cmd/app", "./cmd/b"}, true},
		{[]string{"impact", "--json", "./cmd/app", "."}, true},
		{[]string{"who", "./cmd/app", "..."}, false},
		{[]string{"who", "./cmd/app", "example.com/dots/a...b"}, false},
		{[]string{"impact", "./cmd/app", "example.com/dots/a...b"}, false},
		{[]string{"who", "./cmd/app", "example.com/absent"}, false},
		{[]string{"who", "./nothing/here", "./cmd/b"}, false},
		{[]string{"impact", "all", "./cmd/b"}, false},
	} {
		t.Run(strings.Join(c.args, " "), func(t *testing.T) {
			var out, errb bytes.Buffer
			if got := run(c.args, &out, &errb); got != exitError {
				t.Fatalf("exit %d, want %d\nstderr: %s", got, exitError, errb.String())
			}
			subject := c.args[len(c.args)-1]
			hinted := strings.Contains(errb.String(), subject+" "+note[c.args[0]]+" "+spelled)
			if hinted != c.hint {
				t.Errorf("subject note present = %v, want %v:\n%s", hinted, c.hint, errb.String())
			}
			for _, wrong := range []string{"depmag " + c.args[0], "forg", "missing"} {
				if strings.Contains(errb.String(), wrong) {
					t.Errorf("the diagnostic contains %q:\n%s", wrong, errb.String())
				}
			}
			// Read off the text, not off CommandRecorder, so a command written
			// into the message directly is caught too.
			if cmds := printedCommands(errb.String()); len(cmds) != 0 {
				t.Errorf("the diagnostic prints a command, %q:\n%s", cmds, errb.String())
			}
			if c.hint && c.args[0] == "impact" {
				if want := impactNoted(subject); errb.String() != want {
					t.Errorf("stderr = %q, want %q", errb.String(), want)
				}
			}
			if out.Len() != 0 {
				t.Errorf("a subject error must print no result: %q", out.String())
			}
		})
	}
}

// TestImpactSuggestsTheTypedMultiPatternTarget is §11's "`go.work`
// workspace, target spanning two modules" clause "the suggested command keeps
// the typed arguments", on a command run() prints for a TARGET of several
// patterns. impact's redirect for a reachable module that is not a direct
// root (§6.3) suggests `who`: its explanation names the whole canonical
// target, and its command carries the target as typed - order and repeats
// kept, through Result.CommandTarget, which renders an absolute pattern
// relative to the working directory - followed by the subject. The printed
// line is CommandLine of the recorded vector, and that vector runs, exit 0.
// The precondition is asserted for each target: corp.example/t is among the
// reachable external modules and is no direct root.
func TestImpactSuggestsTheTypedMultiPatternTarget(t *testing.T) {
	dir := fixtureDir(t, impactWhoDir)
	t.Chdir(dir)
	abs := filepath.Join(filepath.Dir(dir), "tools") + "/..."
	for _, c := range []struct {
		typed []string
		want  []string // the target arguments of the suggested command
	}{
		{[]string{"../tools/...", "./...", "./..."}, []string{"../tools/...", "./...", "./..."}},
		{[]string{"./...", "../tools/..."}, []string{"./...", "../tools/..."}},
		{[]string{abs, "./..."}, []string{"../tools/...", "./..."}},
	} {
		t.Run(strings.Join(c.want, " "), func(t *testing.T) {
			res, err := collect.Collect(collect.Options{Dir: dir, Patterns: slices.Clone(c.typed),
				Flags: buildctx.Flags{Tests: "include"}})
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Contains(res.Reported().AnalysedExternalModules, model.ModuleID("corp.example/t")) {
				t.Fatal("corp.example/t is not a reachable external module of this target; the redirect is not the case")
			}
			for _, d := range res.DirectRoots() {
				if d.Module == "corp.example/t" {
					t.Fatal("corp.example/t is a direct root of this target; the redirect is not the case")
				}
			}
			if got, ok := res.CommandTarget(); !ok || !slices.Equal(got, c.want) {
				t.Fatalf("CommandTarget = %q (ok %v), want %q", got, ok, c.want)
			}

			args := append(append([]string{"impact", "--tests=include"}, c.typed...), "corp.example/t")
			var out, errb bytes.Buffer
			var code int
			cmds := recording(func() { code = run(args, &out, &errb) })
			if code != exitError {
				t.Fatalf("exit %d, want %d: a subject that is not a direct root is an error\n%s", code, exitError, errb.String())
			}
			if want := "corp.example/t is reachable but is not a direct root for \"./app/... ./tools/...\".\n"; !strings.Contains(errb.String(), want) {
				t.Errorf("the redirect does not name the whole target; want %q in:\n%s", want, errb.String())
			}
			if len(cmds) != 1 {
				t.Fatalf("recorded %d commands, want 1: %q", len(cmds), cmds)
			}
			argv := cmds[0]
			n := len(argv)
			if argv[0] != "who" || n < len(c.want)+2 || argv[n-1] != "corp.example/t" ||
				!slices.Equal(argv[n-1-len(c.want):n-1], c.want) {
				t.Errorf("recorded %q, want `who`, its flags, then %q, then corp.example/t", argv, c.want)
			}
			if !slices.Contains(argv[1:n-1-len(c.want)], "--tests=include") {
				t.Errorf("recorded %q does not carry --tests=include before the target", argv)
			}
			line := report.CommandLine(argv)
			if !strings.Contains(errb.String(), "  "+line+"\n") {
				t.Errorf("printed line is not CommandLine of the recorded vector %q:\n%s", line, errb.String())
			}
			var out2, errb2 bytes.Buffer
			if got := run(argv, &out2, &errb2); got != exitOK {
				t.Errorf("the suggested %s exits %d:\n%s", line, got, errb2.String())
			}
			if !strings.Contains(out2.String(), "DepMag who — corp.example/t") {
				t.Errorf("the suggested command did not answer for corp.example/t:\n%s", out2.String())
			}
		})
	}
}

// TestARejectedSpellingAnywhereInTheTargetIsRefused is §2.1's "It applies to
// a rejected spelling in any `TARGET` pattern position, not only as the sole
// pattern" (spec/depmag_spec.md:115–117), for `surface`. While the CLI took one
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
