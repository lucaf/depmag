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
// record's generated blocks in place. The base tables are first read back
// from their encoded bytes under the complete contract (every table's
// columns, its cross-cell checks and the cross-table references), and the
// derivation and the blocks are computed from what was read back, so that
// a reader of the written tables recomputes exactly what was written.
//
// Exit status of the first form:
//
//	0  written; findings.tsv is empty.
//	1  written; findings.tsv holds findings, also printed on standard
//	   error. A finding makes the evidence it touches not an input: what
//	   depends on that evidence is reported unavailable, unscored or not
//	   validated in the tables, and everything independent of it is
//	   reported. An unscored, unavailable, refused or undefined comparison
//	   is an outcome in comparisons.tsv, not an exit status.
//	2  an input or generation failure: a usage error; a record, the
//	   committed manifest or the archive that cannot be read; an archive
//	   whose digest is not -sha256, or whose layout or a decoded member the
//	   reader refuses; generated tables that break their own contract; a
//	   record whose blocks cannot be filled. Nothing is written. Or a write
//	   failure: each table is written through a temporary file renamed into
//	   place, and the message names the tables already written; a record
//	   that cannot be written after the tables were is reported as "the
//	   tables were written; the record was not".
//
// The second form writes nothing: it reads the committed base tables under
// the same contract, holds the membership table's sample to the committed
// collection record and manifest (sampleAgainstRecords), regenerates the
// derived tables and every generated block, and compares them byte for
// byte with the committed files; given the archive, it regenerates the base
// tables as well, compares them the same way and prints the archive's
// findings. Without the archive that is all it checks: the base tables
// held to the contract, to one another and to the records as far as those
// references go, and the derived tables and blocks to what the base tables
// give; a cell nothing binds, such as checker_records, is held to its type
// alone, and nothing is recomputed from the archived records. Only the
// archive check checks the tables against the authenticated archive. Exit
// 0: everything equal; 1: a difference, named on standard error; 2: a
// refusal, as above.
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
	if *check && (*out != "" || *record != "") {
		return fail("-check writes nothing: -out and -record do not apply")
	}
	if !*check && (!withArchive || *out == "") {
		return fail("usage: -archive … -out DIR [-record FILE], or -check")
	}
	var base *Base
	read := func(rel string) ([]byte, error) { return os.ReadFile(filepath.Join(*root, rel)) }
	col, err := read(collectionRecord)
	if err != nil {
		return fail("%v", err)
	}
	man, err := read(committedManifest)
	if err != nil {
		return fail("%v", err)
	}
	if withArchive {
		reg, err := read(registrationRecord)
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
		return runCheck(*root, base, man, string(col), stderr)
	}
	// What is written is what a reader reads: the tables are encoded and
	// read back under the complete contract before anything is written,
	// and the derivation and the record are computed from what was read
	// back, so a generate run never leaves tables its own -check refuses
	// or derives differently from.
	tables := baseTables(base)
	readBack, err := baseFromTables(tables)
	if err == nil {
		err = sampleAgainstRecords(readBack, man, string(col))
	}
	if err != nil {
		return fail("the generated tables break their contract; nothing was written: %v", err)
	}
	d, err := deriveBase(readBack)
	if err != nil {
		return fail("%v", err)
	}
	var spliced string
	if *record != "" {
		doc, err := os.ReadFile(*record)
		if err != nil {
			return fail("%v", err)
		}
		spliced, err = spliceBlocks(string(doc), renderBlocks(readBack, d))
		if err != nil {
			return fail("record: %v", err)
		}
	}
	if err := writeTables(*out, append(tables, derivedTables(d)...)); err != nil {
		return fail("writing the tables failed: %v", err)
	}
	if *record != "" {
		if err := writeFileAtomic(*record, []byte(spliced)); err != nil {
			return fail("the tables were written; the record was not: %v", err)
		}
	}
	return reportFindings(stderr, readBack.Findings)
}

// writeFileAtomic writes a file through a temporary file renamed into
// place, so that a failed write leaves the old file whole.
func writeFileAtomic(path string, b []byte) error {
	tmp := filepath.Join(filepath.Dir(path), "."+filepath.Base(path)+".tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// runCheck is the -check mode: the committed base tables are read under the
// column contract and their sample held to the committed records; the
// derived tables and every generated block are regenerated from them and
// compared with the committed ones; with the archive, the base tables are
// regenerated and compared too.
func runCheck(root string, fromArchive *Base, manifest []byte, collection string, stderr io.Writer) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "corpusreport: "+format+"\n", a...)
		return 2
	}
	dir := filepath.Join(root, dataDirRel)
	committed, err := readBase(dir)
	if err != nil {
		return fail("%v", err)
	}
	if err := sampleAgainstRecords(committed, manifest, collection); err != nil {
		return fail("the committed tables disagree with the committed records: %v", err)
	}
	var differ []string
	if fromArchive != nil {
		tables := baseTables(fromArchive)
		if _, err := baseFromTables(tables); err != nil {
			return fail("the tables regenerated from the archive break their contract: %v", err)
		}
		for _, t := range tables {
			want, err := os.ReadFile(filepath.Join(dir, t.name))
			if err != nil || !bytes.Equal(want, t.bytes()) {
				differ = append(differ, t.name+" (from the archive)")
			}
		}
		printFindings(stderr, fromArchive.Findings)
	}
	d, err := deriveBase(committed)
	if err != nil {
		return fail("%v", err)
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
	printFindings(stderr, findings)
	if len(findings) > 0 {
		return 1
	}
	return 0
}

// printFindings prints one line per finding, its cells encoded as the
// tables encode them, so that a detail holding a newline stays one line.
func printFindings(stderr io.Writer, findings []FindingRow) {
	for _, f := range findings {
		fmt.Fprintf(stderr, "corpusreport: finding: %s %s %s %s: %s\n", encodeCell(f.Check), encodeCell(f.Condition), encodeCell(f.Kind),
			encodeCell(f.Subject), encodeCell(f.Detail))
	}
}
