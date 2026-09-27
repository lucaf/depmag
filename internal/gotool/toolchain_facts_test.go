package gotool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Behaviours of the Go toolchain that DepMag's design and decision records
// rest on.
//
// These do not test DepMag. They test the answers the Go command gives, so
// that a release which changes one turns a named toolchain red instead of
// leaving a recorded measurement quietly false. A failure here is therefore
// not a defect in this package: it means the toolchain moved and the reasoning
// that cited it has to be reread. Each test names what to reread.
//
// They exist because `docs/implementation/DEFECTS.md` records toolchain
// behaviour "measured on go1.26.3" and states that two arguments in ADR-0003
// must be revisited if it changes, while nothing asserted it.

// workspace writes a two-member Go workspace and returns its root.
//
// The go directives are deliberately low. This fixture has to build under
// every toolchain the check matrix names, and the oldest of those is the floor
// that go.mod declares.
func workspace(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatalf("creating %s: %v", rel, err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatalf("writing %s: %v", rel, err)
		}
	}
	write("go.work", "go 1.21\n\nuse (\n\t./a\n\t./b\n)\n")
	write("a/go.mod", "module example.com/a\n\ngo 1.21\n")
	write("a/a.go", "package a\n")
	write("b/go.mod", "module example.com/b\n\ngo 1.21\n")
	write("b/b.go", "package b\n")
	return root
}

// Spec §4.3.1 and P7: default first-party membership is read from the packages
// the target matches, never from Main alone, because in a workspace every
// member reports Main. internal/ownership/classify.go cites that directly. If
// Go ever reported Main for one member only, the rule would be defending
// against something that no longer happens.
func TestEveryWorkspaceMemberReportsMain(t *testing.T) {
	root := workspace(t)
	pkgs, err := NewRunner(filepath.Join(root, "a"), false).
		ListDeps("example.com/a/...", "example.com/b/...")
	if err != nil {
		t.Fatalf("listing both workspace members from inside one of them: %v", err)
	}
	main := map[string]bool{}
	listed := map[string]bool{}
	for _, p := range pkgs {
		if p.Module == nil {
			continue
		}
		listed[p.ImportPath] = true
		main[p.ImportPath] = p.Module.Main
	}
	for _, path := range []string{"example.com/a", "example.com/b"} {
		if !listed[path] {
			t.Fatalf("%s was not listed from inside a sibling member", path)
		}
		if !main[path] {
			t.Errorf("%s reports Main=false. Every workspace member reported Main when"+
				" this was written; reread spec §4.3.1, P7, and the membership rule in"+
				" internal/ownership/classify.go", path)
		}
	}
}

// DEFECTS.md D2 records, measured on go1.26.3, that `./...` does not span a
// workspace from its root. Alternative D's pricing argument in ADR-0003 and
// the §4.3.1 respell both assume the workspace root is not a usable working
// directory today. If this starts succeeding, both are built on a fact that
// has expired.
func TestWorkspaceRootDoesNotSpanTheWorkspace(t *testing.T) {
	root := workspace(t)
	pkgs, err := NewRunner(root, false).ListDeps("./...")
	if err == nil {
		t.Fatalf("`go list ./...` now spans a workspace from its root and returned %d packages."+
			" Reread DEFECTS.md D2 and the two ADR-0003 arguments that assume it does not",
			len(pkgs))
	}
}

// The toolchain half of DEFECTS.md D2's cause: Directives invokes
// `go mod edit -json`, which requires a go.mod, so the tool cannot run from a
// directory holding only go.work. If this starts succeeding, D2 has stopped
// reproducing on its own and should be closed rather than fixed.
func TestModEditRequiresAGoModFile(t *testing.T) {
	root := workspace(t)
	if _, err := NewRunner(root, false).Directives(); err == nil {
		t.Fatal("`go mod edit -json` now succeeds at a directory holding only go.work." +
			" DEFECTS.md D2 no longer reproduces: close it, and reread the ADR-0003" +
			" arguments it shapes")
	}
}

// DEFECTS.md D39: WorkDirectives reads `go work edit -print`, because `-json`
// omits Toolchain through Go 1.26. This asserts, on the toolchain running the
// suite, that `-print` reports both declared directives in a form
// parseWorkDirectives reads back, and, as a printer-shape pin, that it
// re-emits unchanged a go.work whose `use` path, quoted as `-use` quotes it,
// holds a parenthesis. A hand-written `use "("` is not re-emitted unchanged
// (D39), which is why the quoting is taken from `-use`.
//
// The `use` line comes first. A parser that mistakes a parenthesis for a block
// opener swallows only the lines after it, so with the directives first it
// would read both before reaching the path and pass. `go work edit -use`
// appends, so it is used only to learn how this toolchain quotes the path, and
// the file is then rewritten in the discriminating order.
//
// `./a ( //b` is the shape that broke the first parser in this candidate,
// which split on whitespace, cut the `//b"` field as a comment and took the
// `(` left last for a block opener; `go work edit -use` writes it verbatim,
// and the directory it names is `a ( /b`. `./(` is the plainest parenthesised
// path, and is one token under any split. The directives sit below every toolchain the matrix
// names, so no GOTOOLCHAIN setting switches toolchains on them. If this
// fails, reread D39 and internal/gotool/workfile.go.
func TestWorkEditPrintKeepsAParenthesisedUsePathBeforeTheDirectives(t *testing.T) {
	for _, c := range []struct{ dir, use string }{
		{"(", "./("},
		{"a ( /b", "./a ( //b"},
	} {
		root := t.TempDir()
		work := filepath.Join(root, "go.work")
		if err := os.MkdirAll(filepath.Join(root, c.dir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, c.dir, "go.mod"), []byte("module example.com/p\n\ngo 1.21\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(work, []byte("go 1.21\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// GOFLAGS is a space, not empty: the Go command reads an empty value as
		// unset and falls back to the go env file (internal/collect's
		// declaredDirectives reads under the same override).
		r := NewRunner(root, false).With("GOFLAGS= ", "GOWORK="+work)

		if _, err := r.run("work", "edit", "-use", c.use); err != nil {
			t.Fatalf("%s: go work edit -use: %v", c.use, err)
		}
		written, err := os.ReadFile(work)
		if err != nil {
			t.Fatal(err)
		}
		var use string
		for _, l := range strings.Split(string(written), "\n") {
			if strings.HasPrefix(l, "use ") && strings.Contains(l, "(") {
				use = l
			}
		}
		if use == "" {
			t.Fatalf("%s: go work edit -use wrote no single-line use of the path:\n%s", c.use, written)
		}

		want := use + "\n\ngo 1.21\n\ntoolchain go1.21.0\n"
		if err := os.WriteFile(work, []byte(want), 0o644); err != nil {
			t.Fatal(err)
		}
		printed, err := r.run("work", "edit", "-print")
		if err != nil {
			t.Fatalf("%s: go work edit -print refused a file it wrote the use line of: %v", c.use, err)
		}
		if string(printed) != want {
			t.Fatalf("%s: go work edit -print no longer re-emits the file unchanged.\nwrote:\n%s\nprinted:\n%s", c.use, want, printed)
		}

		if d := parseWorkDirectives(printed); d.Go != "1.21" || d.Toolchain != "go1.21.0" {
			t.Errorf("%s: parsed go %q toolchain %q from -print, want 1.21 and go1.21.0", c.use, d.Go, d.Toolchain)
		}
		if d, err := r.WorkDirectives(); err != nil || d.Go != "1.21" || d.Toolchain != "go1.21.0" {
			t.Errorf("%s: WorkDirectives = %+v, %v, want 1.21 and go1.21.0", c.use, d, err)
		}
	}
}
