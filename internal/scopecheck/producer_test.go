package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/report"
)

func strp(s string) *string { return &s }
func boolp(b bool) *bool    { return &b }

// documentProducer is the producer every document this package's tests
// write carries, on both sides of every case: ADR-0010's released build,
// {v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}. So the existing
// toolchain-warning and configuration-digest cases are equal-producer cases.
var documentProducer = report.Producer{
	Version:  strp("v0.1.0"),
	Revision: strp("03931079cdeb3343fa703ca3734d6d223cf020a0"),
	Modified: boolp(false),
}

// TestProducerIsOutsideComparability is ADR-0010's item 2: §8.4's `producer`
// is not part of a result's identity, a difference in it does not by itself
// make two results incomparable, and equality in it does not make them
// comparable. Under N4 a version-1 document without `producer` is compared
// like any other.
//
// The documents are edgeremoval's `surface --json ./cmd/app` under
// --goos=linux --goarch=amd64 --cgo=0, and the same under --goos=darwin
// --goarch=arm64, each rendered with the producer a case names, or with the
// member deleted. Every exit-0 case's standard output is S1's, which has no
// producer on either side; S5's differs from it in its toolchain line alone.
// No line of either stream, in any case, names the producer or a member.
func TestProducerIsOutsideComparability(t *testing.T) {
	const dir = "../collect/testdata/edgeremoval"
	linux := buildctx.Flags{GOOS: "linux", GOARCH: "amd64", CGO: "0"}
	darwin := buildctx.Flags{GOOS: "darwin", GOARCH: "arm64", CGO: "0"}
	collected := func(f buildctx.Flags) *collect.Result {
		t.Helper()
		res, err := collect.Collect(collect.Options{Dir: mustAbs(t, dir), Patterns: []string{"./cmd/app"}, Flags: f})
		if err != nil {
			t.Fatalf("collecting %s ./cmd/app %+v: %v", dir, f, err)
		}
		return res
	}
	linuxRes, darwinRes := collected(linux), collected(darwin)
	render := func(res *collect.Result, p report.Producer) string {
		t.Helper()
		var b bytes.Buffer
		if err := report.SurfaceJSON(&b, p, res); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	withProducer := func(res *collect.Result, p report.Producer) string {
		return writeFile(t, render(res, p))
	}
	withoutProducer := func(res *collect.Result) string {
		t.Helper()
		path := mutate(t, render(res, documentProducer), func(doc map[string]any) {
			if _, ok := doc["producer"]; !ok {
				t.Fatal("the rendered document has no producer to delete")
			}
			delete(doc, "producer")
		})
		if strings.Contains(readFile(t, path), `"producer"`) {
			t.Fatal("the producer was not deleted")
		}
		return path
	}

	released := documentProducer
	devel := report.Producer{Version: strp("(devel)")}
	pseudo := report.Producer{
		Version:  strp("v0.1.1-0.20261112151218-86b5ffc3cfec"),
		Revision: strp("86b5ffc3cfec8f0f5cd8b07de2f8aa2fbb3d1b0f"),
		Modified: boolp(true),
	}
	// Words that would name the producer or one of its members.
	named := []string{"producer", "produced", "v0.1.0", "v0.1.1", "(devel)",
		"03931079cdeb", "86b5ffc3cfec", "modified"}
	silent := func(t *testing.T, streams ...string) {
		t.Helper()
		for _, s := range streams {
			for _, w := range named {
				if strings.Contains(s, w) {
					t.Errorf("the checker's output names %q:\n%s", w, s)
				}
			}
		}
	}

	// S1, the reference: neither side carries the member.
	s1 := withoutProducer(linuxRes)
	code, reference, errs := check(t, s1, s1)
	if code != exitUnchanged || errs != "" || !strings.HasSuffix(reference, "verdict\tunchanged\n") ||
		strings.Count(reference, "\n") != 7 {
		t.Fatalf("S1: exit %d, stderr %q, stdout:\n%s", code, errs, reference)
	}

	unchanged := []struct{ name, target, aggregate string }{
		{"S2", withProducer(linuxRes, released), withProducer(linuxRes, devel)},
		{"S2n", withProducer(linuxRes, released), withProducer(linuxRes, pseudo)},
		{"S2a target", withProducer(linuxRes, released), withoutProducer(linuxRes)},
		{"S2a aggregate", withoutProducer(linuxRes), withProducer(linuxRes, released)},
		{"S2ad target", withProducer(linuxRes, devel), withoutProducer(linuxRes)},
		{"S2ad aggregate", withoutProducer(linuxRes), withProducer(linuxRes, devel)},
	}
	for _, c := range unchanged {
		t.Run(c.name, func(t *testing.T) {
			code, out, errs := check(t, c.target, c.aggregate)
			if code != exitUnchanged || out != reference || errs != "" {
				t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit 0, no stderr and S1's stdout:\n%s",
					code, errs, out, reference)
			}
			silent(t, out, errs)
		})
	}

	t.Run("S3n", func(t *testing.T) {
		// S4, the control: the same two contexts, neither side with the member.
		_, _, s4errs := check(t, withoutProducer(linuxRes), withoutProducer(darwinRes))
		if !strings.Contains(s4errs, "effective_context differ in goarch, goos") {
			t.Fatalf("S4: stderr %q", s4errs)
		}
		code, out, errs := check(t, withProducer(linuxRes, released), withProducer(darwinRes, released))
		if code != exitError || out != "" || errs != s4errs {
			t.Fatalf("exit %d, stdout %q, stderr %q; want exit 2, no stdout and S4's stderr %q",
				code, out, errs, s4errs)
		}
		silent(t, out, errs)
	})

	t.Run("S5", func(t *testing.T) {
		target := withProducer(linuxRes, released)
		aggregate := mutate(t, render(linuxRes, released), func(doc map[string]any) {
			doc["effective_context"].(map[string]any)["toolchain"] = "go1.26.3"
		})
		code, out, errs := check(t, target, aggregate)
		toolchain := toolchainLine(t, target, aggregate)
		want := strings.Replace(reference, toolchainLine(t, s1, s1), toolchain, 1)
		warning := fmt.Sprintf("scopecheck: warning: the documents' toolchains differ, %q and %q; "+
			"§2.2.2 reports this as a warning, not an incompatibility\n", toolchainOf(t, target), "go1.26.3")
		if code != exitUnchanged || want == reference || out != want || errs != warning {
			t.Fatalf("exit %d, stderr %q, stdout:\n%s\nwant exit 0, stderr %q and stdout:\n%s",
				code, errs, out, warning, want)
		}
		silent(t, out, errs)
	})
}

// TestTheCheckerFixturesCarryTheProducer keeps the equal-producer reading of
// the existing cases true: a document surfaceFile writes carries
// documentProducer, and so does one surfaceFileConfig writes, the digest
// case's.
func TestTheCheckerFixturesCarryTheProducer(t *testing.T) {
	config := writeFile(t, `{"ownership":{}}`)
	for name, path := range map[string]string{
		"surfaceFile":       surfaceFile(t, "testdata/scoping", []string{"./cmd/u"}, buildctx.Flags{}),
		"surfaceFileConfig": surfaceFileConfig(t, "testdata/scoping", []string{"./cmd/u"}, config),
	} {
		var doc struct {
			Producer *report.Producer `json:"producer"`
		}
		if err := json.Unmarshal([]byte(readFile(t, path)), &doc); err != nil {
			t.Fatal(err)
		}
		p := doc.Producer
		if p == nil || p.Version == nil || *p.Version != "v0.1.0" ||
			p.Revision == nil || *p.Revision != "03931079cdeb3343fa703ca3734d6d223cf020a0" ||
			p.Modified == nil || *p.Modified {
			t.Errorf("%s: producer %+v, want {v0.1.0, 03931079cdeb3343fa703ca3734d6d223cf020a0, false}", name, p)
		}
	}
}
