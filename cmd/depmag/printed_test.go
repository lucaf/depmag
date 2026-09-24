package main

import (
	"bytes"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/report"
)

// printedCommand finds a depmag command line in anything the tool prints: the
// word `depmag`, lower-case, at the start of a line or after whitespace or a
// backtick, followed by a space; the command runs to the end of the line or to
// a closing backtick. "depmag:" (the diagnostic prefix) and ".depmag.json" do
// not match, and neither does the "DepMag" of a screen title.
//
// Anything it does match must be a runnable command: a match whose first word
// is not a declared subcommand fails the test instead of being skipped.
var printedCommand = regexp.MustCompile("(?m)(?:^|[\\s`])depmag ([^\\n`]+)")

// recording runs f and returns the argument vector of every command it
// prints, as report.CommandRecorder receives them.
func recording(f func()) [][]string {
	var got [][]string
	prev := report.CommandRecorder
	report.CommandRecorder = func(argv []string) { got = append(got, argv) }
	defer func() { report.CommandRecorder = prev }()
	f()
	return got
}

func printedCommands(text string) []string {
	var out []string
	for _, m := range printedCommand.FindAllStringSubmatch(text, -1) {
		out = append(out, strings.TrimSpace(m[1]))
	}
	return out
}

// printedTargets is one TARGET per fixture root the CLI accepts. The CLI takes
// a single pattern (D17), so workoutside/app is given one.
// TestPrintedCommandsCoverEveryFixture keeps the list from drifting.
var printedTargets = []struct{ dir, pattern string }{
	{"assertedexternal/app", "./cmd/app"},
	{"assertedtail/app", "./cmd/app"},
	{"cgo", "./cmd/c"},
	{"classified", "./app/cmd/app"},
	{"contextroots", "./cmd/app"},
	{"dupimport", "./cmd/app"},
	{"edgeremoval", "./cmd/app"},
	{"localboundary/app", "./cmd/app"},
	{"localdownstream/app", "./cmd/app"},
	{"localthrough/app", "./cmd/app"},
	{"matchednotreachable", "./cmd/app"},
	{"mixedclass", "./cmd/app"},
	{"mixedexternal/app", "./cmd/app"},
	{"mixedlocal", "./cmd/app"},
	{"mixchain", "./..."},
	{"mixchainboth", "./..."},
	{"mixdirect", "./..."},
	{"mixedreading/app", "./cmd/app"},
	{"localvariant/app", "./..."},
	{"mixshared", "./..."},
	{"outsider", "."},
	{"onlyownerless/app", "./..."},
	{"onlyownerless/app", "./lib2"},
	{"onlyownerless/app", "./lib3"},
	{"onlylocal/app", "./lib"},
	{"onlysurvive", "./app"},
	{"ownerless/app", "./cmd/app"},
	{"ownedvariant/app", "./..."},
	{"partialdepfixed", "."},
	{"partialmodule", "./cmd/app"},
	{"reentry", "./cmd/direct"},
	{"reentry", "./cmd/reentry"},
	{"sharedmodule", "./cmd/app"},
	{"sharedowner", "./cmd/app"},
	{"tags", "./cmd/t"},
	{"testmodes", "./..."},
	{"testseeds/app", "./a"},
	{"tooldir", "./..."},
	{"twotargets", "./cmd/alpha"},
	{"twotargets", "./cmd/beta"},
	{"vendored", "./cmd/v"},
	{"vendorplain", "./cmd/v"},
	{"versioned", "./cmd/v"},
	{"whoincomplete/app", "./cmd/app"},
	{"workoutside/app", "./..."},
	{"workspace", "./app/..."},
	{"wsvendor", "./app/cmd/app"},
	{"xgroup", "./..."},
}

var printedExcluded = map[string]string{
	"missingdep": "collection fails offline by design, so no screen is ever printed",
	"partialdep": "a dependency fails to load by design, so no screen is ever printed",
}

// printContext is one effective build context the commands are driven in.
type printContext struct {
	name     string
	args     []string          // flags given to the driving invocations
	flags    buildctx.Flags    // the same flags, for the collection subjects are read from
	env      map[string]string // environment while driving
	crawlEnv map[string]string // environment the printed commands then run in
	only     []string          // fixture dirs; nil means every target
}

// Every graph-affecting flag depmag has, each on a fixture where it changes
// which direct roots exist (testdata/contextroots), plus GOFLAGS supplying the
// tags - where the printed command must carry them on its own, and is run with
// GOFLAGS cleared to prove it.
var printContexts = []printContext{
	{name: "default"},
	{name: "tests=include", args: []string{"--tests=include"}, flags: buildctx.Flags{Tests: "include"}},
	// --tests=only takes a second, runtime load (§10.3), so it is driven on
	// the two fixtures whose test-aware graph differs from their runtime one,
	// not on the whole matrix.
	{name: "tests=only", args: []string{"--tests=only"}, flags: buildctx.Flags{Tests: "only"},
		only: []string{"testmodes", "testseeds/app", "onlysurvive", "onlyownerless/app", "mixshared", "localvariant/app", "ownedvariant/app", "onlylocal/app", "xgroup"}},
	{name: "tags=gated", args: []string{"--tags=gated"}, flags: buildctx.Flags{Tags: "gated"},
		only: []string{"contextroots", "tags"}},
	{name: "GOFLAGS=-tags=gated", env: map[string]string{"GOFLAGS": "-tags=gated"},
		crawlEnv: map[string]string{"GOFLAGS": ""}, only: []string{"contextroots"}},
	{name: "cgo=0", args: []string{"--cgo=0"}, flags: buildctx.Flags{CGO: "0"},
		only: []string{"contextroots", "cgo", "edgeremoval"}},
	{name: "goos=linux", args: []string{"--goos=linux", "--goarch=amd64"},
		flags: buildctx.Flags{GOOS: "linux", GOARCH: "amd64"}, only: []string{"contextroots", "edgeremoval"}},
}

// TestEveryPrintedCommandRunsAsPromised checks the depmag commands the tool
// prints on the paths it drives, below: each is a declared command, carries
// the flags of the context it was printed in, sits in a text that carries the
// caveat, and exits 0 when run from the same directory and environment. A
// printed command is a hint, not a contract; this test does not establish
// that every command answers in every context or on every path.
//
// It does not know where commands are printed. It drives the screens and
// diagnostics over the fixture matrix and every reachable subject, takes the
// argument vector of every command they print from report.CommandRecorder,
// and runs each one through run() - then does the same to whatever THOSE
// print, to a fixpoint. A command printed from a new place is covered as soon
// as that place prints. It never parses a printed line: splitting one on
// whitespace could not observe a path with a space in it, which is the
// failure this test exists to catch. It does hold every `depmag ...` line the
// pattern finds to be the display form of a recorded command, so nothing
// prints a command this test does not run.
//
// Subjects are driven through internal/report on one collection per target
// and context, which is exactly what run() does after collecting; running
// run() per subject would cost one `go list` each. Text that cmd/depmag
// writes itself is driven through run(), once per context. Every printed
// command is run through run().
//
// A printed command fails the test if its first word is not a declared
// subcommand, if it omits any flag of the context it was printed in, if it
// does not exit 0 - a refusal included - or if the text that printed it does
// not carry report.CommandCaveat. A printed command is a hint, not a
// contract: the caveat says what it assumes that no flag carries, and this
// test holds the commands to the part that flags DO carry.
func TestEveryPrintedCommandRunsAsPromised(t *testing.T) {
	ran := map[string]int{}
	for _, pc := range printContexts {
		for _, tgt := range printedTargets {
			if pc.only != nil && !slices.Contains(pc.only, tgt.dir) {
				continue
			}
			t.Run(pc.name+"/"+tgt.dir+" "+tgt.pattern, func(t *testing.T) {
				dir := fixtureDir(t, tgt.dir)
				t.Chdir(dir)
				for k, v := range pc.env {
					t.Setenv(k, v)
				}
				res, err := collect.Collect(collect.Options{
					Dir: dir, Patterns: []string{tgt.pattern}, Flags: pc.flags,
				})
				if err != nil {
					t.Fatalf("collecting: %v", err)
				}

				var texts []string
				initial := recording(func() {
					texts = driveReport(res)
					if tgt.dir == "contextroots" {
						for _, inv := range [][]string{
							{"surface"},
							{"who", "--packages"},
							{"who", "--all-paths"},
							{"who", "--module", "--package"},
						} {
							args := append(append(append([]string{}, inv...), pc.args...), tgt.pattern)
							if inv[0] == "who" {
								args = append(args, "corp.example/u")
							}
							var out, errb bytes.Buffer
							run(args, &out, &errb)
							texts = append(texts, out.String()+errb.String())
						}
					}
				})

				want := res.Context.Flags().Args()
				var queue [][]string
				// found queues the commands recorded while texts were printed,
				// holds the text printing each to carrying the caveat, and holds
				// every command line in texts to being a recorded one.
				found := func(texts []string, cmds [][]string) {
					lines := map[string]bool{}
					for _, c := range cmds {
						line := report.CommandLine(c)
						lines[line] = true
						printed := false
						for _, text := range texts {
							if strings.Contains(text, line) {
								printed = true
								if !strings.Contains(text, report.CommandCaveat) {
									t.Errorf("printed %q without the caveat:\n%s", line, text)
								}
							}
						}
						if !printed {
							t.Errorf("recorded %q, which no text printed", line)
						}
						queue = append(queue, c)
					}
					for _, text := range texts {
						for _, m := range printedCommands(text) {
							if !lines["depmag "+m] {
								t.Errorf("printed `depmag %s`, which is not a recorded command", m)
							}
						}
					}
				}
				found(texts, initial)
				for k, v := range pc.crawlEnv {
					t.Setenv(k, v)
				}
				seen := map[string]bool{}
				for len(queue) > 0 {
					args := queue[0]
					queue = queue[1:]
					line := report.CommandLine(args)
					if seen[line] {
						continue
					}
					seen[line] = true
					if _, ok := commands[args[0]]; !ok {
						t.Errorf("printed `%s`, which is not a depmag command line", line)
						continue
					}
					for _, f := range want {
						if !slices.Contains(args, f) {
							t.Errorf("printed `%s` omits %s, so it does not reproduce the "+
								"context it was printed in", line, f)
						}
					}
					var out, errb bytes.Buffer
					var code int
					cmds := recording(func() { code = run(args, &out, &errb) })
					if code != exitOK {
						t.Errorf("printed `%s` exits %d:\n%s", line, code, errb.String())
						continue
					}
					ran[pc.name]++
					found([]string{out.String() + errb.String()}, cmds)
				}
			})
		}
	}
	for _, pc := range printContexts {
		if ran[pc.name] == 0 {
			t.Errorf("no printed command answered in context %s; the test measured nothing there", pc.name)
		}
	}
}

// TestWhoMixedClassNamesThroughRun: on mixedclass the name's package reading
// is first-party and its module reading external, so `who` reports the
// ambiguity, names both readings with their classes, and prints one command,
// for the module, which answers when run. On mixedlocal neither reading is
// external and the classes differ: there is nothing to disambiguate, so `who`
// answers with exit 0 (O4), names both readings, and prints no command. On
// mixedexternal the classes are mixedclass's swapped: the package reading is
// external and the module reading `local`, so the one command printed is for
// the package reading, and it answers when run.
func TestWhoMixedClassNamesThroughRun(t *testing.T) {
	t.Run("mixedexternal", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "mixedexternal/app"))
		var out, errb bytes.Buffer
		var got int
		cmds := recording(func() { got = run([]string{"who", "./cmd/app", "corp.example/e/tools"}, &out, &errb) })
		if got != exitError {
			t.Fatalf("exit %d, want %d:\n%s", got, exitError, out.String())
		}
		if out.Len() != 0 {
			t.Errorf("an ambiguous name printed a result:\n%s", out.String())
		}
		flat := strings.Join(strings.Fields(errb.String()), " ")
		for _, want := range []string{
			"so the subject is ambiguous, and only one reading is third-party code.",
			"As a package, in a module classified `external`.",
			"As a module, classified `local`.",
			"The module reading is `local`, not third-party code, so the question `who` answers is not about it.",
			"To ask about the package, run",
			report.CommandCaveat,
		} {
			if !strings.Contains(flat, want) {
				t.Errorf("missing %q:\n%s", want, errb.String())
			}
		}
		if len(cmds) != 1 || !slices.Contains(cmds[0], "--package") ||
			slices.Contains(cmds[0], "--module") {
			t.Fatalf("printed %q, want exactly one command, for the package reading", cmds)
		}
		out.Reset()
		errb.Reset()
		if got := run(cmds[0], &out, &errb); got != exitOK {
			t.Errorf("the printed `depmag %s` exits %d:\n%s", cmds[0], got, errb.String())
		}
		if errb.Len() != 0 {
			t.Errorf("the printed `depmag %s` writes to stderr:\n%s", cmds[0], errb.String())
		}
		if !strings.Contains(out.String(), "sole owner: corp.example/e") {
			t.Errorf("the package reading's answer does not name its owner:\n%s", out.String())
		}
	})
	t.Run("mixedclass", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "mixedclass"))
		var out, errb bytes.Buffer
		var got int
		cmds := recording(func() { got = run([]string{"who", "./cmd/app", "example.com/app/lib"}, &out, &errb) })
		if got != exitError {
			t.Fatalf("exit %d, want %d:\n%s", got, exitError, out.String())
		}
		flat := strings.Join(strings.Fields(errb.String()), " ")
		for _, want := range []string{
			"so the subject is ambiguous, and only one reading is third-party code.",
			"As a package, in a module classified `first-party`.",
			"As a module, classified `external`.",
			"The package reading is `first-party`, not third-party code, so the question `who` answers is not about it.",
			report.CommandCaveat,
		} {
			if !strings.Contains(flat, want) {
				t.Errorf("missing %q:\n%s", want, errb.String())
			}
		}
		if len(cmds) != 1 || !slices.Contains(cmds[0], "--module") {
			t.Fatalf("printed %q, want exactly one command, for the module reading", cmds)
		}
		out.Reset()
		errb.Reset()
		if got := run(cmds[0], &out, &errb); got != exitOK {
			t.Errorf("the printed `depmag %s` exits %d:\n%s", cmds[0], got, errb.String())
		}
	})
	t.Run("mixedlocal", func(t *testing.T) {
		t.Chdir(fixtureDir(t, "mixedlocal"))
		var out, errb bytes.Buffer
		if got := run([]string{"who", "./cmd/app", "example.com/ml/tools"}, &out, &errb); got != exitOK {
			t.Fatalf("exit %d, want %d:\n%s", got, exitOK, errb.String())
		}
		flat := strings.Join(strings.Fields(out.String()), " ")
		for _, want := range []string{
			"Yes, example.com/ml/tools is reachable from ./cmd/app: it is both a package of this " +
				"target's graph, in a module classified `first-party`, and a module of this target's " +
				"graph, classified `local`.",
			"The ownership of its `local` reading is not established.",
		} {
			if !strings.Contains(flat, want) {
				t.Errorf("missing %q:\n%s", want, out.String())
			}
		}
		if cmds := printedCommands(out.String()); len(cmds) != 0 {
			t.Errorf("the answer suggests commands %q", cmds)
		}
		if lines := numberedLines(out.String(), "example.com/ml/tools"); len(lines) > 0 {
			t.Errorf("the answer prints a number on %q:\n%s", lines, out.String())
		}
	})
}

// TestCaveatIsNotACommand: the caveat printed beside every suggested command
// must not itself match the printed-command pattern.
func TestCaveatIsNotACommand(t *testing.T) {
	if cmds := printedCommands("  " + report.CommandCaveat + "\n"); len(cmds) != 0 {
		t.Errorf("the caveat is read as the command(s) %q", cmds)
	}
}

// TestWhoAnswersAnAmbiguousNonExternalNameDirectly: a name that is both a
// reachable module and a reachable package, neither of them external, is
// answered at once (O4, exit 0) - not "Name the one you mean" above two
// commands whose answers would both be that the question is not about the
// subject. versioned asserts corp.example/* first-party; example.com/lb/tools
// is an unclassified local workspace module with a package at its own path.
func TestWhoAnswersAnAmbiguousNonExternalNameDirectly(t *testing.T) {
	for _, c := range []struct{ dir, target, subject, what string }{
		{"versioned", "./cmd/v", "corp.example/auth",
			"corp.example/auth is reachable from ./cmd/v: it is a module of this target's graph, classified `first-party`."},
		{"localboundary/app", "./cmd/app", "example.com/lb/tools",
			"example.com/lb/tools is reachable from ./cmd/app: it is a module of this target's graph, classified `local`."},
	} {
		t.Run(c.dir, func(t *testing.T) {
			t.Chdir(fixtureDir(t, c.dir))
			var out, errb bytes.Buffer
			if got := run([]string{"who", c.target, c.subject}, &out, &errb); got != exitOK {
				t.Fatalf("exit %d, want %d:\n%s", got, exitOK, errb.String())
			}
			flat := strings.Join(strings.Fields(out.String()), " ")
			for _, want := range []string{c.what, "This subject is not third-party code, so that question is not about it."} {
				if !strings.Contains(flat, want) {
					t.Errorf("missing %q:\n%s", want, out.String())
				}
			}
			if strings.Contains(flat, "ambiguous") || strings.Contains(flat, "Name the one you mean") {
				t.Errorf("an all-non-external name is offered a choice:\n%s", out.String())
			}
			if cmds := printedCommands(out.String()); len(cmds) != 0 {
				t.Errorf("the answer suggests commands %q", cmds)
			}
			if lines := numberedLines(out.String(), c.subject); len(lines) > 0 {
				t.Errorf("the answer prints a number on %q:\n%s", lines, out.String())
			}
		})
	}
}

// driveReport renders every screen and diagnostic run() would print after
// collecting, for every reachable subject: `who` auto-detected, --module and
// --package, and `impact`, plus one unreachable subject and `surface`.
func driveReport(res *collect.Result) []string {
	var texts []string
	var b bytes.Buffer
	err := report.Surface(&b, res)
	texts = append(texts, b.String()+errText(err))
	for _, s := range printSubjects(res) {
		for _, kind := range []string{"", model.SubjectModule, model.SubjectPackage} {
			b.Reset()
			err := report.Who(&b, res, s, kind)
			texts = append(texts, b.String()+errText(err))
		}
		b.Reset()
		err := report.Impact(&b, res, s)
		texts = append(texts, b.String()+errText(err))
	}
	return texts
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return "\n" + err.Error()
}

// printSubjects is every module and every non-standard package path of
// Reachable(T, G), computed from the collection's own import lists, one
// standard-library package when the target reaches any, and one subject that
// is not reachable at all.
func printSubjects(res *collect.Result) []string {
	edges := map[model.PackageID][]model.PackageID{}
	pkg := map[model.PackageID]model.Package{}
	for _, p := range res.Packages {
		edges[p.ID], pkg[p.ID] = p.Imports, p
	}
	seen := map[model.PackageID]bool{}
	stack := append([]model.PackageID(nil), res.MatchedPackages...)
	for _, s := range stack {
		seen[s] = true
	}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for _, q := range edges[p] {
			if !seen[q] {
				seen[q] = true
				stack = append(stack, q)
			}
		}
	}
	set := map[string]bool{"example.com/absent": true}
	var std []string
	for id := range seen {
		p := pkg[id]
		if p.Module == "" {
			std = append(std, p.Path)
			continue
		}
		set[string(p.Module)], set[p.Path] = true, true
	}
	if len(std) > 0 {
		sort.Strings(std)
		set[std[0]] = true
	}
	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// TestPrintedCommandsCoverEveryFixture: every fixture root is driven by
// TestEveryPrintedCommandRunsAsPromised, or excluded with a reason.
func TestPrintedCommandsCoverEveryFixture(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "internal", "collect", "testdata"))
	if err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	covered := map[string]bool{}
	for _, tgt := range printedTargets {
		covered[strings.SplitN(tgt.dir, "/", 2)[0]] = true
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if !covered[e.Name()] && printedExcluded[e.Name()] == "" {
			t.Errorf("testdata/%s is neither driven for printed commands nor excluded with a reason", e.Name())
		}
	}
}

// TestAPrintedCommandRunsWhereItWasTyped is DEFECTS.md D30: a printed command
// carried Result.Target, rendered against the analysis root, and from a
// directory other than the root it exited 2. Its target is now rendered
// against the working directory: a typed absolute pattern becomes relative to
// it, including with a leading `..` for a target outside its subtree, and a
// typed relative one is unchanged. Each command must carry that rendering,
// print no absolute path (ADR-0001), and run from where it was typed.
func TestAPrintedCommandRunsWhereItWasTyped(t *testing.T) {
	for _, tc := range []struct {
		dir  string
		args func(dir string) []string
		want string
	}{
		{filepath.Join("assertedexternal", "app"), func(dir string) []string {
			return []string{"who", filepath.Join(dir, "cmd", "app"), "example.com/ae/tools"}
		}, "./cmd/app"},
		{filepath.Join("assertedexternal", "tools"), func(dir string) []string {
			return []string{"who", filepath.Join(dir, "..", "app", "cmd", "app"), "example.com/ae/tools"}
		}, "../app/cmd/app"},
		{filepath.Join("assertedexternal", "app"), func(string) []string {
			return []string{"who", "./cmd/app", "example.com/ae/tools"}
		}, "./cmd/app"},
		{filepath.Join("sharedmodule", "cmd"), func(dir string) []string {
			return []string{"impact", filepath.Join(dir, "app"), "corp.example/y"}
		}, "./app"},
	} {
		t.Run(tc.dir+" "+tc.want, func(t *testing.T) {
			dir := fixtureDir(t, tc.dir)
			t.Chdir(dir)
			var out, errb bytes.Buffer
			cmds := recording(func() { run(tc.args(dir), &out, &errb) })
			if len(cmds) == 0 {
				t.Fatalf("fixture drifted: no command printed:\n%s%s", out.String(), errb.String())
			}
			if root := fixtureDir(t, "."); strings.Contains(out.String()+errb.String(), root) {
				t.Errorf("an absolute path reached output:\n%s%s", out.String(), errb.String())
			}
			for _, c := range cmds {
				if !slices.Contains(c, tc.want) {
					t.Errorf("printed `%s` does not carry the target %s", report.CommandLine(c), tc.want)
				}
				var o, e bytes.Buffer
				if got := run(c, &o, &e); got != exitOK {
					t.Errorf("printed `%s` exits %d from where it was typed:\n%s", report.CommandLine(c), got, e.String())
				}
			}
		})
	}
}
