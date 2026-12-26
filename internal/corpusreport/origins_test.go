package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/report"
)

// TestTheOriginsChangeNothingRead is ADR-0016's F15 for this reader: it reads
// the same in a document with the origins of §4.8 and without them.
func TestTheOriginsChangeNothingRead(t *testing.T) {
	with, without := withAndWithoutOrigins(t, overlaidDocument(t))
	want, err := parseDoc(without)
	if err != nil {
		t.Fatal(err)
	}
	got, err := parseDoc(with)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("with the origins: %+v, %v\nwithout: %+v", got, err, want)
	}
	if got := want.RetainingViaLocal(); !reflect.DeepEqual(got, []string{"corp.example/aaa"}) {
		t.Errorf("roots retaining outside the others: %v", got)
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

// withAndWithoutOrigins is a document encoded again, and the same without the two
// lists ADR-0016 added, which it must hold. Both are encoded alike, so that a
// reader that keeps a value's bytes sees no other difference.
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
