package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"
)

// The committed tables and the record that reports them. The archive is the
// owner's evidence and is not in the repository, so `make check` always
// regenerates the derived tables and every generated block from the
// committed base tables and holds the committed files to them; with
// DEPMAG_COLLECT_ROOT set it regenerates the base tables from the archive
// as well, and an absent or wrong archive then fails rather than skips.

const (
	dataDir    = "../../docs/implementation/corpus-data"
	resultsDoc = "../../docs/implementation/CORPUS-RESULTS.md"
	collectDoc = "../../docs/implementation/CORPUS-COLLECTION.md"
	moduleRoot = "../.."

	// The archive's identity, as the record's Reproduction block names it.
	archiveName   = "ownership-20261016T164700Z.tar.gz"
	archiveSHA256 = "0b871d19e044d3a9da2ee907d34c2e1865f23f9237498c128e48214d512ce5b4"
	toolsCommit   = "09bfd0ffa32431d9c381cb6374277794c3d75a56"
	admitSession  = "20261016T164124Z-admit-86858"
	compareSess   = "20261016T164347Z-compare-87421"
)

func readFile(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestCommittedRecordFollowsFromCommittedTables is the command's -check
// mode without the archive: the committed base tables read under the column
// contract, the derived tables and every generated block regenerated from
// them and compared byte for byte with what is committed.
func TestCommittedRecordFollowsFromCommittedTables(t *testing.T) {
	var stderr bytes.Buffer
	if code := run([]string{"-check", "-root", moduleRoot}, &stderr); code != 0 {
		t.Fatalf("-check exited %d:\n%s", code, stderr.String())
	}
}

// TestEveryGeneratedBlockIsInTheRecord: the record shows every block the
// command generates, once, and no block the command does not generate.
func TestEveryGeneratedBlockIsInTheRecord(t *testing.T) {
	committed, err := readBase(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	d, err := deriveBase(committed)
	if err != nil {
		t.Fatal(err)
	}
	spans, _, err := blockSpans(string(readFile(t, resultsDoc)))
	if err != nil {
		t.Fatal(err)
	}
	blocks := renderBlocks(committed, d)
	for name := range blocks {
		if _, ok := spans[name]; !ok {
			t.Errorf("the record has no generated block %q", name)
		}
	}
	for name := range spans {
		if _, ok := blocks[name]; !ok {
			t.Errorf("the record's block %q is not generated", name)
		}
	}
}

func checkArgs(root string) []string {
	return []string{"-check", "-root", moduleRoot, "-archive", filepath.Join(root, "runs", archiveName), "-sha256", archiveSHA256,
		"-tools-commit", toolsCommit, "-admission-session", admitSession, "-comparison-session", compareSess}
}

// compareWithArchive runs -check with the archive under root/runs. Any
// failure is an error: an absent archive, one whose digest differs, a
// refusal, or a table or block that differs.
func compareWithArchive(root string) error {
	var stderr bytes.Buffer
	if code := run(checkArgs(root), &stderr); code != 0 {
		return fmt.Errorf("-check with the archive exited %d: %s", code, stderr.String())
	}
	return nil
}

// TestCommittedTablesFollowFromTheArchive runs the check against the
// archive under DEPMAG_COLLECT_ROOT and requires every committed table and
// block byte for byte. With the variable unset it is skipped, and says so;
// with it set it runs, and an absent or invalid archive under that root
// fails it.
func TestCommittedTablesFollowFromTheArchive(t *testing.T) {
	root, set := os.LookupEnv("DEPMAG_COLLECT_ROOT")
	if !set {
		t.Skip("DEPMAG_COLLECT_ROOT is unset: archive-backed verification skipped")
	}
	if err := compareWithArchive(root); err != nil {
		t.Fatal(err)
	}
	t.Logf("archive-backed verification ran against %s under DEPMAG_COLLECT_ROOT", archiveName)
}

// TestArchiveComparisonFailsClosed: an absent archive, and one whose bytes
// are not the archive's, are errors, not skips.
func TestArchiveComparisonFailsClosed(t *testing.T) {
	empty := t.TempDir()
	if err := compareWithArchive(empty); err == nil {
		t.Error("an absent archive was accepted")
	}
	bad := t.TempDir()
	if err := os.MkdirAll(filepath.Join(bad, "runs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bad, "runs", archiveName), newFixture().tarball(t), 0o444); err != nil {
		t.Fatal(err)
	}
	if err := compareWithArchive(bad); err == nil || !strings.Contains(err.Error(), "archive SHA-256 is") {
		t.Errorf("an archive with other bytes was accepted: %v", err)
	}
}

// childGuard marks a child `go test` this file starts, so that the child
// never starts another.
const childGuard = "DEPMAG_CORPUSREPORT_ARCHIVE_CHILD"

// TestArchiveTestFailsWithoutItsArchive runs TestCommittedTablesFollowFromTheArchive
// alone in a child `go test`, with DEPMAG_COLLECT_ROOT set to a directory
// holding no archive and to one holding other bytes under the archive's
// name, and requires the named test's FAIL line and a non-zero exit from
// each.
func TestArchiveTestFailsWithoutItsArchive(t *testing.T) {
	if os.Getenv(childGuard) != "" {
		t.Skip("inside the child run")
	}
	if testing.Short() {
		t.Skip("-short: the child go test is not run")
	}
	missing := t.TempDir()
	invalid := t.TempDir()
	if err := os.MkdirAll(filepath.Join(invalid, "runs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(invalid, "runs", archiveName), newFixture().tarball(t), 0o444); err != nil {
		t.Fatal(err)
	}
	for name, root := range map[string]string{"missing": missing, "invalid": invalid} {
		cmd := exec.Command("go", "test", "-count=1", "-v", "-run", "^TestCommittedTablesFollowFromTheArchive$", ".")
		cmd.Env = append(os.Environ(), "DEPMAG_COLLECT_ROOT="+root, childGuard+"=1")
		out, err := cmd.CombinedOutput()
		exit, ok := err.(*exec.ExitError)
		if err != nil && !ok {
			t.Fatalf("%s archive: the child go test did not run: %v", name, err)
		}
		if err == nil || exit.ExitCode() == 0 {
			t.Errorf("%s archive: the child go test exited 0:\n%s", name, out)
		}
		if !strings.Contains(string(out), "--- FAIL: TestCommittedTablesFollowFromTheArchive") {
			t.Errorf("%s archive: the child does not report TestCommittedTablesFollowFromTheArchive as failed:\n%s", name, out)
		}
	}
}

// TestNoMachineLocalPathInTheTables: no committed table, the record or the
// collection record's appended section carries a machine-local path.
func TestNoMachineLocalPathInTheTables(t *testing.T) {
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	local := regexp.MustCompile(`/Users/|/home/|/tmp/|/private/|/var/folders/`)
	for _, e := range entries {
		if local.Match(readFile(t, filepath.Join(dataDir, e.Name()))) {
			t.Errorf("%s carries a machine-local path", e.Name())
		}
	}
	if local.Match(readFile(t, resultsDoc)) {
		t.Error("CORPUS-RESULTS.md carries a machine-local path")
	}
	col := string(readFile(t, collectDoc))
	if _, appended, ok := strings.Cut(col, "\n## Ownership collection — owner run, 2026-10-16\n"); !ok {
		t.Error("CORPUS-COLLECTION.md has no ownership collection section")
	} else if local.MatchString(appended) {
		t.Error("the ownership collection section carries a machine-local path")
	}
}

// reproduction is the record's fenced block under "## Reproduction", one
// command per line once continuations are joined.
func reproduction(t *testing.T) []string {
	t.Helper()
	doc := string(readFile(t, resultsDoc))
	_, rest, ok := strings.Cut(doc, "\n## Reproduction\n")
	if !ok {
		t.Fatal("CORPUS-RESULTS.md has no Reproduction section")
	}
	_, block, ok := strings.Cut(rest, "```sh\n")
	if !ok {
		t.Fatal("the Reproduction section has no sh block")
	}
	block, _, _ = strings.Cut(block, "```")
	var cmds []string
	for _, l := range strings.Split(strings.ReplaceAll(block, "\\\n", " "), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			cmds = append(cmds, strings.Join(strings.Fields(l), " "))
		}
	}
	return cmds
}

// TestDocumentedReproduction reads the record's commands, checks that the
// identities they name are the ones the tests verify, builds the program as
// the record says, and runs the check the record gives without the archive.
func TestDocumentedReproduction(t *testing.T) {
	cmds := reproduction(t)
	want := []string{
		"go build -o \"$BIN\" ./internal/corpusreport",
		"\"$BIN\" -archive \"$COLLECT_ROOT/runs/" + archiveName + "\" -sha256 " + archiveSHA256 +
			" -tools-commit " + toolsCommit + " -admission-session " + admitSession + " -comparison-session " + compareSess +
			" -out docs/implementation/corpus-data -record docs/implementation/CORPUS-RESULTS.md",
		"\"$BIN\" -check",
		"\"$BIN\" -check -archive \"$COLLECT_ROOT/runs/" + archiveName + "\" -sha256 " + archiveSHA256 +
			" -tools-commit " + toolsCommit + " -admission-session " + admitSession + " -comparison-session " + compareSess,
	}
	if strings.Join(cmds, "\n") != strings.Join(want, "\n") {
		t.Fatalf("the Reproduction block reads\n%s\nwant\n%s", strings.Join(cmds, "\n"), strings.Join(want, "\n"))
	}
	arch := string(readFile(t, filepath.Join(dataDir, "archive.tsv")))
	if !strings.Contains(arch, "archive_sha256\t"+archiveSHA256+"\n") {
		t.Error("archive.tsv does not record the archive SHA-256 the command verifies")
	}
	bin := filepath.Join(t.TempDir(), "corpusreport")
	build := exec.Command("go", "build", "-o", bin, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	check := exec.Command(bin, "-check")
	check.Dir = moduleRoot
	if out, err := check.CombinedOutput(); err != nil {
		t.Fatalf("the documented check failed: %v\n%s", err, out)
	}
}

// TestGenerationIsDeterministic: generating twice from one store gives the
// same tables and blocks.
func TestGenerationIsDeterministic(t *testing.T) {
	f := hwSpec().render()
	var first, second []byte
	for i, out := range []*[]byte{&first, &second} {
		b := f.build(t)
		d, err := deriveBase(b)
		if err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		for _, tb := range append(baseTables(b), derivedTables(d)...) {
			buf.Write(tb.bytes())
		}
		blocks := renderBlocks(b, d)
		for _, k := range sortedKeysString(blocks) {
			buf.WriteString(k + "\n" + blocks[k])
		}
		*out = buf.Bytes()
		_ = i
	}
	if !bytes.Equal(first, second) {
		t.Error("two generations from one store differ")
	}
}

// TestSpliceAndCheckBlocks: blocks are filled between their markers and
// checked against regeneration; a marker with no generated block, a block
// with no marker, and a changed cell are each reported.
func TestSpliceAndCheckBlocks(t *testing.T) {
	doc := "# R\n\n<!-- generated: a -->\nold\n<!-- end: a -->\n\ntext\n\n<!-- generated: b -->\n<!-- end: b -->\n"
	blocks := map[string]string{"a": "| x |\n", "b": "line\n"}
	got, err := spliceBlocks(doc, blocks)
	if err != nil {
		t.Fatal(err)
	}
	if want := "# R\n\n<!-- generated: a -->\n| x |\n<!-- end: a -->\n\ntext\n\n<!-- generated: b -->\nline\n<!-- end: b -->\n"; got != want {
		t.Errorf("spliced:\n%s\nwant:\n%s", got, want)
	}
	if differ, err := checkBlocks(got, blocks); err != nil || len(differ) != 0 {
		t.Errorf("the spliced record differs: %v %v", differ, err)
	}
	if differ, _ := checkBlocks(doc, blocks); strings.Join(differ, ",") != "a,b" {
		t.Errorf("the old record's differences %v, want a,b", differ)
	}
	if _, err := spliceBlocks(doc, map[string]string{"a": "x\n"}); err == nil {
		t.Error("a marker with no generated block was accepted")
	}
	if _, err := spliceBlocks(doc, map[string]string{"a": "x\n", "b": "y\n", "c": "z\n"}); err == nil {
		t.Error("a generated block with no marker was accepted")
	}
	if differ, _ := checkBlocks(got, map[string]string{"a": "| x |\n", "b": "line\n", "c": "z\n"}); strings.Join(differ, ",") != "c (not in the record)" {
		t.Errorf("a missing marker is reported as %v", differ)
	}
	if _, _, err := blockSpans("<!-- generated: a -->\nno end\n"); err == nil {
		t.Error("an unterminated block was accepted")
	}
}

// retainedDir holds the tables of candidate/corpus-report at e6793a69,
// frozen as comparison fixtures (testdata/retained-e6793a69/PROVENANCE.md).
const retainedDir = "testdata/retained-e6793a69"

// TestRegressionAgainstRetainedTables (plan §6 and §9, Q3) compares the
// committed tables with the retained ones: byte for byte where the format
// is unchanged, by named quantities where it changed. Every difference is
// one listed here; any other fails.
//
// Explained differences:
//
//   - aggregates.tsv: the retained table printed `0` in
//     roots_retaining_via_local for the three rows with no available
//     aggregate (viper, testify, cert-manager), where external_packages and
//     direct_roots were already `-`. The new table prints `-` in all three,
//     under the column contract, since no aggregate document was read for
//     those rows. Every other cell is equal.
//   - membership.tsv: the new table carries the per-purpose columns of plan
//     §5 (S2): readable, rerun_attempts, configured_attempts,
//     configured_first, other_purpose_attempts, unreadable_attempts. The
//     retained columns, by name, are equal cell for cell in every row; the
//     new columns on this archive read: readable true, rerun_attempts 0,
//     configured_attempts = configured_reruns, configured_first 0,
//     other_purpose_attempts 0, unreadable_attempts 0 in every row with
//     attempts, as the attempt-purposes block of the record states from the
//     same table.
//   - tools.tsv and attempts.tsv are new (plan §9, Q6) and have no retained
//     counterpart.
//
// Explained differences added at the repair of 254b408, each presentation
// only; no count, rate, ratio or band differs:
//
//   - sessions.tsv: started_utc and ended_utc carry the fractional seconds
//     the session records hold, so that sessions starting in one second
//     are ordered as they ran; truncated to the second, each time is the
//     retained one, and every other cell is equal.
//   - configs.tsv: the retained `authority` column, a classification the
//     report made by matching words in the archived text, is replaced by
//     `authority_text`, the archived text itself with each host path
//     reduced to its base name; every other column is equal by name.
//   - repositories.tsv: the new `validated_targets` column, the targets
//     whose surface the command validated, equals `admitted_targets` in
//     every row of this archive; every retained column is equal by name.
//   - strata.tsv: the new `descriptive` column marks the groups of fewer
//     than four repositories (§14.4); the sensitivity cell reads "1
//     repository" where the retained one read "1 repositories"; every
//     other cell is equal by name.
//
// Explained differences added at the repair of 095b9f8, each a new column
// whose every cell on this archive is "-"; strata.tsv is byte for byte the
// one 095b9f8 committed, so no stratum's membership, size or descriptive
// label changed:
//
//   - repositories.tsv: `configuration_unknown_targets`, the admitted
//     targets whose configuration use validated evidence does not
//     establish; none here.
//   - comparisons.tsv: `checker_warnings`, the warnings an authenticated
//     run carried; none here.
//
// Explained difference added at the repair of 99feb48: strata.tsv's
// `configuration` labels name the separated reading by its operational
// definition. "mixed: " becomes "split: " and "homogeneous: configured" and
// "homogeneous: unconfigured" become "homogeneous: configuration present"
// and "homogeneous: configuration absent"; the parts' labels and every other
// cell, membership, size and descriptive label included, are unchanged.
//
// Explained differences added at the repair of 2b52978; no count, rate,
// ratio, band, membership, size or descriptive label differs:
//
//   - strata.tsv: five new columns give, beside each denominator, the
//     stratum's admitted repositories and targets and the preflight-passing
//     repositories and patterns of the population it is drawn from
//     (ADR-0005, point 4); on this archive the two agree wherever the
//     population is the stratum itself.
//   - criteria.tsv: each denominator is followed by the same two counts of
//     its stratum, as strata.tsv gives them; the denominator itself is the
//     retained one.
//   - configs.tsv: `parses_as_configuration`, whether the bytes parse as a
//     configuration, so that an empty rule list from bytes that do not is
//     not read as an empty policy; true in every row here.
//
// Explained differences added at the repair of 81ccf7c, each a new column;
// no retained cell, figure, membership, size or label differs:
//
//   - membership.tsv: `admission_state` and `admitted_attempt`, the
//     admission assessment's two facts; on this archive every collected row
//     is admitted with its latest attempt, and the dropped row has neither.
//   - repositories.tsv: `undetermined_admission_targets`; none here.
//   - strata.tsv: `admission_undetermined`, the repositories named beside a
//     stratum and counted in none; none here.
//
// Explained difference added at the repair of 7fa3205, a new column; no
// retained cell, figure, membership, size or label differs:
//
//   - membership.tsv: `comparison_admission`, the status the comparison
//     session's own reassessment recorded in a target's disposition; on
//     this archive every collected row's gives eligible, and the dropped
//     row has no disposition.
func TestRegressionAgainstRetainedTables(t *testing.T) {
	for _, name := range []string{"archive.tsv", "registration.tsv", "targets.tsv", "configurations.tsv",
		"findings.tsv", "sensitivity.tsv"} {
		if !bytes.Equal(readFile(t, filepath.Join(dataDir, name)), readFile(t, filepath.Join(retainedDir, name))) {
			t.Errorf("%s differs from the retained table and the difference is not an explained one", name)
		}
	}
	// The four tables whose format changed: every retained column equal by
	// name, but for the one explained change each.
	byName := func(name string, explain func(col, o, n string, row []string, now tsvTable) bool, newCols ...string) tsvTable {
		old := parseTSV(readFile(t, filepath.Join(retainedDir, name)))
		now := parseTSV(readFile(t, filepath.Join(dataDir, name)))
		if len(old.rows) != len(now.rows) || len(now.header) != len(old.header)+len(newCols)-countIn(old.header, "authority") {
			t.Fatalf("%s: %d rows and %d columns, retained %d and %d", name, len(now.rows), len(now.header), len(old.rows), len(old.header))
		}
		for _, c := range newCols {
			if now.col(c) < 0 {
				t.Errorf("%s has no column %s", name, c)
			}
		}
		for i := range old.rows {
			if old.rows[i][0] != now.rows[i][0] {
				t.Fatalf("%s row %d: retained %q, now %q", name, i+2, old.rows[i][0], now.rows[i][0])
			}
			for _, col := range old.header {
				nc := col
				if col == "authority" {
					nc = "authority_text"
				}
				o, n := old.rows[i][old.col(col)], now.rows[i][now.col(nc)]
				if o != n && !explain(col, o, n, now.rows[i], now) {
					t.Errorf("%s row %s %s: retained %q, now %q, not an explained difference", name, now.rows[i][0], col, o, n)
				}
			}
		}
		return now
	}
	byName("sessions.tsv", func(col, o, n string, _ []string, _ tsvTable) bool {
		ot, err1 := time.Parse(time.RFC3339, o)
		nt, err2 := time.Parse(time.RFC3339Nano, n)
		return (col == "started_utc" || col == "ended_utc") && err1 == nil && err2 == nil && nt.Truncate(time.Second).Equal(ot)
	})
	cf := byName("configs.tsv", func(col, o, n string, _ []string, _ tsvTable) bool {
		return col == "authority" && strings.HasPrefix(o, "relayed: ") == strings.Contains(n, "session conversation") && !strings.Contains(n, "/tmp/")
	}, "authority_text", "parses_as_configuration")
	for _, r := range cf.rows {
		if v := r[cf.col("parses_as_configuration")]; v != "true" {
			t.Errorf("configs.tsv %s: parses_as_configuration %q", r[0], v)
		}
	}
	rp := byName("repositories.tsv", func(string, string, string, []string, tsvTable) bool { return false }, "validated_targets", "configuration_unknown_targets",
		"undetermined_admission_targets")
	for _, r := range rp.rows {
		if v := r[rp.col("undetermined_admission_targets")]; v != "-" {
			t.Errorf("repositories.tsv %s: undetermined_admission_targets %q on an archive where every admission is established", r[0], v)
		}
	}
	for _, r := range rp.rows {
		if v := r[rp.col("configuration_unknown_targets")]; v != "-" {
			t.Errorf("repositories.tsv %s: configuration_unknown_targets %q on an archive where every use is established", r[0], v)
		}
	}
	co := byName("comparisons.tsv", func(string, string, string, []string, tsvTable) bool { return false }, "checker_warnings")
	for _, r := range co.rows {
		if v := r[co.col("checker_warnings")]; v != "-" {
			t.Errorf("comparisons.tsv %s: checker_warnings %q on an archive with no warned run", r[0], v)
		}
	}
	for _, r := range rp.rows {
		if r[rp.col("validated_targets")] != r[rp.col("admitted_targets")] {
			t.Errorf("repositories.tsv %s: validated %s of %s admitted", r[0], r[rp.col("validated_targets")], r[rp.col("admitted_targets")])
		}
	}
	st := byName("strata.tsv", func(col, o, n string, _ []string, _ tsvTable) bool {
		if col == "configuration" {
			relabel := strings.NewReplacer("homogeneous: configured", "homogeneous: configuration present",
				"homogeneous: unconfigured", "homogeneous: configuration absent")
			if rest, ok := strings.CutPrefix(o, "mixed: "); ok {
				return n == "split: "+rest
			}
			return relabel.Replace(o) == n
		}
		return col == "sensitivity" && strings.Replace(o, "N/A: 1 repositories ", "N/A: 1 repository ", 1) == n
	}, "descriptive", "admitted_repositories", "admitted_targets", "preflight_population", "preflight_repositories", "preflight_targets", "admission_undetermined")
	for _, r := range st.rows {
		if v := r[st.col("admission_undetermined")]; v != "-" {
			t.Errorf("strata.tsv %s: admission_undetermined %q", r[0], v)
		}
	}
	beside := map[string]string{}
	for _, r := range st.rows {
		c := func(name string) string { return r[st.col(name)] }
		of := ""
		if c("preflight_population") != r[0] {
			of = " of " + c("preflight_population") + ", the population it is drawn from"
		} else if c("admitted_repositories") != c("preflight_repositories") || c("admitted_targets") != c("preflight_targets") {
			t.Errorf("strata.tsv %s: admitted %s and %s, preflight-passing %s and %s, on an archive where they agree", r[0],
				c("admitted_repositories"), c("admitted_targets"), c("preflight_repositories"), c("preflight_targets"))
		}
		beside[r[0]] = ", beside " + c("admitted_repositories") + " repositories and " + c("admitted_targets") + " targets admitted, and " +
			c("preflight_repositories") + " repositories and " + c("preflight_targets") + " targets preflight-passing" + of
	}
	byName("criteria.tsv", func(col, o, n string, row []string, _ tsvTable) bool {
		return col == "denominator" && n == o+beside[row[0]]
	})
	for _, r := range st.rows {
		members := len(strings.Split(r[st.col("repositories")], ","))
		if want := map[bool]string{true: "yes", false: "no"}[members < 4]; r[st.col("descriptive")] != want {
			t.Errorf("strata.tsv %s: descriptive %s with %d repositories", r[0], r[st.col("descriptive")], members)
		}
	}
	// aggregates.tsv: equal except the one explained cell.
	old := parseTSV(readFile(t, filepath.Join(retainedDir, "aggregates.tsv")))
	now := parseTSV(readFile(t, filepath.Join(dataDir, "aggregates.tsv")))
	if strings.Join(old.header, "\t") != strings.Join(now.header, "\t") || len(old.rows) != len(now.rows) {
		t.Fatalf("aggregates.tsv: headers or row counts differ")
	}
	for i := range old.rows {
		for j, col := range old.header {
			o, n := old.rows[i][j], now.rows[i][j]
			if o == n {
				continue
			}
			if col == "roots_retaining_via_local" && o == "0" && n == "-" && map[string]bool{"viper": true, "testify": true, "cert-manager": true}[now.rows[i][0]] {
				continue
			}
			t.Errorf("aggregates.tsv row %s %s: retained %q, now %q", now.rows[i][0], col, o, n)
		}
	}
	// membership.tsv: the retained columns equal by name, row for row.
	old = parseTSV(readFile(t, filepath.Join(retainedDir, "membership.tsv")))
	now = parseTSV(readFile(t, filepath.Join(dataDir, "membership.tsv")))
	if len(old.rows) != len(now.rows) {
		t.Fatalf("membership.tsv: %d retained rows, %d now", len(old.rows), len(now.rows))
	}
	for i := range old.rows {
		for _, col := range old.header {
			if o, n := old.rows[i][old.col(col)], now.rows[i][now.col(col)]; o != n {
				t.Errorf("membership.tsv row %s %s: retained %q, now %q", now.rows[i][0], col, o, n)
			}
		}
		state, attempt := now.rows[i][now.col("admission_state")], now.rows[i][now.col("admitted_attempt")]
		if collected := now.rows[i][now.col("record_disposition")] != "DROPPED (unbuildable)"; collected && (state != "admitted" || attempt != now.rows[i][now.col("latest_attempt")]) ||
			!collected && (state != "-" || attempt != "-") {
			t.Errorf("membership.tsv row %s: admission_state %q, admitted_attempt %q", now.rows[i][0], state, attempt)
		}
		if c, collected := now.rows[i][now.col("comparison_admission")], now.rows[i][now.col("record_disposition")] != "DROPPED (unbuildable)"; collected && c != "eligible" || !collected && c != "-" {
			t.Errorf("membership.tsv row %s: comparison_admission %q", now.rows[i][0], c)
		}
		if now.rows[i][now.col("readable")] != "true" || now.rows[i][now.col("unreadable_attempts")] != "0" {
			t.Errorf("membership.tsv row %s: readable %q, unreadable %q", now.rows[i][0], now.rows[i][now.col("readable")], now.rows[i][now.col("unreadable_attempts")])
		}
		if now.rows[i][now.col("attempts")] != "0" && (now.rows[i][now.col("rerun_attempts")] != "0" || now.rows[i][now.col("configured_first")] != "0" ||
			now.rows[i][now.col("other_purpose_attempts")] != "0" || now.rows[i][now.col("configured_attempts")] != now.rows[i][now.col("configured_reruns")]) {
			t.Errorf("membership.tsv row %s: the new columns read %v", now.rows[i][0], now.rows[i])
		}
	}
	// The frozen copies are what PROVENANCE.md says they are.
	prov := string(readFile(t, filepath.Join(retainedDir, "PROVENANCE.md")))
	for _, name := range []string{"archive.tsv", "sessions.tsv", "membership.tsv", "registration.tsv", "targets.tsv", "configurations.tsv", "configs.tsv",
		"aggregates.tsv", "comparisons.tsv", "findings.tsv", "repositories.tsv", "strata.tsv", "sensitivity.tsv", "criteria.tsv"} {
		sum := sha256Hex(readFile(t, filepath.Join(retainedDir, name)))
		if !strings.Contains(prov, sum+"  "+name) {
			t.Errorf("PROVENANCE.md does not record %s's digest %s", name, sum)
		}
	}
}

func countIn(xs []string, x string) int {
	n := 0
	for _, y := range xs {
		if y == x {
			n++
		}
	}
	return n
}

type tsvTable struct {
	header []string
	rows   [][]string
}

func (t tsvTable) col(name string) int {
	for i, h := range t.header {
		if h == name {
			return i
		}
	}
	return -1
}

func parseTSV(b []byte) tsvTable {
	lines := strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
	out := tsvTable{header: strings.Split(lines[0], "\t")}
	for _, l := range lines[1:] {
		out.rows = append(out.rows, strings.Split(l, "\t"))
	}
	return out
}

// TestConfigurationAuthorityEvidence (plan §4.5): with the archive present,
// external-secrets' evidence file cites the registration's ruling of
// 2026-10-13, which the registration carries under its own heading, and the
// other eight evidence files state a conversation approval. This holds the
// record's description of the archived text to that text; it authenticates
// no approval, and the report derives nothing from the words: the eight
// approvals are relayed statements, recorded as the archive gives them
// (configs.tsv, authority_text). Without the archive the test is skipped;
// with DEPMAG_COLLECT_ROOT set to a root without the archive it fails.
func TestConfigurationAuthorityEvidence(t *testing.T) {
	root, set := os.LookupEnv("DEPMAG_COLLECT_ROOT")
	if !set {
		t.Skip("DEPMAG_COLLECT_ROOT is unset: archive-backed verification skipped")
	}
	ev, err := readArchive(filepath.Join(root, "runs", archiveName), archiveSHA256)
	if err != nil {
		t.Fatal(err)
	}
	reg := string(readFile(t, filepath.Join(moduleRoot, registrationRecord)))
	const heading = "### Ownership configuration — authorship **Ruled by the owner** (2026-10-13); need not established"
	if !strings.Contains(reg, heading) {
		t.Error("the registration no longer carries external-secrets' ruling heading of 2026-10-13")
	}
	// The heading's text, emphasis aside, as the evidence file quotes it.
	quoted := strings.ReplaceAll(strings.TrimPrefix(strings.SplitN(heading, ";", 2)[0], "### "), "**", "")
	var relayed []string
	committed := 0
	for _, d := range ev.subjects("configs") {
		var e ConfigEvidence
		if err := strict(ev.Files["configs/"+d+"/evidence.json"], &e); err != nil {
			t.Fatal(err)
		}
		switch {
		case e.Repository == "external-secrets":
			committed++
			if !strings.Contains(e.Authority, "CORPUS-REGISTRATION.md") || !strings.Contains(e.Authority, `"`+quoted+`"`) {
				t.Errorf("external-secrets' evidence does not quote the registration's heading %q: %q", quoted, e.Authority)
			}
		default:
			relayed = append(relayed, e.Repository)
			if !strings.Contains(e.Authority, "session conversation") || !strings.Contains(e.Authority, "2026-10-16") {
				t.Errorf("%s's evidence does not state a conversation approval of 2026-10-16: %q", e.Repository, e.Authority)
			}
		}
	}
	sort.Strings(relayed)
	// Plan §4.5: the eight configurations resting on the relayed approval.
	if want := "argo-cd,cert-manager,etcd,gatekeeper,jaeger,loki,nomad,rook"; committed != 1 || strings.Join(relayed, ",") != want {
		t.Errorf("committed %d, relayed %v; want external-secrets alone and %s", committed, relayed, want)
	}
}
