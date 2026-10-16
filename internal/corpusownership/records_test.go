package main

import (
	"fmt"
	"os"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// This file makes the manifest's fidelity to the records executable. The
// expected side is parsed from docs/implementation/CORPUS-COLLECTION.md and
// docs/implementation/CORPUS-REGISTRATION.md each time the test runs; no
// second list of targets is written here. Tables are found by the heading
// they sit under and their exact columns, never by line number.

const (
	collectionRecord   = "../../docs/implementation/CORPUS-COLLECTION.md"
	registrationRecord = "../../docs/implementation/CORPUS-REGISTRATION.md"
	specRecord         = "../../spec/depmag_spec.md"
)

// mdTable is one pipe table and the headings it sits under.
type mdTable struct {
	h2, h3 string
	header []string
	rows   [][]string
	line   int
}

// splitRow splits a `| a | b |` line into trimmed cells.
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

// parseTables reads every table. A table is a header row, a separator row,
// and the rows after it up to the first line that is not a row. A row whose
// cell count differs from the header's is an error, never skipped.
func parseTables(doc string) ([]mdTable, error) {
	lines := strings.Split(doc, "\n")
	var out []mdTable
	var h2, h3 string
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
		switch {
		case strings.HasPrefix(l, "## "):
			h2, h3 = strings.TrimPrefix(l, "## "), ""
			continue
		case strings.HasPrefix(l, "### "):
			h3 = strings.TrimPrefix(l, "### ")
			continue
		}
		header, ok := splitRow(l)
		if !ok {
			continue
		}
		// A pipe row is either a table's header or inside a table: a row
		// standing apart from any table is malformed, not skipped.
		sep, sepOK := []string(nil), false
		if i+1 < len(lines) {
			sep, sepOK = splitRow(lines[i+1])
		}
		isSep := sepOK && len(sep) == len(header)
		for _, c := range sep {
			isSep = isSep && separatorCell.MatchString(c)
		}
		if !isSep {
			return nil, fmt.Errorf("under %q: row %q belongs to no table", h2, l)
		}
		t := mdTable{h2: h2, h3: h3, header: header, line: i + 1}
		j := i + 2
		for ; j < len(lines); j++ {
			cells, ok := splitRow(lines[j])
			if !ok {
				break
			}
			if len(cells) != len(header) {
				return nil, fmt.Errorf("table under %q: row %q has %d cells, the header %d", h2, lines[j], len(cells), len(header))
			}
			t.rows = append(t.rows, cells)
		}
		out = append(out, t)
		i = j - 1
	}
	return out, nil
}

// findTable returns the one table under a `## ` heading starting with h2
// whose columns are exactly header. With unique set, no other table in the
// document may have those columns either.
func findTable(tables []mdTable, h2 string, header []string, unique bool) (mdTable, error) {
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
	switch {
	case len(under) == 0:
		return mdTable{}, fmt.Errorf("no table with columns %q under a heading %q", header, h2)
	case len(under) > 1:
		return mdTable{}, fmt.Errorf("%d tables with columns %q under %q: ambiguous", len(under), header, h2)
	case unique && len(anywhere) > 1:
		return mdTable{}, fmt.Errorf("%d tables with columns %q in the record: ambiguous", len(anywhere), header)
	}
	return under[0], nil
}

var (
	targetTableHeader = []string{"No.", "Repository", "Workdir / pattern", "Matched package import path(s)",
		"Module", "`go.mod`", "Disposition", "Command"}
	checkoutTableHeader = []string{"Repository", "`HEAD` equals the registered SHA", "`status --porcelain --ignored`",
		"`fsck`", "Case-folded duplicates", "Root `vendor/modules.txt`", "Root `go.work`"}
	coverageHeader = []string{"Repository", "Verdict", "Aggregate packages", "Resolved target packages / patterns"}
	rookHashHeader = []string{"File", "Checkout and archived copy SHA-256"}

	codeCell     = regexp.MustCompile("^`([^`]+)`$")
	workdirCell  = regexp.MustCompile("^`([^`]+)` / `([^`]+)`$")
	pinCell      = regexp.MustCompile("^`([0-9a-f]{40})`, yes$")
	repoName     = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*$`)
	sha256Cell   = regexp.MustCompile("^`([0-9a-f]{64})`$")
	coverageCell = regexp.MustCompile(`^(\d+) / (\d+)$`)
)

// dispositions is every disposition the accepted target table may carry and
// whether it admits the row to collection. The original preflight statuses,
// LOAD-ERROR and SETUP-SUSPECT, were superseded by these and are not here.
var dispositions = map[string]bool{
	"MATCH":                 true,
	"MATCH (supplement)":    true,
	"DROPPED (unbuildable)": false,
}

// recordTarget is one row of the accepted target table.
type recordTarget struct {
	Row                                           int
	Repo, Workdir, Pattern, Module, GoMod, Dispos string
	Accepted                                      bool
}

func parseTargetTable(t mdTable) ([]recordTarget, error) {
	var out []recordTarget
	seen := map[int]bool{}
	for _, c := range t.rows {
		n, err := strconv.Atoi(c[0])
		if err != nil || n <= 0 {
			return nil, fmt.Errorf("row number %q is malformed", c[0])
		}
		if seen[n] {
			return nil, fmt.Errorf("row %d appears twice", n)
		}
		seen[n] = true
		wp := workdirCell.FindStringSubmatch(c[2])
		mod := codeCell.FindStringSubmatch(c[4])
		gm := codeCell.FindStringSubmatch(c[5])
		if !repoName.MatchString(c[1]) || wp == nil || mod == nil || gm == nil {
			return nil, fmt.Errorf("row %d is malformed: %q", n, c)
		}
		accepted, known := dispositions[c[6]]
		if !known {
			return nil, fmt.Errorf("row %d has unrecognised disposition %q", n, c[6])
		}
		out = append(out, recordTarget{Row: n, Repo: c[1], Workdir: wp[1], Pattern: wp[2], Module: mod[1],
			GoMod: gm[1], Dispos: c[6], Accepted: accepted})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("the target table has no rows")
	}
	return out, nil
}

func parsePins(t mdTable) (map[string]string, error) {
	pins := map[string]string{}
	for _, c := range t.rows {
		p := pinCell.FindStringSubmatch(c[1])
		if !repoName.MatchString(c[0]) || p == nil {
			return nil, fmt.Errorf("checkout row %q is malformed or not at its registered SHA", c)
		}
		if c[2] != "empty" || c[3] != "0" {
			return nil, fmt.Errorf("checkout %s is not recorded clean", c[0])
		}
		if _, dup := pins[c[0]]; dup {
			return nil, fmt.Errorf("checkout %s appears twice", c[0])
		}
		pins[c[0]] = p[1]
	}
	return pins, nil
}

// collectionFacts is everything the collection record fixes for the manifest.
type collectionFacts struct {
	targets []recordTarget
	pins    map[string]string
}

func readCollection(doc string) (collectionFacts, error) {
	tables, err := parseTables(doc)
	if err != nil {
		return collectionFacts{}, err
	}
	tt, err := findTable(tables, "Target preflight", targetTableHeader, true)
	if err != nil {
		return collectionFacts{}, err
	}
	ct, err := findTable(tables, "Session checkouts", checkoutTableHeader, true)
	if err != nil {
		return collectionFacts{}, err
	}
	var f collectionFacts
	if f.targets, err = parseTargetTable(tt); err != nil {
		return f, err
	}
	f.pins, err = parsePins(ct)
	return f, err
}

// checkManifestTargets compares the manifest with the accepted rows, row
// for row by source row ID, and the pins with the checkout table.
func checkManifestTargets(m *Manifest, f collectionFacts) []error {
	var errs []error
	byRow := map[int]Target{}
	for _, t := range m.Targets {
		if _, dup := byRow[t.Row]; dup {
			errs = append(errs, fmt.Errorf("manifest row %d appears twice", t.Row))
		}
		byRow[t.Row] = t
	}
	want := map[int]recordTarget{}
	repos := map[string]bool{}
	for _, r := range f.targets {
		if !r.Accepted {
			if _, ok := byRow[r.Row]; ok {
				errs = append(errs, fmt.Errorf("manifest includes row %d, disposed %s", r.Row, r.Dispos))
			}
			continue
		}
		want[r.Row], repos[r.Repo] = r, true
		t, ok := byRow[r.Row]
		if !ok {
			errs = append(errs, fmt.Errorf("manifest lacks accepted row %d (%s %s)", r.Row, r.Repo, r.Pattern))
			continue
		}
		for _, c := range []struct{ field, got, want string }{
			{"repository", t.Repository, r.Repo},
			{"working directory", t.Workdir, r.Workdir},
			{"pattern", t.Pattern, r.Pattern},
			{"module set", strings.Join(t.FirstPartyModules, ","), r.Module},
			{"go.mod location", strings.Join(t.GoMod, ","), r.GoMod},
		} {
			if c.got != c.want {
				errs = append(errs, fmt.Errorf("row %d %s: manifest %q, record %q", r.Row, c.field, c.got, c.want))
			}
		}
	}
	for row := range byRow {
		if _, ok := want[row]; !ok {
			if !containsRow(f.targets, row) {
				errs = append(errs, fmt.Errorf("manifest row %d is not in the record", row))
			}
		}
	}
	for _, r := range m.Repositories {
		if !repos[r.Name] {
			errs = append(errs, fmt.Errorf("manifest repository %s has no accepted target", r.Name))
		}
		if pin, ok := f.pins[r.Name]; !ok || pin != r.Pin {
			errs = append(errs, fmt.Errorf("repository %s pin: manifest %s, checkout table %s", r.Name, r.Pin, pin))
		}
	}
	for name := range repos {
		if m.repo(name) == nil {
			errs = append(errs, fmt.Errorf("manifest lacks repository %s", name))
		}
	}
	return errs
}

func containsRow(rs []recordTarget, row int) bool {
	for _, r := range rs {
		if r.Row == row {
			return true
		}
	}
	return false
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func embedded(t *testing.T) *Manifest {
	t.Helper()
	m, err := loadManifest(manifestJSON)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// TestManifestMatchesCollectionRecord is the fidelity check: the manifest's
// targets are exactly the accepted rows of the collection record.
func TestManifestMatchesCollectionRecord(t *testing.T) {
	f, err := readCollection(readFile(t, collectionRecord))
	if err != nil {
		t.Fatal(err)
	}
	m := embedded(t)
	for _, err := range checkManifestTargets(m, f) {
		t.Error(err)
	}
	// The count follows from the dispositions; it is reported, not assumed.
	accepted := 0
	for _, r := range f.targets {
		if r.Accepted {
			accepted++
		}
	}
	if len(m.Targets) != accepted {
		t.Errorf("manifest has %d targets, the record accepts %d", len(m.Targets), accepted)
	}
	t.Logf("accepted targets: %d of %d registered rows", accepted, len(f.targets))
}

// regFacts is what the registration fixes per repository.
type regFacts struct {
	class    map[string]string
	expected map[string]map[string]string // repo -> pattern -> module
	contexts map[string]Context
	image    string
	section  map[string]string
}

func sectionsOf(doc string) map[string]string {
	out := map[string]string{}
	var name string
	var b strings.Builder
	flush := func() {
		if name != "" {
			out[name] = b.String()
		}
		b.Reset()
	}
	for _, l := range strings.Split(doc, "\n") {
		if strings.HasPrefix(l, "## ") {
			flush()
			name = strings.TrimPrefix(l, "## ")
		}
		b.WriteString(l + "\n")
	}
	flush()
	return out
}

var (
	containerdSet = regexp.MustCompile("every expected module set is `([^`]+)`")
	measuredRe    = map[string]*regexp.Regexp{
		"GOOS": regexp.MustCompile("`GOOS=([a-z0-9]+)`"), "GOARCH": regexp.MustCompile("`GOARCH=([a-z0-9]+)`"),
		"CGO_ENABLED": regexp.MustCompile("`CGO_ENABLED=([01])`"), "GOVERSION": regexp.MustCompile("`GOVERSION=(go[0-9.]+)`"),
	}
	backticked = regexp.MustCompile("`([^`]+)`")
	arrowMod   = regexp.MustCompile("→ `([^`]+)`")
	digestRe   = regexp.MustCompile("at digest\\s+`(sha256:[0-9a-f]{64})`")
)

func readRegistration(doc string) (regFacts, error) {
	f := regFacts{class: map[string]string{}, expected: map[string]map[string]string{},
		contexts: map[string]Context{}, section: map[string]string{}}
	secs := sectionsOf(doc)
	for heading, body := range secs {
		parts := strings.Split(heading, "/")
		if len(parts) != 2 || strings.ContainsAny(heading, " `") {
			continue
		}
		repo := parts[1]
		f.section[repo] = heading
		tables, err := parseTables(body)
		if err != nil {
			return f, err
		}
		exp := map[string]string{}
		for _, t := range tables {
			if t.h3 == "Ruling 4's items" {
				for _, r := range t.rows {
					if r[0] == "§14.3 class" {
						f.class[repo] = r[1][:1]
					}
				}
			}
			if !strings.HasPrefix(t.h3, "Target") {
				continue
			}
			pc, ec, wc := -1, -1, -1
			rootWhole := strings.Contains(squash(body), "Every pattern is given from the repository root")
			for i, h := range t.header {
				if h == "Working directory" {
					wc = i
				}
				if strings.HasPrefix(h, "Pattern") {
					pc = i
				}
				if strings.HasPrefix(h, "Expected module set") {
					ec = i
				}
			}
			for _, r := range t.rows {
				if pc < 0 {
					// Containerd's table: the pattern leads the first cell,
					// its expected set is stated once for all.
					p := codeCell.FindStringSubmatch(strings.SplitN(r[0], " — ", 2)[0])
					all := containerdSet.FindStringSubmatch(squash(body))
					if p == nil || all == nil || !rootWhole {
						return f, fmt.Errorf("%s: target row %q has no pattern, root working directory or expected set", repo, r)
					}
					exp[". "+p[1]] = all[1]
					continue
				}
				wd := "."
				switch {
				case wc < 0 && rootWhole:
				case wc < 0:
					return f, fmt.Errorf("%s: no working directory is registered for %q", repo, r)
				case strings.HasPrefix(r[wc], "repository root"):
				default:
					w := codeCell.FindStringSubmatch(r[wc])
					if w == nil {
						return f, fmt.Errorf("%s: working directory %q is malformed", repo, r[wc])
					}
					wd = w[1]
				}
				p, e := codeCell.FindStringSubmatch(r[pc]), codeCell.FindStringSubmatch(r[ec])
				if p == nil || e == nil || ec < 0 {
					return f, fmt.Errorf("%s: target row %q is malformed", repo, r)
				}
				if _, dup := exp[wd+" "+p[1]]; dup {
					return f, fmt.Errorf("%s: %s in %s registered twice", repo, p[1], wd)
				}
				exp[wd+" "+p[1]] = e[1]
			}
		}
		f.expected[repo] = exp
	}
	// The effective-context section: measured shared values, the policy
	// table, and the per-repository workspace and module mode.
	ctxSec := ""
	for h, b := range secs {
		if strings.HasPrefix(h, "What each section records") {
			ctxSec = b
		}
	}
	measured := map[string]string{}
	for k, re := range measuredRe {
		m := re.FindStringSubmatch(ctxSec)
		if m == nil {
			return f, fmt.Errorf("the registration's measured values state no %s", k)
		}
		measured[k] = m[1]
	}
	for _, phrase := range []string{"`GOFLAGS=\"\"`", "the modfile and overlay identities are a verified absence"} {
		if !strings.Contains(squash(ctxSec), phrase) {
			return f, fmt.Errorf("the registration's measured values do not state %s", phrase)
		}
	}
	if d := digestRe.FindStringSubmatch(ctxSec); d != nil {
		f.image = "golang@" + d[1]
	}
	tables, err := parseTables(ctxSec)
	if err != nil {
		return f, err
	}
	policy := map[string]string{}
	var modes mdTable
	for _, t := range tables {
		switch {
		case equalStrings(t.header, []string{"Input", "Ruled default policy"}):
			for _, r := range t.rows {
				policy[r[0]] = r[1]
			}
		case len(t.header) == 3 && t.header[0] == "Repository" && strings.HasPrefix(t.header[2], "Module mode, derived"):
			modes = t
		}
	}
	if policy["build tags"] != "none" || policy["test policy"] != "`tests=exclude`" || policy["toolchain"] != "pinned at "+measured["GOVERSION"] {
		return f, fmt.Errorf("the ruled policy table is not tags none, tests=exclude, toolchain %s: %q", measured["GOVERSION"], policy)
	}
	etcdMembers := arrowMod.FindAllStringSubmatch(secs["etcd-io/etcd"], -1)
	listed := map[string]bool{}
	var others []string
	for _, r := range modes.rows {
		mode := backticked.FindStringSubmatch(r[2])
		if mode == nil {
			return f, fmt.Errorf("module mode row %q is malformed", r)
		}
		ws := []string{}
		switch {
		case strings.HasPrefix(r[1], "none"):
		case r[0] == "etcd" && strings.Contains(r[1], "fourteen modules of its inventory"):
			for _, m := range etcdMembers {
				ws = append(ws, m[1])
			}
			if len(ws) != 14 {
				return f, fmt.Errorf("etcd's inventory lists %d modules, the workspace row fourteen", len(ws))
			}
		case strings.Contains(r[1], "members "):
			members := strings.SplitN(strings.SplitN(r[1], "members ", 2)[1], ", its", 2)[0]
			for _, m := range backticked.FindAllStringSubmatch(members, -1) {
				ws = append(ws, m[1])
			}
		default:
			return f, fmt.Errorf("workspace cell %q is not read", r[1])
		}
		sort.Strings(ws)
		c := Context{GOOS: measured["GOOS"], GOARCH: measured["GOARCH"], CGO: measured["CGO_ENABLED"] == "1",
			Tags: []string{}, ModuleMode: mode[1], ModFile: nullBytes, Overlay: nullBytes, Workspace: ws,
			Tests: "exclude", Toolchain: measured["GOVERSION"]}
		if r[0] == "the other fifteen" {
			others = append(others, "*")
			f.contexts["*"] = c
			continue
		}
		listed[r[0]] = true
		f.contexts[r[0]] = c
	}
	n := 0
	for repo := range f.expected {
		if !listed[repo] {
			n++
		}
	}
	if len(others) != 1 || n != 15 {
		return f, fmt.Errorf("the context table's remainder covers %d repositories, not fifteen", n)
	}
	return f, nil
}

func checkRegistration(m *Manifest, f regFacts) []error {
	var errs []error
	if m.Image != f.image {
		errs = append(errs, fmt.Errorf("image %s, registration %s", m.Image, f.image))
	}
	for _, r := range m.Repositories {
		if r.Class != f.class[r.Name] {
			errs = append(errs, fmt.Errorf("%s class %s, registration %s", r.Name, r.Class, f.class[r.Name]))
		}
		if f.section[r.Name] != r.RegistrationSection {
			errs = append(errs, fmt.Errorf("%s section %q, registration %q", r.Name, r.RegistrationSection, f.section[r.Name]))
		}
		want, ok := f.contexts[r.Name]
		if !ok {
			want = f.contexts["*"]
		}
		if why := contextDiff(r.Context, want); why != "" {
			errs = append(errs, fmt.Errorf("%s context: %s", r.Name, why))
		}
	}
	for _, t := range m.Targets {
		mod, ok := f.expected[t.Repository][t.Workdir+" "+t.Pattern]
		if !ok || strings.Join(t.FirstPartyModules, ",") != mod {
			errs = append(errs, fmt.Errorf("%s: expected set %q in %s, registration %q", t.ID(), t.FirstPartyModules, t.Workdir, mod))
		}
	}
	return errs
}

func contextDiff(a, b Context) string {
	ga := fmt.Sprintf("%s %s %t %q %s %s %s %q %s %s", a.GOOS, a.GOARCH, a.CGO, a.Tags, a.ModuleMode, a.ModFile, a.Overlay, a.Workspace, a.Tests, a.Toolchain)
	gb := fmt.Sprintf("%s %s %t %q %s %s %s %q %s %s", b.GOOS, b.GOARCH, b.CGO, b.Tags, b.ModuleMode, b.ModFile, b.Overlay, b.Workspace, b.Tests, b.Toolchain)
	if ga != gb {
		return fmt.Sprintf("manifest %s; registration %s", ga, gb)
	}
	return ""
}

// TestManifestMatchesRegistration checks expected module sets, classes and
// effective contexts against the registration's own tables and text.
func TestManifestMatchesRegistration(t *testing.T) {
	f, err := readRegistration(readFile(t, registrationRecord))
	if err != nil {
		t.Fatal(err)
	}
	for _, err := range checkRegistration(embedded(t), f) {
		t.Error(err)
	}
}

// TestManifestContainerEnvironment ties each container variable to the
// record that states it: the preflight's offline settings, the registered
// platform and cgo, and coverage round 2's empty GOFLAGS and GOWORK under
// GOENV=off.
func TestManifestContainerEnvironment(t *testing.T) {
	coll := readFile(t, collectionRecord)
	m := embedded(t)
	want := map[string]string{}
	for _, s := range []string{"GOTOOLCHAIN=local", "GOPROXY=off", "GONOPROXY=none", "GOSUMDB=off"} {
		if !strings.Contains(coll, "`"+s+"`") {
			t.Fatalf("the collection record does not state %s", s)
		}
		want[s] = "offline"
	}
	for _, s := range []string{"GOOS=linux", "GOARCH=amd64", "CGO_ENABLED=1"} {
		if !strings.Contains(squash(coll), "explicitly set `GOOS=linux`, `GOARCH=amd64` and `CGO_ENABLED=1`") {
			t.Fatal("coverage round 2 does not state the explicit platform and cgo")
		}
		want[s] = "platform"
	}
	if !strings.Contains(squash(coll), "with `GOENV=off`, empty `GOFLAGS` and empty `GOWORK`") {
		t.Fatal("coverage round 2 does not state GOENV=off and empty GOFLAGS and GOWORK")
	}
	for _, s := range []string{"GOENV=off", "GOFLAGS=", "GOWORK="} {
		want[s] = "round 2"
	}
	if !strings.Contains(coll, "`--platform linux/amd64`") || m.Platform != "linux/amd64" {
		t.Fatal("platform is not the recorded linux/amd64")
	}
	got := map[string]bool{}
	for _, e := range m.ContainerEnv {
		if _, ok := want[e]; !ok {
			t.Errorf("container variable %s is in no record", e)
		}
		got[e] = true
	}
	for e := range want {
		if !got[e] {
			t.Errorf("container variable %s is missing", e)
		}
	}
	if !strings.Contains(coll, "IMAGE="+m.Image) {
		t.Errorf("the collection record's scripts do not use %s", m.Image)
	}
}

// TestManifestAggregates checks the aggregates against the two coverage
// records: exactly the PASS repositories, each with its round's archive and
// the command the record states, and cert-manager's exception alone.
func TestManifestAggregates(t *testing.T) {
	coll := readFile(t, collectionRecord)
	tables, err := parseTables(coll)
	if err != nil {
		t.Fatal(err)
	}
	secs := sectionsOf(coll)
	m := embedded(t)
	type pass struct {
		archive, sum string
		targets      int
	}
	passed := map[string]pass{}
	for _, h := range []string{"Aggregate package coverage check", "Aggregate package coverage, round 2"} {
		tb, err := findTable(tables, h, coverageHeader, false)
		if err != nil {
			t.Fatal(err)
		}
		body := ""
		for name, b := range secs {
			if strings.HasPrefix(name, h) {
				body = b
			}
		}
		ev := regexp.MustCompile("`(coverage[^`]*\\.tar\\.gz)`, SHA-256\\s+`([0-9a-f]{64})`").FindStringSubmatch(body)
		if ev == nil {
			t.Fatalf("%s states no archive and SHA-256", h)
		}
		for _, r := range tb.rows {
			c := coverageCell.FindStringSubmatch(r[3])
			if r[1] != "PASS" || c == nil || c[1] != c[2] {
				t.Fatalf("%s: row %q is not a full PASS", h, r)
			}
			if _, dup := passed[r[0]]; dup {
				t.Fatalf("%s passed twice", r[0])
			}
			n, _ := strconv.Atoi(c[2])
			passed[r[0]] = pass{ev[1], ev[2], n}
		}
	}
	round2 := sectionsOf(coll)
	var r2 string
	for name, b := range round2 {
		if strings.HasPrefix(name, "Aggregate package coverage, round 2") {
			r2 = b
		}
	}
	etcd := regexp.MustCompile("Etcd's aggregate patterns were `([^`]+)`").FindStringSubmatch(r2)
	other := regexp.MustCompile("Each of the other nine\\s+aggregates used `([^`]+)` from the root").FindStringSubmatch(r2)
	round1 := regexp.MustCompile("offline\\s+`([^`]+)`\\s+aggregate").FindStringSubmatch(coll)
	if etcd == nil || other == nil || round1 == nil {
		t.Fatal("the coverage records do not state their aggregate patterns")
	}
	for _, r := range m.Repositories {
		p, ok := passed[r.Name]
		switch {
		case r.Aggregate == nil && ok:
			t.Errorf("%s passed coverage but has no aggregate", r.Name)
		case r.Aggregate == nil:
			continue
		case !ok:
			t.Errorf("%s has an aggregate without a coverage PASS", r.Name)
			continue
		}
		a := r.Aggregate
		want := round1[1]
		if p.archive != "coverage-20261015T135711Z-24218.tar.gz" {
			want = other[1]
		}
		if r.Name == "etcd" {
			want = etcd[1]
		}
		if strings.Join(a.Patterns, " ") != want || a.Workdir != "." {
			t.Errorf("%s aggregate %q in %s; the record's %q from the root", r.Name, a.Patterns, a.Workdir, want)
		}
		if a.CoverageEvidence.Archive != p.archive || a.CoverageEvidence.SHA256 != p.sum {
			t.Errorf("%s coverage evidence %+v; the record's %s %s", r.Name, a.CoverageEvidence, p.archive, p.sum)
		}
		if n := len(m.repoTargetsTest(r.Name)); n != p.targets {
			t.Errorf("%s has %d targets; its coverage resolved %d", r.Name, n, p.targets)
		}
	}
	if !strings.Contains(coll, "Cert-manager retains its explicit §14.5 exception") ||
		!strings.Contains(readFile(t, specRecord), "Cert-manager is the explicit exception.") {
		t.Fatal("the records no longer state cert-manager's exception")
	}
	for _, r := range m.Repositories {
		if (r.AggregateException != "") != (r.Name == "cert-manager") {
			t.Errorf("%s: aggregate exception %q; only cert-manager's is recorded", r.Name, r.AggregateException)
		}
	}
}

func (m *Manifest) repoTargetsTest(repo string) []Target {
	var out []Target
	for _, t := range m.Targets {
		if t.Repository == repo {
			out = append(out, t)
		}
	}
	return out
}

// TestManifestDisposableCopy ties the disposable copy to the supplement row
// and its file hashes to the record's table.
func TestManifestDisposableCopy(t *testing.T) {
	coll := readFile(t, collectionRecord)
	f, err := readCollection(coll)
	if err != nil {
		t.Fatal(err)
	}
	tables, _ := parseTables(coll)
	ht, err := findTable(tables, "Target preflight", rookHashHeader, true)
	if err != nil {
		t.Fatal(err)
	}
	hashes := map[string]string{}
	for _, r := range ht.rows {
		file, sum := codeCell.FindStringSubmatch(r[0]), sha256Cell.FindStringSubmatch(r[1])
		if file == nil || sum == nil {
			t.Fatalf("hash row %q is malformed", r)
		}
		hashes[file[1]] = sum[1]
	}
	supplement := map[string]bool{}
	for _, r := range f.targets {
		if r.Dispos == "MATCH (supplement)" {
			supplement[r.Repo] = true
		}
	}
	for _, r := range embedded(t).Repositories {
		if (r.DisposableCopy != nil) != supplement[r.Name] {
			t.Errorf("%s: disposable copy %v, supplement %v", r.Name, r.DisposableCopy != nil, supplement[r.Name])
		}
		if r.DisposableCopy != nil && fmt.Sprint(r.DisposableCopy.IntegrityFiles) != fmt.Sprint(hashes) {
			t.Errorf("%s integrity files %v; the record's %v", r.Name, r.DisposableCopy.IntegrityFiles, hashes)
		}
	}
}

// TestManifestOwnershipRuling ties external-secrets' ruling to the
// registration: the go.mod groups and counts of the module inventory rows it
// names, sixty-one in all, and no ruling elsewhere.
func TestManifestOwnershipRuling(t *testing.T) {
	sec := sectionsOf(readFile(t, registrationRecord))["external-secrets/external-secrets"]
	if !strings.Contains(squash(sec), "**Ruled by the owner, 2026-10-13.** The sixty-one modules in the recorded `apis`, `runtime`, provider and generator groups") ||
		!strings.Contains(squash(sec), "the decision does not extend to `e2e` or the two `hack/` modules") {
		t.Fatal("the registration does not state the ruling as the manifest reads it")
	}
	tables, err := parseTables(sec)
	if err != nil {
		t.Fatal(err)
	}
	groups, count := []string{}, 0
	for _, tb := range tables {
		if !strings.HasPrefix(tb.h3, "Module inventory") {
			continue
		}
		for _, r := range tb.rows {
			if r[0] != "Core libraries" && r[0] != "Providers" && r[0] != "Generators" {
				continue
			}
			// "every `go.mod` matching `providers/v1/*/go.mod`": the group
			// is the path rule, not the generic file name before it.
			for _, g := range backticked.FindAllStringSubmatch(r[1], -1) {
				if g[1] != "go.mod" {
					groups = append(groups, g[1])
				}
			}
			n, err := strconv.Atoi(r[2])
			if err != nil {
				t.Fatalf("count %q", r[2])
			}
			count += n
		}
	}
	sort.Strings(groups)
	for _, r := range embedded(t).Repositories {
		o := r.OwnershipRuling
		if r.Name != "external-secrets" {
			if o != nil {
				t.Errorf("%s carries a ruling the registration does not record", r.Name)
			}
			continue
		}
		got := append([]string(nil), o.GoModGroups...)
		sort.Strings(got)
		if !equalStrings(got, groups) || o.Count != count || count != 61 {
			t.Errorf("ruling groups %q count %d; the registration's %q count %d", got, o.Count, groups, count)
		}
		for _, g := range o.GoModGroups {
			if ok, _ := path.Match(g, "e2e/go.mod"); ok || strings.HasPrefix(g, "hack/") {
				t.Errorf("group %s reaches a module the ruling excludes", g)
			}
		}
	}
}

// Controlled records: a fixed small collection record whose expected rows
// are written out here, independent of the manifest's constants.
const controlledCollection = "# Record\n\n" +
	"## Session checkouts (temporary)\n\n" +
	"| Repository | `HEAD` equals the registered SHA | `status --porcelain --ignored` | `fsck` | Case-folded duplicates | Root `vendor/modules.txt` | Root `go.work` |\n" +
	"|---|---|---|---|---|---|---|\n" +
	"| alpha | `1111111111111111111111111111111111111111`, yes | empty | 0 | 0 | absent | absent |\n" +
	"| rook | `2222222222222222222222222222222222222222`, yes | empty | 0 | 0 | absent | present |\n" +
	"| containerd | `3333333333333333333333333333333333333333`, yes | empty | 0 | 0 | present | absent |\n\n" +
	"## Target preflight — closed\n\n" +
	"| No. | Repository | Workdir / pattern | Matched package import path(s) | Module | `go.mod` | Disposition | Command |\n" +
	"|---:|---|---|---|---|---|---|---|\n" +
	"| 1 | alpha | `.` / `./cmd/a` | `ex.com/alpha/cmd/a` | `ex.com/alpha` | `go.mod` | MATCH | `1-a` |\n" +
	"| 2 | alpha | `sub` / `.` | `ex.com/alpha/sub` | `ex.com/alpha/sub` | `sub/go.mod` | MATCH | `2-a` |\n" +
	"| 3 | containerd | `.` / `./tools` | `ex.com/c/tools` | `ex.com/c` | `go.mod` | DROPPED (unbuildable) | `3-c` |\n" +
	"| 4 | containerd | `.` / `./cmd/c` | `ex.com/c/cmd/c` | `ex.com/c` | `go.mod` | MATCH | `4-c` |\n" +
	"| 5 | rook | `.` / `./cmd/rook` | `ex.com/rook/cmd/rook` | `ex.com/rook` | `go.mod` | MATCH (supplement) | `rook diagnostic` |\n"

// controlledExpected is the accepted rows of controlledCollection, written
// out by hand.
var controlledExpected = []recordTarget{
	{1, "alpha", ".", "./cmd/a", "ex.com/alpha", "go.mod", "MATCH", true},
	{2, "alpha", "sub", ".", "ex.com/alpha/sub", "sub/go.mod", "MATCH", true},
	{4, "containerd", ".", "./cmd/c", "ex.com/c", "go.mod", "MATCH", true},
	{5, "rook", ".", "./cmd/rook", "ex.com/rook", "go.mod", "MATCH (supplement)", true},
}

func controlledManifest() *Manifest {
	ctx := Context{GOOS: "linux", GOARCH: "amd64", CGO: true, Tags: []string{}, ModuleMode: "readonly",
		ModFile: nullBytes, Overlay: nullBytes, Workspace: []string{}, Tests: "exclude", Toolchain: "go1.27.1"}
	m := &Manifest{Repositories: []Repository{
		{Name: "alpha", Pin: strings.Repeat("1", 40), Context: ctx},
		{Name: "containerd", Pin: strings.Repeat("3", 40), Context: ctx},
		{Name: "rook", Pin: strings.Repeat("2", 40), Context: ctx},
	}}
	for _, r := range controlledExpected {
		m.Targets = append(m.Targets, Target{Row: r.Row, Repository: r.Repo, Workdir: r.Workdir, Pattern: r.Pattern,
			FirstPartyModules: []string{r.Module}, GoMod: []string{r.GoMod}})
	}
	return m
}

func TestParserOnControlledRecord(t *testing.T) {
	f, err := readCollection(controlledCollection)
	if err != nil {
		t.Fatal(err)
	}
	var accepted []recordTarget
	dropped := 0
	for _, r := range f.targets {
		if r.Accepted {
			accepted = append(accepted, r)
		} else if r.Row == 3 && r.Dispos == "DROPPED (unbuildable)" {
			dropped++
		}
	}
	if fmt.Sprint(accepted) != fmt.Sprint(controlledExpected) {
		t.Fatalf("accepted rows:\n%v\nwant:\n%v", accepted, controlledExpected)
	}
	if dropped != 1 {
		t.Fatal("the dropped containerd row is not parsed as dropped")
	}
	if errs := checkManifestTargets(controlledManifest(), f); len(errs) != 0 {
		t.Fatalf("a faithful manifest is rejected: %v", errs)
	}
}

// TestFidelityRejectsIndependentChanges changes one thing at a time and
// requires the check to name it.
func TestFidelityRejectsIndependentChanges(t *testing.T) {
	f, err := readCollection(controlledCollection)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		mutate func(m *Manifest)
		want   string
	}{
		{"working directory", func(m *Manifest) { m.Targets[1].Workdir = "." }, "row 2 working directory"},
		{"pattern", func(m *Manifest) { m.Targets[0].Pattern = "./cmd/b" }, "row 1 pattern"},
		{"pin", func(m *Manifest) { m.Repositories[2].Pin = strings.Repeat("4", 40) }, "repository rook pin"},
		{"module set", func(m *Manifest) { m.Targets[2].FirstPartyModules = []string{"ex.com/c", "ex.com/d"} }, "row 4 module set"},
		{"go.mod location", func(m *Manifest) { m.Targets[1].GoMod = []string{"go.mod"} }, "row 2 go.mod location"},
		{"missing row", func(m *Manifest) { m.Targets = m.Targets[1:] }, "lacks accepted row 1"},
		{"missing supplement", func(m *Manifest) { m.Targets = m.Targets[:3] }, "lacks accepted row 5"},
		{"dropped row included", func(m *Manifest) {
			m.Targets = append(m.Targets, Target{Row: 3, Repository: "containerd", Workdir: ".", Pattern: "./tools",
				FirstPartyModules: []string{"ex.com/c"}, GoMod: []string{"go.mod"}})
		}, "includes row 3, disposed DROPPED"},
		{"extra row", func(m *Manifest) {
			m.Targets = append(m.Targets, Target{Row: 9, Repository: "alpha", Workdir: ".", Pattern: "./x",
				FirstPartyModules: []string{"ex.com/alpha"}, GoMod: []string{"go.mod"}})
		}, "row 9 is not in the record"},
		{"duplicate row", func(m *Manifest) { m.Targets = append(m.Targets, m.Targets[0]) }, "row 1 appears twice"},
		{"extra repository", func(m *Manifest) {
			m.Repositories = append(m.Repositories, Repository{Name: "omega", Pin: strings.Repeat("5", 40)})
		}, "omega has no accepted target"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := controlledManifest()
			c.mutate(m)
			errs := checkManifestTargets(m, f)
			if !strings.Contains(fmt.Sprint(errs), c.want) {
				t.Fatalf("errors %v do not include %q", errs, c.want)
			}
		})
	}
}

// TestParserRejectsMalformedRecords: missing, ambiguous and malformed input
// is an error, never a skipped row.
func TestParserRejectsMalformedRecords(t *testing.T) {
	row1 := "| 1 | alpha | `.` / `./cmd/a` | `ex.com/alpha/cmd/a` | `ex.com/alpha` | `go.mod` | MATCH | `1-a` |\n"
	header := "| No. | Repository | Workdir / pattern | Matched package import path(s) | Module | `go.mod` | Disposition | Command |\n|---:|---|---|---|---|---|---|---|\n"
	for _, c := range []struct{ name, doc, want string }{
		{"missing target table", strings.Replace(controlledCollection, "| No. |", "| Number |", 1), "no table with columns"},
		{"target table under another heading", strings.Replace(controlledCollection, "## Target preflight", "## Preflight", 1), "no table with columns"},
		{"ambiguous target table", controlledCollection + "\n## Target preflight again\n\n" + header + row1, "ambiguous"},
		{"duplicate table elsewhere", controlledCollection + "\n## Elsewhere\n\n" + header + row1, "ambiguous"},
		{"missing checkout table", strings.Replace(controlledCollection, "## Session checkouts", "## Checkouts", 1), "no table with columns"},
		{"unrecognised disposition", strings.Replace(controlledCollection, "| MATCH | `4-c` |", "| LOAD-ERROR | `4-c` |", 1), "unrecognised disposition"},
		{"superseded status", strings.Replace(controlledCollection, "MATCH (supplement)", "SETUP-SUSPECT", 1), "unrecognised disposition"},
		{"short row", strings.Replace(controlledCollection, " `1-a` |", "", 1), "cells"},
		{"unquoted pattern", strings.Replace(controlledCollection, "`.` / `./cmd/a`", "./cmd/a", 1), "row 1 is malformed"},
		{"bad row number", strings.Replace(controlledCollection, "| 2 | alpha", "| two | alpha", 1), "malformed"},
		{"duplicate row number", strings.Replace(controlledCollection, "| 4 | containerd", "| 2 | containerd", 1), "appears twice"},
		{"short pin", strings.Replace(controlledCollection, "`1111111111111111111111111111111111111111`, yes", "`1111`, yes", 1), "malformed"},
		{"pin not confirmed", strings.Replace(controlledCollection, "`1111111111111111111111111111111111111111`, yes", "`1111111111111111111111111111111111111111`, no", 1), "malformed"},
		{"two coverage tables under one heading", controlledCollection + "\n## Coverage\n\n" + coverageTable + "\n" + coverageTable, "ambiguous"},
		{"stray row after the target table", strings.Replace(controlledCollection,
			"| 5 | rook |", "| 4b | containerd | `.` / `./x` | `x` | `ex.com/c` | `go.mod` | MATCH | `x` |\n\n| 5 | rook |", 1), "no table"},
		{"duplicate checkout", strings.Replace(controlledCollection, "| rook | `2222", "| alpha | `2222", 1), "appears twice"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := readCollection(c.doc)
			if c.name == "two coverage tables under one heading" {
				tables, perr := parseTables(c.doc)
				if perr != nil {
					t.Fatal(perr)
				}
				_, err = findTable(tables, "Coverage", coverageHeader, false)
			}
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("error %v, want one containing %q", err, c.want)
			}
		})
	}
}

const coverageTable = "| Repository | Verdict | Aggregate packages | Resolved target packages / patterns |\n|---|---|---:|---:|\n| alpha | PASS | 3 | 2 / 2 |\n"

// controlledRegistration is one repository's registration, enough for the
// registration check to read every fixed value.
const controlledRegistration = "# Reg\n\n## What each section records\n\n" +
	"| Input | Ruled default policy |\n|---|---|\n| build tags | none |\n| test policy | `tests=exclude` |\n| toolchain | pinned at go1.27.1 |\n\n" +
	"at digest\n`sha256:" + "8d48e12ec56735e9358640898b9d9b9fcca110612ed8a5567438c0a1baa24e66" + "`, measured: `GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`,\n" +
	"`GOVERSION=go1.27.1`, `GOFLAGS=\"\"`. So the modfile and overlay identities are a verified absence.\n\n" +
	"| Repository | Workspace mode, measured | Module mode, derived |\n|---|---|---|\n" +
	"| rook | root `go.work` in effect; members `ex.com/rook` and `ex.com/rook/apis`, its two `use` entries | `readonly` |\n" +
	"| the other fifteen | none | `readonly` |\n\n" +
	"## owner/rook\n\n### Ruling 4's items\n\n| Item | Value | Kind |\n|---|---|---|\n| §14.3 class | A — one | owner's |\n\n" +
	"### Target — approved\n\n| Target | Working directory | Pattern | Expected module set (`first_party_modules`) |\n|---|---|---|---|\n" +
	"| `rook` | repository root | `./cmd/rook` | `ex.com/rook` |\n"

func TestRegistrationCheckRejectsChanges(t *testing.T) {
	reg := controlledRegistration
	for i := 0; i < 15; i++ {
		reg += fmt.Sprintf("\n## owner/other%d\n", i)
	}
	f, err := readRegistration(reg)
	if err != nil {
		t.Fatal(err)
	}
	good := func() *Manifest {
		return &Manifest{Image: "golang@sha256:8d48e12ec56735e9358640898b9d9b9fcca110612ed8a5567438c0a1baa24e66",
			Repositories: []Repository{{Name: "rook", Class: "A", RegistrationSection: "owner/rook",
				Context: Context{GOOS: "linux", GOARCH: "amd64", CGO: true, Tags: []string{}, ModuleMode: "readonly",
					ModFile: nullBytes, Overlay: nullBytes, Workspace: []string{"ex.com/rook", "ex.com/rook/apis"},
					Tests: "exclude", Toolchain: "go1.27.1"}}},
			Targets: []Target{{Row: 5, Repository: "rook", Workdir: ".", Pattern: "./cmd/rook",
				FirstPartyModules: []string{"ex.com/rook"}, GoMod: []string{"go.mod"}}}}
	}
	if errs := checkRegistration(good(), f); len(errs) != 0 {
		t.Fatalf("a faithful manifest is rejected: %v", errs)
	}
	for _, c := range []struct {
		name   string
		mutate func(m *Manifest)
		want   string
	}{
		{"expected set", func(m *Manifest) { m.Targets[0].FirstPartyModules = []string{"ex.com/rook/apis"} }, "expected set"},
		{"workspace", func(m *Manifest) { m.Repositories[0].Context.Workspace = []string{"ex.com/rook"} }, "context"},
		{"module mode", func(m *Manifest) { m.Repositories[0].Context.ModuleMode = "vendor" }, "context"},
		{"tests", func(m *Manifest) { m.Repositories[0].Context.Tests = "include" }, "context"},
		{"toolchain", func(m *Manifest) { m.Repositories[0].Context.Toolchain = "go1.27.2" }, "context"},
		{"cgo", func(m *Manifest) { m.Repositories[0].Context.CGO = false }, "context"},
		{"class", func(m *Manifest) { m.Repositories[0].Class = "B" }, "class"},
		{"image", func(m *Manifest) { m.Image = "golang:1.27.1" }, "image"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := good()
			c.mutate(m)
			if errs := checkRegistration(m, f); !strings.Contains(fmt.Sprint(errs), c.want) {
				t.Fatalf("errors %v do not include %q", errs, c.want)
			}
		})
	}
}

// squash collapses runs of white space, so a phrase is found across the
// record's line breaks.
func squash(s string) string { return strings.Join(strings.Fields(s), " ") }
