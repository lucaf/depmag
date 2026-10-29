package gotool

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// DEFECTS.md D60. Every test here is CONSTRUCTED: the streams are written by
// hand, not listed by the Go command, so they test the comparison and say
// nothing about what the Go command emits. internal/collect's
// duplicateid_test.go holds the native measurements.

// A record and a repetition of it with its keys reordered and spaced
// otherwise, and its absent lists given empty: decoded, the two are one
// record.
const (
	recordY = `{"ImportPath":"example.com/dt/cmd/m.test","Name":"main","Dir":"/r/cmd/m.test",` +
		`"Root":"/r","Match":["./..."],"Imports":["corp.example/y"],` +
		`"Module":{"Path":"example.com/dt","Main":true,"Dir":"/r","GoMod":"/r/go.mod","GoVersion":"1.24"}}`
	recordYAgain = "{\n  \"Imports\": [ \"corp.example/y\" ],\n  \"Name\": \"main\",\n" +
		"  \"Module\": {\"GoVersion\": \"1.24\", \"GoMod\": \"/r/go.mod\", \"Dir\": \"/r\", \"Main\": true, \"Path\": \"example.com/dt\"},\n" +
		"  \"Match\": [\"./...\"], \"Root\": \"/r\", \"Dir\": \"/r/cmd/m.test\",\n" +
		"  \"ImportMap\": {}, \"DepsErrors\": [],\n  \"ImportPath\": \"example.com/dt/cmd/m.test\"\n}"
	recordOther = `{"ImportPath":"corp.example/y","Name":"y","Dir":"/r/vendor/corp.example/y","Root":"/r",` +
		`"DepOnly":true,"Module":{"Path":"corp.example/y","Version":"v1.0.0"}}`
)

func TestAnEquivalentRepetitionIsKeptOnce(t *testing.T) {
	pkgs, err := decodePackages([]byte(recordY + "\n" + recordOther + "\n" + recordYAgain + "\n"))
	if err != nil {
		t.Fatalf("an equivalent repetition was refused: %v", err)
	}
	var got []string
	for _, p := range pkgs {
		got = append(got, p.ImportPath)
	}
	if want := "example.com/dt/cmd/m.test corp.example/y"; strings.Join(got, " ") != want {
		t.Errorf("records = %v, want %s, each once and in the order listed", got, want)
	}
}

// Distinct IDs are not compared at all: a package and its test variants, alike
// in everything but the ID, all pass through as listed.
func TestRecordsWithDistinctIDsAreUnchanged(t *testing.T) {
	a := `{"ImportPath":"example.com/a","Name":"a","Imports":["corp.example/y"]}`
	av := `{"ImportPath":"example.com/a [example.com/a.test]","Name":"a","ForTest":"example.com/a","Imports":["corp.example/y"]}`
	ax := `{"ImportPath":"example.com/a_test [example.com/a.test]","Name":"a_test","ForTest":"example.com/a","Imports":["corp.example/y"]}`
	pkgs, err := decodePackages([]byte(a + av + ax))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, p := range pkgs {
		got = append(got, p.ImportPath+"|"+p.ForTest+"|"+p.Name)
	}
	want := []string{"example.com/a||a", "example.com/a [example.com/a.test]|example.com/a|a",
		"example.com/a_test [example.com/a.test]|example.com/a|a_test"}
	if !slices.Equal(got, want) {
		t.Errorf("records = %q, want %q, as listed", got, want)
	}
}

// Absent and empty are one value, for every list and map decoded and for a
// replacement: a repetition spelling them otherwise is the same record.
func TestARepetitionSpellingAnEmptyValueOtherwiseIsKeptOnce(t *testing.T) {
	for _, c := range []struct{ field, both, with string }{
		{"Imports", `"Imports":null`, `"Imports":[]`},
		{"Match", `"Match":null`, `"Match":[]`},
		{"ImportMap", `"ImportMap":null`, `"ImportMap":{}`},
		{"DepsErrors", `"DepsErrors":null`, `"DepsErrors":[]`},
		{"Error.ImportStack", `"Error":{"Err":"a"}`, `"Error":{"Err":"a","ImportStack":[]}`},
		{"Module.Replace", `"Module":{"Path":"example.com/dt"}`, `"Module":{"Path":"example.com/dt","Replace":null}`},
	} {
		t.Run(c.field, func(t *testing.T) {
			first := withFields(recordY, c.both)
			pkgs, err := decodePackages([]byte(first + recordOther + withFields(first, c.with)))
			if err != nil || len(pkgs) != 2 || pkgs[0].ImportPath != "example.com/dt/cmd/m.test" ||
				pkgs[1].ImportPath != "corp.example/y" {
				t.Errorf("records %+v, err %v, want m.test and y once each", pkgs, err)
			}
		})
	}
}

// withFields is a record with fields added after its own, which replace any
// of the same name when decoded.
func withFields(record, fields string) string {
	if fields == "" {
		return record
	}
	return strings.TrimSuffix(record, "}") + "," + fields + "}"
}

// Each decoded field, changed alone in the repetition, makes it a conflict:
// a comparison that left one out would keep a record that differs there. A
// field nested in Module, Error or DepsErrors is changed with the rest of its
// object present in both records. The diagnostic names the difference and
// carries no directory.
func TestARepetitionDifferingInAnyDecodedFieldIsAConflict(t *testing.T) {
	const mod = `"Path":"example.com/dt","Main":true,"Dir":"/r","GoMod":"/r/go.mod","GoVersion":"1.24"`
	const sameMod = `both belong to module "example.com/dt", recorded differently`
	for _, c := range []struct{ field, both, with, says string }{
		{"Imports", "", `"Imports":["corp.example/z"]`, `the first imports "corp.example/y" and the second does not`},
		{"Imports added", "", `"Imports":["corp.example/y","os"]`, `the second imports "os" and the first does not`},
		{"Imports repeated", "", `"Imports":["corp.example/y","corp.example/y"]`, "they list their imports differently"},
		{"Imports order", `"Imports":["corp.example/y","os"]`, `"Imports":["os","corp.example/y"]`, "they list their imports differently"},
		{"Name", "", `"Name":"libtest"`, `the first is package "main" and the second package "libtest"`},
		{"ForTest", "", `"ForTest":"example.com/dt/cmd/m"`, `the second is built for the test of "example.com/dt/cmd/m" and the first is not`},
		{"ForTest of another", `"ForTest":"example.com/p"`, `"ForTest":"example.com/q"`, `the first is built for the test of "example.com/p" and the second for "example.com/q"`},
		{"Standard", "", `"Standard":true`, "only one of them is in the standard library"},
		{"Module", "", `"Module":null`, `the first belongs to module "example.com/dt" and the second to no module`},
		{"Module path", "", `"Module":{"Path":"example.com/other","Main":true,"Dir":"/r","GoMod":"/r/go.mod","GoVersion":"1.24"}`,
			`the first belongs to module "example.com/dt" and the second to module "example.com/other"`},
		{"Module version", "", `"Module":{` + mod + `,"Version":"v1.0.0"}`, sameMod},
		{"Module main", "", `"Module":{` + mod + `,"Main":false}`, sameMod},
		{"Module dir", "", `"Module":{` + mod + `,"Dir":"/qdir"}`, sameMod},
		{"Module go.mod", "", `"Module":{` + mod + `,"GoMod":"/qdir/go.mod"}`, sameMod},
		{"Module go version", "", `"Module":{` + mod + `,"GoVersion":"1.25"}`, sameMod},
		{"Module replace", "", `"Module":{` + mod + `,"Replace":{"Path":"../x"}}`, sameMod},
		{"Module replace path", `"Module":{` + mod + `,"Replace":{"Path":"../x"}}`,
			`"Module":{` + mod + `,"Replace":{"Path":"../w"}}`, sameMod},
		{"Module replace version", `"Module":{` + mod + `,"Replace":{"Path":"corp.example/x","Version":"v1.0.0"}}`,
			`"Module":{` + mod + `,"Replace":{"Path":"corp.example/x","Version":"v1.1.0"}}`, sameMod},
		{"ImportMap", "", `"ImportMap":{"corp.example/y":"corp.example/y [example.com/dt/cmd/m.test]"}`, "resolve their imports differently"},
		{"Dir", "", `"Dir":"/r/cmd/m"`, "their source directories differ"},
		{"Root", "", `"Root":"/elsewhere"`, "their source directories differ"},
		{"Match", "", `"Match":["./cmd/..."]`, "the target matches them differently"},
		{"DepOnly", "", `"DepOnly":true`, "the target matches them differently"},
		{"Error", "", `"Error":{"Err":"broken"}`, "different load errors"},
		{"Error text", `"Error":{"Err":"a"}`, `"Error":{"Err":"b"}`, "different load errors"},
		{"Error position", `"Error":{"Err":"a"}`, `"Error":{"Err":"a","Pos":"x.go:1"}`, "different load errors"},
		{"Error import stack", `"Error":{"Err":"a"}`, `"Error":{"Err":"a","ImportStack":["example.com/q"]}`, "different load errors"},
		{"DepsErrors", "", `"DepsErrors":[{"Err":"broken"}]`, "different load errors"},
		{"DepsErrors element", `"DepsErrors":[{"Err":"a"}]`, `"DepsErrors":[{"Err":"b"}]`, "different load errors"},
	} {
		t.Run(c.field, func(t *testing.T) {
			first := withFields(recordY, c.both)
			_, err := decodePackages([]byte(first + recordOther + withFields(first, c.with)))
			var ce *ConflictError
			if !errors.As(err, &ce) {
				t.Fatalf("a repetition differing in %s was not refused: err = %v", c.field, err)
			}
			msg := err.Error()
			if ce.ID != "example.com/dt/cmd/m.test" || !strings.Contains(msg, `"example.com/dt/cmd/m.test"`) {
				t.Errorf("the conflict names ID %q, message %q", ce.ID, msg)
			}
			if !strings.Contains(msg, c.says) {
				t.Errorf("the diagnostic %q does not say %q", msg, c.says)
			}
			for _, local := range []string{"/r", "/qdir", "/elsewhere", "../x", "../w"} {
				if strings.Contains(msg, local) {
					t.Errorf("the diagnostic carries a directory, %s: %q", local, msg)
				}
			}
		})
	}
}

// The modules' paths are named beside a difference found first in another
// field when the paths differ, a missing module said to be none; modules of
// one path are not, however else they are recorded.
func TestAConflictNamesDifferentModulePathsWhateverDiffersFirst(t *testing.T) {
	const mod = `"Path":"example.com/dt","Main":true,"Dir":"/r","GoMod":"/r/go.mod","GoVersion":"1.24"`
	const name = `the first is package "main" and the second package "mtest"`
	for _, c := range []struct{ field, with, says string }{
		{"Name and module path", `"Name":"mtest","Module":{"Path":"example.com/dt/cmd/m.test","Version":"v1.0.0","Dir":"/qdir"}`,
			name + `, and the first belongs to module "example.com/dt" and the second to module "example.com/dt/cmd/m.test"`},
		{"Name and no module", `"Name":"mtest","Module":null`,
			name + `, and the first belongs to module "example.com/dt" and the second to no module`},
		{"Name and module version", `"Name":"mtest","Module":{` + mod + `,"Version":"v1.0.0"}`, name},
		// Module is compared before Imports, so the paths are the difference
		// itself, said once.
		{"Module path and imports", `"Imports":["os"],"Module":{"Path":"example.com/other"}`,
			`the first belongs to module "example.com/dt" and the second to module "example.com/other"`},
	} {
		t.Run(c.field, func(t *testing.T) {
			_, err := decodePackages([]byte(recordY + recordOther + withFields(recordY, c.with)))
			var ce *ConflictError
			if !errors.As(err, &ce) {
				t.Fatalf("err = %v, want a conflict", err)
			}
			if ce.Difference != c.says {
				t.Errorf("the difference reads %q, want %q", ce.Difference, c.says)
			}
			if strings.Contains(err.Error(), "/qdir") || strings.Contains(err.Error(), "/r") {
				t.Errorf("the diagnostic carries a directory: %q", err)
			}
		})
	}
}

// Decoding goes on past a conflict, and the error carries every record
// listed: both of the pair, an equivalent repetition once, and a record
// after them, so the target's own findings can be read from them.
func TestAConflictCarriesEveryRecordListed(t *testing.T) {
	conflict := strings.Replace(recordY, `"Imports":["corp.example/y"]`, `"Imports":["os"]`, 1)
	later := `{"ImportPath":"example.com/dt/cmd/m","Name":"main","Match":["./..."]}`
	_, err := decodePackages([]byte(recordY + recordOther + conflict + recordYAgain + later))
	var ce *ConflictError
	if !errors.As(err, &ce) {
		t.Fatalf("err = %v, want a conflict", err)
	}
	var got []string
	for _, p := range ce.Packages {
		got = append(got, p.ImportPath+"|"+strings.Join(p.Imports, ","))
	}
	want := []string{"example.com/dt/cmd/m.test|corp.example/y", "corp.example/y|", "example.com/dt/cmd/m.test|os",
		"example.com/dt/cmd/m|"}
	if !slices.Equal(got, want) {
		t.Errorf("the conflict carries %q, want %q", got, want)
	}
}

// The remedy the diagnostic gives holds for a directory and for a module
// path: it names import paths, not directories.
func TestAConflictsRemedyIsAnImportPath(t *testing.T) {
	msg := (&ConflictError{ID: "example.com/a/cmd/m.test", Difference: "d"}).Error()
	for _, want := range []string{`"p.test" and "p_test [p.test]"`, "import path is p.test or p_test",
		"a directory or a module of that name", "differ once either package's import path does"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the diagnostic %q does not say %q", msg, want)
		}
	}
	if strings.Contains(msg, "renaming the directory") {
		t.Errorf("the diagnostic gives renaming the directory as the remedy: %q", msg)
	}
}

// The ID is escaped as other diagnostics escape what they quote.
func TestAConflictingIDIsEscaped(t *testing.T) {
	id := "example.com/a\n[b]"
	a := `{"ImportPath":"example.com/a\n[b]","Name":"a"}`
	b := `{"ImportPath":"example.com/a\n[b]","Name":"b"}`
	_, err := decodePackages([]byte(a + b))
	if err == nil || !strings.Contains(err.Error(), `"example.com/a\n[b]"`) || strings.Contains(err.Error(), id) {
		t.Errorf("err = %v, want the ID escaped", err)
	}
}

// The stand-in go: run with fakeListEnv naming a file, the test binary prints
// that file and exits 0, as `go list` would with the stream in it.
const fakeListEnv = "DEPMAG_TEST_FAKE_LIST"

func TestMain(m *testing.M) {
	// Only as a `go list`: the variable left in the environment of a test run
	// does not replace the tests with a printed file.
	if f := os.Getenv(fakeListEnv); f != "" && len(os.Args) > 1 && os.Args[1] == "list" {
		data, err := os.ReadFile(f)
		if err != nil {
			os.Exit(3)
		}
		os.Stdout.Write(data)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// Both loads go through the one check: a conflicting stream from either is
// refused, and an equivalent repetition is accepted from either.
func TestBothLoadsRefuseAConflict(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	conflict := strings.Replace(recordY, `"Imports":["corp.example/y"]`, `"Imports":["os"]`, 1)
	for _, c := range []struct {
		stream string
		refuse bool
	}{{recordY + recordOther + conflict, true}, {recordY + recordOther + recordYAgain, false}} {
		stream := filepath.Join(t.TempDir(), "stream.json")
		if err := os.WriteFile(stream, []byte(c.stream), 0o644); err != nil {
			t.Fatal(err)
		}
		r := NewRunner(t.TempDir(), false).With(fakeListEnv + "=" + stream)
		r.Bin = exe
		for name, load := range map[string]func(...string) ([]RawPackage, error){
			"ListDeps": r.ListDeps, "ListDepsTest": r.ListDepsTest,
		} {
			pkgs, err := load("./...")
			var ce *ConflictError
			if got := errors.As(err, &ce); got != c.refuse {
				t.Errorf("%s: refused = %v (err %v), want %v", name, got, err, c.refuse)
			}
			if !c.refuse && (len(pkgs) != 2 || pkgs[0].ImportPath != "example.com/dt/cmd/m.test" ||
				pkgs[1].ImportPath != "corp.example/y") {
				t.Errorf("%s: records %+v, want m.test and y once each", name, pkgs)
			}
		}
	}
}
