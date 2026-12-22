package main

import (
	"bytes"
	"encoding/json"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// outsideModuleTree writes DEFECTS.md D68's layout under a new directory and
// makes its workspace, w, the working directory: members w/m and o, w/m
// requiring corp.example/y replaced by ../../y, `go work vendor` run in w,
// and then w/vendor/modules.txt edited by hand to list other.example/z as a
// package of corp.example/y, with package z written to w/vendor and to
// o/vendor, and package y to o/vendor/corp.example/y.
func outsideModuleTree(t *testing.T) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	writeFiles(t, dir, map[string]string{
		"y/go.mod":    "module corp.example/y\n\ngo 1.24\n",
		"y/y.go":      "package y\n\nfunc Y() {}\n",
		"w/go.work":   "go 1.24\n\nuse ./m\nuse ../o\n",
		"w/m/go.mod":  "module example.com/m\n\ngo 1.24\n\nrequire corp.example/y v1.0.0\n\nreplace corp.example/y => ../../y\n",
		"w/m/main.go": "package main\n\nimport \"corp.example/y\"\n\nfunc main() { y.Y() }\n",
		"o/go.mod":    "module example.com/o\n\ngo 1.24\n",
		"o/o.go":      "package o\n",
	})
	for _, k := range []string{"GOFLAGS", "GOWORK", "GOOS", "GOARCH", "CGO_ENABLED"} {
		t.Setenv(k, "")
	}
	t.Setenv("GOTOOLCHAIN", "local")
	w := filepath.Join(dir, "w")
	cmd := exec.Command("go", "work", "vendor")
	cmd.Dir = w
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go work vendor: %v\n%s", err, out)
	}
	writeFiles(t, dir, map[string]string{
		"w/vendor/modules.txt": "## workspace\n# corp.example/y v1.0.0 => ../y\n## explicit; go 1.24\n" +
			"other.example/z\ncorp.example/y\ncorp.example/yz/p\n# corp.example/y => ../y\n",
		"w/vendor/other.example/z/z.go":   "package z\n",
		"o/vendor/other.example/z/z.go":   "package z\n",
		"o/vendor/corp.example/y/y.go":    "package y\n",
		"w/vendor/corp.example/yz/p/p.go": "package p\n",
		"o/vendor/corp.example/yz/p/p.go": "package p\n",
	})
	t.Chdir(w)
}

// DEFECTS.md D68: a pattern naming one directory, outside the analysis root,
// whose package the Go command places in a module its import path is not
// within, by whole path elements, has no label of §9.4's form. By the owner's ruling of
// 2026-12-01 DepMag stops, exit 2 with nothing on standard output, and says
// what it saw. At b7dc4a9 each command below exited 2 with "internal
// invariant violated (not a user error): target pattern N lies outside the
// analysis root and cannot be labelled: a matched package's import path is
// not within its module", which this rejects. corp.example/yz/p, listed
// under corp.example/y, begins with that module's path as text but not as a
// path, and the message must be true of it (the owner's ruling of
// 2026-12-01); at 09447c0 it said the import path "does not begin with that
// module's path", which this rejects. The message is the one a `...` pattern
// gets too (the owner's decision of 2026-12-06, D9.3 of the records
// ADR-0013 cites, whose wording the owner approved): "DepMag stops", where
// b533899 says "DepMag cannot label it and stops".
func TestAPackageOutsideItsModuleStopsWithWhatDepMagSaw(t *testing.T) {
	outsideModuleTree(t)
	said := func(n, pkg string) string {
		return "depmag: target pattern " + n + " lies outside the analysis root, and DepMag stops: " +
			"it matched package " + pkg + ", which the Go command places in module " +
			"corp.example/y, and the package's import path is not within that module's path: it " +
			"neither equals it nor begins with it followed by a slash\n"
	}
	const z, yz = "other.example/z", "corp.example/yz/p"
	for _, tc := range []struct {
		args   []string
		n, pkg string
	}{
		{[]string{"surface", "--tests=exclude", "./m", "../o/vendor/other.example/z"}, "2", z},
		{[]string{"surface", "../o/vendor/other.example/z"}, "1", z},
		{[]string{"surface", "--json", "--tests=include", "./m", "../o/vendor/other.example/z"}, "2", z},
		{[]string{"surface", "--json", "--tests=only", "./m", "../o/vendor/other.example/z"}, "2", z},
		{[]string{"impact", "./m", "../o/vendor/other.example/z", "corp.example/y"}, "2", z},
		{[]string{"who", "./m", "../o/vendor/other.example/z", "corp.example/y"}, "2", z},
		{[]string{"surface", "../o/vendor/corp.example/yz/p"}, "1", yz},
		{[]string{"surface", "--json", "./m", "../o/vendor/corp.example/yz/p"}, "2", yz},
	} {
		var out, errb bytes.Buffer
		got := run(tc.args, &out, &errb)
		if got != exitError || out.Len() != 0 {
			t.Errorf("depmag %q: exit %d, %d bytes on stdout, want exit %d and none\nstderr: %s",
				tc.args, got, out.Len(), exitError, errb.String())
		}
		if msg := errb.String(); msg != said(tc.n, tc.pkg) {
			t.Errorf("depmag %q: stderr\n%q\nwant\n%q", tc.args, msg, said(tc.n, tc.pkg))
		}
	}
}

// The nearest counterexamples, unchanged: a pattern naming one directory
// outside the analysis root whose package's import path lies within its
// module is labelled, in the same vendor directory and as a member's root.
func TestAPackageWithinItsModuleOutsideTheRootIsLabelled(t *testing.T) {
	inheritNoGoflags(t)
	outsideModuleTree(t)
	for _, tc := range []struct {
		pattern, label string
	}{
		{"../o/vendor/corp.example/y", "module:corp.example/y:."},
		{"../o", "module:example.com/o:."},
	} {
		args := []string{"surface", "--json", "./m", tc.pattern}
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != exitOK || errb.Len() != 0 {
			t.Fatalf("depmag %q: exit %d, want %d and nothing on stderr\nstderr: %s", args, got, exitOK, errb.String())
		}
		var doc struct {
			Target []string `json:"target"`
		}
		if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
			t.Fatal(err)
		}
		if want := []string{"./m", tc.label}; !slices.Equal(doc.Target, want) {
			t.Errorf("depmag %q: target %v, want %v", args, doc.Target, want)
		}
	}
}
