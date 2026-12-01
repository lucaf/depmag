package report

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
)

// DEFECTS.md D67: the refusal under --tests=only names each differing field
// of buildctx.Context by its `doc` tag, as the document names it in
// effective_context (the owner's ruling of 2026-12-01). The collect package
// cannot import this one, so the names are held to the document here: each
// field, changed alone, changes exactly the effective_context key its tag
// names, and every key is some field's tag.
func TestContextDocTagsAreTheDocumentsKeys(t *testing.T) {
	base := buildctx.Context{GOOS: "darwin", GOARCH: "arm64", Tags: []string{"a"}, Mode: buildctx.ModeReadonly,
		Workspace: []string{"example.com/w"}, Tests: "only",
		ModFile:    &buildctx.FileRef{RelPath: "alt.mod", Digest: "d"},
		Overlay:    &buildctx.FileRef{RelPath: "ov.json", Digest: "d"},
		DeclaredGo: "1.24", DeclaredToolchain: "go1.24.2", EffectiveToolchain: "go1.27.1"}
	keys := func(c buildctx.Context) map[string]json.RawMessage {
		b, err := json.Marshal(newContextDoc(c))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]json.RawMessage
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	before := keys(base)

	var tags []string
	v := reflect.ValueOf(base)
	for i := range v.NumField() {
		field := v.Type().Field(i)
		tag := field.Tag.Get("doc")
		tags = append(tags, tag)
		changed := base
		switch x := reflect.ValueOf(&changed).Elem().Field(i).Addr().Interface().(type) {
		case *string:
			*x += "x"
		case *buildctx.ModuleMode:
			*x += "x"
		case *bool:
			*x = !*x
		case *[]string:
			*x = append(slices.Clone(*x), "x")
		case **buildctx.FileRef:
			*x = &buildctx.FileRef{RelPath: "other", Digest: "e"}
		default:
			t.Fatalf("field %s has type %s, which this test does not change", field.Name, field.Type)
		}
		after := keys(changed)
		var differ []string
		for k := range before {
			if !bytes.Equal(before[k], after[k]) {
				differ = append(differ, k)
			}
		}
		if len(differ) != 1 || differ[0] != tag {
			t.Errorf("%s (doc tag %q) changed alone changes effective_context keys %v, want [%s]",
				field.Name, tag, differ, tag)
		}
	}
	var docKeys []string
	for k := range before {
		docKeys = append(docKeys, k)
	}
	slices.Sort(tags)
	slices.Sort(docKeys)
	if !slices.Equal(tags, docKeys) {
		t.Errorf("doc tags %v, effective_context keys %v: want the same set", tags, docKeys)
	}
}
