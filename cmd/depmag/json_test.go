package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

// §8.4: `--json` writes one document, and only when the command exits 0. A
// successful `surface --json` writes exactly one JSON value carrying the
// `surface` payload and nothing on stderr; a run that exits 2 writes nothing
// on stdout.
func TestSurfaceJSONWritesOneDocumentOnlyOnSuccess(t *testing.T) {
	t.Chdir(fixtureDir(t, "twotargets"))

	var out, errb bytes.Buffer
	if got := run([]string{"surface", "--json", "./cmd/alpha"}, &out, &errb); got != exitOK {
		t.Fatalf("exit %d, want %d:\n%s", got, exitOK, errb.String())
	}
	if errb.Len() != 0 {
		t.Errorf("a successful run wrote to stderr:\n%s", errb.String())
	}
	dec := json.NewDecoder(&out)
	var doc map[string]json.RawMessage
	if err := dec.Decode(&doc); err != nil {
		t.Fatalf("stdout is not a JSON document: %v", err)
	}
	if dec.More() {
		t.Error("stdout holds more than one JSON value")
	}
	for _, key := range []string{"schema_version", "target", "effective_context", "surface"} {
		if _, ok := doc[key]; !ok {
			t.Errorf("the document has no %q", key)
		}
	}
	for _, key := range []string{"impact", "who", "packages", "context", "counts", "diagnostics"} {
		if _, ok := doc[key]; ok {
			t.Errorf("the document carries %q at the top level", key)
		}
	}

	out.Reset()
	errb.Reset()
	if got := run([]string{"surface", "--json", "./cmd/nosuch"}, &out, &errb); got != exitError {
		t.Fatalf("exit %d, want %d", got, exitError)
	}
	if out.Len() != 0 {
		t.Errorf("a run that exits 2 wrote a document:\n%s", out.String())
	}
}
