package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
)

// §9.4's rendering of target_locations on a constructed Result: each label's
// relative paths under that label only, in target_locations' order; a missing
// relative path is the line `at no path relative to the analysis root` on the
// screen and `null` in the document. A missing path is reachable end to end
// only on another volume (Windows), and a screen with two labels is not one
// ADR-0011's fixture puts on the screen, so both are pinned here.
func TestTargetLocationsRenderUnderTheirOwnLabel(t *testing.T) {
	a, b := "./../a", "./../b"
	r := &collect.Result{
		Target: []string{"./cmd/app", "module:m:x", "module:m:y"},
		TargetLocations: []collect.TargetLocation{
			{Target: "module:m:x", RelativePath: nil},
			{Target: "module:m:x", RelativePath: &a},
			{Target: "module:m:y", RelativePath: &b},
		},
	}
	var w bytes.Buffer
	scope(&w, r)
	want := "Target\n  ./cmd/app\n  module:m:x\n    at no path relative to the analysis root\n    at ./../a\n" +
		"  module:m:y\n    at ./../b\n\nBuild context\n"
	if !strings.HasPrefix(w.String(), want) {
		t.Errorf("the screen opens\n%s\nwant\n%s", w.String(), want)
	}

	got, err := json.Marshal(targetLocationDocs(r.TargetLocations))
	if err != nil {
		t.Fatal(err)
	}
	const doc = `[{"target":"module:m:x","relative_path":null},{"target":"module:m:x","relative_path":"./../a"},` +
		`{"target":"module:m:y","relative_path":"./../b"}]`
	if string(got) != doc {
		t.Errorf("target_locations %s, want %s", got, doc)
	}
	if got, _ := json.Marshal(targetLocationDocs(nil)); string(got) != "[]" {
		t.Errorf("no location gives %s, want []", got)
	}
}
