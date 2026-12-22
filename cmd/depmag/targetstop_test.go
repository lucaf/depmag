package main

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/report"
)

// beforeStop restates DEFECTS.md D71's rule for tests that compute the target
// they expect: a displayed target ending in "." is written in double quotes
// where a sentence's full stop follows it.
func beforeStop(target string) string {
	if strings.HasSuffix(target, ".") {
		return `"` + target + `"`
	}
	return target
}

// stopTree is one module, corp.example/app, whose root package and packages
// cmd/app and lib each import two direct roots, corp.example/a and
// corp.example/b, which share corp.example/s. a and s each have a second
// package, sub. Every sentence of D71 has a subject here under any target:
//
//	app, app/cmd/app, app/lib -> a, b;  a -> a/sub, s;  b -> s;  s -> s/sub
var stopTree = map[string]string{
	"go.mod": "module corp.example/app\n\ngo 1.24\n\nrequire (\n\tcorp.example/a v1.0.0\n" +
		"\tcorp.example/b v1.0.0\n)\n\nrequire corp.example/s v1.0.0 // indirect\n",
	"app.go":         "package app\n\nimport (\n\t_ \"corp.example/a\"\n\t_ \"corp.example/b\"\n)\n",
	"cmd/app/app.go": "package main\n\nimport (\n\t_ \"corp.example/a\"\n\t_ \"corp.example/b\"\n)\n\nfunc main() {}\n",
	"lib/lib.go":     "package lib\n\nimport (\n\t_ \"corp.example/a\"\n\t_ \"corp.example/b\"\n)\n",
	"vendor/modules.txt": "# corp.example/a v1.0.0\n## explicit; go 1.24\ncorp.example/a\ncorp.example/a/sub\n" +
		"# corp.example/b v1.0.0\n## explicit; go 1.24\ncorp.example/b\n" +
		"# corp.example/s v1.0.0\n## explicit; go 1.24\ncorp.example/s\ncorp.example/s/sub\n",
	"vendor/corp.example/a/a.go":       "package a\n\nimport (\n\t_ \"corp.example/a/sub\"\n\t_ \"corp.example/s\"\n)\n",
	"vendor/corp.example/a/sub/sub.go": "package sub\n",
	"vendor/corp.example/b/b.go":       "package b\n\nimport _ \"corp.example/s\"\n",
	"vendor/corp.example/s/s.go":       "package s\n\nimport _ \"corp.example/s/sub\"\n",
	"vendor/corp.example/s/sub/sub.go": "package sub\n",
}

// TestASentenceEndingWithTheTargetKeepsItsFullStopApart is DEFECTS.md D71:
// every sentence that ends with the displayed target, through run(), for
// targets whose displayed string ends in "." and for ones whose does not.
// The expected target is written out for each. The displayed string is sorted
// and deduplicated, so neither the last pattern typed nor the first decides:
// one case is typed ending in "./cmd/app" and displayed ending in "./lib/...",
// and one the other way round; and one is typed starting with "./cmd/app" and
// displayed ending in "./lib/...", and one typed starting with "./..." and
// displayed ending in "./cmd/app". "./li..." ends in "." and is neither "."
// nor a "/..." pattern. Each sentence is compared with the line break after it, so neither
// a missing nor a doubled stop passes, and each suggested command is checked
// to carry the target as typed, unquoted. The sentence that goes on after the
// target with a comma is the nearest one the rule leaves alone: it is checked
// to write every target without quotes.
func TestASentenceEndingWithTheTargetKeepsItsFullStopApart(t *testing.T) {
	inheritNoGoflags(t)
	for _, k := range []string{"GOWORK", "GOOS", "GOARCH", "CGO_ENABLED"} {
		t.Setenv(k, "")
	}
	dir := t.TempDir()
	writeFiles(t, dir, stopTree)
	t.Chdir(dir)

	sentences := []struct {
		name     string
		args     []string // the command and its flags
		subject  string
		exit     int
		before   string // the sentence up to the target
		commands bool   // a command follows it
	}{
		{"shared subject", []string{"who", "--module"}, "corp.example/s", exitOK,
			"  direct roots to corp.example/s must be eliminated before the module becomes\n  unreachable from ", false},
		{"direct root, module", []string{"who", "--module"}, "corp.example/a", exitOK,
			"  corp.example/a is itself a direct root of ", true},
		{"direct root, package", []string{"who", "--package"}, "corp.example/a/sub", exitOK,
			"  This package's module, corp.example/a, is itself a direct root of ", true},
		{"subject not found", []string{"who"}, "nosuch.example/z", exitError,
			"depmag: no package or module named nosuch.example/z is reachable from ", false},
		{"package not found", []string{"who", "--package"}, "nosuch.example/z", exitError,
			"depmag: no package named nosuch.example/z is reachable from ", false},
		{"module not found", []string{"who", "--module"}, "nosuch.example/z", exitError,
			"depmag: no module named nosuch.example/z is reachable from ", false},
		{"external non-root", []string{"impact"}, "corp.example/s", exitError,
			"depmag: corp.example/s is reachable but is not a direct root for ", true},
		{"package of a root", []string{"impact"}, "corp.example/a/sub", exitError,
			"This package belongs to corp.example/a, which is a direct\nroot of ", true},
		{"package of a non-root", []string{"impact"}, "corp.example/s/sub", exitError,
			"This package belongs to corp.example/s, which is not a direct\nroot of ", true},
		{"module not external", []string{"impact"}, "corp.example/app", exitError,
			"depmag: corp.example/app is reachable but is not a direct root for ", true},
		{"unmatched", []string{"impact"}, "nosuch.example/z", exitError,
			"depmag: nosuch.example/z is not a direct root of ", false},
	}
	for _, c := range []struct {
		typed []string
		shown string // the target as the sentence writes it, before its stop
	}{
		{[]string{"."}, `"."`},
		{[]string{"./..."}, `"./..."`},
		{[]string{"./li..."}, `"./li..."`},
		{[]string{"./lib/...", "./lib/...", "./cmd/app"}, `"./cmd/app ./lib/..."`},
		{[]string{"./cmd/app"}, "./cmd/app"},
		{[]string{"./cmd/app", "./..."}, "./... ./cmd/app"},
		{[]string{"./cmd/app", "./lib/..."}, `"./cmd/app ./lib/..."`},
		{[]string{"./...", "./cmd/app"}, "./... ./cmd/app"},
	} {
		typed := strings.Join(c.typed, " ")
		res, err := collect.Collect(collect.Options{Dir: dir, Patterns: slices.Clone(c.typed)})
		if err != nil {
			t.Fatal(err)
		}
		// The branch each subject takes, established from the collection.
		if !isDirectRoot(res, "corp.example/a") || !isDirectRoot(res, "corp.example/b") || isDirectRoot(res, "corp.example/s") {
			t.Fatalf("%s: direct roots %v; want a and b", typed, res.DirectRoots())
		}
		if m := moduleOf(t, res, "corp.example/app"); m.Ownership != model.FirstParty {
			t.Fatalf("%s: corp.example/app is %s", typed, m.Ownership)
		}
		t.Run(typed+"/ambiguous subject", func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := run(append(append([]string{"who"}, c.typed...), "corp.example/a"), &out, &errb); code != exitError {
				t.Fatalf("exit %d, want %d\nstderr: %s", code, exitError, errb.String())
			}
			want := "depmag: corp.example/a is both a reachable package and a reachable module of " +
				strings.Trim(c.shown, `"`) + ",\n"
			if !strings.HasPrefix(errb.String(), want) {
				t.Errorf("want %q first in:\n%s", want, errb.String())
			}
		})
		for _, s := range sentences {
			t.Run(typed+"/"+s.name, func(t *testing.T) {
				args := append(append(slices.Clone(s.args), c.typed...), s.subject)
				var out, errb bytes.Buffer
				var code int
				cmds := recording(func() { code = run(args, &out, &errb) })
				if code != s.exit {
					t.Fatalf("exit %d, want %d\nstderr: %s", code, s.exit, errb.String())
				}
				text := out.String()
				if s.exit == exitError {
					text = errb.String()
				}
				if want := s.before + c.shown + ".\n"; strings.Count(text, want) != 1 {
					t.Errorf("want exactly one %q in:\n%s", want, text)
				}
				if !s.commands {
					if len(cmds) != 0 {
						t.Errorf("recorded commands %q, want none", cmds)
					}
					return
				}
				if len(cmds) != 1 {
					t.Fatalf("recorded %d commands, want 1: %q", len(cmds), cmds)
				}
				argv := cmds[0]
				n := len(argv) - 1 // the subject's place
				if n < len(c.typed) || !slices.Equal(argv[n-len(c.typed):n], c.typed) {
					t.Errorf("recorded %q, want the target as typed, %q, before the subject", argv, c.typed)
				}
				if line := report.CommandLine(argv); !strings.Contains(text, "  "+line+"\n") || strings.Contains(line, `"`) {
					t.Errorf("the command line %q is not printed as recorded, or is quoted:\n%s", line, text)
				}
			})
		}
	}
}
