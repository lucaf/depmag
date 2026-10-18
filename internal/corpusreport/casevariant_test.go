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
// valid control.
func TestSurfaceDocumentRejectsCaseVariantKeys(t *testing.T) {
	if code, stderr, _ := runCommand(t, newFixture()); code != 0 {
		t.Fatalf("the canonical control exits %d:\n%s", code, stderr)
	}
	for _, c := range []struct{ name, member, from, to string }{
		{"a case variant after the canonical key", "attempts/delta-05/001/stdout", `"ownership_complete": true`, `"ownership_complete": true,"Ownership_Complete": false`},
		{"a case variant before the canonical key", "attempts/delta-05/001/stdout", `"ownership_complete": true`, `"Ownership_complete": false,"ownership_complete": true`},
		{"a case variant alone", "attempts/delta-05/001/stdout", `"ownership_complete": true`, `"OWNERSHIP_COMPLETE": true`},
		{"a case variant of a count", "attempts/beta-02/001/stdout", `"ownerless_external_packages": 0`, `"ownerless_external_packages": 0,"OWNERLESS_EXTERNAL_PACKAGES": 3`},
	} {
		f := newFixture()
		b := f.files[c.member]
		if !bytes.Contains(b, []byte(c.from)) {
			t.Fatalf("%s: the fixture document has no %s", c.name, c.from)
		}
		f.files[c.member] = bytes.Replace(b, []byte(c.from), []byte(c.to), 1)
		if _, err := parseDoc(f.files[c.member]); err == nil || !strings.Contains(err.Error(), "document/key-spelling") {
			t.Errorf("%s: parseDoc gives %v", c.name, err)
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
	// left alone: documents carry fields the report does not read.
	f := newFixture()
	f.files["attempts/delta-05/001/stdout"] = bytes.Replace(f.files["attempts/delta-05/001/stdout"], []byte(`"ownership_complete": true`), []byte(`"ownership_complete": true,"Unread_Field": 1`), 1)
	if code, stderr, _ := runCommand(t, f); code != 0 {
		t.Errorf("an unread unknown key: exit %d:\n%s", code, stderr)
	}
}
