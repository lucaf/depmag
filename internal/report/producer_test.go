package report

import (
	"bytes"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// renderProducer is the producer the render matrix and this package's other
// rendering tests pass: every member null. The tests below that are about
// the producer supply their own values; nothing in this package reads the
// test binary's build information.
var renderProducer = Producer{}

func strp(s string) *string { return &s }
func boolp(b bool) *bool    { return &b }

// producerCase is one supplied producer and what ADR-0010's item 3 expects
// of it: the document's producer block, written as encoding/json indents it
// at the envelope's depth, and the screen's line directly below its title.
type producerCase struct {
	name  string
	p     Producer
	block string
	line  string
}

// producerBlock writes the expected producer block from its three member values,
// already written as JSON, in P-A's order.
func producerBlock(version, revision, modified string) string {
	return "  \"producer\": {\n" +
		"    \"version\": " + version + ",\n" +
		"    \"revision\": " + revision + ",\n" +
		"    \"modified\": " + modified + "\n" +
		"  },\n"
}

const rev0393 = "03931079cdeb3343fa703ca3734d6d223cf020a0"

// producerCases are item 3's nine producers, with their expected bytes
// written out rather than derived from Producer.
var producerCases = []producerCase{
	{"F2", Producer{strp("v0.1.0"), strp(rev0393), boolp(false)},
		producerBlock(`"v0.1.0"`, `"`+rev0393+`"`, "false"),
		"  produced by DepMag v0.1.0, revision " + rev0393},
	{"EOM", Producer{strp("(devel)"), strp("69e5dca867362ed9785dc451aa8815b2bfa3dcb3"), boolp(true)},
		producerBlock(`"(devel)"`, `"69e5dca867362ed9785dc451aa8815b2bfa3dcb3"`, "true"),
		"  produced by DepMag (devel), revision 69e5dca867362ed9785dc451aa8815b2bfa3dcb3, modified"},
	{"all null", Producer{},
		producerBlock("null", "null", "null"),
		"  produced by DepMag (version not reported)"},
	{"F3", Producer{Version: strp("(devel)")},
		producerBlock(`"(devel)"`, "null", "null"),
		"  produced by DepMag (devel)"},
	{"F1", Producer{strp("v0.0.0-20261112135004-03931079cdeb"), strp(rev0393), boolp(false)},
		producerBlock(`"v0.0.0-20261112135004-03931079cdeb"`, `"`+rev0393+`"`, "false"),
		"  produced by DepMag v0.0.0-20261112135004-03931079cdeb, revision " + rev0393},
	{"F7", Producer{strp("v0.1.0+dirty"), strp(rev0393), boolp(true)},
		producerBlock(`"v0.1.0+dirty"`, `"`+rev0393+`"`, "true"),
		"  produced by DepMag v0.1.0+dirty, revision " + rev0393 + ", modified"},
	{"EO", Producer{strp("(devel)"), strp("ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894"), boolp(false)},
		producerBlock(`"(devel)"`, `"ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894"`, "false"),
		"  produced by DepMag (devel), revision ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894"},
	{"IN", Producer{Version: strp("v0.1.0")},
		producerBlock(`"v0.1.0"`, "null", "null"),
		"  produced by DepMag v0.1.0"},
	{"empty stamp", Producer{Revision: strp(rev0393), Modified: boolp(false)},
		producerBlock("null", `"`+rev0393+`"`, "false"),
		"  produced by DepMag (version not reported), revision " + rev0393},
}

// documentOpening is what every document opens with before its producer
// block: §8.4's envelope puts `producer` directly after `schema_version`.
const documentOpening = "{\n  \"schema_version\": 1,\n"

// carriesProducer reports what is wrong with one rendered output, if
// anything, for the producer case c: a document opens with documentOpening
// and then c's block, written once; a screen's second line is c's line, and
// the screen names the producer once.
func carriesProducer(out string, document bool, c producerCase) string {
	if document {
		if !strings.HasPrefix(out, documentOpening+c.block) {
			return "the document does not open with schema_version and then the block\n" + c.block
		}
		if n := strings.Count(out, `"producer"`); n != 1 {
			return "the document names producer " + strconv.Itoa(n) + " times, not once"
		}
		return ""
	}
	lines := strings.SplitN(out, "\n", 3)
	if len(lines) < 3 || !strings.HasPrefix(lines[0], "DepMag ") || lines[1] != c.line {
		return "the line below the title is not " + strings.TrimSpace(c.line)
	}
	if n := strings.Count(out, "produced by DepMag"); n != 1 {
		return "the screen names the producer " + strconv.Itoa(n) + " times, not once"
	}
	return ""
}

// withoutProducer removes c's block or line from an output that carries it.
func withoutProducer(out string, document bool, c producerCase) string {
	if document {
		return strings.Replace(out, documentOpening+c.block, documentOpening, 1)
	}
	return strings.Replace(out, "\n"+c.line+"\n", "\n", 1)
}

// TestRenderersFollowTheProducerTheyAreGiven is ADR-0010's item 3: one
// result, edgeremoval's ./cmd/app collected as the render matrix collects
// it, rendered ten ways under each of nine supplied producers. Each output
// carries the producer it was given, where §7.6 and §8.4 put it, and nothing
// else changes: with the block or the line removed, the nine are
// byte-identical, and with it they differ from each other.
func TestRenderersFollowTheProducerTheyAreGiven(t *testing.T) {
	res := collectTarget(t, "edgeremoval", []string{"./cmd/app"})
	renderings := []struct {
		name     string
		document bool
		render   func(io.Writer, Producer) error
	}{
		{"surface screen", false, func(w io.Writer, p Producer) error { return Surface(w, p, res) }},
		{"surface document", true, func(w io.Writer, p Producer) error { return SurfaceJSON(w, p, res) }},
		{"impact corp.example/a screen", false, func(w io.Writer, p Producer) error {
			return Impact(w, p, res, "corp.example/a")
		}},
		{"impact corp.example/a document", true, func(w io.Writer, p Producer) error {
			return ImpactJSON(w, p, res, "corp.example/a")
		}},
		{"who --module corp.example/c screen", false, func(w io.Writer, p Producer) error {
			return Who(w, p, res, "corp.example/c", model.SubjectModule)
		}},
		{"who --module corp.example/c document", true, func(w io.Writer, p Producer) error {
			return WhoJSON(w, p, res, "corp.example/c", model.SubjectModule)
		}},
		{"who --packages --all-paths --module corp.example/c screen", false, func(w io.Writer, p Producer) error {
			return WhoWith(w, p, res, "corp.example/c", model.SubjectModule, WhoOptions{Packages: true, AllPaths: true})
		}},
		{"who --all-paths --module corp.example/c document", true, func(w io.Writer, p Producer) error {
			return WhoJSONWith(w, p, res, "corp.example/c", model.SubjectModule, WhoOptions{AllPaths: true})
		}},
		{"who --module example.com/er screen (not_third_party)", false, func(w io.Writer, p Producer) error {
			return Who(w, p, res, "example.com/er", model.SubjectModule)
		}},
		{"who --module example.com/er document (not_third_party)", true, func(w io.Writer, p Producer) error {
			return WhoJSON(w, p, res, "example.com/er", model.SubjectModule)
		}},
	}
	for _, r := range renderings {
		t.Run(r.name, func(t *testing.T) {
			outs := map[string]string{}
			var bare string
			for i, c := range producerCases {
				var b bytes.Buffer
				if err := r.render(&b, c.p); err != nil {
					t.Fatalf("%s: %v", c.name, err)
				}
				out := b.String()
				if problem := carriesProducer(out, r.document, c); problem != "" {
					t.Fatalf("%s: %s\noutput:\n%s", c.name, problem, out)
				}
				for other, o := range outs {
					if o == out {
						t.Errorf("%s and %s render the same bytes", c.name, other)
					}
				}
				outs[c.name] = out
				without := withoutProducer(out, r.document, c)
				if i == 0 {
					bare = without
				} else if without != bare {
					t.Errorf("%s: without the producer the output differs from %s's",
						c.name, producerCases[0].name)
				}
			}
			if r.name == "who --module example.com/er screen (not_third_party)" &&
				!strings.Contains(bare, "Reachable, and not third-party code") {
				t.Fatalf("not the not_third_party screen:\n%s", bare)
			}
			if r.name == "who --module example.com/er document (not_third_party)" &&
				!strings.Contains(bare, `"answer": "not_third_party"`) {
				t.Fatalf("not the not_third_party document:\n%s", bare)
			}
		})
	}
}

// matrixProducers are item 4's two producers for the whole render matrix:
// F7's, every member filled, and the all-null one.
var matrixProducers = []producerCase{producerCases[5], producerCases[2]}

// subjectOf reads the subject and its kind off a matrix entry's name, which
// ends "--KIND SUBJECT" for every `who` entry (screens, whoDocuments).
func subjectOf(t *testing.T, name string) (subject, kind string) {
	t.Helper()
	f := strings.Fields(name)
	if len(f) < 3 || !strings.HasPrefix(f[len(f)-2], "--") {
		t.Fatalf("%q does not end with a kind and a subject", name)
	}
	return f[len(f)-1], strings.TrimPrefix(f[len(f)-2], "--")
}

// lastField is the last space-separated word of a matrix entry's name: an
// `impact` entry's root.
func lastField(name string) string {
	f := strings.Fields(name)
	return f[len(f)-1]
}

// TestEveryOutputCarriesTheProducerWhereSpecified is ADR-0010's item 4 over
// the render matrix: every document documents(), impactDocuments() and
// whoDocuments() encode, and every screen of screens(), rendered afresh from
// the same collection under each of matrixProducers, carries that producer:
// a document directly after `"schema_version": 1,`, a screen on the line
// directly below its title, each once.
func TestEveryOutputCarriesTheProducerWhereSpecified(t *testing.T) {
	type output struct {
		name     string
		document bool
		render   func(io.Writer, Producer) error
	}
	var all []output
	for _, d := range documents(t) {
		res := d.res
		all = append(all, output{d.name, true, func(w io.Writer, p Producer) error { return SurfaceJSON(w, p, res) }})
	}
	for _, d := range impactDocuments(t) {
		res, root := d.res, string(d.im.Root)
		all = append(all, output{d.name, true, func(w io.Writer, p Producer) error { return ImpactJSON(w, p, res, root) }})
	}
	for _, d := range whoDocuments(t) {
		res := d.res
		subject, kind := subjectOf(t, d.name)
		all = append(all, output{d.name, true, func(w io.Writer, p Producer) error { return WhoJSON(w, p, res, subject, kind) }})
	}
	for _, s := range screens(t) {
		res := s.res
		switch {
		case strings.HasPrefix(s.name, "surface "):
			all = append(all, output{s.name, false, func(w io.Writer, p Producer) error { return Surface(w, p, res) }})
		case strings.HasPrefix(s.name, "impact "):
			root := lastField(s.name)
			all = append(all, output{s.name, false, func(w io.Writer, p Producer) error { return Impact(w, p, res, root) }})
		case strings.HasPrefix(s.name, "who "):
			subject, kind := subjectOf(t, s.name)
			all = append(all, output{s.name, false, func(w io.Writer, p Producer) error { return Who(w, p, res, subject, kind) }})
		default:
			t.Fatalf("a screen of no known command: %q", s.name)
		}
	}
	var docs, scrs int
	for _, o := range all {
		if o.document {
			docs++
		} else {
			scrs++
		}
	}
	if docs < 200 || scrs < 100 {
		t.Fatalf("only %d documents and %d screens; the property is being checked on almost nothing", docs, scrs)
	}
	for _, c := range matrixProducers {
		for _, o := range all {
			var b bytes.Buffer
			if err := o.render(&b, c.p); err != nil {
				t.Fatalf("%s under %s: %v", o.name, c.name, err)
			}
			if problem := carriesProducer(b.String(), o.document, c); problem != "" {
				t.Errorf("%s under %s: %s\noutput:\n%s", o.name, c.name, problem, b.String())
			}
		}
	}
}

// TestRenderMatrixOutputsAreTheMatrixs keeps item 4's re-rendering honest:
// rendered under renderProducer, each re-rendered output is the matrix's own
// cached bytes, so the names were read back as the subjects, kinds and roots
// they were built from.
func TestRenderMatrixOutputsAreTheMatrixs(t *testing.T) {
	check := func(name string, got bytes.Buffer, err error, want string) {
		t.Helper()
		if err != nil || got.String() != want {
			t.Errorf("%s: re-rendered under renderProducer, it is not the matrix's output (err %v)", name, err)
		}
	}
	for _, d := range whoDocuments(t) {
		subject, kind := subjectOf(t, d.name)
		var b bytes.Buffer
		err := WhoJSON(&b, renderProducer, d.res, subject, kind)
		check(d.name, b, err, string(d.blob))
	}
	for _, s := range screens(t) {
		var b bytes.Buffer
		var err error
		switch {
		case strings.HasPrefix(s.name, "impact "):
			err = Impact(&b, renderProducer, s.res, lastField(s.name))
		case strings.HasPrefix(s.name, "who "):
			subject, kind := subjectOf(t, s.name)
			err = Who(&b, renderProducer, s.res, subject, kind)
		default:
			continue
		}
		check(s.name, b, err, s.out)
	}
}
