package main

import (
	"regexp"
	"strconv"
	"strings"
)

// Registration identity — targets, contexts, expected module sets, pins,
// classes, aggregate commands — is read from the committed manifest and
// nowhere else (CORPUS-REPORT-PLAN.md §9, Q1); the fidelity tests in
// internal/corpusownership/records_test.go hold that manifest to the
// collection record and the registration. Two things the manifest does not
// carry are read here from the records, by the column they sit in and
// never by line number:
//
//   - from the collection record's target table: each row's number,
//     repository and disposition, so that the rows the manifest lacks (the
//     dropped ones) are listed with their disposition, and the accepted rows
//     are checked to be exactly the manifest's;
//   - from the registration's summary table: each repository's composition
//     row and origin pool, two descriptive attributes the strata of §14.4
//     are reported by. They are not identity; nothing admits or compares
//     a document by them.
//
// Neither reading is a registration parser: no target, context, module set
// or pin is read from either record.

// mdTable is one pipe table and the `## ` heading it sits under.
type mdTable struct {
	h2     string
	header []string
	rows   [][]string
}

func splitRow(l string) ([]string, bool) {
	l = strings.TrimSpace(l)
	if !strings.HasPrefix(l, "|") || !strings.HasSuffix(l, "|") || len(l) < 2 {
		return nil, false
	}
	parts := strings.Split(l[1:len(l)-1], "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts, true
}

var separatorCell = regexp.MustCompile(`^:?-{3,}:?$`)

// parseTables reads every table outside code fences.
func parseTables(doc string) ([]mdTable, error) {
	lines := strings.Split(doc, "\n")
	var out []mdTable
	var h2 string
	fence := false
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		if strings.HasPrefix(l, "## ") {
			h2 = strings.TrimPrefix(l, "## ")
			continue
		}
		header, ok := splitRow(l)
		if !ok {
			continue
		}
		sep, sepOK := []string(nil), false
		if i+1 < len(lines) {
			sep, sepOK = splitRow(lines[i+1])
		}
		isSep := sepOK && len(sep) == len(header)
		for _, c := range sep {
			isSep = isSep && separatorCell.MatchString(c)
		}
		if !isSep {
			return nil, refuse("records", "orphan-row", "under %q: row %q belongs to no table", h2, l)
		}
		t := mdTable{h2: h2, header: header}
		j := i + 2
		for ; j < len(lines); j++ {
			cells, ok := splitRow(lines[j])
			if !ok {
				break
			}
			if len(cells) != len(header) {
				return nil, refuse("records", "cell-count", "table under %q: row %q has %d cells, the header %d", h2, lines[j], len(cells), len(header))
			}
			t.rows = append(t.rows, cells)
		}
		out = append(out, t)
		i = j - 1
	}
	return out, nil
}

// findTable returns the one table under a `## ` heading starting with h2
// whose columns are exactly header, and refuses a second table with those
// columns anywhere in the record.
func findTable(tables []mdTable, h2 string, header []string) (mdTable, error) {
	var under, anywhere []mdTable
	for _, t := range tables {
		if !equalStrings(t.header, header) {
			continue
		}
		anywhere = append(anywhere, t)
		if strings.HasPrefix(t.h2, h2) {
			under = append(under, t)
		}
	}
	if len(under) == 0 {
		return mdTable{}, refuse("records", "table-absent", "no table with columns %q under a heading %q", header, h2)
	}
	if len(anywhere) > 1 {
		return mdTable{}, refuse("records", "table-ambiguous", "%d tables with columns %q in the record", len(anywhere), header)
	}
	return under[0], nil
}

var (
	targetTableHeader = []string{"No.", "Repository", "Workdir / pattern", "Matched package import path(s)",
		"Module", "`go.mod`", "Disposition", "Command"}
	summaryHeader = []string{"#", "Repository", "Composition row (owner's)", "Alternative row (owner's)",
		"Origin pool (owner's)", "Pinned SHA (fixed for this registration)", "Vendors at the pin; cache priming", "Section"}

	repoName   = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)
	ownerRepo  = regexp.MustCompile("^`([a-z0-9][a-z0-9.-]*)/([a-z0-9][a-z0-9.-]*)`$")
	originPool = regexp.MustCompile(`^(landscape|awesome-go)\b`)
)

// dispositions is every disposition the accepted target table may carry and
// whether it admits the row to collection, as records_test.go has them.
var dispositions = map[string]bool{
	"MATCH":                 true,
	"MATCH (supplement)":    true,
	"DROPPED (unbuildable)": false,
}

// RecordRow is one row of the collection record's target table: its number,
// repository and disposition, and nothing else.
type RecordRow struct {
	Row         int
	Repo        string
	Disposition string
	Accepted    bool
}

// ID is the runner's target name for the row.
func (r RecordRow) ID() string { return r.Repo + "-" + twoDigits(r.Row) }

func twoDigits(n int) string {
	s := strconv.Itoa(n)
	if len(s) < 2 {
		s = "0" + s
	}
	return s
}

// recordRows reads the collection record's target table.
func recordRows(collection string) ([]RecordRow, error) {
	tables, err := parseTables(collection)
	if err != nil {
		return nil, err
	}
	t, err := findTable(tables, "Target preflight", targetTableHeader)
	if err != nil {
		return nil, err
	}
	var out []RecordRow
	seen := map[int]bool{}
	for _, c := range t.rows {
		n, err := strconv.Atoi(c[0])
		if err != nil || n <= 0 {
			return nil, refuse("records", "row-number", "row number %q is not a positive number", c[0])
		}
		if seen[n] {
			return nil, refuse("records", "row-duplicate", "row %d appears twice", n)
		}
		seen[n] = true
		if !repoName.MatchString(c[1]) {
			return nil, refuse("records", "row-repository", "row %d's repository %q is malformed", n, c[1])
		}
		accepted, known := dispositions[c[6]]
		if !known {
			return nil, refuse("records", "row-disposition", "row %d has unrecognised disposition %q", n, c[6])
		}
		out = append(out, RecordRow{Row: n, Repo: c[1], Disposition: c[6], Accepted: accepted})
	}
	if len(out) == 0 {
		return nil, refuse("records", "rows-empty", "the target table has no rows")
	}
	return out, nil
}

// SummaryRow is a repository's two descriptive attributes from the
// registration's summary table.
type SummaryRow struct{ Composition, Origin string }

// summaryRows reads the registration's summary table, by repository name.
func summaryRows(registration string) (map[string]SummaryRow, error) {
	tables, err := parseTables(registration)
	if err != nil {
		return nil, err
	}
	st, err := findTable(tables, "Summary", summaryHeader)
	if err != nil {
		return nil, err
	}
	out := map[string]SummaryRow{}
	for _, c := range st.rows {
		or, pool := ownerRepo.FindStringSubmatch(c[1]), originPool.FindStringSubmatch(c[4])
		if or == nil {
			return nil, refuse("records", "summary-repository", "summary row's repository %q is malformed", c[1])
		}
		if pool == nil {
			return nil, refuse("records", "summary-pool", "summary row %s's origin pool %q is malformed", or[2], c[4])
		}
		if c[2] == "" {
			return nil, refuse("records", "summary-composition", "summary row %s states no composition row", or[2])
		}
		if _, dup := out[or[2]]; dup {
			return nil, refuse("records", "summary-duplicate", "repository %s is registered twice", or[2])
		}
		out[or[2]] = SummaryRow{Composition: c[2], Origin: pool[1]}
	}
	return out, nil
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
