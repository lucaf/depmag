package gotool

import (
	"errors"
	"os"
	"path/filepath"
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
	if len(pkgs) != 3 || pkgs[0].ImportPath != "example.com/a" || pkgs[1].ForTest != "example.com/a" ||
		pkgs[2].Name != "a_test" {
		t.Errorf("records = %+v, want the three as listed", pkgs)
	}
}

// Each decoded field, changed alone in the repetition, makes it a conflict:
// a comparison that left one out would keep a record that differs there. The
// diagnostic names the difference and carries no directory.
func TestARepetitionDifferingInAnyDecodedFieldIsAConflict(t *testing.T) {
	for _, c := range []struct{ field, with, says string }{
		{"Imports", `"Imports":["corp.example/z"]`, `the first imports "corp.example/y" and the second does not`},
		{"Imports added", `"Imports":["corp.example/y","os"]`, `the second imports "os" and the first does not`},
		{"Imports order", `"Imports":["corp.example/y","corp.example/y"]`, "they list their imports differently"},
		{"Name", `"Name":"libtest"`, `the first is package "main" and the second package "libtest"`},
		{"ForTest", `"ForTest":"example.com/dt/cmd/m"`, `the second is built for the test of "example.com/dt/cmd/m" and the first is not`},
		{"Standard", `"Standard":true`, "only one of them is in the standard library"},
		{"Module", `"Module":{"Path":"example.com/other","Main":true,"Dir":"/r","GoMod":"/r/go.mod","GoVersion":"1.24"}`, "different modules"},
		{"Module version", `"Module":{"Path":"example.com/dt","Main":true,"Dir":"/r","GoMod":"/r/go.mod","GoVersion":"1.25"}`, "different modules"},
		{"Module replace", `"Module":{"Path":"example.com/dt","Main":true,"Dir":"/r","GoMod":"/r/go.mod","GoVersion":"1.24","Replace":{"Path":"../x"}}`, "different modules"},
		{"ImportMap", `"ImportMap":{"corp.example/y":"corp.example/y [example.com/dt/cmd/m.test]"}`, "resolve their imports differently"},
		{"Dir", `"Dir":"/r/cmd/m"`, "their source directories differ"},
		{"Root", `"Root":"/elsewhere"`, "their source directories differ"},
		{"Match", `"Match":["./cmd/..."]`, "the target matches them differently"},
		{"DepOnly", `"DepOnly":true`, "the target matches them differently"},
		{"Error", `"Error":{"Err":"broken"}`, "different load errors"},
		{"DepsErrors", `"DepsErrors":[{"Err":"broken"}]`, "different load errors"},
	} {
		t.Run(c.field, func(t *testing.T) {
			changed := strings.TrimSuffix(recordY, "}") + "," + c.with + "}"
			// A later key replaces an earlier one when decoded, which is how
			// the field is changed in place.
			_, err := decodePackages([]byte(recordY + recordOther + changed))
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
			if strings.Contains(msg, "/r") || strings.Contains(msg, "/elsewhere") {
				t.Errorf("the diagnostic carries a directory: %q", msg)
			}
		})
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
	if f := os.Getenv(fakeListEnv); f != "" {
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
			if !c.refuse && len(pkgs) != 2 {
				t.Errorf("%s: %d records, want 2", name, len(pkgs))
			}
		}
	}
}
