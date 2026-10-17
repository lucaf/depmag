// Command corpusreport derives the corpus report's tables and generated
// blocks from the owner's archived ownership collection
// (docs/implementation/CORPUS-OWNERSHIP.md), offline and read-only.
//
// It reads the .tar.gz the runner's `pack` wrote, verifies its SHA-256,
// validates what it holds against the committed manifest and the records
// (CORPUS-REPORT-PLAN.md §4.2), computes the §14 statistics (§4.3) and
// generates the tables and the record's blocks (§4.4). It never extracts
// the archive, runs no other program, writes only what it is asked to
// write, and reads no network. Like internal/scopecheck and
// internal/corpusownership it is a reporting program outside the analyzer.
//
// Usage, from the DepMag module root:
//
//	go build -o BIN ./internal/corpusreport
//	BIN -archive ARCHIVE -sha256 HEX -tools-commit SHA \
//	    -admission-session NAME -comparison-session NAME \
//	    -out docs/implementation/corpus-data -record docs/implementation/CORPUS-RESULTS.md
//	BIN -check [-archive ARCHIVE -sha256 HEX -tools-commit SHA \
//	    -admission-session NAME -comparison-session NAME]
//
// The first form writes the base and derived tables to -out and fills the
// record's generated blocks in place. Exit 0: written, no finding; 1:
// written, with findings in findings.tsv and on standard error; 2: refused
// before anything was written, except that a record that cannot be written
// after the tables were is reported as such. The second form writes nothing: it reads the committed base
// tables under the column contract, regenerates the derived tables and
// every generated block, and compares them byte for byte with the committed
// files; given the archive, it regenerates the base tables as well and
// compares them the same way. Exit 0: everything equal; 1: a difference,
// named on standard error; 2: a refusal.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func main() { os.Exit(run(os.Args[1:], os.Stderr)) }

// runBody is the command below the panic guard; a test substitutes it to
// exercise the guard.
var runBody = runInner

const (
	collectionRecord   = "docs/implementation/CORPUS-COLLECTION.md"
	registrationRecord = "docs/implementation/CORPUS-REGISTRATION.md"
	committedManifest  = "internal/corpusownership/manifest.json"
	dataDirRel         = "docs/implementation/corpus-data"
	resultsRecord      = "docs/implementation/CORPUS-RESULTS.md"
)

// run is the command. A panic anywhere below it is a defect; it is reported
// as a refusal, exit 2, with nothing written, rather than a stack trace.
func run(args []string, stderr io.Writer) (code int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(stderr, "corpusreport: internal error: %v\n", r)
			code = 2
		}
	}()
	return runBody(args, stderr)
}

func runInner(args []string, stderr io.Writer) int {
	fs := flag.NewFlagSet("corpusreport", flag.ContinueOnError)
	fs.SetOutput(stderr)
	archive := fs.String("archive", "", "the ownership collection archive (.tar.gz)")
	sum := fs.String("sha256", "", "the archive's expected SHA-256")
	tools := fs.String("tools-commit", "", "the DepMag commit the archived tools must be built from")
	admit := fs.String("admission-session", "", "the admission session's name")
	compare := fs.String("comparison-session", "", "the comparison session's name")
	root := fs.String("root", ".", "the DepMag module root, holding the records and the committed manifest")
	out := fs.String("out", "", "the directory the tables are written to")
	record := fs.String("record", "", "the record whose generated blocks are filled")
	check := fs.Bool("check", false, "compare the committed tables and record with a regeneration; write nothing")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "corpusreport: "+format+"\n", a...)
		return 2
	}
	if fs.NArg() != 0 {
		return fail("usage: see the package documentation")
	}
	withArchive := *archive != "" || *sum != "" || *tools != "" || *admit != "" || *compare != ""
	if withArchive && (*archive == "" || *sum == "" || *tools == "" || *admit == "" || *compare == "") {
		return fail("-archive, -sha256, -tools-commit, -admission-session and -comparison-session are all required together")
	}
	var base *Base
	if withArchive {
		read := func(rel string) ([]byte, error) { return os.ReadFile(filepath.Join(*root, rel)) }
		col, err := read(collectionRecord)
		if err != nil {
			return fail("%v", err)
		}
		reg, err := read(registrationRecord)
		if err != nil {
			return fail("%v", err)
		}
		man, err := read(committedManifest)
		if err != nil {
			return fail("%v", err)
		}
		ev, err := readArchive(*archive, *sum)
		if err != nil {
			return fail("%v", err)
		}
		base, err = build(ev, Options{ToolsCommit: *tools, AdmitSession: *admit, CompareSession: *compare,
			CommittedManifest: man, Collection: string(col), Registration: string(reg)})
		if err != nil {
			return fail("%v", err)
		}
	}
	if *check {
		if *out != "" || *record != "" {
			return fail("-check writes nothing: -out and -record do not apply")
		}
		return runCheck(*root, base, stderr)
	}
	if !withArchive || *out == "" {
		return fail("usage: -archive … -out DIR [-record FILE], or -check")
	}
	d, err := derive(base.Registration, base.Targets, base.Comparisons)
	if err != nil {
		return fail("%v", err)
	}
	base.Findings = append(base.Findings, d.Findings...)
	sortFindings(base.Findings)
	// The derivation's findings are in findings.tsv; the derived tables are
	// computed from the base tables as a reader would recompute them.
	var spliced string
	if *record != "" {
		doc, err := os.ReadFile(*record)
		if err != nil {
			return fail("%v", err)
		}
		spliced, err = spliceBlocks(string(doc), renderBlocks(base, d))
		if err != nil {
			return fail("record: %v", err)
		}
	}
	// What is written must read back under the column contract: the
	// tables are validated before anything is written, so a generate run
	// never leaves tables its own -check refuses.
	tables := baseTables(base)
	for i, s := range baseSchemas() {
		if err := s.validate(tables[i].rows); err != nil {
			return fail("the generated %s breaks the column contract: %v", tables[i].name, err)
		}
	}
	if err := writeTables(*out, append(tables, derivedTables(d)...)); err != nil {
		return fail("%v", err)
	}
	if *record != "" {
		if err := os.WriteFile(*record, []byte(spliced), 0o644); err != nil {
			return fail("the tables were written; the record was not: %v", err)
		}
	}
	return reportFindings(stderr, base.Findings)
}

// runCheck is the -check mode: the committed base tables are read under the
// column contract; the derived tables and every generated block are
// regenerated from them and compared with the committed ones; with the
// archive, the base tables are regenerated and compared too.
func runCheck(root string, fromArchive *Base, stderr io.Writer) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "corpusreport: "+format+"\n", a...)
		return 2
	}
	dir := filepath.Join(root, dataDirRel)
	committed, err := readBase(dir)
	if err != nil {
		return fail("%v", err)
	}
	var differ []string
	if fromArchive != nil {
		d, err := derive(fromArchive.Registration, fromArchive.Targets, fromArchive.Comparisons)
		if err != nil {
			return fail("%v", err)
		}
		fromArchive.Findings = append(fromArchive.Findings, d.Findings...)
		sortFindings(fromArchive.Findings)
		for _, t := range baseTables(fromArchive) {
			want, err := os.ReadFile(filepath.Join(dir, t.name))
			if err != nil || !bytes.Equal(want, t.bytes()) {
				differ = append(differ, t.name+" (from the archive)")
			}
		}
		for _, f := range fromArchive.Findings {
			fmt.Fprintf(stderr, "corpusreport: finding: %s %s %s: %s\n", f.Check, f.Kind, f.Subject, f.Detail)
		}
	}
	// The committed findings.tsv holds the derivation's findings as well;
	// derive again from the committed base tables and hold it to them.
	d, err := derive(committed.Registration, committed.Targets, committed.Comparisons)
	if err != nil {
		return fail("%v", err)
	}
	for _, f := range d.Findings {
		found := false
		for _, c := range committed.Findings {
			found = found || c == f
		}
		if !found {
			differ = append(differ, "findings.tsv (the derivation finds "+f.Check+" "+f.Subject+", which the committed table lacks)")
		}
	}
	for _, t := range derivedTables(d) {
		want, err := os.ReadFile(filepath.Join(dir, t.name))
		if err != nil || !bytes.Equal(want, t.bytes()) {
			differ = append(differ, t.name)
		}
	}
	doc, err := os.ReadFile(filepath.Join(root, resultsRecord))
	if err != nil {
		return fail("%v", err)
	}
	blocks, err := checkBlocks(string(doc), renderBlocks(committed, d))
	if err != nil {
		return fail("record: %v", err)
	}
	for _, b := range blocks {
		differ = append(differ, "block "+b)
	}
	if len(differ) > 0 {
		for _, x := range differ {
			fmt.Fprintf(stderr, "corpusreport: differs: %s\n", x)
		}
		return 1
	}
	return 0
}

// reportFindings prints the findings and gives the exit status they mean.
func reportFindings(stderr io.Writer, findings []FindingRow) int {
	for _, f := range findings {
		fmt.Fprintf(stderr, "corpusreport: finding: %s %s %s: %s\n", f.Check, f.Kind, f.Subject, f.Detail)
	}
	if len(findings) > 0 {
		return 1
	}
	return 0
}
