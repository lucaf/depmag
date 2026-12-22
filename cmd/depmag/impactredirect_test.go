package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/report"
)

// reachedModules is the set of modules owning a package of Reachable(T, G),
// walked here from the matched packages over the collection's import lists:
// a check of the fixture's geometry that does not ask `who`'s resolver, which
// the code under test asks.
func reachedModules(res *collect.Result) map[model.ModuleID]bool {
	pkg := map[model.PackageID]model.Package{}
	for _, p := range res.Packages {
		pkg[p.ID] = p
	}
	seen := map[model.PackageID]bool{}
	stack := slices.Clone(res.MatchedPackages)
	for _, s := range stack {
		seen[s] = true
	}
	mods := map[model.ModuleID]bool{}
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if m := pkg[p].Module; m != "" {
			mods[m] = true
		}
		for _, q := range pkg[p].Imports {
			if !seen[q] {
				seen[q] = true
				stack = append(stack, q)
			}
		}
	}
	return mods
}

// moduleOf returns the collected module with this ID, failing the test when
// the collection does not carry it.
func moduleOf(t *testing.T, res *collect.Result, id model.ModuleID) model.Module {
	t.Helper()
	for _, m := range res.Modules {
		if m.ID == id {
			return m
		}
	}
	t.Fatalf("the collection carries no module %s", id)
	return model.Module{}
}

func isDirectRoot(res *collect.Result, id model.ModuleID) bool {
	for _, d := range res.DirectRoots() {
		if d.Module == id {
			return true
		}
	}
	return false
}

// TestImpactRedirectsAReachableNonExternalModule is DEFECTS.md D18: §6.3's
// "For a reachable module that is not a direct root" redirect, which does not
// restrict the module's class, for a `local` and a first-party module.
//
// byteorder is a pure workspace: a/b holds example.com/bo/first, which imports
// the lib member example.com/bo/lib; a-b holds example.com/bo/second. From
// ./a/b/... lib is reachable and `local` (a workspace member outside the
// target). From ./a/b/... ./a-b/... second is reachable and first-party
// because the target includes it. Neither is external, so neither is a direct
// root. Each precondition is asserted on the collection first, reachability
// by a walk of the collected imports rather than by `who`.
//
// Through run(): impact exits 2 on stderr with nothing on stdout, and records
// one `who` command whose vector is exactly the effective context flags,
// --module, the target as typed - order and repeats kept - and the subject.
// The printed line is CommandLine of that vector. The vector runs, exit 0,
// and answers that the module is reachable and not external, in the wording
// its class allows (checkWhoNonExternalWording); with
// --json added, its payload is not_third_party with one module reading and
// no owners or count.
func TestImpactRedirectsAReachableNonExternalModule(t *testing.T) {
	inheritNoGoflags(t)
	dir := fixtureDir(t, "byteorder")
	t.Chdir(dir)
	for _, c := range []struct {
		name    string
		flags   buildctx.Flags
		args    []string // flags given to impact
		typed   []string
		subject model.ModuleID
		class   model.OwnershipClass
		basis   model.Basis
	}{
		{"local", buildctx.Flags{}, nil, []string{"./a/b/..."},
			"example.com/bo/lib", model.Local, model.ByWorkspaceMember},
		{"first-party", buildctx.Flags{CGO: "0"}, []string{"--cgo=0"}, []string{"./a/b/...", "./a-b/..."},
			"example.com/bo/second", model.FirstParty, model.ByTarget},
		{"first-party repeated", buildctx.Flags{}, nil, []string{"./a/b/...", "./a-b/...", "./a/b/..."},
			"example.com/bo/second", model.FirstParty, model.ByTarget},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, err := collect.Collect(collect.Options{Dir: dir, Patterns: slices.Clone(c.typed), Flags: c.flags})
			if err != nil {
				t.Fatal(err)
			}
			if m := moduleOf(t, res, c.subject); m.Ownership != c.class || m.DecidedBy != c.basis {
				t.Fatalf("%s is %s decided_by %s, want %s decided_by %s", c.subject, m.Ownership, m.DecidedBy, c.class, c.basis)
			}
			if !reachedModules(res)[c.subject] {
				t.Fatalf("%s owns no package reachable from %q; the redirect is not the case", c.subject, c.typed)
			}
			if isDirectRoot(res, c.subject) {
				t.Fatalf("%s is a direct root of %q; the redirect is not the case", c.subject, c.typed)
			}
			if slices.Contains(res.Reported().AnalysedExternalModules, c.subject) {
				t.Fatalf("%s is a reachable external module; this is the external case", c.subject)
			}

			args := append(append(append([]string{"impact"}, c.args...), c.typed...), string(c.subject))
			var out, errb bytes.Buffer
			var code int
			cmds := recording(func() { code = run(args, &out, &errb) })
			if code != exitError {
				t.Fatalf("exit %d, want %d\nstderr: %s", code, exitError, errb.String())
			}
			if out.Len() != 0 {
				t.Errorf("a redirected subject printed a result: %q", out.String())
			}
			for _, want := range []string{
				"depmag: " + string(c.subject) + " is reachable but is not a direct root for " +
					beforeStop(strings.Join(res.Target, " ")) + ".\n",
				"classified `" + string(c.class) + "`",
				report.CommandCaveat,
			} {
				if !strings.Contains(errb.String(), want) {
					t.Errorf("stderr is missing %q:\n%s", want, errb.String())
				}
			}
			if len(cmds) != 1 {
				t.Fatalf("recorded %d commands, want 1: %q", len(cmds), cmds)
			}
			argv := cmds[0]
			want := append(append(append(append([]string{"who"}, res.Context.Flags().Args()...),
				"--module"), c.typed...), string(c.subject))
			if !slices.Equal(argv, want) {
				t.Fatalf("recorded %q, want %q", argv, want)
			}
			for _, f := range c.args {
				if !slices.Contains(argv, f) {
					t.Errorf("recorded %q does not carry the typed %s", argv, f)
				}
			}
			line := report.CommandLine(argv)
			if !strings.Contains(errb.String(), "\n  "+line+"\n") {
				t.Errorf("printed line is not CommandLine of the recorded vector %q:\n%s", line, errb.String())
			}

			var out2, errb2 bytes.Buffer
			if got := run(argv, &out2, &errb2); got != exitOK {
				t.Fatalf("the suggested %s exits %d:\n%s", line, got, errb2.String())
			}
			for _, w := range []string{
				"DepMag who — " + string(c.subject) + "\n",
				"  module " + string(c.subject) + "\n",
				"classified `" + string(c.class) + "`",
			} {
				if !strings.Contains(out2.String(), w) {
					t.Errorf("the suggested command's answer is missing %q:\n%s", w, out2.String())
				}
			}

			checkWhoNonExternalWording(t, out2.String(), c.class == model.Local)

			doc := decodeValue(t, runOK(t, append([]string{"who", "--json"}, argv[1:]...)...))
			w, _ := doc["who"].(map[string]any)
			var keys []string
			for k := range w {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			if !slices.Equal(keys, []string{"answer", "readings", "subject"}) {
				t.Errorf("the who payload has keys %q, want answer, readings and subject only: %v", keys, w)
			}
			if w["answer"] != "not_third_party" || w["subject"] != string(c.subject) {
				t.Errorf("answer %v, subject %v; want not_third_party for %s", w["answer"], w["subject"], c.subject)
			}
			if r, _ := w["readings"].([]any); len(r) != 1 || len(r[0].(map[string]any)) != 1 ||
				r[0].(map[string]any)["kind"] != model.SubjectModule {
				t.Errorf("readings = %v, want exactly one module reading", w["readings"])
			}
		})
	}
}

// TestImpactRedirectKeepsItsOtherBranches holds the branches around D18's to
// what they did before it: an external module that is not a direct root keeps
// its redirect, a direct root is answered, a workspace member absent from the
// target's collected reachable graph gets no command, and a reachable package that
// is not a module path gets no `who --module` command. Each through run(),
// with the fixture fact that makes it that branch asserted first.
func TestImpactRedirectKeepsItsOtherBranches(t *testing.T) {
	inheritNoGoflags(t)
	type check func(t *testing.T, res *collect.Result, code int, stderr string, cmds [][]string)
	noCommand := func(t *testing.T, res *collect.Result, code int, stderr string, cmds [][]string) {
		t.Helper()
		if code != exitError {
			t.Fatalf("exit %d, want %d\nstderr: %s", code, exitError, stderr)
		}
		if len(cmds) != 0 || len(printedCommands(stderr)) != 0 {
			t.Errorf("printed a command, %q:\n%s", cmds, stderr)
		}
		if strings.Contains(stderr, "is reachable but") {
			t.Errorf("the diagnostic calls the subject reachable:\n%s", stderr)
		}
		if !strings.Contains(stderr, " is not a direct root of "+beforeStop(strings.Join(res.Target, " "))+".\n") {
			t.Errorf("the final branch's sentence is missing:\n%s", stderr)
		}
	}
	for _, c := range []struct {
		name, dir string
		typed     []string
		subject   string
		pre       func(t *testing.T, res *collect.Result)
		check     check
	}{
		{"external non-root", "edgeremoval", []string{"./cmd/app"}, "corp.example/c",
			func(t *testing.T, res *collect.Result) {
				if !slices.Contains(res.Reported().AnalysedExternalModules, "corp.example/c") || isDirectRoot(res, "corp.example/c") {
					t.Fatal("corp.example/c is not a reachable external non-root here")
				}
			},
			func(t *testing.T, res *collect.Result, code int, stderr string, cmds [][]string) {
				if code != exitError {
					t.Fatalf("exit %d, want %d", code, exitError)
				}
				if !strings.Contains(stderr, "No package of the first-party code your target reaches on its own imports it\ndirectly.") {
					t.Errorf("the external redirect's reason is missing:\n%s", stderr)
				}
				// corp.example/c is also a package path, so whoHint names --module.
				want := append(append([]string{"who"}, res.Context.Flags().Args()...), "--module", "./cmd/app", "corp.example/c")
				if len(cmds) != 1 || !slices.Equal(cmds[0], want) {
					t.Fatalf("recorded %q, want [%q]", cmds, want)
				}
				var out, errb bytes.Buffer
				if got := run(cmds[0], &out, &errb); got != exitOK {
					t.Errorf("the suggested command exits %d:\n%s", got, errb.String())
				}
			}},
		{"direct root", "edgeremoval", []string{"./cmd/app"}, "corp.example/a",
			func(t *testing.T, res *collect.Result) {
				if !isDirectRoot(res, "corp.example/a") {
					t.Fatal("corp.example/a is not a direct root here")
				}
			},
			func(t *testing.T, res *collect.Result, code int, stderr string, cmds [][]string) {
				if code != exitOK || stderr != "" {
					t.Fatalf("exit %d, stderr %q; want an answer", code, stderr)
				}
				for _, c := range cmds {
					if c[0] == "who" {
						t.Errorf("a direct root was redirected to %q", c)
					}
				}
			}},
		{"unreachable module", "byteorder", []string{"./a/b/..."}, "example.com/bo/second",
			func(t *testing.T, res *collect.Result) {
				// A workspace member the target does not reach: not reachable
				// merely by being a member.
				if reachedModules(res)["example.com/bo/second"] {
					t.Fatal("example.com/bo/second is reachable from ./a/b/...")
				}
			}, noCommand},
		{"reachable package only", "localboundary/app", []string{"./cmd/app"}, "example.com/lb/app/cmd/app",
			func(t *testing.T, res *collect.Result) {
				reached := false
				for _, p := range res.Packages {
					reached = reached || (p.Path == "example.com/lb/app/cmd/app" && slices.Contains(res.MatchedPackages, p.ID))
				}
				if !reached {
					t.Fatal("example.com/lb/app/cmd/app is not a matched package here")
				}
				for _, m := range res.Modules {
					if m.ID == "example.com/lb/app/cmd/app" {
						t.Fatal("example.com/lb/app/cmd/app is also a module path here")
					}
				}
			}, noCommand},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := fixtureDir(t, c.dir)
			t.Chdir(dir)
			res, err := collect.Collect(collect.Options{Dir: dir, Patterns: slices.Clone(c.typed)})
			if err != nil {
				t.Fatal(err)
			}
			c.pre(t, res)
			var out, errb bytes.Buffer
			var code int
			cmds := recording(func() {
				code = run(append(append([]string{"impact"}, c.typed...), c.subject), &out, &errb)
			})
			if code != exitOK && out.Len() != 0 {
				t.Errorf("an unsuccessful impact printed a result: %q", out.String())
			}
			c.check(t, res, code, errb.String(), cmds)
		})
	}
}
