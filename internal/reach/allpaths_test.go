package reach_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/reach"
	"github.com/lucaf/depmag/internal/report"
)

// These are ADR-0008 AC1's runtime checks of the selected strategy. Each graph
// is collected from its fixture and answered by report.WhoJSONWith and
// report.WhoWith, the calls `depmag who` makes, so the work observed is the
// production path's and not an enumerator called alone. The observation is
// reach.Observe's, a hook inside the walk that records what it does, not
// anything the result reports.
//
// The expected sets are hand-derived: deadf0's, the diamond's and
// variantorder's reverse-adjacency facts as AC1 gives them, the paths as AC1,
// AC3 and AC5 give them, and the rest of each set from the same structures
// (the fixture's comment draws each graph). Node IDs are written in full, a
// test variant with its bracketed suffix.

const voTest = " [example.com/vo/a/t.test]"

type allPathsGraph struct {
	name, dir string
	patterns  []string
	tests     string
	subject   string
	kind      string

	// processed is every node whose reverse adjacency the backward walk
	// processes, each exactly once: the co-reachable set B, subject nodes
	// included under this implementation's convention.
	processed []model.PackageID
	// subjects are the subject nodes, so B's non-subject membership is
	// processed less these.
	subjects []model.PackageID
	// nonSubject is B's non-subject membership as AC1 states it, where it
	// does.
	nonSubject []model.PackageID
	// reads is, per owner, how many times enumeration reads each node's
	// imports. An owner absent from it reads none.
	reads map[model.ModuleID]map[model.PackageID]int
	// paths is each owner's listed paths, in order.
	paths map[string][][]string
}

var allPathsGraphs = []allPathsGraph{
	{
		name: "deadf0", dir: "deadf0", patterns: []string{"./cmd/app"},
		subject: "corp.example/y", kind: model.SubjectModule,
		processed:  []model.PackageID{"corp.example/r", "corp.example/s", "corp.example/y"},
		subjects:   []model.PackageID{"corp.example/y"},
		nonSubject: []model.PackageID{"corp.example/r", "corp.example/s"},
		reads: map[model.ModuleID]map[model.PackageID]int{
			"corp.example/r": {"corp.example/r": 1},
			"corp.example/s": {"corp.example/s": 1},
		},
		paths: map[string][][]string{
			"corp.example/r": {{"corp.example/r", "corp.example/y"}},
			"corp.example/s": {{"corp.example/s", "corp.example/y"}},
		},
	},
	{
		name: "diamond", dir: "diamond", patterns: []string{"./cmd/app"},
		subject: "corp.example/y", kind: model.SubjectModule,
		processed: []model.PackageID{"corp.example/a", "corp.example/a/b", "corp.example/a/c",
			"corp.example/a/d", "corp.example/y"},
		subjects:   []model.PackageID{"corp.example/y"},
		nonSubject: []model.PackageID{"corp.example/a", "corp.example/a/b", "corp.example/a/c", "corp.example/a/d"},
		// a/d once under each of [a], [a, a/b] and [a, a/c].
		reads: map[model.ModuleID]map[model.PackageID]int{
			"corp.example/a": {"corp.example/a": 1, "corp.example/a/b": 1, "corp.example/a/c": 1, "corp.example/a/d": 3},
		},
		paths: map[string][][]string{
			"corp.example/a": {
				{"corp.example/a", "corp.example/a/d", "corp.example/y"},
				{"corp.example/a", "corp.example/a/b", "corp.example/a/d", "corp.example/y"},
				{"corp.example/a", "corp.example/a/c", "corp.example/a/d", "corp.example/y"},
			},
		},
	},
	{
		// AC3's invocation. m's own head m is the subject node, and its head
		// m/m2 reaches none, so m reads no node's imports.
		name: "onlysurvive", dir: "onlysurvive", patterns: []string{"./app"}, tests: "only",
		subject: "corp.example/m", kind: model.SubjectPackage,
		processed: []model.PackageID{"corp.example/m", "corp.example/r"},
		subjects:  []model.PackageID{"corp.example/m"},
		reads: map[model.ModuleID]map[model.PackageID]int{
			"corp.example/r": {"corp.example/r": 1},
		},
		paths: map[string][][]string{
			"corp.example/m": {{"corp.example/m"}},
			"corp.example/r": {{"corp.example/r", "corp.example/m"}},
		},
	},
	{
		// AC5's invocation. The two subject nodes' backward walks meet at
		// w [a/t.test]; zz.example/k's imports are read once under each of
		// [x, w] and [x [a/t.test], w [a/t.test]].
		name: "variantorder", dir: "variantorder", patterns: []string{"./a/..."}, tests: "include",
		subject: "corp.example/z", kind: model.SubjectModule,
		processed: []model.PackageID{"corp.example/w", "corp.example/w" + voTest, "corp.example/x",
			"corp.example/x" + voTest, "corp.example/z/a", "corp.example/z/b", "example.com/vo/m" + voTest,
			"zz.example/k"},
		subjects: []model.PackageID{"corp.example/z/a", "corp.example/z/b"},
		reads: map[model.ModuleID]map[model.PackageID]int{
			"corp.example/x": {"corp.example/x": 1, "corp.example/w": 1, "zz.example/k": 2,
				"corp.example/x" + voTest: 1, "corp.example/w" + voTest: 1, "example.com/vo/m" + voTest: 1},
		},
		paths: map[string][][]string{
			"corp.example/x": {
				{"corp.example/x", "corp.example/w", "example.com/vo/m", "corp.example/z/a"},
				{"corp.example/x", "corp.example/w", "zz.example/k", "corp.example/z/b"},
			},
			"corp.example/z": {{"corp.example/z/a"}, {"corp.example/z/b"}},
		},
	},
}

func collectGraph(t *testing.T, dir string, patterns []string, tests string) *collect.Result {
	t.Helper()
	abs, err := filepath.Abs(filepath.Join("..", "collect", "testdata", dir))
	if err != nil {
		t.Fatal(err)
	}
	res, err := collect.Collect(collect.Options{Dir: abs, Patterns: patterns, Flags: buildctx.Flags{Tests: tests}})
	if err != nil {
		t.Fatalf("collecting %s %v: %v", dir, patterns, err)
	}
	return res
}

// documentPaths reads each owner's `paths` from a `who` document.
func documentPaths(t *testing.T, blob []byte) map[string][][]string {
	t.Helper()
	var doc struct {
		Who struct {
			PathsReported string `json:"paths_reported"`
			Owners        []struct {
				Root  string     `json:"root"`
				Paths [][]string `json:"paths"`
			} `json:"owners"`
		} `json:"who"`
	}
	if err := json.Unmarshal(blob, &doc); err != nil {
		t.Fatalf("decoding: %v\n%s", err, blob)
	}
	if doc.Who.PathsReported != "all" {
		t.Errorf("paths_reported %q, want all", doc.Who.PathsReported)
	}
	out := map[string][][]string{}
	for _, o := range doc.Who.Owners {
		out[o.Root] = o.Paths
	}
	return out
}

// TestAllPathsDoesTheSelectedStrategysWork is AC1's runtime checks, on each
// named graph's invocation with --all-paths, for the document and for the
// screen alike:
//
//   - reverse adjacency is built once, and each node's reverse adjacency is
//     processed at most once - exactly once for each node of B, empty
//     adjacencies included (deadf0's r and s, whose importers are all in F0;
//     variantorder's x and x [a/t.test]);
//   - B's non-subject membership is exactly the stated set, at node identity;
//   - the nodes whose imports enumeration reads are exactly the stated ones,
//     per owner, with how often: none of deadf0's 18 diamond nodes, which an
//     unpruned search would read 2^6 times at r/j6 alone;
//   - each owner's paths are exactly the stated ones, in order.
func TestAllPathsDoesTheSelectedStrategysWork(t *testing.T) {
	for _, g := range allPathsGraphs {
		t.Run(g.name, func(t *testing.T) {
			res := collectGraph(t, g.dir, g.patterns, g.tests)
			opt := report.WhoOptions{AllPaths: true}
			for _, render := range []struct {
				name string
				fn   func(*bytes.Buffer) error
			}{
				{"document", func(b *bytes.Buffer) error { return report.WhoJSONWith(b, anyProducer, res, g.subject, g.kind, opt) }},
				{"screen", func(b *bytes.Buffer) error { return report.WhoWith(b, anyProducer, res, g.subject, g.kind, opt) }},
			} {
				t.Run(render.name, func(t *testing.T) {
					obs := reach.Observe(t, nil)
					var out bytes.Buffer
					if err := render.fn(&out); err != nil {
						t.Fatal(err)
					}
					if obs.ReverseBuilt != 1 {
						t.Errorf("reverse adjacency built %d times, want once", obs.ReverseBuilt)
					}
					for id, n := range obs.ReverseProcessed {
						if n != 1 {
							t.Errorf("%s's reverse adjacency processed %d times, want at most once", id, n)
						}
					}
					want := map[model.PackageID]int{}
					for _, id := range g.processed {
						want[id] = 1
					}
					if !maps.Equal(obs.ReverseProcessed, want) {
						t.Errorf("reverse adjacency processed\n  %v\nwant\n  %v", obs.ReverseProcessed, want)
					}
					if g.nonSubject != nil {
						got := map[model.PackageID]bool{}
						for id := range obs.ReverseProcessed {
							got[id] = true
						}
						for _, s := range g.subjects {
							delete(got, s)
						}
						wantB := map[model.PackageID]bool{}
						for _, id := range g.nonSubject {
							wantB[id] = true
						}
						if !maps.Equal(got, wantB) {
							t.Errorf("B less its subject nodes %v, want %v", got, wantB)
						}
					}
					if !reflect.DeepEqual(obs.ImportsRead, g.reads) {
						t.Errorf("imports read\n  %v\nwant\n  %v", obs.ImportsRead, g.reads)
					}
					if render.name == "document" {
						if got := documentPaths(t, out.Bytes()); !reflect.DeepEqual(got, g.paths) {
							t.Errorf("paths\n  %v\nwant\n  %v", got, g.paths)
						}
					}
				})
			}
		})
	}
}

// TestNoAllPathsWorkWithoutTheFlag is AC1's "Without --all-paths, the same
// invocation builds no reverse adjacency and enumerates no path", on each
// named graph, for the document, the screen and the --packages screen.
func TestNoAllPathsWorkWithoutTheFlag(t *testing.T) {
	for _, g := range allPathsGraphs {
		t.Run(g.name, func(t *testing.T) {
			res := collectGraph(t, g.dir, g.patterns, g.tests)
			obs := reach.Observe(t, nil)
			var out bytes.Buffer
			for _, err := range []error{
				report.WhoJSONWith(&out, anyProducer, res, g.subject, g.kind, report.WhoOptions{}),
				report.WhoWith(&out, anyProducer, res, g.subject, g.kind, report.WhoOptions{}),
				report.WhoWith(&out, anyProducer, res, g.subject, g.kind, report.WhoOptions{Packages: true}),
			} {
				if err != nil {
					t.Fatal(err)
				}
			}
			if obs.ReverseBuilt != 0 || len(obs.ReverseProcessed) != 0 || len(obs.ImportsRead) != 0 ||
				len(obs.Enumerated) != 0 {
				t.Errorf("work without --all-paths: built %d, processed %v, read %v, enumerated %v",
					obs.ReverseBuilt, obs.ReverseProcessed, obs.ImportsRead, obs.Enumerated)
			}
		})
	}
}

var errInjected = errors.New("injected enumeration failure")

// TestAnEnumerationFailureWritesNothing is AC6's completion before output: an
// enumeration failure injected once the first owner's paths are computed is
// the answer's error, and neither the document nor the screen, nor the
// --packages screen, has written a byte. whoincomplete has two owners, a and
// b, so the failure falls between them. `depmag who` turns any such error
// into exit 2 (cmd/depmag/main.go's who), which is a reading of that code: no
// test drives an injected failure through run().
func TestAnEnumerationFailureWritesNothing(t *testing.T) {
	res := collectGraph(t, "whoincomplete/app", []string{"./cmd/app"}, "")
	for _, render := range []struct {
		name string
		fn   func(*bytes.Buffer) error
	}{
		{"document", func(b *bytes.Buffer) error {
			return report.WhoJSONWith(b, anyProducer, res, "corp.example/y", "", report.WhoOptions{AllPaths: true})
		}},
		{"screen", func(b *bytes.Buffer) error {
			return report.WhoWith(b, anyProducer, res, "corp.example/y", "", report.WhoOptions{AllPaths: true})
		}},
		{"packages screen", func(b *bytes.Buffer) error {
			return report.WhoWith(b, anyProducer, res, "corp.example/y", "", report.WhoOptions{AllPaths: true, Packages: true})
		}},
	} {
		t.Run(render.name, func(t *testing.T) {
			obs := reach.Observe(t, func(model.ModuleID) error { return errInjected })
			var out bytes.Buffer
			err := render.fn(&out)
			if !errors.Is(err, errInjected) {
				t.Fatalf("error %v, want the injected one", err)
			}
			if want := []model.ModuleID{"corp.example/a"}; !reflect.DeepEqual(obs.Enumerated, want) {
				t.Errorf("owners enumerated before the failure %v, want %v", obs.Enumerated, want)
			}
			if out.Len() != 0 {
				t.Errorf("a failed enumeration wrote %d bytes:\n%s", out.Len(), out.String())
			}
		})
	}
}

// anyProducer is the producer these renderings are given: every member
// null. What a renderer does with the producer is internal/report's test.
var anyProducer report.Producer
