package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestSurfaceDocumentRejectsCaseVariantKeys (code review NIT 7 and fixture
// review F4 at 99feb48): a surface document's key that is another spelling
// of a field the report reads is refused, whether it stands beside the
// canonical key or alone; encoding/json would otherwise fill the field from
// it. Through the normal document reader, the command, it is a controlled
// refusal, exit 2, naming the condition. The canonical document is the
// valid control. Nested keys are held alike (fixture review 6 at 2b52978):
// a key of the surface object, of the configuration object, of a root in
// the surface's array and of a module, each beside its canonical key.
func TestSurfaceDocumentRejectsCaseVariantKeys(t *testing.T) {
	if code, stderr, _ := runCommand(t, newFixture()); code != 0 {
		t.Fatalf("the canonical control exits %d:\n%s", code, stderr)
	}
	e64 := strings.Repeat("e", 64)
	for _, c := range []struct{ name, member, from, to, at string }{
		{"a case variant after the canonical key", "attempts/delta-05/001/stdout", `"ownership_complete": true`, `"ownership_complete": true,"Ownership_Complete": false`, "$:"},
		{"a case variant before the canonical key", "attempts/delta-05/001/stdout", `"ownership_complete": true`, `"Ownership_complete": false,"ownership_complete": true`, "$:"},
		{"a case variant alone", "attempts/delta-05/001/stdout", `"ownership_complete": true`, `"OWNERSHIP_COMPLETE": true`, "$:"},
		{"a case variant of a count", "attempts/beta-02/001/stdout", `"ownerless_external_packages": 0`, `"ownerless_external_packages": 0,"OWNERLESS_EXTERNAL_PACKAGES": 3`, "$:"},
		{"a nested count in the surface", "attempts/delta-05/001/stdout", `"external_modules": 2`, `"external_modules": 2,"External_Modules": 5`, `$.surface: key "External_Modules"`},
		{"a nested digest in the configuration", "attempts/alpha-01/001/stdout", `"digest": "` + fxDigest + `"`, `"digest": "` + fxDigest + `","Digest": "` + e64 + `"`, `$.config: key "Digest"`},
		{"a key of a root in the surface's array", "attempts/alpha-01/001/stdout", `"reachable_packages": [`, `"Reachable_Packages": [],"reachable_packages": [`, `$.surface.roots[0]: key "Reachable_Packages"`},
		{"a key of a module", "attempts/alpha-01/001/stdout", `"decided_by": "assertion"`, `"decided_by": "assertion","Decided_By": "target"`, `$.modules[0]: key "Decided_By"`},
	} {
		f := newFixture()
		b := f.files[c.member]
		if !bytes.Contains(b, []byte(c.from)) {
			t.Fatalf("%s: the fixture document has no %s", c.name, c.from)
		}
		f.files[c.member] = bytes.Replace(b, []byte(c.from), []byte(c.to), 1)
		if _, err := parseDoc(f.files[c.member]); err == nil || !strings.Contains(err.Error(), "document/key-spelling") || !strings.Contains(err.Error(), c.at) {
			t.Errorf("%s: parseDoc gives %v, want the refusal at %s", c.name, err, c.at)
		}
		code, stderr, out := runCommand(t, f)
		if code != 2 || !strings.Contains(stderr, "document/key-spelling") || strings.Contains(stderr, "panic") {
			t.Errorf("%s: exit %d:\n%s", c.name, code, stderr)
		}
		if _, err := readBase(out); err == nil {
			t.Errorf("%s: the refused run wrote tables", c.name)
		}
	}
	// An unknown key in another spelling of no field the report reads is
	// left alone, at the top level or nested: documents carry fields the
	// report does not read.
	for _, c := range []struct{ from, to string }{
		{`"ownership_complete": true`, `"ownership_complete": true,"Unread_Field": 1`},
		{`"external_modules": 2`, `"external_modules": 2,"Unread_Nested": 1`},
	} {
		f := newFixture()
		f.files["attempts/delta-05/001/stdout"] = bytes.Replace(f.files["attempts/delta-05/001/stdout"], []byte(c.from), []byte(c.to), 1)
		if code, stderr, _ := runCommand(t, f); code != 0 {
			t.Errorf("an unread unknown key, %s: exit %d:\n%s", c.to, code, stderr)
		}
	}
}
