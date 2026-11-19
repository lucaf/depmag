package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
)

// This file holds ADR-0010's items 1, 4 (its cmd/depmag half) and 6, and
// the restatement of the producer the baseline tests insert.

// producerValues is §8.4's `producer` as this package's tests restate it,
// apart from the program's report.Producer: each member nil where the build
// recorded none.
type producerValues struct {
	version, revision *string
	modified          *bool
}

// restatedProducer is ADR-0010 N2's mapping, written again for the tests so
// that an expected producer is never the program's own mapping of the same
// build information. It reads Main.Version, whether Main.Replace is set, and
// the vcs.revision and vcs.modified settings, and nothing else.
func restatedProducer(info *debug.BuildInfo) producerValues {
	var p producerValues
	if info == nil {
		return p
	}
	if info.Main.Replace == nil && len(info.Main.Version) > 0 {
		v := info.Main.Version
		p.version = &v
	}
	for i := range info.Settings {
		k, v := info.Settings[i].Key, info.Settings[i].Value
		if k == "vcs.revision" {
			p.revision = &v
		}
		if k == "vcs.modified" && (v == "true" || v == "false") {
			m := v == "true"
			p.modified = &m
		}
	}
	return p
}

// testBinaryProducer is the producer run() reports in this process: the
// test binary's own build information, read here, restated, and never
// assumed to be `(devel)`, which it is not under -buildvcs=true.
func testBinaryProducer(t *testing.T) producerValues {
	t.Helper()
	info, ok := debug.ReadBuildInfo()
	if !ok {
		info = nil
	}
	return restatedProducer(info)
}

// jsonMember and jsonFlag write a member as JSON: a string quoted, a
// boolean bare, null for nil.
func jsonMember(s *string) string {
	if s == nil {
		return "null"
	}
	b, err := json.Marshal(*s)
	if err != nil {
		panic(err)
	}
	return string(b)
}

func jsonFlag(b *bool) string {
	switch {
	case b == nil:
		return "null"
	case *b:
		return "true"
	}
	return "false"
}

// documentBlock is the producer block §8.4 puts directly after a document's
// `"schema_version": 1,` line, members in ADR-0010 P-A's order, at the
// envelope's two-space indent.
func (p producerValues) documentBlock() string {
	return "  \"producer\": {\n" +
		"    \"version\": " + jsonMember(p.version) + ",\n" +
		"    \"revision\": " + jsonMember(p.revision) + ",\n" +
		"    \"modified\": " + jsonFlag(p.modified) + "\n" +
		"  },\n"
}

// screenLine is §7.6's line directly below a screen's title.
func (p producerValues) screenLine() string {
	line := "  produced by DepMag "
	if p.version == nil {
		line += "(version not reported)"
	} else {
		line += *p.version
	}
	if p.revision != nil {
		line += ", revision " + *p.revision
	}
	if p.modified != nil && *p.modified {
		line += ", modified"
	}
	return line
}

// schemaOpening is what a document opens with before its producer.
const schemaOpening = "{\n  \"schema_version\": 1,\n"

var (
	errCarriesProducer = errors.New("the capture already carries a producer")
	errNotADocument    = errors.New("the capture does not open with schema_version")
	errNotAScreen      = errors.New("the capture does not open with a screen title")
)

// insertProducer is ADR-0010's declared insertion into a historical
// capture: p's block directly after a document's `"schema_version": 1,`
// line, or p's line directly after a screen's title, the capture's first
// line, which begins "DepMag ". Every other byte is the capture's. A
// capture that already names a producer, or that does not open as
// expected, is refused, and the caller fails.
func insertProducer(capture string, document bool, p producerValues) (string, error) {
	if document {
		if strings.Contains(capture, `"producer"`) {
			return "", errCarriesProducer
		}
		rest, ok := strings.CutPrefix(capture, schemaOpening)
		if !ok {
			return "", errNotADocument
		}
		return schemaOpening + p.documentBlock() + rest, nil
	}
	if strings.Contains(capture, "produced by DepMag") {
		return "", errCarriesProducer
	}
	title, rest, ok := strings.Cut(capture, "\n")
	if !ok || !strings.HasPrefix(title, "DepMag ") {
		return "", errNotAScreen
	}
	return title + "\n" + p.screenLine() + "\n" + rest, nil
}

// mustInsertProducer is insertProducer for a test: a refusal fails it.
func mustInsertProducer(t *testing.T, name, capture string, document bool, p producerValues) string {
	t.Helper()
	out, err := insertProducer(capture, document, p)
	if err != nil {
		t.Fatalf("inserting the producer into %s: %v", name, err)
	}
	return out
}

// TestProducerMapsBuildInformation is ADR-0010's item 1: the program's
// mapping from build information, one row per case, each expected result
// the producer as the document encodes it, so a null is told from an empty
// string.
func TestProducerMapsBuildInformation(t *testing.T) {
	const (
		rev   = "03931079cdeb3343fa703ca3734d6d223cf020a0"
		path  = "github.com/lucaf/depmag"
		gover = "go1.27.1"
	)
	vcs := func(revision, time, modified string) []debug.BuildSetting {
		return []debug.BuildSetting{
			{Key: "vcs", Value: "git"}, {Key: "vcs.revision", Value: revision},
			{Key: "vcs.time", Value: time}, {Key: "vcs.modified", Value: modified},
		}
	}
	f2 := vcs(rev, "2026-11-12T13:50:04Z", "false")
	info := func(version string, settings []debug.BuildSetting) *debug.BuildInfo {
		return &debug.BuildInfo{GoVersion: gover, Path: path + "/cmd/depmag",
			Main: debug.Module{Path: path, Version: version}, Settings: settings}
	}
	in := info("v0.1.0", nil)
	in.Main.Sum = "h1:vorHS1HwAkMfvv36aiXX6dHOin3+yl6ad0R9xlynyWw="
	gp := &debug.BuildInfo{GoVersion: gover, Path: path + "/cmd/depmag"}
	rd1 := info("v0.1.0", nil)
	rd1.Main.Replace = &debug.Module{Path: "../dsrc", Version: "(devel)"}
	rs := info("v0.1.0", nil)
	rs.Main.Replace = &debug.Module{Path: path, Version: "v0.1.1",
		Sum: "h1:9Jgarbi71Yk85elRnA+rWQApFqbni7WnuhgyAJzvaV8="}
	replacedVCS := info("v0.1.0", vcs(rev, "2026-11-12T13:50:04Z", "true"))
	replacedVCS.Main.Replace = &debug.Module{Path: "../dsrc", Version: "(devel)"}

	for _, c := range []struct {
		row  string
		info *debug.BuildInfo
		ok   bool
		want string
	}{
		{"F2", info("v0.1.0", f2), true,
			`{"version":"v0.1.0","revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":false}`},
		{"F1", info("v0.0.0-20261112135004-03931079cdeb", f2), true,
			`{"version":"v0.0.0-20261112135004-03931079cdeb","revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":false}`},
		{"F7", info("v0.1.0+dirty", vcs(rev, "2026-11-12T13:50:04Z", "true")), true,
			`{"version":"v0.1.0+dirty","revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":true}`},
		{"IN", in, true, `{"version":"v0.1.0","revision":null,"modified":null}`},
		// A supplied input; no measured route produced it. The revision is
		// not taken from the version's commit suffix.
		{"pseudo-version, no settings", info("v0.0.0-20261112135004-03931079cdeb", nil), true,
			`{"version":"v0.0.0-20261112135004-03931079cdeb","revision":null,"modified":null}`},
		{"F3", info("(devel)", nil), true, `{"version":"(devel)","revision":null,"modified":null}`},
		{"EO", info("(devel)", vcs("ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894", "2026-11-12T22:40:26Z", "false")), true,
			`{"version":"(devel)","revision":"ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894","modified":false}`},
		// modified comes from vcs.modified; the version has no +dirty suffix.
		{"EOM", info("(devel)", vcs("69e5dca867362ed9785dc451aa8815b2bfa3dcb3", "2026-11-13T00:29:29Z", "true")), true,
			`{"version":"(devel)","revision":"69e5dca867362ed9785dc451aa8815b2bfa3dcb3","modified":true}`},
		{"empty stamp", info("", f2), true,
			`{"version":null,"revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":false}`},
		{"GP", gp, true, `{"version":null,"revision":null,"modified":null}`},
		{"None", nil, false, `{"version":null,"revision":null,"modified":null}`},
		{"RD1", rd1, true, `{"version":null,"revision":null,"modified":null}`},
		// A replacement by a module version reports no version either: neither
		// the replacement's nor the required one.
		{"RS", rs, true, `{"version":null,"revision":null,"modified":null}`},
		// Supplied inputs beyond the measured routes. A vcs.modified other than
		// "true" or "false" is no recorded value; a +dirty suffix is not read as
		// modified, with or without vcs.modified; and a replacement nulls the
		// version alone, N2's rules giving the other members.
		{"vcs.modified TRUE", info("v0.1.0", vcs(rev, "2026-11-12T13:50:04Z", "TRUE")), true,
			`{"version":"v0.1.0","revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":null}`},
		{"+dirty, no settings", info("v0.1.0+dirty", nil), true,
			`{"version":"v0.1.0+dirty","revision":null,"modified":null}`},
		{"+dirty, vcs.modified false", info("v0.1.0+dirty", vcs(rev, "2026-11-12T13:50:04Z", "false")), true,
			`{"version":"v0.1.0+dirty","revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":false}`},
		{"replaced, with revision and modified", replacedVCS, true,
			`{"version":null,"revision":"03931079cdeb3343fa703ca3734d6d223cf020a0","modified":true}`},
	} {
		t.Run(c.row, func(t *testing.T) {
			got, err := json.Marshal(producerOf(c.info, c.ok))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Errorf("producer %s, want %s", got, c.want)
			}
		})
	}
}

// TestRestatedProducerAgreesWithTheProgram is item 6's agreement: the
// insertion's restated mapping and the program's give the same producer,
// member by member, a null kept apart from an empty string, on eight inputs.
func TestRestatedProducerAgreesWithTheProgram(t *testing.T) {
	const rev = "03931079cdeb3343fa703ca3734d6d223cf020a0"
	mainModule := func(version string) debug.Module {
		return debug.Module{Path: "github.com/lucaf/depmag", Version: version}
	}
	setting := func(kv ...string) []debug.BuildSetting {
		var s []debug.BuildSetting
		for i := 0; i < len(kv); i += 2 {
			s = append(s, debug.BuildSetting{Key: kv[i], Value: kv[i+1]})
		}
		return s
	}
	rd1 := &debug.BuildInfo{Main: mainModule("v0.1.0")}
	rd1.Main.Replace = &debug.Module{Path: "../dsrc", Version: "(devel)"}
	in := &debug.BuildInfo{Main: mainModule("v0.1.0")}
	in.Main.Sum = "h1:vorHS1HwAkMfvv36aiXX6dHOin3+yl6ad0R9xlynyWw="
	f1 := &debug.BuildInfo{Main: mainModule("v0.0.0-20261112135004-03931079cdeb"),
		Settings: setting("vcs", "git", "vcs.revision", rev, "vcs.time", "2026-11-12T13:50:04Z", "vcs.modified", "false")}

	for _, c := range []struct {
		name string
		info *debug.BuildInfo
	}{
		{"no build information", nil},
		{"empty version, no settings", &debug.BuildInfo{Main: mainModule("")}},
		{"empty version with a revision", &debug.BuildInfo{Main: mainModule(""),
			Settings: setting("vcs.revision", rev, "vcs.modified", "false")}},
		{"(devel), no settings", &debug.BuildInfo{Main: mainModule("(devel)")}},
		{"(devel) with a revision, modified", &debug.BuildInfo{Main: mainModule("(devel)"),
			Settings: setting("vcs.revision", "69e5dca867362ed9785dc451aa8815b2bfa3dcb3", "vcs.modified", "true")}},
		{"RD1", rd1},
		{"IN", in},
		{"F1", f1},
	} {
		t.Run(c.name, func(t *testing.T) {
			program := producerOf(c.info, c.info != nil)
			restated := restatedProducer(c.info)
			same := func(a, b *string) bool { return (a == nil) == (b == nil) && (a == nil || *a == *b) }
			if !same(program.Version, restated.version) || !same(program.Revision, restated.revision) ||
				(program.Modified == nil) != (restated.modified == nil) ||
				(program.Modified != nil && *program.Modified != *restated.modified) {
				t.Errorf("the program's mapping and the restated one differ: %s against %s, %s",
					fmt.Sprintf("%+v", program), restated.documentBlock(), restated.screenLine())
			}
			if c.name == "F1" && (restated.revision == nil || *restated.revision != rev) {
				t.Errorf("the restated revision is %v, want %s", restated.revision, rev)
			}
		})
	}
}

// TestTheDeclaredInsertionRefusesWhatItCannotPlace is item 6's refusals,
// with the producer {v0.1.0, null, null}: a capture that already carries a
// producer, in either format, even one other than the one it would write,
// and a capture that does not open as expected. A well-formed screen gains
// the line below its title and nothing else.
func TestTheDeclaredInsertionRefusesWhatItCannotPlace(t *testing.T) {
	v := "v0.1.0"
	p := producerValues{version: &v}
	for _, c := range []struct {
		capture  string
		document bool
		want     error
	}{
		{"{\n  \"schema_version\": 1,\n  \"producer\": {}\n}\n", true, errCarriesProducer},
		{"DepMag surface\n  produced by DepMag (devel)\n", false, errCarriesProducer},
		{"{\n  \"target\": [],\n  \"schema_version\": 1\n}\n", true, errNotADocument},
		{"Surface of ./cmd/app\n", false, errNotAScreen},
	} {
		if out, err := insertProducer(c.capture, c.document, p); !errors.Is(err, c.want) || out != "" {
			t.Errorf("insertProducer(%q) = %q, %v; want a refusal, %v", c.capture, out, err, c.want)
		}
	}
	got, err := insertProducer("DepMag surface\nrest\n", false, p)
	if want := "DepMag surface\n  produced by DepMag v0.1.0\nrest\n"; err != nil || got != want {
		t.Errorf("insertProducer on a well-formed screen = %q, %v; want %q", got, err, want)
	}
}

// TestNoProducerWithoutAResult is item 4's exit-2 clause: a run that exits 2
// writes nothing on standard output and a standard error that is not empty
// and names no producer, in both formats; and so does a run that never
// reaches a command's analysis, each with its own first line.
func TestNoProducerWithoutAResult(t *testing.T) {
	t.Chdir(fixtureDir(t, "partialmodule"))
	type exit2 struct {
		args  []string
		first string
	}
	var runs []exit2
	for _, args := range [][]string{
		{"surface", "./cmd/nosuch"},
		{"impact", "./cmd/app", "corp.example/y"},
		{"impact", "./cmd/app", "corp.example/nosuch"},
		{"who", "./cmd/app", "corp.example/nosuch"},
		{"who", "--module", "./cmd/app", "corp.example/y/p1"},
	} {
		runs = append(runs, exit2{args, ""},
			exit2{append([]string{args[0], "--json"}, args[1:]...), ""})
	}
	runs = append(runs,
		exit2{nil, "usage: depmag <command> [flags] ARGS"},
		exit2{[]string{"surface", "-h"}, "usage: depmag surface [flags] TARGET"},
		exit2{[]string{"--version"}, `depmag: "--version" is a flag, not a command; flags follow the command`},
	)
	for _, r := range runs {
		var out, errb bytes.Buffer
		if got := run(r.args, &out, &errb); got != exitError {
			t.Errorf("%q: exit %d, want %d", r.args, got, exitError)
		}
		if out.Len() != 0 {
			t.Errorf("%q: a run that exits 2 wrote to stdout:\n%s", r.args, out.String())
		}
		stderr := errb.String()
		if stderr == "" {
			t.Errorf("%q: a run that exits 2 said nothing on stderr", r.args)
		}
		if strings.Contains(stderr, "produced by DepMag") || strings.Contains(stderr, `"producer"`) {
			t.Errorf("%q: the standard error names the producer:\n%s", r.args, stderr)
		}
		if first, _, _ := strings.Cut(stderr, "\n"); r.first != "" && first != r.first {
			t.Errorf("%q: standard error opens %q, want %q", r.args, first, r.first)
		}
	}
}

// TestTheProducerLineIsNotAPrintedCommand is item 4's guard: none of item
// 3's nine producer lines is read as a printed command, while the
// lower-case `depmag` form still is, so the guard keeps its force over the
// line.
func TestTheProducerLineIsNotAPrintedCommand(t *testing.T) {
	const rev = "03931079cdeb3343fa703ca3734d6d223cf020a0"
	for _, line := range []string{
		"  produced by DepMag v0.1.0, revision " + rev,
		"  produced by DepMag (devel), revision 69e5dca867362ed9785dc451aa8815b2bfa3dcb3, modified",
		"  produced by DepMag (version not reported)",
		"  produced by DepMag (devel)",
		"  produced by DepMag v0.0.0-20261112135004-03931079cdeb, revision " + rev,
		"  produced by DepMag v0.1.0+dirty, revision " + rev + ", modified",
		"  produced by DepMag (devel), revision ac863d8ba78c41f4e7ad1dd16e04b89ec2ae1894",
		"  produced by DepMag v0.1.0",
		"  produced by DepMag (version not reported), revision " + rev,
	} {
		screen := "DepMag surface\n" + line + "\n\nTarget\n"
		if got := printedCommands(screen); len(got) != 0 {
			t.Errorf("%q is read as the printed command %q", line, got)
		}
	}
	if got := printedCommands("DepMag surface\n  produced by depmag (devel)\n"); len(got) != 1 || got[0] != "(devel)" {
		t.Errorf("the lower-case form is read as %q; want the one command \"(devel)\"", got)
	}
}

// isDocumentRun reports whether a recorded invocation writes a document:
// whether its arguments carry --json.
func isDocumentRun(args []string) bool { return slices.Contains(args, "--json") }
