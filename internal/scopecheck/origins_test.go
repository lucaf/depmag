package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/report"
)

// TestAnOriginThatIsNotLocalIsUnscored is ADR-0016's F15: as §14.6's aggregate,
// a document that retains surface through no other root leaves the comparison
// unscored whatever the origin is, and the checker reads the same
// in it with the origins and without them.
func TestAnOriginThatIsNotLocalIsUnscored(t *testing.T) {
	now, before := withAndWithoutOrigins(t, overlaidDocument(t))
	var said []string
	for _, blob := range [][]byte{now, before} {
		doc := writeFile(t, string(blob))
		code, out, errs := check(t, doc, doc)
		if code != exitUnscored || !strings.Contains(out, "retaining_via_local\ttarget=1\taggregate=1\n") ||
			!strings.HasSuffix(out, "verdict\tunscored\n") {
			t.Fatalf("exit %d, stdout:\n%s\nstderr:\n%s", code, out, errs)
		}
		said = append(said, out)
	}
	if said[0] != said[1] {
		t.Errorf("with the origins the checker says\n%s\nwithout\n%s", said[0], said[1])
	}

	doc := writeFile(t, string(now))
	emptied := mutate(t, string(now), func(doc map[string]any) {
		for _, r := range rows(t, doc) {
			r["retained_via_local"] = []any{}
		}
	})
	if code, out, _ := check(t, doc, emptied); code != exitUnchanged {
		t.Errorf("with the aggregate's retained_via_local emptied: exit %d, stdout:\n%s", code, out)
	}
}

// overlaidDocument is ADR-0016's F2 document: `surface --tests=include ./app`
// in ../collect/testdata/testmodes, with an overlay that makes the standard
// library's testing import corp.example/aaa. That root retains its package
// through no other root, and no `local` module is in the target.
func overlaidDocument(t *testing.T) []byte {
	t.Helper()
	goroot, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	added, overlay := filepath.Join(dir, "zq.go"), filepath.Join(dir, "ov.json")
	replace, err := json.Marshal(map[string]map[string]string{"Replace": {
		filepath.Join(strings.TrimSpace(string(goroot)), "src", "testing", "zq.go"): added}})
	if err != nil {
		t.Fatal(err)
	}
	for path, body := range map[string]string{added: "package testing\n\nimport _ \"corp.example/aaa\"\n", overlay: string(replace)} {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for k, v := range map[string]string{"GOENV": "off", "GOWORK": "off", "GOFLAGS": "-overlay=" + overlay} {
		t.Setenv(k, v)
	}
	root, err := filepath.Abs("../collect/testdata/testmodes")
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: root, Patterns: []string{"./app"}, Flags: buildctx.Flags{Tests: "include"}})
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := report.SurfaceJSON(&b, report.Producer{}, res); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// withAndWithoutOrigins is a document encoded again, and the same without
// the two lists ADR-0016 added, which it must hold. Both are encoded alike,
// so that a reader that keeps a value's bytes sees no other difference.
func withAndWithoutOrigins(t *testing.T, blob []byte) (with, without []byte) {
	t.Helper()
	var doc map[string]any
	if err := json.Unmarshal(blob, &doc); err != nil {
		t.Fatal(err)
	}
	encode := func() []byte {
		out, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	with = encode()
	named := 0
	for _, r := range doc["surface"].(map[string]any)["roots"].([]any) {
		row := r.(map[string]any)
		named += len(row["retained_origins"].([]any))
		delete(row, "retained_origins")
	}
	if _, ok := doc["ownerless_origins"]; !ok || named != 1 {
		t.Fatalf("the document has %d retained origins, want testing alone, and ownerless_origins %v", named, ok)
	}
	delete(doc, "ownerless_origins")
	return with, encode()
}
