package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The field names the report reads are verified before it parses anything
// with them: the runner's from the json tags of the code that wrote the
// archive, the document's from §8 of the specification. Reused from
// candidate/corpus-report at e6793a69.

// runnerTags reads the json tag names of every struct type declared in the
// runner's non-test sources, in field order.
func runnerTags(t *testing.T) map[string][]string {
	t.Helper()
	fset := token.NewFileSet()
	files, err := filepath.Glob(filepath.Join("..", "corpusownership", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no runner sources: %v", err)
	}
	out := map[string][]string{}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			if st, ok := ts.Type.(*ast.StructType); ok {
				out[ts.Name.Name] = structTags(st)
			}
			return true
		})
	}
	return out
}

func structTags(st *ast.StructType) []string {
	var tags []string
	for _, f := range st.Fields.List {
		if f.Tag == nil {
			continue
		}
		v, _ := strconv.Unquote(f.Tag.Value)
		name := strings.Split(reflect.StructTag(v).Get("json"), ",")[0]
		if name != "" && name != "-" {
			tags = append(tags, name)
		}
	}
	return tags
}

func ownTags(v any) []string {
	var tags []string
	ty := reflect.TypeOf(v)
	for i := 0; i < ty.NumField(); i++ {
		name := strings.Split(ty.Field(i).Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			tags = append(tags, name)
		}
	}
	return tags
}

// TestRunnerFieldNamesMatchTheRunner holds each record type decoded here to
// the runner type that wrote it, name for name and in order.
func TestRunnerFieldNamesMatchTheRunner(t *testing.T) {
	runner := runnerTags(t)
	for name, own := range map[string]any{
		"Attempt": Attempt{}, "ToolIdentity": ToolIdentity{}, "CheckoutState": CheckoutState{}, "CopyIntegrity": CopyIntegrity{},
		"DiscoveredConfig": DiscoveredConfig{}, "Admission": Admission{}, "Observation": Observation{}, "Finding": Finding{},
		"Exclusion": Exclusion{}, "ConfigID": ConfigID{}, "AggregateStatus": AggregateStatus{}, "Comparison": Comparison{},
		"Rule": Rule{}, "ConfigSource": ConfigSource{}, "DocModule": DocModule{}, "Manifest": Manifest{},
		"Repository": Repository{}, "Target": Target{},
	} {
		want, ok := runner[name]
		if !ok {
			t.Errorf("the runner declares no type %s", name)
			continue
		}
		if got := ownTags(own); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: decoded as %v; the runner writes %v", name, got, want)
		}
	}
	for file, keys := range map[string][]string{
		"session.go": {"stage", "args", "started_utc", "manifest_sha256", "manifest_source", "runner_sha256", "runner_build", "ended_utc", "summary"},
		"compare.go": {"argv", "started_utc", "ended_utc", "target_attempt", "aggregate_attempt", "scopecheck", "outcome", "written_utc"},
	} {
		b, err := os.ReadFile(filepath.Join("..", "corpusownership", file))
		if err != nil {
			t.Fatal(err)
		}
		for _, k := range keys {
			if !strings.Contains(string(b), strconv.Quote(k)) {
				t.Errorf("%s writes no key %q", file, k)
			}
		}
	}
	for _, c := range []struct {
		own   any
		names []string
	}{
		{SessionStart{}, []string{"stage", "args", "started_utc", "manifest_sha256", "manifest_source", "runner_sha256", "runner_build"}},
		{CheckerRun{}, []string{"argv", "started_utc", "ended_utc", "target_attempt", "aggregate_attempt", "scopecheck", "outcome", "written_utc"}},
	} {
		if got := ownTags(c.own); !reflect.DeepEqual(got, c.names) {
			t.Errorf("%T: %v, want %v", c.own, got, c.names)
		}
	}
	for own, theirs := range map[string]any{"ConfigRecord": ConfigRecord{}, "Evidence": ConfigEvidence{}} {
		if got, want := ownTags(theirs), runner[own]; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: decoded as %v; the runner writes %v", own, got, want)
		}
	}
	// The runner's three purposes are the ones accounted here.
	b, err := os.ReadFile(filepath.Join("..", "corpusownership", "store.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "// initial | rerun | configured") {
		t.Error("the runner's store.go no longer declares the three purposes this report accounts")
	}
	runnerPurposes := strings.Fields(strings.ReplaceAll("initial | rerun | configured", "|", " "))
	if len(purposes) != len(runnerPurposes) {
		t.Errorf("%d purposes accounted, the runner declares %d", len(purposes), len(runnerPurposes))
	}
	for _, p := range runnerPurposes {
		if !purposes[p] {
			t.Errorf("the runner's purpose %q is not accounted", p)
		}
	}
}

// TestDocumentFieldNamesAreTheSpecifications holds every document field the
// report reads to §8's own names.
func TestDocumentFieldNamesAreTheSpecifications(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "spec", "depmag_spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	spec := string(b)
	start := strings.Index(spec, "\n## 8. Data model")
	end := strings.Index(spec, "\n## 9.")
	if start < 0 || end < start {
		t.Fatal("§8 is not where the test looks for it")
	}
	sec8 := spec[start:end]
	for _, name := range []string{
		"schema_version", "target", "effective_context", "config.declared_rules", "classification.applied_rules",
		"findings.unmatched_rules", "first_party_modules", "module.decided_by", "module.rules", "ownership_complete",
		"unresolved_local_boundaries", "ownerless_external_packages", "external_modules", "packages", "roots", "root",
		"reachable_packages", "retained_by_root", "retained_via_local", "digest",
	} {
		if !regexp.MustCompile("`" + regexp.QuoteMeta(name) + "`|" + regexp.QuoteMeta(name) + " ").MatchString(sec8) {
			t.Errorf("§8 does not name %s", name)
		}
	}
	if !strings.Contains(spec, "\nsources        every origin the selected file was reached by") {
		t.Error("§4.6 does not name sources")
	}
	for _, n := range []string{"schema_version", "target", "effective_context", "config", "classification", "findings",
		"first_party_modules", "modules", "ownership_complete", "unresolved_local_boundaries", "ownerless_external_packages", "surface"} {
		if !strings.Contains(strings.Join(ownTags(rawDoc{}), " "), n) {
			t.Errorf("the decoder does not read %s", n)
		}
	}
}
