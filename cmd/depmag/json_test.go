package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

// §8.4: `--json` writes one document, and only when the command exits 0. A
// successful run of any command writes exactly one JSON value carrying that
// command's payload and nothing on stderr; a run that exits 2 writes nothing
// on stdout - a target that does not load, an `impact` subject that is not a
// direct root, a `who` subject that is not reachable.
func TestJSONWritesOneDocumentOnlyOnSuccess(t *testing.T) {
	inheritNoGoflags(t)
	t.Chdir(fixtureDir(t, "partialmodule"))

	payloads := []string{"surface", "impact", "who"}
	for _, c := range []struct {
		args    []string
		payload string
	}{
		{[]string{"surface", "--json", "./cmd/app"}, "surface"},
		{[]string{"impact", "--json", "./cmd/app", "corp.example/a"}, "impact"},
		{[]string{"who", "--json", "./cmd/app", "corp.example/y"}, "who"},
		{[]string{"who", "--json", "--package", "./cmd/app", "corp.example/y/p1"}, "who"},
		{[]string{"who", "--json", "./cmd/app", "example.com/pm/cmd/app"}, "who"},
	} {
		var out, errb bytes.Buffer
		if got := run(c.args, &out, &errb); got != exitOK {
			t.Fatalf("%v: exit %d, want %d:\n%s", c.args, got, exitOK, errb.String())
		}
		if errb.Len() != 0 {
			t.Errorf("%v: a successful run wrote to stderr:\n%s", c.args, errb.String())
		}
		dec := json.NewDecoder(&out)
		var doc map[string]json.RawMessage
		if err := dec.Decode(&doc); err != nil {
			t.Fatalf("%v: stdout is not a JSON document: %v", c.args, err)
		}
		if dec.More() {
			t.Errorf("%v: stdout holds more than one JSON value", c.args)
		}
		for _, key := range []string{"schema_version", "target", "effective_context", c.payload} {
			if _, ok := doc[key]; !ok {
				t.Errorf("%v: the document has no %q", c.args, key)
			}
		}
		for _, key := range append([]string{"packages", "context", "counts", "diagnostics"}, payloads...) {
			if _, ok := doc[key]; ok && key != c.payload {
				t.Errorf("%v: the document carries %q at the top level", c.args, key)
			}
		}
	}

	for _, args := range [][]string{
		{"surface", "--json", "./cmd/nosuch"},
		{"impact", "--json", "./cmd/app", "corp.example/y"},
		{"impact", "--json", "./cmd/app", "corp.example/nosuch"},
		{"who", "--json", "./cmd/app", "corp.example/nosuch"},
		{"who", "--json", "--module", "./cmd/app", "corp.example/y/p1"},
	} {
		var out, errb bytes.Buffer
		if got := run(args, &out, &errb); got != exitError {
			t.Fatalf("%v: exit %d, want %d", args, got, exitError)
		}
		if out.Len() != 0 {
			t.Errorf("%v: a run that exits 2 wrote a document:\n%s", args, out.String())
		}
		if errb.Len() == 0 {
			t.Errorf("%v: a run that exits 2 said nothing on stderr", args)
		}
	}
}
