package report

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// toolTagLines are the two lines §8.3 has every screen show after its tags, or
// after the build context's first line.
func toolTagLines(tags []string, fips string) string {
	shown := "none"
	if len(tags) > 0 {
		shown = strings.Join(tags, ", ")
	}
	return "\n  tool tags: " + shown + "\n  GOFIPS140: " + fips + "\n"
}

// ADR-0018: every screen and every document carries the tool tags and
// GOFIPS140 of its result, each once, over the render matrix that
// TestTheToolchainVersionIsRecordedInEveryResultInBothFormats reads.
func TestToolTagsAndGOFIPS140AreInEveryResultInBothFormats(t *testing.T) {
	for _, s := range screens(t) {
		c := s.res.Context
		if len(c.ToolTags) == 0 || c.GOFIPS140 == "" {
			t.Errorf("%s: the result has tool tags %q and GOFIPS140 %q", s.name, c.ToolTags, c.GOFIPS140)
		}
		if strings.Count(s.out, toolTagLines(c.ToolTags, c.GOFIPS140)) != 1 ||
			strings.Count(s.out, "tool tags: ") != 1 || strings.Count(s.out, "GOFIPS140: ") != 1 {
			t.Errorf("%s: the screen does not show tool tags %q and GOFIPS140 %q once:\n%s", s.name, c.ToolTags, c.GOFIPS140, s.out)
		}
	}
	check := func(d document) {
		t.Helper()
		tags, fips := recordedToolTags(t, d.name, d.blob)
		if c := d.res.Context; !slices.Equal(tags, c.ToolTags) || fips != c.GOFIPS140 {
			t.Errorf("%s: tool_tags %q and gofips140 %q, want %q and %q", d.name, tags, fips, c.ToolTags, c.GOFIPS140)
		}
	}
	for _, d := range documents(t) {
		check(d)
	}
	for _, d := range impactDocuments(t) {
		check(document{d.name, d.blob, d.res})
	}
	for _, d := range whoDocuments(t) {
		check(document{d.name, d.blob, d.res})
	}
}

// recordedToolTags reads the two fields of a document, which must hold them
// directly after `tags` and in this order, and tool_tags as a list.
func recordedToolTags(t *testing.T, name string, blob []byte) ([]string, string) {
	t.Helper()
	var doc struct {
		Context struct {
			ToolTags *[]string `json:"tool_tags"`
			FIPS     *string   `json:"gofips140"`
		} `json:"effective_context"`
	}
	if err := json.Unmarshal(blob, &doc); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	if doc.Context.ToolTags == nil || doc.Context.FIPS == nil {
		t.Fatalf("%s: tool_tags or gofips140 is absent or null:\n%s", name, blob)
	}
	var order []string
	for line := range strings.Lines(string(blob)) {
		if key, _, ok := strings.Cut(line, `": `); ok && strings.HasPrefix(key, `    "`) {
			order = append(order, strings.TrimPrefix(key, `    "`))
		}
	}
	if i := slices.Index(order, "tags"); i < 0 || !slices.Equal(order[i:min(i+4, len(order))], []string{"tags", "tool_tags", "gofips140", "module_mode"}) {
		t.Errorf("%s: effective_context's fields are in the order %q", name, order)
	}
	return *doc.Context.ToolTags, *doc.Context.FIPS
}

// A build with no tool tag has `[]` and `tool tags: none`, whether the
// context holds a nil list or an empty one, and the nearest other case, one
// tag, has that tag. Each of the three commands, in both formats, without and
// with the user's own tags, which the two lines follow.
func TestABuildWithNoToolTagsSaysSo(t *testing.T) {
	const module = "corp.example/a"
	collected := collectTarget(t, "edgeremoval", []string{"./cmd/app"})
	for _, tc := range []struct {
		name string
		tags []string
		json string
	}{
		{"nil", nil, `"tool_tags": [],`},
		{"empty", []string{}, `"tool_tags": [],`},
		{"one", []string{"amd64.v1"}, "\"tool_tags\": [\n      \"amd64.v1\"\n    ],"},
	} {
		for _, user := range [][]string{nil, {"x", "y"}} {
			r := *collected
			r.Context.ToolTags, r.Context.GOFIPS140, r.Context.Tags = tc.tags, "v1.0.0", user
			first := ", tests=" + r.Context.Tests + "\n"
			if user != nil {
				first += "  tags: [x y]\n"
			}
			var screens, blobs [3]bytes.Buffer
			for i, err := range []error{
				Surface(&screens[0], renderProducer, &r), Impact(&screens[1], renderProducer, &r, module),
				Who(&screens[2], renderProducer, &r, module, model.SubjectModule),
				SurfaceJSON(&blobs[0], renderProducer, &r), ImpactJSON(&blobs[1], renderProducer, &r, module),
				WhoJSON(&blobs[2], renderProducer, &r, module, model.SubjectModule),
			} {
				if err != nil {
					t.Fatalf("%s, rendering %d: %v", tc.name, i, err)
				}
			}
			for i := range screens {
				if want := strings.TrimSuffix(first, "\n") + toolTagLines(tc.tags, "v1.0.0"); !strings.Contains(screens[i].String(), want) {
					t.Errorf("%s, tags %q: the screen does not hold %q:\n%s", tc.name, user, want, screens[i].String())
				}
				if tags, fips := recordedToolTags(t, tc.name, blobs[i].Bytes()); !slices.Equal(tags, tc.tags) || fips != "v1.0.0" ||
					!strings.Contains(blobs[i].String(), tc.json) {
					t.Errorf("%s, tags %q: tool_tags %q and gofips140 %q, want %s and v1.0.0", tc.name, user, tags, fips, tc.json)
				}
			}
		}
	}
}
