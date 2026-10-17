package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strconv"
	"strings"
)

// The checks of CORPUS-REPORT-PLAN.md §4.2, in order. Each failed check is
// a finding, reported with its subject and never repaired around; a record
// that cannot be read at all is a refusal (conditions.go) and stops the
// command. The verified surface is exactly the plan's list; nothing here
// claims more.

// Options are the identities the report is asked to verify, each from the
// owner's brief and each checked against the archive rather than trusted.
type Options struct {
	ToolsCommit       string
	AdmitSession      string
	CompareSession    string
	CommittedManifest []byte
	Collection        string // the collection record's text
	Registration      string // the registration's text
}

// FindingRow is one discrepancy between the archive and the records, or
// within the archive. Check is the stable name of the check that failed and
// Condition the one predicate within it.
type FindingRow struct{ Check, Condition, Kind, Subject, Detail string }

// Base is everything read from the archive and the records, before any
// statistic: the base tables.
type Base struct {
	ArchiveSHA256  string
	ManifestSHA256 string
	Findings       []FindingRow
	Tools          []ToolRow
	Sessions       []SessionRow
	Membership     []MemberRow
	Attempts       []AttemptRow
	Registration   []RepoMeta
	Targets        []TargetRow
	Configurations []ConfigUseRow
	Configs        []ConfigRow
	Aggregates     []AggregateRow
	Comparisons    []ComparisonRow
}

// ToolRow is one archived executable: the runner of a session, or a depmag
// or scopecheck under its tools/. Digest is computed from the archived
// bytes; Recorded is what the identity file (or session.json, for the
// runner) says.
type ToolRow struct {
	Session, Stage, Tool, Digest, Recorded, MainPath, Platform, Revision, Modified, OK string
}

type SessionRow struct {
	Name, Stage, Started, Ended   string
	ManifestOK, RunnerOK, ToolsOK string
	Flags, Result, Error          string
}

// MemberRow is one row of the collection record's target table and what
// became of it. The attempt-derived cells are meaningful only where
// Readable: every attempt of the target parses and names its own
// directory. Where one does not, those cells are absent and nothing is
// computed from the target (plan §5, F4).
type MemberRow struct {
	Row                             int
	Target, Repository, Disposition string
	InManifest                      bool
	Readable                        bool
	Attempts                        int
	// The purposes, each counted from the attempt records themselves:
	// Initial, Reruns and ConfiguredAttempts are the runner's three;
	// ConfiguredFirst is the configured attempts that are their target's
	// first, ConfiguredReruns those that are not.
	Initial, Reruns, ConfiguredAttempts int
	ConfiguredFirst, ConfiguredReruns   int
	OtherPurpose                        int
	Unreadable                          int
	Latest, Admission, Configured       string
	ComparisonRecords                   int
	ComparisonOutcome, Accounting       string
}

// AttemptRow is every attempt in the store, target or aggregate, admitted
// or not, with its purpose read verbatim.
type AttemptRow struct {
	Kind, Subject, Attempt, Session string
	Readable                        bool
	Identity                        string // "ok", or what contradicts the directory
	Purpose, Config                 string
	Previous                        []string
	PreviousOK                      string
	ToolOK, CheckoutOK, CopyOK      string
	Exit                            int
	Outcome                         string
	ExitFileOK                      string
	OwnershipComplete               string // true, false, or - without a document
	UnresolvedLocal, LocalModules   int    // valid only with a document
	ConfigDigestCheck               string
	Reason                          string
}

type RepoMeta struct {
	Repository, Section, Class, Composition, Origin, Pin string
	Preflight                                            int
	Aggregate                                            string
}

// hasAggregate says whether the registration names an aggregate command for
// the repository, as the aggregate cell of registration.tsv writes it.
func (m RepoMeta) hasAggregate() bool {
	return !strings.HasPrefix(m.Aggregate, "none:") && !strings.HasPrefix(m.Aggregate, "exception")
}

type TargetRow struct {
	Target, Repository, Class, Attempt string
	Configured                         bool
	Config                             string
	OwnershipComplete                  bool
	ExternalPackages, ExternalModules  int
	Retention
}

type ConfigUseRow struct {
	Target, Repository string
	Configured         bool
	Config             string
	BytesVerified      string
	DeclaredRules      []Rule
	Assertions         []string
	AppliedRules       []Rule
	AssertedModules    []string
	UnmatchedRules     []Rule
}

type ConfigRow struct {
	Digest, Repository, Origin, Session string
	BytesOK                             bool
	Bytes                               int
	DeclaredRules                       []Rule
	Canonical, AuthorityKind            string
	TriggeredBy                         []string
	UsedBy                              []string
	Draft                               string
}

type AggregateRow struct {
	Repository, Status, Attempt, Config, Earlier string
	OwnershipComplete                            string
	RetainingViaLocal                            int
	ExternalPackages, DirectRoots                int
	Why                                          string
	// Cond names why an aggregate is unavailable.
	Cond string
}

type ComparisonRow struct {
	Target, Repository, Outcome, Record, Exit string
	TargetAttempt, AggregateAttempt           string
	PairsTarget, PairsAggregate               int
	OnlyTarget, OnlyAggregate                 int
	TargetExternal, AggregateExternal         int
	RatioStatus                               string
	Authenticated                             string
}

// builder carries the archive and the records through the checks.
type builder struct {
	ev    *Evidence
	opt   Options
	b     *Base
	m     *Manifest
	rows  []RecordRow
	store string // the host store root the sessions name, used only to strip it
	adm   map[string]Admission
	docs  map[string]*Doc     // admitted target documents by target
	atts  map[string]*Attempt // every readable attempt by kind/id
	// unreadable lists, per subject, the attempts that contradict their
	// directory; a subject with any has nothing computed from it.
	unreadable map[string][]string
	disp       map[string]Comparison
}

// find records that one condition of one check failed.
func (bd *builder) find(check, cond, kind, subject, format string, a ...any) {
	bd.b.Findings = append(bd.b.Findings, FindingRow{check, cond, kind, subject, fmt.Sprintf(format, a...)})
}

// flagged says whether any finding so far names the subject: a target or
// an aggregate that any check has found against is not an input to any
// figure (plan §4.3, "From validated inputs only").
func (bd *builder) flagged(subject string) bool {
	for _, f := range bd.b.Findings {
		if f.Subject == subject {
			return true
		}
	}
	return false
}

// build reads the base tables. It returns an error only when the archive or
// a record cannot be read as what it must be; every other discrepancy is a
// finding.
func build(ev *Evidence, opt Options) (*Base, error) {
	bd := &builder{ev: ev, opt: opt, b: &Base{ArchiveSHA256: ev.SHA256},
		adm: map[string]Admission{}, docs: map[string]*Doc{}, atts: map[string]*Attempt{}, unreadable: map[string][]string{}}
	if err := bd.sessions(); err != nil {
		return nil, err
	}
	if err := bd.membership(); err != nil {
		return nil, err
	}
	bd.storeLayout()
	if err := bd.attempts(); err != nil {
		return nil, err
	}
	if err := bd.admission(); err != nil {
		return nil, err
	}
	bd.targets()
	if err := bd.configs(); err != nil {
		return nil, err
	}
	bd.aggregates()
	if err := bd.comparisons(); err != nil {
		return nil, err
	}
	bd.accounting()
	sortFindings(bd.b.Findings)
	return bd.b, nil
}

func sortFindings(fs []FindingRow) {
	sort.SliceStable(fs, func(i, j int) bool {
		a, b := fs[i], fs[j]
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Subject < b.Subject
	})
}

// rel turns a host path the runner recorded into its store-relative path.
func (bd *builder) rel(p string) (string, bool) {
	r, ok := strings.CutPrefix(p, bd.store+"/")
	return r, ok
}

// member is a store-relative path as the archive names it: relative to the
// archive's root, under the store's one top-level directory.
func (bd *builder) member(rel string) string { return bd.ev.Top + "/" + rel }

func flagValue(args []string, name string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == name {
			return args[i+1]
		}
	}
	return ""
}

// stageTool is the tool each stage runs and archives under tools/: a
// collect or aggregate session runs depmag, a compare session scopecheck;
// the other stages run neither.
var stageTool = map[string]string{"collect": "depmag", "aggregate": "depmag", "compare": "scopecheck"}

// file reads an archived file that must exist; a missing one is a refusal.
func (bd *builder) file(rel string) ([]byte, error) {
	b, ok := bd.ev.Files[rel]
	if !ok {
		return nil, refuse("archive", "missing", "the archive has no member %s", bd.member(rel))
	}
	return b, nil
}

// sessions is check 1, evidence identity: every session's manifest, runner
// and tools, by bytes and by identity, and the named admission and
// comparison sessions. It also reads the committed manifest, the
// registration's machine form, and holds every archived manifest to it.
func (bd *builder) sessions() error {
	m := &Manifest{}
	if err := strict(bd.opt.CommittedManifest, m); err != nil {
		return refuse("fatal", "committed-manifest", "the committed manifest: %v", err)
	}
	for _, r := range m.Repositories {
		if _, err := registeredContext(r); err != nil {
			return fmt.Errorf("the committed manifest: %s: %w", r.Name, err)
		}
	}
	names := map[string]bool{}
	for _, r := range m.Repositories {
		if names[r.Name] {
			return refuse("fatal", "repository-duplicate", "the committed manifest lists repository %q twice", r.Name)
		}
		names[r.Name] = true
	}
	for _, t := range m.Targets {
		if !names[t.Repository] {
			return refuse("fatal", "target-repository", "the committed manifest: row %d names repository %q, which it does not hold", t.Row, t.Repository)
		}
	}
	bd.m = m
	bd.b.ManifestSHA256 = sha256Hex(bd.opt.CommittedManifest)

	stores := map[string]bool{}
	var admit, compare []string
	if len(bd.ev.sessions()) == 0 {
		return refuse("fatal", "no-sessions", "the archive holds no session")
	}
	for _, name := range bd.ev.sessions() {
		dir := "sessions/" + name
		var st SessionStart
		var en SessionEnd
		row := SessionRow{Name: name, ManifestOK: "yes", RunnerOK: "yes", ToolsOK: "-"}
		b, err := bd.file(dir + "/session.json")
		if err != nil {
			return err
		}
		if err := strict(b, &st); err != nil {
			return refuse("session-json", "parse", "%s/session.json: %v", dir, err)
		}
		b, err = bd.file(dir + "/session-end.json")
		if err != nil {
			return err
		}
		if err := strict(b, &en); err != nil {
			return refuse("session-end-json", "parse", "%s/session-end.json: %v", dir, err)
		}
		row.Stage, row.Started, row.Ended = st.Stage, st.Started.UTC().Format("2006-01-02T15:04:05Z"), en.Ended.UTC().Format("2006-01-02T15:04:05Z")
		if !strings.Contains(name, "-"+st.Stage+"-") {
			bd.find("session-stage", "name", "session", name, "session.json names stage %s", st.Stage)
		}
		stores[flagValue(st.Args, "-store")] = true
		if bd.ev.Digest[dir+"/manifest.json"] != st.ManifestSHA256 {
			row.ManifestOK = "no"
			bd.find("session-manifest", "digest", "session", name, "the archived manifest does not hash to session.json's manifest_sha256")
		}
		if st.ManifestSource != "embedded" {
			row.ManifestOK = "no"
			bd.find("session-manifest", "source", "session", name, "the session's manifest was %q, not the embedded one", st.ManifestSource)
		}
		if bd.ev.Digest[dir+"/manifest.json"] != bd.b.ManifestSHA256 {
			row.ManifestOK = "no"
			bd.find("session-manifest", "committed", "session", name, "the archived manifest hashes to %s; the committed manifest to %s", bd.ev.Digest[dir+"/manifest.json"], bd.b.ManifestSHA256)
		}
		// The runner: an absent member hashes to nothing, which an empty
		// recorded digest would match; its absence is a finding of its own.
		runnerDigest, runner := bd.ev.Digest[dir+"/runner.bin"]
		tr := ToolRow{Session: name, Stage: st.Stage, Tool: "runner", Digest: runnerDigest, Recorded: st.RunnerSHA256,
			MainPath: st.RunnerBuild.MainPath, Platform: st.RunnerBuild.GOOS + "/" + st.RunnerBuild.GOARCH,
			Revision: st.RunnerBuild.Revision, Modified: st.RunnerBuild.Modified, OK: "yes"}
		if !runner {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "absent", "session", name, "runner.bin is not archived")
		}
		if runner && runnerDigest != st.RunnerSHA256 {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "digest", "session", name, "runner.bin does not hash to runner_sha256")
		}
		if st.RunnerBuild.Revision != bd.opt.ToolsCommit {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "revision", "session", name, "the runner was built from %s, not the tools commit", st.RunnerBuild.Revision)
		}
		if st.RunnerBuild.Modified != "false" {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "modified", "session", name, "the runner was built from a modified tree")
		}
		if st.RunnerBuild.MainPath != "github.com/lucaf/depmag/internal/corpusownership" {
			row.RunnerOK, tr.OK = "no", "no"
			bd.find("session-runner", "main-path", "session", name, "the runner is %s, not the corpusownership runner", st.RunnerBuild.MainPath)
		}
		bd.b.Tools = append(bd.b.Tools, tr)
		for _, tool := range []string{"depmag", "scopecheck"} {
			p := dir + "/tools/" + tool
			digest, ok := bd.ev.Digest[p]
			if !ok && stageTool[st.Stage] == tool {
				row.ToolsOK = "no"
				bd.find("session-tools", "absent", "session", name, "a %s session's tools/%s is not archived", st.Stage, tool)
			}
			if !ok {
				continue
			}
			if row.ToolsOK == "-" {
				row.ToolsOK = "yes"
			}
			tr := ToolRow{Session: name, Stage: st.Stage, Tool: tool, Digest: digest, OK: "yes"}
			var id ToolIdentity
			ib, err := bd.file(p + ".identity.json")
			if err != nil {
				return err
			}
			if err := strict(ib, &id); err != nil {
				return refuse("session-tools", "identity-json", "%s.identity.json: %v", p, err)
			}
			tr.Recorded, tr.MainPath, tr.Platform, tr.Revision, tr.Modified = id.SHA256, id.MainPath, id.GOOS+"/"+id.GOARCH, id.Revision, id.Modified
			if cond, err := checkTool(id, tool, bd.opt.ToolsCommit); err != nil {
				row.ToolsOK, tr.OK = "no", "no"
				bd.find("session-tools", cond, "session", name, "tools/%s: %v", tool, err)
			}
			if id.SHA256 != digest {
				row.ToolsOK, tr.OK = "no", "no"
				bd.find("session-tools", "bytes", "session", name, "tools/%s's bytes hash to %s, its identity says %s", tool, digest, id.SHA256)
			}
			bd.b.Tools = append(bd.b.Tools, tr)
		}
		var flags []string
		for _, f := range []string{"-targets", "-repos", "-config", "-reason", "-repo"} {
			if v := flagValue(st.Args, f); v != "" {
				flags = append(flags, f+"="+v)
			}
		}
		// A file named on the command line is a host path; only its base
		// name is recorded.
		for _, f := range []string{"-file", "-evidence", "-exclusions", "-acquisition-evidence"} {
			if v := flagValue(st.Args, f); v != "" {
				flags = append(flags, f+"=…/"+path.Base(v))
			}
		}
		row.Flags = strings.Join(flags, " ")
		row.Error = en.Summary.Error
		row.Result = compactResult(en.Summary.Result)
		if st.Stage == "admit" {
			admit = append(admit, name)
		}
		if st.Stage == "compare" {
			compare = append(compare, name)
		}
		bd.b.Sessions = append(bd.b.Sessions, row)
	}
	if len(stores) != 1 {
		return refuse("fatal", "stores", "the sessions name %d different stores", len(stores))
	}
	for s := range stores {
		bd.store = s
	}
	if !path.IsAbs(bd.store) || path.Clean(bd.store) != bd.store {
		return refuse("fatal", "store-path", "the sessions name the store %q, not an absolute clean path", pathForOutput(bd.store))
	}
	// The tool identities' archived paths are compared once the store is
	// known.
	for i := range bd.b.Tools {
		tr := &bd.b.Tools[i]
		if tr.Tool == "runner" {
			continue
		}
		var id ToolIdentity
		_ = strict(bd.ev.Files["sessions/"+tr.Session+"/tools/"+tr.Tool+".identity.json"], &id)
		if rp, ok := bd.rel(id.Path); !ok || rp != "sessions/"+tr.Session+"/tools/"+tr.Tool {
			tr.OK = "no"
			bd.find("session-tools", "archived-path", "session", tr.Session, "tools/%s's identity names %s, not its own archived path", tr.Tool, pathForOutput(id.Path))
		}
	}
	if path.Base(bd.store) != bd.ev.Top {
		bd.find("session-store-name", "name", "session", "-", "the sessions' store is named %s, the archive's top directory %s", path.Base(bd.store), bd.ev.Top)
	}
	if len(admit) != 1 {
		bd.find("session-named", "admit-count", "session", bd.opt.AdmitSession, "the archive holds %d admit sessions", len(admit))
	}
	if len(admit) == 1 && admit[0] != bd.opt.AdmitSession {
		bd.find("session-named", "admit-name", "session", bd.opt.AdmitSession, "the archive's admit session is %s", admit[0])
	}
	if len(compare) != 1 {
		bd.find("session-named", "compare-count", "session", bd.opt.CompareSession, "the archive holds %d compare sessions", len(compare))
	}
	if len(compare) == 1 && compare[0] != bd.opt.CompareSession {
		bd.find("session-named", "compare-name", "session", bd.opt.CompareSession, "the archive's compare session is %s", compare[0])
	}
	if _, ok := bd.ev.Files["sessions/"+bd.opt.AdmitSession+"/session.json"]; !ok {
		return refuse("fatal", "admit-session", "the named admission session %s is not archived", bd.opt.AdmitSession)
	}
	if _, ok := bd.ev.Files["sessions/"+bd.opt.CompareSession+"/session.json"]; !ok {
		return refuse("fatal", "compare-session", "the named comparison session %s is not archived", bd.opt.CompareSession)
	}
	return nil
}

// pathForOutput is a host path reduced to its base name, so that no
// machine-local path reaches a table.
func pathForOutput(p string) string { return "…/" + path.Base(p) }

func compactResult(raw json.RawMessage) string {
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		return strings.Join(list, ",")
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var buf bytes.Buffer
	if json.Compact(&buf, raw) == nil {
		return buf.String()
	}
	return string(raw)
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

func sha256Hex(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// checkTool is the runner's own check of a tool's build identity. It names
// the condition that failed.
func checkTool(id ToolIdentity, tool, commit string) (string, error) {
	main := map[string]string{"depmag": "github.com/lucaf/depmag/cmd/depmag", "scopecheck": "github.com/lucaf/depmag/internal/scopecheck"}[tool]
	if id.MainPath != main {
		return "main-path", fmt.Errorf("built from %q, not %s", id.MainPath, main)
	}
	if tool == "depmag" && id.GOOS+"/"+id.GOARCH != "linux/amd64" {
		return "platform", fmt.Errorf("built for %s/%s, not linux/amd64", id.GOOS, id.GOARCH)
	}
	if id.Revision != commit {
		return "revision", fmt.Errorf("built from %s, not the tools commit %s", id.Revision, commit)
	}
	if id.Modified != "false" {
		return "modified", fmt.Errorf("built from a modified tree (vcs.modified=%s)", id.Modified)
	}
	return "", nil
}

// membership is check 2, registered target membership: the manifest's
// targets are exactly the collection record's accepted rows, by row number
// and repository; the dropped rows are absent from it. The registration
// rows carry each repository's class, section and pin from the manifest and
// its composition row and origin pool from the registration's summary.
func (bd *builder) membership() error {
	rows, err := recordRows(bd.opt.Collection)
	if err != nil {
		return fmt.Errorf("collection record: %w", err)
	}
	bd.rows = rows
	summary, err := summaryRows(bd.opt.Registration)
	if err != nil {
		return fmt.Errorf("registration: %w", err)
	}
	byRow := map[int]Target{}
	for _, t := range bd.m.Targets {
		if _, dup := byRow[t.Row]; dup {
			bd.find("manifest-row-dup", "duplicate", "membership", t.ID(), "the manifest lists row %d twice", t.Row)
		}
		byRow[t.Row] = t
	}
	recRows := map[int]bool{}
	preflight := map[string]int{}
	for _, r := range rows {
		recRows[r.Row] = true
		t, in := byRow[r.Row]
		if !r.Accepted {
			if in {
				bd.find("manifest-includes-dropped", "included", "membership", r.ID(), "the manifest includes row %d, which the record disposes %s", r.Row, r.Disposition)
			}
			continue
		}
		preflight[r.Repo]++
		if !in {
			bd.find("manifest-lacks-row", "absent", "membership", r.ID(), "the manifest lacks accepted row %d", r.Row)
			continue
		}
		if t.Repository != r.Repo {
			bd.find("manifest-repository", "mismatch", "membership", r.ID(), "repository: manifest %q, collection record %q", t.Repository, r.Repo)
		}
	}
	for row, t := range byRow {
		if !recRows[row] {
			bd.find("manifest-row-unknown", "unknown", "membership", t.ID(), "the manifest's row %d is not in the collection record", row)
		}
	}
	for _, r := range bd.m.Repositories {
		s, ok := summary[r.Name]
		if !ok {
			bd.find("registration-summary", "absent", "membership", r.Name, "the registration's summary table has no row for the repository")
			s = SummaryRow{Composition: "-", Origin: "-"}
		}
		if preflight[r.Name] == 0 {
			bd.find("repo-no-preflight", "none", "membership", r.Name, "the manifest's repository has no preflight-passing target in the record")
		}
		agg := "none: class C, the target is already ./..."
		if r.AggregateException != "" {
			agg = "exception (§14.5)"
		}
		if r.Aggregate != nil {
			agg = r.Aggregate.Workdir + " " + strings.Join(r.Aggregate.Patterns, " ")
		}
		bd.b.Registration = append(bd.b.Registration, RepoMeta{Repository: r.Name, Section: r.RegistrationSection, Class: r.Class,
			Composition: s.Composition, Origin: s.Origin, Pin: r.Pin, Preflight: preflight[r.Name], Aggregate: agg})
	}
	for name := range summary {
		if bd.repo(name) == nil {
			bd.find("registration-summary", "unregistered", "membership", name, "the registration's summary names a repository the manifest does not hold")
		}
	}
	sort.Slice(bd.b.Registration, func(i, j int) bool { return bd.b.Registration[i].Repository < bd.b.Registration[j].Repository })
	return nil
}

// storeLayout is check 3: every subject under attempts/, aggregates/ and
// comparisons/ is a manifest target or repository, and every entry under a
// subject is a numbered record directory as the runner names it. A name the
// runner does not emit is reported and never read as the number it might
// mean.
func (bd *builder) storeLayout() {
	targets := map[string]bool{}
	for _, t := range bd.m.Targets {
		targets[t.ID()] = true
	}
	repos := map[string]bool{}
	for _, r := range bd.m.Repositories {
		repos[r.Name] = true
	}
	// Every member is a file the runner writes, where it writes it: a
	// session's files, a numbered record's files, Rook's disposable-copy
	// files under container/ of a record of a repository the manifest gives
	// a disposable copy, or a configuration's three files. Anything else is
	// reported; it is never read.
	copied := map[string]bool{}
	for _, t := range bd.m.Targets {
		if r := bd.repo(t.Repository); r != nil && len(r.DisposableCopy) > 0 {
			copied[t.ID()] = true
		}
	}
	for _, r := range bd.m.Repositories {
		if len(r.DisposableCopy) > 0 {
			copied[r.Name] = true
		}
	}
	for _, rel := range sortedSet(fileSet(bd.ev)) {
		parts := strings.Split(rel, "/")
		ok := false
		switch parts[0] {
		case "sessions":
			ok = len(parts) >= 3
		case "attempts", "aggregates":
			ok = len(parts) == 4 && recordFiles[parts[3]] ||
				len(parts) == 5 && parts[3] == "container" && containerFiles[parts[4]] && copied[parts[1]]
		case "comparisons":
			ok = len(parts) == 4 && comparisonFiles[parts[3]]
		case "configs":
			ok = len(parts) == 3 && configFiles[parts[2]]
		}
		if !ok {
			bd.find("store-layout", "unexpected", "membership", rel, "a member where the runner writes none")
		}
	}
	known := map[string]map[string]bool{"attempts": targets, "aggregates": repos, "comparisons": targets}
	for _, kind := range []string{"attempts", "aggregates", "comparisons"} {
		for _, s := range bd.ev.subjects(kind) {
			if !known[kind][s] {
				bd.find("store-subject", "unknown", "membership", kind+"/"+s, "the store holds %s for a subject not in the manifest", kind)
			}
			for _, bad := range bd.ev.badNumbers(kind, s) {
				detail := map[string]string{
					"malformed":     "not a numbered record directory",
					"aliased":       "another spelling of a record directory the store also holds",
					"non-canonical": "not the runner's spelling of a record number",
					"file":          "a file where a record directory is expected",
				}[bad[1]]
				bd.find("store-numbering", bad[1], "membership", kind+"/"+s+"/"+bad[0], "%s", detail)
			}
		}
	}
}

// The files the runner writes in each kind of record directory
// (internal/corpusownership/run.go and compare.go).
var (
	recordFiles     = map[string]bool{"attempt.json": true, "command.json": true, "exit": true, "stdout": true, "stderr": true}
	containerFiles  = map[string]bool{"depmag-exit": true, "generated-go.work.sum": true, "gosum-after.sha256": true, "gosum-before.sha256": true, "integrity-after.sha256": true, "integrity-before.sha256": true}
	comparisonFiles = map[string]bool{"comparison.json": true, "exit": true, "stdout": true, "stderr": true}
	configFiles     = map[string]bool{"config.json": true, "evidence.json": true, "record.json": true}
)

func fileSet(ev *Evidence) map[string]bool {
	out := map[string]bool{}
	for f := range ev.Digest {
		out[f] = true
	}
	return out
}

func (bd *builder) repo(name string) *Repository {
	for i := range bd.m.Repositories {
		if bd.m.Repositories[i].Name == name {
			return &bd.m.Repositories[i]
		}
	}
	return nil
}

// attemptIdentity is the condition by which an attempt's own metadata
// contradicts the directory it is archived in, kind/<subject>/<n>: its id,
// its kind and its subject.
func attemptIdentity(kind, id string, a *Attempt) (string, error) {
	if a.ID != id {
		return "id", fmt.Errorf("%s/%s/attempt.json names itself %s", kind, id, a.ID)
	}
	if want := map[string]string{"attempts": "target", "aggregates": "aggregate"}[kind]; a.Kind != want {
		return "kind", fmt.Errorf("%s/%s/attempt.json is of kind %q, not %q", kind, id, a.Kind, want)
	}
	if subject, _, _ := strings.Cut(id, "/"); a.Subject != subject {
		return "subject", fmt.Errorf("%s/%s/attempt.json names subject %s", kind, id, a.Subject)
	}
	return "", nil
}

var purposes = map[string]bool{"initial": true, "rerun": true, "configured": true}

// admissionStatuses are the runner's admission statuses
// (internal/corpusownership/admit.go).
var admissionStatuses = map[string]bool{"execution_failure": true, "evidence_failure": true, "identity_mismatch": true,
	"configuration_unverified": true, "unresolved_ownership": true, "eligible": true, "final_exclusion": true}

// attempts is check 4, attempt accounting: every attempt in the store,
// target and aggregate, admitted or not, is listed with its purpose read
// verbatim and its own evidence checked. An attempt whose record
// contradicts its directory is rejected: it is listed as unreadable, and
// nothing is computed from its subject (plan §5, F4).
func (bd *builder) attempts() error {
	subjects := []struct {
		kind, subject string
		repo          *Repository
	}{}
	for _, t := range bd.m.Targets {
		subjects = append(subjects, struct {
			kind, subject string
			repo          *Repository
		}{"attempts", t.ID(), bd.repo(t.Repository)})
	}
	for i := range bd.m.Repositories {
		subjects = append(subjects, struct {
			kind, subject string
			repo          *Repository
		}{"aggregates", bd.m.Repositories[i].Name, &bd.m.Repositories[i]})
	}
	for _, s := range subjects {
		ns := bd.ev.numbered(s.kind, s.subject)
		for i, id := range ns {
			row := AttemptRow{Kind: strings.TrimSuffix(s.kind, "s"), Subject: s.subject, Attempt: id, Identity: "ok", OwnershipComplete: "-",
				PreviousOK: "-", ToolOK: "-", CheckoutOK: "-", CopyOK: "-", ExitFileOK: "-"}
			if s.kind == "attempts" {
				row.Kind = "target"
			}
			b, ok := bd.ev.Files[s.kind+"/"+id+"/attempt.json"]
			if !ok {
				// The runner writes attempt.json last; a record directory
				// without it is an interrupted attempt and remains as
				// evidence. It is unreadable, and its subject has nothing
				// computed from it.
				row.Identity = "missing: no attempt.json"
				bd.find("attempt-identity", "missing", "membership", s.kind+"/"+id, "the record directory has no attempt.json: an interrupted attempt")
				bd.unreadable[s.subject] = append(bd.unreadable[s.subject], id)
				bd.b.Attempts = append(bd.b.Attempts, row)
				continue
			}
			at := &Attempt{}
			if err := strict(b, at); err != nil {
				return refuse("attempt-json", "parse", "%s/%s/attempt.json: %v", s.kind, id, err)
			}
			if cond, err := attemptIdentity(s.kind, id, at); err != nil {
				row.Identity = cond + ": " + err.Error()
				bd.find("attempt-identity", cond, "membership", s.kind+"/"+id, "%v", err)
				bd.unreadable[s.subject] = append(bd.unreadable[s.subject], id)
				bd.b.Attempts = append(bd.b.Attempts, row)
				continue
			}
			row.Readable = true
			bd.atts[s.kind+"/"+id] = at
			row.Session, row.Purpose, row.Config, row.Reason = at.Session, at.Purpose, at.Config, at.Reason
			row.Previous, row.Exit, row.Outcome, row.ConfigDigestCheck = at.Previous, at.Exit, at.Outcome, at.ConfigDigestCheck
			if row.Previous == nil {
				row.Previous = []string{}
			}
			// The purpose is one of the runner's three, and agrees with the
			// configuration and the store: configured iff a configuration
			// was mounted; rerun only after an earlier attempt.
			switch {
			case !purposes[at.Purpose]:
				bd.find("attempt-purpose", "unknown", "membership", s.kind+"/"+id, "purpose %q is not one of the runner's three", at.Purpose)
			case at.Purpose == "configured" && at.Config == "none":
				bd.find("attempt-purpose", "configured-unconfigured", "membership", s.kind+"/"+id, "purpose configured with no configuration mounted")
			case at.Purpose != "configured" && at.Config != "none":
				bd.find("attempt-purpose", "unconfigured-configured", "membership", s.kind+"/"+id, "purpose %s with configuration %s mounted", at.Purpose, at.Config)
			case at.Purpose == "rerun" && i == 0:
				bd.find("attempt-purpose", "rerun-first", "membership", s.kind+"/"+id, "purpose rerun on the subject's first attempt")
			case at.Purpose == "initial" && i > 0:
				bd.find("attempt-purpose", "initial-later", "membership", s.kind+"/"+id, "purpose initial on an attempt after the first")
			}
			row.PreviousOK = "yes"
			if !equalStrings(at.Previous, ns[:i]) {
				row.PreviousOK = "no"
				bd.find("attempt-previous", "mismatch", "membership", s.kind+"/"+id, "previous_attempts %v; the store's earlier records are %v", at.Previous, ns[:i])
			}
			if err := bd.checkAttemptEvidence(&row, s.kind, at, s.repo); err != nil {
				return err
			}
			if at.Outcome == "document" {
				d := bd.ev.Docs[s.kind+"/"+id+"/stdout"]
				if d == nil {
					return refuse("attempt-doc", "parse", "%s/%s/stdout: %v", s.kind, id, bd.ev.DocErr[s.kind+"/"+id+"/stdout"])
				}
				row.OwnershipComplete = strconv.FormatBool(d.OwnershipComplete)
				row.UnresolvedLocal, row.LocalModules = len(d.UnresolvedLocal), d.LocalModules()
			}
			bd.b.Attempts = append(bd.b.Attempts, row)
		}
	}
	return nil
}

// checkAttemptEvidence checks what every attempt records about itself,
// whatever became of it: its manifest, its session and the depmag that ran,
// the checkout, Rook's copy and the exit file.
func (bd *builder) checkAttemptEvidence(row *AttemptRow, kind string, at *Attempt, r *Repository) error {
	subject := kind + "/" + at.ID
	if _, err := strconv.Atoi(strings.TrimSpace(string(bd.ev.Files[kind+"/"+at.ID+"/exit"]))); err != nil {
		return refuse("attempt-exit-file", "parse", "%s/%s/exit: %v", kind, at.ID, err)
	}
	if at.ManifestSHA256 != bd.b.ManifestSHA256 {
		bd.find("attempt-manifest", "digest", "membership", subject, "planned from manifest %s, not the committed one", at.ManifestSHA256)
	}
	if _, ok := bd.ev.Files["sessions/"+at.Session+"/session.json"]; !ok {
		bd.find("attempt-session", "unarchived", "membership", subject, "names session %s, which is not archived", at.Session)
	}
	row.ToolOK = "yes"
	toolPath, ok := bd.rel(at.Tool.Path)
	if !ok {
		row.ToolOK = "no"
		bd.find("attempt-tool-bytes", "outside-store", "membership", subject, "the depmag that ran is not in the store")
	}
	if ok && toolPath != "sessions/"+at.Session+"/tools/depmag" {
		row.ToolOK = "no"
		bd.find("attempt-tool-bytes", "session", "membership", subject, "the depmag that ran is %s, not its own session's tools/depmag", toolPath)
	}
	digest, archived := bd.ev.Digest[toolPath]
	if ok && !archived {
		row.ToolOK = "no"
		bd.find("attempt-tool-bytes", "absent", "membership", subject, "the depmag that ran, %s, is not archived", toolPath)
	}
	if ok && archived && digest != at.Tool.SHA256 {
		row.ToolOK = "no"
		bd.find("attempt-tool-bytes", "digest", "membership", subject, "the archived depmag's bytes do not hash to the attempt's recorded identity")
	}
	if cond, err := checkTool(at.Tool, "depmag", bd.opt.ToolsCommit); err != nil {
		row.ToolOK = "no"
		bd.find("attempt-tool-identity", cond, "membership", subject, "depmag: %v", err)
	}
	row.CheckoutOK = "yes"
	for _, c := range []struct {
		bad  bool
		cond string
	}{
		{!at.Before.OK, "before-ok"}, {!at.After.OK, "after-ok"},
		{at.Before.Head != r.Pin, "before-head"}, {at.After.Head != r.Pin, "after-head"},
		{at.Before.Status != "", "before-status"}, {at.After.Status != "", "after-status"},
	} {
		if c.bad {
			row.CheckoutOK = "no"
			bd.find("attempt-checkout", c.cond, "membership", subject, "the checkout was not clean at the pin: %s", c.cond)
		}
	}
	if len(r.DisposableCopy) > 0 {
		row.CopyOK = "yes"
		var dc struct {
			IntegrityFiles map[string]string `json:"integrity_files"`
		}
		_ = json.Unmarshal(r.DisposableCopy, &dc)
		switch {
		case at.Copy == nil:
			row.CopyOK = "no"
			bd.find("attempt-copy", "absent", "membership", subject, "records no disposable-copy integrity")
		case !at.Copy.OK:
			row.CopyOK = "no"
			bd.find("attempt-copy", "not-ok", "membership", subject, "the disposable copy is not verified")
		case jsonOf(at.Copy.Before) != jsonOf(dc.IntegrityFiles) || jsonOf(at.Copy.After) != jsonOf(dc.IntegrityFiles):
			// The runner's ok flag is not taken on trust: the hashes it
			// recorded before and after are the manifest's, file for file.
			row.CopyOK = "no"
			bd.find("attempt-copy", "hashes", "membership", subject, "the copy's recorded hashes before or after are not the manifest's integrity files")
		}
	}
	row.ExitFileOK = "yes"
	if strings.TrimSpace(string(bd.ev.Files[kind+"/"+at.ID+"/exit"])) != strconv.Itoa(at.Exit) {
		row.ExitFileOK = "no"
		bd.find("attempt-exit-file", "mismatch", "membership", subject, "the exit file disagrees with attempt.json")
	}
	return nil
}

// checkAttemptProduced checks what an attempt the report reads must have
// done: exited 0 with a document.
func (bd *builder) checkAttemptProduced(subject string, at *Attempt) {
	if at.Exit != 0 {
		bd.find("attempt-exit", "exit", "authentication", subject, "%s exited %d", at.ID, at.Exit)
	}
	if at.Outcome != "document" {
		bd.find("attempt-exit", "outcome", "authentication", subject, "%s's outcome is %s", at.ID, at.Outcome)
	}
}

// admission is check 5's first half: admission.json and admission.tsv
// against the manifest and the store.
func (bd *builder) admission() error {
	dir := "sessions/" + bd.opt.AdmitSession
	b, err := bd.file(dir + "/admission.json")
	if err != nil {
		return err
	}
	var ads []Admission
	if err := strict(b, &ads); err != nil {
		return refuse("admission-json", "parse", "admission.json: %v", err)
	}
	for _, a := range ads {
		if _, dup := bd.adm[a.Target]; dup {
			bd.find("admission-dup", "duplicate", "admission", a.Target, "admission.json has two entries")
		}
		if !admissionStatuses[a.Status] {
			bd.find("admission-status", "unknown", "admission", a.Target, "status %q is not one of the runner's", a.Status)
		}
		if a.Status == "eligible" && !strings.HasPrefix(a.Attempt, a.Target+"/") {
			bd.find("admission-attempt", "other-subject", "admission", a.Target, "admission read attempt %s, which is not the target's", a.Attempt)
		}
		bd.adm[a.Target] = a
	}
	want := map[string]bool{}
	for _, t := range bd.m.Targets {
		want[t.ID()] = true
		if _, ok := bd.adm[t.ID()]; !ok {
			bd.find("admission-missing", "absent", "admission", t.ID(), "admission.json has no entry for a manifest target")
		}
	}
	for id := range bd.adm {
		if !want[id] {
			bd.find("admission-extra", "unknown", "admission", id, "admission.json has an entry for a target not in the manifest")
		}
	}
	// admission.tsv is the same verdicts in another form, one row per entry.
	tb, err := bd.file(dir + "/admission.tsv")
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimSuffix(string(tb), "\n"), "\n")
	if lines[0] != "target\tattempt\tstatus\tconfigured\tgates" {
		return refuse("admission-tsv", "header", "admission.tsv has no expected header")
	}
	seen := map[string]bool{}
	for i, l := range lines[1:] {
		c := strings.Split(l, "\t")
		if len(c) != 5 {
			return refuse("admission-tsv", "cells", "admission.tsv row %d has %d cells", i+2, len(c))
		}
		a, ok := bd.adm[c[0]]
		if !ok {
			bd.find("admission-tsv", "unknown", "admission", c[0], "admission.tsv names a target admission.json does not")
			continue
		}
		if seen[c[0]] {
			bd.find("admission-tsv", "repeated", "admission", c[0], "admission.tsv lists the target twice")
		}
		seen[c[0]] = true
		if c[1] != a.Attempt {
			bd.find("admission-tsv", "attempt", "admission", c[0], "admission.tsv attempt %s, admission.json %s", c[1], a.Attempt)
		}
		if c[2] != a.Status {
			bd.find("admission-tsv", "status", "admission", c[0], "admission.tsv status %s, admission.json %s", c[2], a.Status)
		}
		cfg := "-"
		if a.Observation != nil {
			cfg = strconv.FormatBool(a.Observation.Configured)
		}
		if c[3] != cfg {
			bd.find("admission-tsv", "configured", "admission", c[0], "admission.tsv configured %s, admission.json %s", c[3], cfg)
		}
		var gates []string
		for _, f := range a.Findings {
			gates = append(gates, f.Gate)
		}
		if c[4] != strings.Join(gates, ",") {
			bd.find("admission-tsv", "gates", "admission", c[0], "admission.tsv gates %q, admission.json's findings %q", c[4], strings.Join(gates, ","))
		}
	}
	if len(seen) != len(bd.adm) {
		bd.find("admission-tsv", "coverage", "admission", bd.opt.AdmitSession, "admission.tsv covers %d targets, admission.json %d", len(seen), len(bd.adm))
	}
	for _, t := range bd.m.Targets {
		if len(bd.unreadable[t.ID()]) > 0 {
			continue
		}
		ns := bd.ev.numbered("attempts", t.ID())
		a, ok := bd.adm[t.ID()]
		if len(ns) == 0 {
			bd.find("attempts-none", "none", "membership", t.ID(), "no attempt is archived")
			continue
		}
		if ok && a.Attempt != ns[len(ns)-1] {
			bd.find("admission-latest", "latest", "admission", t.ID(), "admission read attempt %s; the store's latest is %s", a.Attempt, ns[len(ns)-1])
		}
		if ok && !equalStrings(a.Earlier, ns[:len(ns)-1]) {
			bd.find("admission-latest", "earlier", "admission", t.ID(), "admission lists earlier attempts %v; the store holds %v", a.Earlier, ns[:len(ns)-1])
		}
	}
	return nil
}

// registeredContext is a manifest repository's context, every registered key.
func registeredContext(r Repository) (map[string]json.RawMessage, error) {
	var ctx map[string]json.RawMessage
	if err := json.Unmarshal(r.Context, &ctx); err != nil {
		return nil, refuse("fatal", "registered-context-json", "context: %v", err)
	}
	for _, k := range registeredContextKeys {
		if _, ok := ctx[k]; !ok {
			return nil, refuse("fatal", "registered-context", "context has no %s", k)
		}
	}
	if len(ctx) != len(registeredContextKeys) {
		return nil, refuse("fatal", "registered-context-extra", "context has %d keys, the registration %d", len(ctx), len(registeredContextKeys))
	}
	return ctx, nil
}

// registeredContextKeys are the effective-context keys the registration
// fixes; a document carries these and the two directives, declared_go and
// declared_toolchain, which are properties of a file and are not registered.
var registeredContextKeys = []string{"goos", "goarch", "cgo", "tags", "module_mode", "modfile", "overlay", "workspace", "tests", "toolchain"}

// documentContextKeys is schema version 1's effective_context.
var documentContextKeys = append(append([]string(nil), registeredContextKeys...), "declared_go", "declared_toolchain")

// contextIssue is one failed condition of an effective_context comparison.
type contextIssue struct{ Cond, Detail string }

// contextMismatch compares a document's effective_context with a registered
// one: no key beyond schema version 1's, every one of its keys present, and
// each registered value equal.
func contextMismatch(want, got map[string]json.RawMessage) []contextIssue {
	var out []contextIssue
	known := map[string]bool{}
	for _, k := range documentContextKeys {
		known[k] = true
	}
	for _, k := range sortedKeysOf(got) {
		if !known[k] {
			out = append(out, contextIssue{"extra-key", "effective_context carries " + k + ", which schema version 1 does not"})
		}
	}
	for _, k := range documentContextKeys {
		if _, ok := got[k]; !ok {
			out = append(out, contextIssue{"missing-key", "effective_context has no " + k})
		}
	}
	for _, k := range registeredContextKeys {
		if g, ok := got[k]; ok && !jsonEqual(want[k], g) {
			out = append(out, contextIssue{"value-" + k, fmt.Sprintf("effective_context.%s is %s, registered %s", k, g, want[k])})
		}
	}
	return out
}

func sortedKeysOf(m map[string]json.RawMessage) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func jsonEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	ca, _ := json.Marshal(x)
	cb, _ := json.Marshal(y)
	return bytes.Equal(ca, cb)
}

// analysisRoot is the accepted runner's analysisRoot
// (internal/corpusownership/manifest.go), restated because that package is
// package main of another command: the registered workspace root where a
// workspace is in effect, and otherwise the main module's root, the
// directory of the target's one registered go.mod, which is not necessarily
// the working directory.
func analysisRoot(gomod []string, workspace bool) (string, string, error) {
	if workspace {
		return ".", "", nil
	}
	if len(gomod) != 1 {
		return "", "render-main-module", fmt.Errorf("without a workspace a target has one main module")
	}
	return path.Dir(gomod[0]), "", nil
}

// renderTarget is §9.4's `target` for ./-relative patterns typed in workdir:
// each re-based to the analysis root, cleaned, sorted, deduplicated, as the
// runner's renderTarget does it. It names the condition that refused a
// pattern.
func renderTarget(workdir, root string, patterns []string) ([]string, string, error) {
	seen := map[string]bool{}
	var out []string
	for _, p := range patterns {
		if p != "." && !strings.HasPrefix(p, "./") {
			return nil, "render-not-relative", fmt.Errorf("pattern %q is not a ./-relative filesystem pattern", p)
		}
		full := path.Clean(path.Join(workdir, p))
		var rel string
		switch {
		case root == ".":
			rel = full
		case full == root:
			rel = "."
		case strings.HasPrefix(full, root+"/"):
			rel = strings.TrimPrefix(full, root+"/")
		default:
			return nil, "render-outside-root", fmt.Errorf("pattern %q in %q lies outside the analysis root %q", p, workdir, root)
		}
		if strings.HasPrefix(rel, "../") || rel == ".." {
			return nil, "render-climbs", fmt.Errorf("pattern %q climbs out of the repository", p)
		}
		r := "."
		if rel != "." {
			r = "./" + rel
		}
		if !seen[r] {
			seen[r] = true
			out = append(out, r)
		}
	}
	sort.Strings(out)
	return out, "", nil
}

func hasWorkspace(ctx map[string]json.RawMessage) bool {
	var ws []string
	_ = json.Unmarshal(ctx["workspace"], &ws)
	return len(ws) > 0
}

// expectedTarget is the `target` a document of t must carry, or the
// condition that refused to render it.
func expectedTarget(t Target, ctx map[string]json.RawMessage) ([]string, string, error) {
	root, cond, err := analysisRoot(t.GoMod, hasWorkspace(ctx))
	if err != nil {
		return nil, cond, err
	}
	return renderTarget(t.Workdir, root, []string{t.Pattern})
}

// targets is checks 5 (the observation against its document), 6
// (registered identity), 7 (ownership completeness), 8 (configuration
// identity and use) and 9 (class D by membership), for every admitted
// target.
func (bd *builder) targets() {
	for _, t := range bd.m.Targets {
		a, ok := bd.adm[t.ID()]
		if !ok || a.Status != "eligible" {
			continue
		}
		if len(bd.unreadable[t.ID()]) > 0 || bd.flagged(t.ID()) || bd.flagged("attempts/"+a.Attempt) {
			// Reported by check 4 or 5; nothing is computed from the target.
			continue
		}
		r := bd.repo(t.Repository)
		at, ok := bd.atts["attempts/"+a.Attempt]
		if !ok {
			bd.find("admission-attempt", "absent", "admission", t.ID(), "admission names attempt %s, which the store does not hold", a.Attempt)
			continue
		}
		bd.checkAttemptProduced(t.ID(), at)
		d := bd.ev.Docs["attempts/"+a.Attempt+"/stdout"]
		if d == nil {
			bd.find("attempt-doc", "absent", "authentication", t.ID(), "the admitted attempt %s produced no document", a.Attempt)
			continue
		}
		bd.identity(t, r, d)
		o := a.Observation
		if o == nil {
			bd.find("admission-observation", "absent", "admission", t.ID(), "an eligible entry carries no observation")
			continue
		}
		// Check 7: §14.1 and §14.4 admit no incomplete ownership; such a
		// target is a finding and is not counted.
		if !d.OwnershipComplete {
			bd.find("ownership-complete", "false", "authentication", t.ID(), "an admitted document has ownership_complete false; the target is not counted")
			continue
		}
		ret, err := retention(d)
		if err != nil {
			bd.find("retention", condOf(err), "authentication", t.ID(), "%v", err)
			continue
		}
		row := TargetRow{Target: t.ID(), Repository: t.Repository, Class: r.Class, Attempt: a.Attempt,
			Configured: d.Config != nil, Config: at.Config, OwnershipComplete: d.OwnershipComplete,
			ExternalPackages: d.ExternalPackages(), ExternalModules: d.ExternalModules, Retention: ret}

		// Check 5: the observation the runner admitted is the one the
		// document gives.
		var declared []Rule
		if d.Config != nil {
			declared = d.Config.DeclaredRules
		}
		var asserted []string
		var assertedMods []DocModule
		for _, m := range d.Modules {
			if m.DecidedBy == "assertion" {
				asserted = append(asserted, m.Module+" <- "+rulesString(m.Rules))
				assertedMods = append(assertedMods, m)
			}
		}
		differs := func(got, want any) bool { return jsonOf(got) != jsonOf(want) }
		if differs(o.Target, d.Target) {
			bd.find("observation-target", "mismatch", "authentication", t.ID(), "observation target %v; the document %v", o.Target, d.Target)
		}
		if o.OwnershipComplete != d.OwnershipComplete {
			bd.find("observation-ownership", "mismatch", "authentication", t.ID(), "observation ownership_complete %t; the document %t", o.OwnershipComplete, d.OwnershipComplete)
		}
		if o.ExternalPackages != d.ExternalPackages() {
			bd.find("observation-external-packages", "mismatch", "authentication", t.ID(), "observation external_packages %d; the document gives %d", o.ExternalPackages, d.ExternalPackages())
		}
		if o.ExternalModules != d.ExternalModules {
			bd.find("observation-external-modules", "mismatch", "authentication", t.ID(), "observation external_modules %d; the document %d", o.ExternalModules, d.ExternalModules)
		}
		if o.DirectRoots != len(d.Roots) {
			bd.find("observation-direct-roots", "mismatch", "authentication", t.ID(), "observation direct_roots %d; the document has %d", o.DirectRoots, len(d.Roots))
		}
		if o.Configured != (d.Config != nil) {
			bd.find("observation-configured", "mismatch", "authentication", t.ID(), "observation configured %t; the document's config present %t", o.Configured, d.Config != nil)
		}
		if differs(nonNil(o.DeclaredRules), nonNil(declared)) {
			bd.find("observation-declared", "mismatch", "authentication", t.ID(), "observation declared_rules %v; the document %v", o.DeclaredRules, declared)
		}
		if differs(nonNil(o.AppliedRules), nonNil(d.AppliedRules)) {
			bd.find("observation-applied", "mismatch", "authentication", t.ID(), "observation applied_rules %v; the document %v", o.AppliedRules, d.AppliedRules)
		}
		if differs(o.AssertedBy, nonNilMods(assertedMods)) {
			bd.find("observation-asserted", "mismatch", "authentication", t.ID(), "observation modules_decided_by_assertion differ from the document's")
		}
		if differs(o.RetainingViaLocal, d.RetainingViaLocal()) {
			bd.find("observation-local", "mismatch", "authentication", t.ID(), "observation roots_retaining_via_local %v; the document %v", o.RetainingViaLocal, d.RetainingViaLocal())
		}
		if o.Repository != t.Repository {
			bd.find("observation-repository", "mismatch", "authentication", t.ID(), "observation repository %s; the manifest's %s", o.Repository, t.Repository)
		}
		if o.RegistrationSection != r.RegistrationSection {
			bd.find("observation-section", "mismatch", "authentication", t.ID(), "observation registration_section %s; the manifest's %s", o.RegistrationSection, r.RegistrationSection)
		}
		if (o.Configuration != nil) != (at.Config != "none") {
			bd.find("observation-configuration", "presence", "authentication", t.ID(), "observation configuration present %t; the run mounted %s", o.Configuration != nil, at.Config)
		}
		if o.Configuration != nil && at.Config != "none" && o.Configuration.Digest != at.Config {
			bd.find("observation-configuration", "digest", "authentication", t.ID(), "observation configuration %s; the run mounted %s", o.Configuration.Digest, at.Config)
		}
		if o.RepositoryKind != r.Class {
			bd.find("observation-kind", "mismatch", "authentication", t.ID(), "observation repository_kind %s; the manifest's class %s", o.RepositoryKind, r.Class)
		}
		if differs(json.RawMessage(compactJSON(o.EffectiveContext)), contextOf(d)) {
			bd.find("observation-context", "mismatch", "authentication", t.ID(), "observation effective_context differs from the document's")
		}
		// Check 8: configuration identity and use.
		cu := ConfigUseRow{Target: t.ID(), Repository: t.Repository, Configured: d.Config != nil, Config: at.Config,
			DeclaredRules: declared, Assertions: o.OwnershipAssertions, AppliedRules: d.AppliedRules,
			AssertedModules: asserted, UnmatchedRules: d.UnmatchedRules, BytesVerified: "-"}
		if d.Config != nil && at.Config == "none" {
			bd.find("config-presence", "document-only", "configuration", t.ID(), "the document reports a configuration the run did not mount")
		}
		if d.Config == nil && at.Config != "none" {
			bd.find("config-presence", "attempt-only", "configuration", t.ID(), "the run mounted configuration %s and the document reports none", at.Config)
		}
		if len(at.Discovered) > 0 {
			bd.find("config-presence", "discovered", "configuration", t.ID(), "the run discovered %d configuration file(s), which this report does not verify", len(at.Discovered))
		}
		if d.Config != nil && at.Config != "none" {
			bd.configBytes(t.ID(), at, d, &cu)
			// The configuration is the target's own repository's.
			var rec ConfigRecord
			if rb, ok := bd.ev.Files["configs/"+at.Config+"/record.json"]; ok && strict(rb, &rec) == nil && rec.Repository != t.Repository {
				bd.find("config-repo", "mismatch", "configuration", t.ID(), "the run mounted a configuration of %s", rec.Repository)
			}
			wantA := []string{}
			if rules, err := configRules(bd.ev.Files["configs/"+at.Config+"/config.json"]); err == nil {
				for _, r := range rules {
					wantA = append(wantA, assertionString(r))
				}
			}
			if !equalStrings(o.OwnershipAssertions, wantA) {
				bd.find("config-assertions", "mismatch", "configuration", t.ID(), "ownership_assertions %v; the bytes declare %v", o.OwnershipAssertions, wantA)
			}
			if at.ConfigDigestCheck != "ok" {
				bd.find("config-digest-check", "not-ok", "configuration", t.ID(), "the attempt's config_digest_check is %q", at.ConfigDigestCheck)
			}
		}
		if d.Config == nil && len(o.OwnershipAssertions) != 0 {
			bd.find("config-unconfigured-assertions", "present", "configuration", t.ID(), "an unconfigured observation carries ownership_assertions %v", o.OwnershipAssertions)
		}
		// Every applied and every unmatched rule is a declared one, and no rule
		// is both: §8, "the complement".
		decl := map[Rule]bool{}
		for _, r := range declared {
			decl[r] = true
		}
		applied := map[Rule]bool{}
		for _, r := range d.AppliedRules {
			applied[r] = true
			if !decl[r] {
				bd.find("rule-applied-undeclared", "undeclared", "configuration", t.ID(), "applied rule %v is not declared", r)
			}
		}
		for _, r := range d.UnmatchedRules {
			if !decl[r] {
				bd.find("rule-unmatched-undeclared", "undeclared", "configuration", t.ID(), "unmatched rule %v is not declared", r)
			}
			if applied[r] {
				bd.find("rule-unmatched-applied", "both", "configuration", t.ID(), "rule %v is both applied and unmatched", r)
			}
		}
		if len(d.AppliedRules)+len(d.UnmatchedRules) != len(declared) {
			bd.find("rule-partition", "count", "configuration", t.ID(), "%d applied and %d unmatched rules do not partition %d declared", len(d.AppliedRules), len(d.UnmatchedRules), len(declared))
		}
		// Check 9: class D by membership. §14.3 analyses class D "with
		// ownership configuration active"; each admitted target of a class D
		// repository ran under a configuration whose bytes are archived and
		// verified, or it is a finding.
		if r.Class == "D" && !(d.Config != nil && at.Config != "none" && cu.BytesVerified == "yes") {
			bd.find("class-d", "unconfigured", "configuration", t.ID(), "a class D target's admitted attempt ran without a verified active configuration (configured %t, bytes verified %s)", d.Config != nil, cu.BytesVerified)
		}
		// A target any check found against is not counted: its findings
		// are reported, and no figure reads it.
		if bd.flagged(t.ID()) || bd.flagged("attempts/"+a.Attempt) {
			continue
		}
		bd.docs[t.ID()] = d
		bd.b.Targets = append(bd.b.Targets, row)
		bd.b.Configurations = append(bd.b.Configurations, cu)
	}
}

// configBytes checks a configured run's archived bytes against what the run
// mounted and the document reports, one condition at a time.
func (bd *builder) configBytes(id string, at *Attempt, d *Doc, cu *ConfigUseRow) {
	b, ok := bd.ev.Files["configs/"+at.Config+"/config.json"]
	cu.BytesVerified = "yes"
	if !ok {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "absent", "configuration", id, "configuration %s is not archived", at.Config)
		return
	}
	if sha256Hex(b) != at.Config {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "digest", "configuration", id, "configs/%s/config.json hashes to %s", at.Config, sha256Hex(b))
	}
	if d.Config.Digest != at.Config {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "document-digest", "configuration", id, "the document reports digest %s; the run mounted %s", d.Config.Digest, at.Config)
	}
	rules, err := configRules(b)
	if err != nil {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "parse", "configuration", id, "configs/%s/config.json: %v", at.Config, err)
		return
	}
	if jsonOf(rules) != jsonOf(d.Config.DeclaredRules) {
		cu.BytesVerified = "no"
		bd.find("config-bytes", "rules", "configuration", id, "the bytes declare %v; the document %v", rules, d.Config.DeclaredRules)
	}
}

// identity is check 6, §14.4's admissibility condition, checked here rather
// than taken from the runner's admission: "An observation is admissible only
// where its `target`, its `effective_context` and its `first_party_modules`
// each equal what the registration fixed".
func (bd *builder) identity(t Target, r *Repository, d *Doc) {
	ctx, _ := registeredContext(*r)
	want, cond, err := expectedTarget(t, ctx)
	if err != nil {
		bd.find("identity-target", cond, "identity", t.ID(), "the registered target does not render: %v", err)
	}
	if err == nil && !equalStrings(d.Target, want) {
		bd.find("identity-target", "mismatch", "identity", t.ID(), "target %q, registered %q", d.Target, want)
	}
	for _, issue := range contextMismatch(ctx, d.Context) {
		bd.find("identity-context", issue.Cond, "identity", t.ID(), "%s", issue.Detail)
	}
	if !equalStrings(d.FirstPartyModules, t.FirstPartyModules) {
		bd.find("identity-first-party", "mismatch", "identity", t.ID(), "first_party_modules %q, registered %q", d.FirstPartyModules, t.FirstPartyModules)
	}
}

func compactJSON(b []byte) []byte {
	var buf bytes.Buffer
	if json.Compact(&buf, b) != nil {
		return b
	}
	return buf.Bytes()
}

func contextOf(d *Doc) json.RawMessage {
	b, _ := json.Marshal(d.Context)
	return b
}

func nonNil(rs []Rule) []Rule {
	if rs == nil {
		return []Rule{}
	}
	return rs
}

func nonNilMods(ms []DocModule) []DocModule {
	if ms == nil {
		return []DocModule{}
	}
	return ms
}

func jsonOf(v any) string {
	b, _ := json.Marshal(v)
	if raw, ok := v.(json.RawMessage); ok {
		var x any
		if json.Unmarshal(raw, &x) == nil {
			b, _ = json.Marshal(x)
		}
	}
	return string(b)
}

// configRules is the declared rules of configuration bytes, in §8's
// canonical order: every first_party rule, then every external rule, each in
// array order. Unknown keys are refused, as §4.6's parse refuses them.
func configRules(b []byte) ([]Rule, error) {
	var c struct {
		Ownership struct {
			FirstParty []string `json:"first_party"`
			External   []string `json:"external"`
		} `json:"ownership"`
	}
	if err := strict(b, &c); err != nil {
		return nil, err
	}
	out := []Rule{}
	for _, p := range c.Ownership.FirstParty {
		out = append(out, Rule{"first_party", p})
	}
	for _, p := range c.Ownership.External {
		out = append(out, Rule{"external", p})
	}
	return out, nil
}

// canonicalJSON is the bytes' JSON value re-encoded with sorted keys and no
// insignificant whitespace, so two files that differ only in formatting
// encode alike.
func canonicalJSON(b []byte) (string, error) {
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return "", err
	}
	out, err := json.Marshal(v)
	return string(out), err
}

// authorityKind reads what kind of authority an evidence file states. It
// classifies the statement and does not establish it.
func authorityKind(s string) string {
	if strings.Contains(s, "session conversation") {
		return "relayed: owner approval in the session conversation of 2026-10-16, recorded in the archive's evidence.json"
	}
	if strings.Contains(s, "CORPUS-REGISTRATION.md") {
		return "committed: an owner ruling in CORPUS-REGISTRATION.md"
	}
	return "unclassified"
}

// configs reads every archived configuration: its bytes, record and
// evidence file. A configuration present under configs/ is evidence of
// nothing until an attempt names it; the used_by column says which do.
func (bd *builder) configs() error {
	used := map[string][]string{}
	for _, t := range bd.b.Targets {
		if t.Config != "none" {
			used[t.Config] = append(used[t.Config], t.Target)
		}
	}
	sessions := map[string]SessionRow{}
	for _, s := range bd.b.Sessions {
		sessions[s.Name] = s
	}
	for _, d := range bd.ev.subjects("configs") {
		dir := "configs/" + d
		b, ok := bd.ev.Files[dir+"/config.json"]
		row := ConfigRow{Digest: d, BytesOK: ok && sha256Hex(b) == d, Bytes: len(b), UsedBy: used[d]}
		var rec ConfigRecord
		var evd ConfigEvidence
		rb, err := bd.file(dir + "/record.json")
		if err != nil {
			return err
		}
		if err := strict(rb, &rec); err != nil {
			return refuse("config-record-json", "parse", "%s/record.json: %v", dir, err)
		}
		eb, err := bd.file(dir + "/evidence.json")
		if err != nil {
			return err
		}
		if err := strict(eb, &evd); err != nil {
			return refuse("config-evidence-json", "parse", "%s/evidence.json: %v", dir, err)
		}
		rules, err := configRules(b)
		if err != nil {
			bd.find("config-parse", "parse", "configuration", d, "config.json: %v", err)
		}
		row.Repository, row.Origin, row.Session, row.DeclaredRules = rec.Repository, rec.Origin, rec.Session, rules
		row.Canonical, _ = canonicalJSON(b)
		row.Draft = "-"
		for _, s := range bd.b.Sessions {
			if s.Stage == "review" && bd.ev.Digest["sessions/"+s.Name+"/drafts/"+rec.Repository+".config.json"] == d {
				row.Draft = s.Name
			}
		}
		row.AuthorityKind, row.TriggeredBy = authorityKind(evd.Authority), evd.TriggeredBy
		if row.AuthorityKind == "unclassified" {
			bd.find("config-authority", "unclassified", "configuration", d, "the evidence file's authority is neither a named committed record nor a stated conversation approval")
		}
		if !ok {
			bd.find("config-record", "bytes-absent", "configuration", d, "configs/%s has no config.json", d)
		}
		if ok && sha256Hex(b) != d {
			bd.find("config-record", "bytes-digest", "configuration", d, "configs/%s/config.json hashes to %s", d, sha256Hex(b))
		}
		if rec.SHA256 != d {
			bd.find("config-record", "record-digest", "configuration", d, "record.json names digest %s", rec.SHA256)
		}
		if err == nil && jsonOf(nonNil(rec.DeclaredRules)) != jsonOf(rules) {
			bd.find("config-record", "record-rules", "configuration", d, "record.json declares %v; the bytes %v", rec.DeclaredRules, rules)
		}
		if evd.Repository != rec.Repository {
			bd.find("config-record", "evidence-repository", "configuration", d, "evidence.json names %s; record.json %s", evd.Repository, rec.Repository)
		}
		if evd.Origin != rec.Origin {
			bd.find("config-record", "evidence-origin", "configuration", d, "evidence.json origin %s; record.json %s", evd.Origin, rec.Origin)
		}
		if err == nil && len(evd.Assertions) != len(rules) {
			bd.find("config-record", "evidence-assertions", "configuration", d, "evidence.json supports %d assertions; the bytes declare %d", len(evd.Assertions), len(rules))
		}
		if bd.repo(rec.Repository) == nil {
			bd.find("config-record", "repository", "configuration", d, "record.json names repository %q, not in the manifest", rec.Repository)
		}
		s, ok := sessions[rec.Session]
		if !ok {
			bd.find("config-session", "absent", "configuration", d, "archived by session %s, which the store does not hold", rec.Session)
		}
		if ok && s.Stage != "configure" {
			bd.find("config-session", "stage", "configuration", d, "archived by %s, a %s session", rec.Session, s.Stage)
		}
		if ok && s.Stage == "configure" && s.Result != d {
			bd.find("config-session", "result", "configuration", d, "session %s reports digest %s", rec.Session, s.Result)
		}
		for _, id := range evd.TriggeredBy {
			// A repository's name is an aggregate subject; a target's is
			// <repository>-<row>.
			kind := "attempts"
			if bd.repo(strings.SplitN(id, "/", 2)[0]) != nil {
				kind = "aggregates"
			}
			if _, ok := bd.ev.Files[kind+"/"+id+"/attempt.json"]; !ok {
				bd.find("config-trigger", "absent", "configuration", d, "triggering attempt %s is not archived under %s", id, kind)
			}
		}
		bd.b.Configs = append(bd.b.Configs, row)
	}
	return nil
}

func (bd *builder) targetRow(id string) *TargetRow {
	for i := range bd.b.Targets {
		if bd.b.Targets[i].Target == id {
			return &bd.b.Targets[i]
		}
	}
	return nil
}

// latestAggregate is the latest aggregate attempt of a repository under a
// configuration, as the runner pairs them, and the others under any. A
// repository with an attempt that contradicts its directory has no pairing
// at all: nothing falls back to an earlier attempt (plan §5, F4).
func (bd *builder) latestAggregate(repo, config string) (*Attempt, []string, string) {
	if bad := bd.unreadable[repo]; len(bad) > 0 {
		return nil, nil, "unreadable attempt " + strings.Join(bad, ",") + " (see findings)"
	}
	var latest *Attempt
	var all []string
	for _, id := range bd.ev.numbered("aggregates", repo) {
		all = append(all, id)
		a := bd.atts["aggregates/"+id]
		if a != nil && a.Config == config {
			latest = a
		}
	}
	var earlier []string
	for _, id := range all {
		if latest != nil && id < latest.ID {
			earlier = append(earlier, id)
		}
	}
	return latest, earlier, ""
}

// aggregateModules is the aggregate's expected first-party set: the union
// of the expected modules of the repository's registered targets, as the
// runner's aggregateModules has it.
func (bd *builder) aggregateModules(repo string) []string {
	set := map[string]bool{}
	for _, t := range bd.m.Targets {
		if t.Repository == repo {
			for _, mod := range t.FirstPartyModules {
				set[mod] = true
			}
		}
	}
	return sortedSet(set)
}

// aggregateRoot is the directory an aggregate's patterns are rendered from,
// as the runner's expectedAggregateTarget renders them: the workspace root
// when a workspace is in effect, else the registered command's working
// directory. Check 10 holds that directory to the main module root of
// each of the repository's targets, so that the rule coincides with
// analysisRoot where it applies.
func aggregateRoot(workdir string, workspace bool) string {
	if workspace {
		return "."
	}
	return workdir
}

// aggregates is check 10: per repository and per configuration its admitted
// targets ran under, the aggregate those targets were paired with. No check
// assumes one configuration per repository: a repository whose targets ran
// under two digests has two rows, and each target is paired under its own.
// An aggregate is a §14.5 diagnostic, never an admitted observation.
func (bd *builder) aggregates() {
	for _, r := range bd.m.Repositories {
		configs := map[string]bool{}
		for _, t := range bd.b.Targets {
			if t.Repository == r.Name {
				configs[t.Config] = true
			}
		}
		if len(configs) == 0 {
			configs["-"] = true
		}
		for _, config := range sortedSet(configs) {
			bd.aggregateUnder(r, config)
		}
	}
}

// aggregateUnder reads the aggregate of one repository under one
// configuration.
func (bd *builder) aggregateUnder(r Repository, config string) {
	row := AggregateRow{Repository: r.Name, OwnershipComplete: "-", Attempt: "-", Config: config, Earlier: "-"}
	if r.Class == "C" {
		row.Status, row.Why = "not_applicable", "class C: its target is already ./..., and §14.6's comparison applies to application repositories"
		if len(bd.ev.numbered("aggregates", r.Name)) > 0 {
			bd.find("aggregate-classc", "attempts", "aggregate", r.Name, "a class C repository has aggregate attempts")
		}
		bd.b.Aggregates = append(bd.b.Aggregates, row)
		return
	}
	if r.Aggregate == nil {
		row.Status, row.Why = "undefined", "§14.5's explicit exception: no conforming repository aggregate under its registered contexts"
		if r.Name != "cert-manager" {
			bd.find("aggregate-exception-repo", "not-cert-manager", "aggregate", r.Name, "the manifest gives an aggregate exception to a repository §14.5 does not name")
		}
		if len(bd.ev.numbered("aggregates", r.Name)) > 0 {
			bd.find("aggregate-exception-attempts", "attempts", "aggregate", r.Name, "a repository under §14.5's exception has aggregate attempts")
		}
		bd.b.Aggregates = append(bd.b.Aggregates, row)
		return
	}
	ctx, _ := registeredContext(r)
	// The aggregate's root is the main module root of each of its targets
	// where no workspace is in effect.
	if !hasWorkspace(ctx) {
		for _, t := range bd.m.Targets {
			if t.Repository != r.Name {
				continue
			}
			root, _, err := analysisRoot(t.GoMod, false)
			if err != nil || root != r.Aggregate.Workdir {
				bd.find("aggregate-root", "mismatch", "aggregate", r.Name+" "+config, "the registered aggregate command's directory %q is not the main module root %q of %s", r.Aggregate.Workdir, root, t.ID())
			}
		}
	}
	if config == "-" {
		row.Status, row.Why, row.Cond = "unavailable", "no admitted target names a configuration to pair under", "no-target"
		bd.b.Aggregates = append(bd.b.Aggregates, row)
		return
	}
	a, earlier, why := bd.latestAggregate(r.Name, config)
	row.Earlier = strings.Join(earlier, ",")
	if row.Earlier == "" {
		row.Earlier = "-"
	}
	if why != "" {
		row.Status, row.Why, row.Cond = "unavailable", why, "unreadable-attempt"
		bd.b.Aggregates = append(bd.b.Aggregates, row)
		return
	}
	if a == nil {
		row.Status, row.Why, row.Cond = "unavailable", "no aggregate attempt under the targets' configuration", "no-attempt"
		bd.b.Aggregates = append(bd.b.Aggregates, row)
		return
	}
	subject := r.Name + " " + config
	row.Attempt = a.ID
	bd.checkAttemptProduced(r.Name+" aggregate", a)
	d := bd.ev.Docs["aggregates/"+a.ID+"/stdout"]
	if d == nil {
		row.Status, row.Why, row.Cond = "unavailable", "the paired attempt produced no document", "document"
		bd.b.Aggregates = append(bd.b.Aggregates, row)
		return
	}
	want, cond, err := renderTarget(r.Aggregate.Workdir, aggregateRoot(r.Aggregate.Workdir, hasWorkspace(ctx)), r.Aggregate.Patterns)
	if err != nil {
		bd.find("aggregate-target", cond, "aggregate", subject, "the registered aggregate command does not render: %v", err)
	}
	if err == nil && !equalStrings(d.Target, want) {
		bd.find("aggregate-target", "mismatch", "aggregate", subject, "aggregate target %v, the registered command's %v", d.Target, want)
	}
	for _, issue := range contextMismatch(ctx, d.Context) {
		bd.find("aggregate-context", issue.Cond, "aggregate", subject, "%s", issue.Detail)
	}
	if want := bd.aggregateModules(r.Name); !equalStrings(d.FirstPartyModules, want) {
		bd.find("aggregate-first-party", "mismatch", "aggregate", subject, "first_party_modules %q; the union of its targets' expected modules is %q", d.FirstPartyModules, want)
	}
	if d.Config == nil && a.Config != "none" {
		bd.find("aggregate-config", "document-missing", "aggregate", subject, "the run mounted %s and the document reports no configuration", a.Config)
	}
	if d.Config != nil && a.Config == "none" {
		bd.find("aggregate-config", "document-unexpected", "aggregate", subject, "the document reports a configuration the run did not mount")
	}
	if d.Config != nil && a.Config != "none" && d.Config.Digest != a.Config {
		bd.find("aggregate-config", "digest", "aggregate", subject, "the document reports %s; the run mounted %s", d.Config.Digest, a.Config)
	}
	if a.Config != "none" {
		b, ok := bd.ev.Files["configs/"+a.Config+"/config.json"]
		if !ok || sha256Hex(b) != a.Config {
			bd.find("aggregate-config", "bytes", "aggregate", subject, "the mounted configuration %s is not archived under its digest", a.Config)
		}
		// Check 8 for a configured aggregate attempt: the document declares
		// the bytes' rules, the applied and unmatched rules partition them,
		// and the runner's digest check passed.
		if ok && d.Config != nil {
			if rules, err := configRules(b); err == nil && jsonOf(rules) != jsonOf(d.Config.DeclaredRules) {
				bd.find("aggregate-config", "rules", "aggregate", subject, "the bytes declare %v; the document %v", rules, d.Config.DeclaredRules)
			}
			if len(d.AppliedRules)+len(d.UnmatchedRules) != len(d.Config.DeclaredRules) {
				bd.find("aggregate-config", "partition", "aggregate", subject, "%d applied and %d unmatched rules do not partition %d declared", len(d.AppliedRules), len(d.UnmatchedRules), len(d.Config.DeclaredRules))
			}
		}
		if a.ConfigDigestCheck != "ok" {
			bd.find("aggregate-config", "digest-check", "aggregate", subject, "the attempt's config_digest_check is %q", a.ConfigDigestCheck)
		}
	}
	if bd.flagged(subject) || bd.flagged(r.Name+" aggregate") || bd.flagged("aggregates/"+a.ID) {
		// Reported above; an aggregate a check found against pairs with
		// nothing.
		row.Status, row.Why, row.Cond = "unavailable", "the paired attempt "+a.ID+" fails validation: see findings", "validation"
		bd.b.Aggregates = append(bd.b.Aggregates, row)
		return
	}
	row.Status, row.OwnershipComplete = "available", strconv.FormatBool(d.OwnershipComplete)
	row.RetainingViaLocal, row.ExternalPackages, row.DirectRoots = len(d.RetainingViaLocal()), d.ExternalPackages(), len(d.Roots)
	bd.b.Aggregates = append(bd.b.Aggregates, row)
}

var verdictForExit = map[int]string{0: "unchanged", 1: "changed", 3: "unscored"}

// comparisons is check 11: comparisons.json and every checker run's record,
// each run authenticated against its archived inputs.
func (bd *builder) comparisons() error {
	dir := "sessions/" + bd.opt.CompareSession
	b, err := bd.file(dir + "/comparisons.json")
	if err != nil {
		return err
	}
	var cs []Comparison
	if err := strict(b, &cs); err != nil {
		return refuse("comparison-json", "parse", "comparisons.json: %v", err)
	}
	byTarget := map[string]Comparison{}
	for _, c := range cs {
		if _, dup := byTarget[c.Target]; dup {
			bd.find("comparison-dup", "duplicate", "comparison", c.Target, "comparisons.json has two dispositions")
		}
		byTarget[c.Target] = c
	}
	bd.disp = byTarget
	for id, a := range bd.adm {
		if _, ok := byTarget[id]; !ok && a.Status == "eligible" {
			bd.find("comparison-missing", "absent", "comparison", id, "an admitted target has no comparison disposition")
		}
	}
	for id := range byTarget {
		if _, ok := bd.adm[id]; !ok {
			bd.find("comparison-extra", "unknown", "comparison", id, "a comparison disposition for a target admission does not list")
		}
	}
	// The store's comparison records are exactly the runs comparisons.json
	// names, one per target.
	for _, s := range bd.ev.subjects("comparisons") {
		ns := bd.ev.numbered("comparisons", s)
		c, ok := byTarget[s]
		rec, _ := bd.rel(c.Record)
		if len(ns) != 1 {
			bd.find("comparison-records", "count", "comparison", s, "the store holds %d checker records %v", len(ns), ns)
		}
		if !ok {
			bd.find("comparison-records", "unnamed", "comparison", s, "comparisons.json names no disposition for a stored checker record")
		}
		if ok && len(ns) == 1 && rec != "comparisons/"+ns[0] {
			bd.find("comparison-records", "path", "comparison", s, "comparisons.json names another record; the store's is %s", ns[0])
		}
	}
	scopeID := ToolIdentity{}
	ib, err := bd.file(dir + "/tools/scopecheck.identity.json")
	if err != nil {
		return err
	}
	if err := strict(ib, &scopeID); err != nil {
		return refuse("comparison-tool-json", "parse", "tools/scopecheck.identity.json: %v", err)
	}
	for _, t := range bd.m.Targets {
		c, ok := byTarget[t.ID()]
		if ok && c.Admission != bd.adm[t.ID()].Status {
			bd.find("comparison-admission", "mismatch", "comparison", t.ID(), "the disposition was made under admission %q; admission.json gives %q", c.Admission, bd.adm[t.ID()].Status)
		}
		if ok && c.Aggregate.Repository != t.Repository {
			bd.find("comparison-aggregate-repository", "mismatch", "comparison", t.ID(), "the disposition's aggregate is %s's", c.Aggregate.Repository)
		}
		tr := bd.targetRow(t.ID())
		if !ok || tr == nil {
			continue
		}
		r := bd.repo(t.Repository)
		row := ComparisonRow{Target: t.ID(), Repository: t.Repository, Outcome: c.Outcome, Record: "-", Exit: "-",
			TargetAttempt: tr.Attempt, AggregateAttempt: "-", TargetExternal: tr.ExternalPackages, AggregateExternal: noValue,
			Authenticated: "-"}
		agg := bd.aggregateRow(t.Repository, tr.Config)
		if r.Class == "C" {
			row.RatioStatus = "not_applicable: class C"
			if c.Outcome != "not_applicable" {
				bd.find("comparison-classc", "outcome", "comparison", t.ID(), "class C disposition is %q", c.Outcome)
			}
			if c.Ratio != "not_applicable" {
				bd.find("comparison-classc", "ratio", "comparison", t.ID(), "class C ratio is %q", c.Ratio)
			}
			if c.Record != "" {
				bd.find("comparison-classc", "record", "comparison", t.ID(), "a class C disposition names a checker record")
			}
			row.Outcome = "not_applicable"
			bd.b.Comparisons = append(bd.b.Comparisons, row)
			continue
		}
		if r.Aggregate == nil {
			row.RatioStatus = "undefined: §14.5 exception"
			if !strings.HasPrefix(c.Outcome, "undefined: ") {
				bd.find("comparison-exception", "outcome", "comparison", t.ID(), "exception disposition is %q", c.Outcome)
			}
			if !strings.HasPrefix(c.Ratio, "undefined: ") {
				bd.find("comparison-exception", "ratio", "comparison", t.ID(), "exception ratio is %q", c.Ratio)
			}
			if c.Record != "" {
				bd.find("comparison-exception", "record", "comparison", t.ID(), "an exception disposition names a checker record")
			}
			row.Outcome = "undefined"
			bd.b.Comparisons = append(bd.b.Comparisons, row)
			continue
		}
		row.AggregateAttempt = agg.Attempt
		row.AggregateExternal = agg.ExternalPackages
		row.RatioStatus = ratioStatus(tr.ExternalPackages, agg)
		if want := ratioString(tr.ExternalPackages, agg); want != c.Ratio {
			bd.find("comparison-ratio", "mismatch", "comparison", t.ID(), "comparisons.json ratio %q; the documents give %q", c.Ratio, want)
		}
		if c.Aggregate.Attempt != agg.Attempt && agg.Status == "available" {
			bd.find("comparison-pairing", "attempt", "comparison", t.ID(), "comparisons.json pairs aggregate %s; the store's latest under %s is %s", c.Aggregate.Attempt, tr.Config, agg.Attempt)
		}
		if c.Aggregate.Config != tr.Config {
			bd.find("comparison-pairing", "config", "comparison", t.ID(), "comparisons.json pairs under configuration %s; the target ran under %s", c.Aggregate.Config, tr.Config)
		}
		if c.Aggregate.Status != agg.Status {
			bd.find("comparison-pairing", "status", "comparison", t.ID(), "comparisons.json records aggregate status %s; the store's is %s", c.Aggregate.Status, agg.Status)
		}
		if agg.Status != "available" {
			row.Outcome = "unavailable"
			row.AggregateExternal = noValue
			row.RatioStatus = "N/A: no aggregate available"
			bd.find("comparison-no-aggregate", agg.Cond, "comparison", t.ID(), "no aggregate is available: %s", agg.Why)
			bd.b.Comparisons = append(bd.b.Comparisons, row)
			continue
		}
		if err := bd.authenticateRun(t.ID(), c, &row, scopeID); err != nil {
			return err
		}
		bd.b.Comparisons = append(bd.b.Comparisons, row)
	}
	return nil
}

// aggregateRow is the repository's aggregate under one configuration.
func (bd *builder) aggregateRow(repo, config string) AggregateRow {
	for _, a := range bd.b.Aggregates {
		if a.Repository == repo && a.Config == config {
			return a
		}
	}
	return AggregateRow{Status: "unavailable", Attempt: "-", Cond: "no-row", Why: "no aggregate row under the target's configuration"}
}

// ratioStatus is §14.5's ratio with its N/A cases, in the order §14.5 and
// §14.6 state them: an incomplete aggregate first, then a zero aggregate,
// whose ratios are all N/A, then a zero target.
func ratioStatus(target int, a AggregateRow) string {
	if a.OwnershipComplete != "true" {
		return "N/A: aggregate ownership incomplete; excluded from the ratio denominator"
	}
	if a.ExternalPackages == 0 {
		return "N/A: aggregate has zero external package surface"
	}
	if target == 0 {
		return "N/A: target has zero external package surface"
	}
	return "defined"
}

// ratioString is the runner's spelling of the same ratio, for comparison.
func ratioString(target int, a AggregateRow) string {
	if s := ratioStatus(target, a); s != "defined" {
		return s
	}
	return fmt.Sprintf("%d/%d", a.ExternalPackages, target)
}

// authenticateRun checks one checker run: the tool that ran, the two inputs
// it was given, its exit, its verdict, and its output against the relation
// difference the two archived documents give.
func (bd *builder) authenticateRun(id string, c Comparison, row *ComparisonRow, scopeID ToolIdentity) error {
	var problems []string
	fail := func(check, cond, format string, a ...any) {
		problems = append(problems, fmt.Sprintf(format, a...))
		bd.find(check, cond, "comparison", id, format, a...)
	}
	rec, ok := bd.rel(c.Record)
	if !ok {
		fail("run-record", "absent", "no checker record under the store")
		row.Authenticated, row.Outcome = "no: no record under the store", "unauthenticated"
		return nil
	}
	row.Record = bd.member(rec)
	var run CheckerRun
	if err := strict(bd.ev.Files[rec+"/comparison.json"], &run); err != nil {
		fail("run-json", "parse", "comparison.json: %v", err)
	}
	exit, err := strconv.Atoi(strings.TrimSpace(string(bd.ev.Files[rec+"/exit"])))
	if err != nil {
		return refuse("run-exit-file", "parse", "%s/exit: %v", rec, err)
	}
	row.Exit = strconv.Itoa(exit)
	if c.Exit == nil {
		fail("run-exit-recorded", "absent", "comparisons.json records no exit, exit file %d", exit)
	}
	if c.Exit != nil && *c.Exit != exit {
		fail("run-exit-recorded", "differs", "comparisons.json exit %d, exit file %d", *c.Exit, exit)
	}
	sc := "sessions/" + bd.opt.CompareSession + "/tools/scopecheck"
	if len(run.Argv) != 3 {
		fail("run-argv", "length", "argv has %d elements", len(run.Argv))
		run.Argv = append(run.Argv, "", "", "")
	}
	if p, _ := bd.rel(run.Argv[0]); p != sc {
		fail("run-tool-path", "mismatch", "the checker that ran is not the session's archived scopecheck")
	}
	if run.Scopecheck != scopeID {
		fail("run-tool-record", "mismatch", "the run's recorded checker identity is not the session's archived scopecheck identity")
	}
	_, archived := bd.ev.Digest[sc]
	if !archived {
		fail("run-tool-bytes", "absent", "the session's scopecheck is not archived")
	}
	if archived && bd.ev.Digest[sc] != scopeID.SHA256 {
		fail("run-tool-bytes", "mismatch", "the session's scopecheck bytes hash to %s, its identity says %s", bd.ev.Digest[sc], scopeID.SHA256)
	}
	if cond, err := checkTool(run.Scopecheck, "scopecheck", bd.opt.ToolsCommit); err != nil {
		fail("run-tool-identity", cond, "scopecheck: %v", err)
	}
	tgt, _ := bd.rel(run.Argv[1])
	agg, _ := bd.rel(run.Argv[2])
	if tgt != "attempts/"+row.TargetAttempt+"/stdout" {
		fail("run-target-input", "path", "the target input is not the admitted attempt %s", row.TargetAttempt)
	}
	if run.TargetAttempt != row.TargetAttempt {
		fail("run-target-input", "recorded", "the run records target attempt %s, not the admitted %s", run.TargetAttempt, row.TargetAttempt)
	}
	if agg != "aggregates/"+row.AggregateAttempt+"/stdout" {
		fail("run-aggregate-input", "path", "the aggregate input is not the paired aggregate %s", row.AggregateAttempt)
	}
	if run.AggregateAttempt != row.AggregateAttempt {
		fail("run-aggregate-input", "recorded", "the run records aggregate attempt %s, not the paired %s", run.AggregateAttempt, row.AggregateAttempt)
	}
	v, scored := verdictForExit[exit]
	out := string(bd.ev.Files[rec+"/stdout"])
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if !scored {
		fail("run-exit-verdict", "unknown", "exit %d is no verdict", exit)
	}
	if lines[len(lines)-1] != "verdict\t"+v {
		fail("run-last-line", "mismatch", "exit %d, last line %q", exit, lines[len(lines)-1])
	}
	if c.Outcome != v {
		fail("run-outcome", "mismatch", "comparisons.json outcome %q; the exit gives %q", c.Outcome, v)
	}
	if run.Outcome != v {
		fail("run-outcome-record", "mismatch", "comparison.json outcome %q; the exit gives %q", run.Outcome, v)
	}
	td, ad := bd.ev.Docs[tgt], bd.ev.Docs[agg]
	if td == nil {
		fail("run-inputs-parse", "target", "the target input does not parse")
	}
	if ad == nil {
		fail("run-inputs-parse", "aggregate", "the aggregate input does not parse")
	}
	if td != nil && ad != nil {
		want, onlyT, onlyA, verdict := expectedOutput(td, ad)
		row.PairsTarget, row.PairsAggregate, row.OnlyTarget, row.OnlyAggregate = len(td.Pairs()), len(ad.Pairs()), onlyT, onlyA
		if out != want {
			fail("run-output", "mismatch", "stdout is not the relation difference of its two inputs")
		}
		if verdict != v {
			fail("run-verdict", "mismatch", "the inputs give verdict %s; the run %s", verdict, v)
		}
	}
	if stderr := string(bd.ev.Files[rec+"/stderr"]); stderr != "" {
		fail("run-stderr", "nonempty", "stderr is not empty")
	}
	if len(c.Warnings) != 0 {
		fail("run-warnings", "present", "comparisons.json records warnings %v", c.Warnings)
	}
	if len(problems) == 0 {
		// The verdict is read from the exit status, which every record of
		// the run has been held to.
		row.Authenticated, row.Outcome = "yes", v
		return nil
	}
	// A run that does not authenticate yields no verdict: its repository
	// is never scored from it, and never counted as unchanged.
	row.Authenticated, row.Outcome = "no: "+strings.Join(problems, "; "), "unauthenticated"
	return nil
}

// expectedOutput is the record set ADR-0005 fixes for the checker's standard
// output, computed from two documents: header lines, the pairs on each side
// only, sorted by root then package in byte order, and the verdict. The
// verdict's conditions are §14.6's: unscored where either document's
// ownership is incomplete or the aggregate has a root with non-empty
// S_X^local; otherwise changed where a pair is on one side only.
func expectedOutput(t, a *Doc) (string, int, int, string) {
	tj, _ := json.Marshal(t.Target)
	aj, _ := json.Marshal(a.Target)
	var b strings.Builder
	fmt.Fprintf(&b, "target\t%s\n", tj)
	fmt.Fprintf(&b, "aggregate\t%s\n", aj)
	fmt.Fprintf(&b, "ownership_complete\ttarget=%t\taggregate=%t\n", t.OwnershipComplete, a.OwnershipComplete)
	fmt.Fprintf(&b, "toolchain\ttarget=%s\taggregate=%s\n", t.toolchain(), a.toolchain())
	fmt.Fprintf(&b, "retaining_via_local\ttarget=%d\taggregate=%d\n", len(t.RetainingViaLocal()), len(a.RetainingViaLocal()))
	tp, ap := t.Pairs(), a.Pairs()
	fmt.Fprintf(&b, "pairs\ttarget=%d\taggregate=%d\n", len(tp), len(ap))
	only := func(x, y map[string]bool) []string {
		var out []string
		for p := range x {
			if !y[p] {
				out = append(out, p)
			}
		}
		sort.Strings(out)
		return out
	}
	ot, oa := only(tp, ap), only(ap, tp)
	for _, p := range ot {
		fmt.Fprintf(&b, "only_in_target\t%s\n", p)
	}
	for _, p := range oa {
		fmt.Fprintf(&b, "only_in_aggregate\t%s\n", p)
	}
	verdict := "unchanged"
	if len(ot) > 0 || len(oa) > 0 {
		verdict = "changed"
	}
	if !t.OwnershipComplete || !a.OwnershipComplete || len(a.RetainingViaLocal()) > 0 {
		verdict = "unscored"
	}
	fmt.Fprintf(&b, "verdict\t%s\n", verdict)
	return b.String(), len(ot), len(oa), verdict
}

// accounting is the membership table: every registered row, what became of
// it, and, for every admitted target without a checker run, the reason by
// name. An admitted target whose omission no rule explains is a finding.
func (bd *builder) accounting() {
	inManifest := map[int]bool{}
	for _, t := range bd.m.Targets {
		inManifest[t.Row] = true
	}
	comp := map[string]ComparisonRow{}
	for _, c := range bd.b.Comparisons {
		comp[c.Target] = c
	}
	for _, r := range bd.rows {
		row := MemberRow{Row: r.Row, Target: r.ID(), Repository: r.Repo, Disposition: r.Disposition,
			InManifest: inManifest[r.Row], Latest: "-", Admission: "-", Configured: "-", ComparisonOutcome: "-", Readable: true}
		ns := bd.ev.numbered("attempts", r.ID())
		row.Attempts = len(ns)
		row.Unreadable = len(bd.unreadable[r.ID()])
		if row.Unreadable > 0 {
			row.Readable = false
			row.Accounting = "unreadable: attempt " + strings.Join(bd.unreadable[r.ID()], ",") + " (see findings)"
			row.ComparisonRecords = len(bd.ev.numbered("comparisons", r.ID()))
			bd.b.Membership = append(bd.b.Membership, row)
			continue
		}
		if len(ns) > 0 {
			row.Latest = ns[len(ns)-1]
		}
		for i, id := range ns {
			at := bd.atts["attempts/"+id]
			switch at.Purpose {
			case "initial":
				row.Initial++
			case "rerun":
				row.Reruns++
			case "configured":
				row.ConfiguredAttempts++
				if i == 0 {
					row.ConfiguredFirst++
				} else {
					row.ConfiguredReruns++
				}
			default:
				row.OtherPurpose++
			}
		}
		if row.OtherPurpose > 0 {
			bd.find("attempt-purpose", "sum", "membership", r.ID(), "%d initial, %d rerun and %d configured attempts do not sum to %d; %d have another purpose", row.Initial, row.Reruns, row.ConfiguredAttempts, row.Attempts, row.OtherPurpose)
		}
		if a, ok := bd.adm[r.ID()]; ok {
			row.Admission = a.Status
			if a.Observation != nil {
				row.Configured = strconv.FormatBool(a.Observation.Configured)
			}
		}
		row.ComparisonRecords = len(bd.ev.numbered("comparisons", r.ID()))
		c, hasC := comp[r.ID()]
		if hasC {
			row.ComparisonOutcome = c.Outcome
		}
		repo := bd.repo(r.Repo)
		if !r.Accepted {
			row.Accounting = "not collected: " + r.Disposition + " in the collection record"
			if row.Attempts > 0 {
				bd.find("accounting-dropped", "attempts", "membership", r.ID(), "a row the record disposes %s has attempts", r.Disposition)
			}
			if row.ComparisonRecords > 0 {
				bd.find("accounting-dropped", "records", "membership", r.ID(), "a row the record disposes %s has checker records", r.Disposition)
			}
			bd.b.Membership = append(bd.b.Membership, row)
			continue
		}
		if row.Admission != "eligible" {
			row.Accounting = "not admitted: " + row.Admission
			if row.ComparisonRecords > 0 {
				bd.find("accounting-not-admitted", "records", "membership", r.ID(), "a target not admitted (%s) has checker records", row.Admission)
			}
			if d := bd.disp[r.ID()]; d.Outcome != "not_compared: target not admitted ("+row.Admission+")" {
				bd.find("accounting-not-admitted", "outcome", "membership", r.ID(), "a target not admitted (%s) has disposition %q", row.Admission, d.Outcome)
			}
			if d := bd.disp[r.ID()]; d.Ratio != "N/A: target not admitted" {
				bd.find("accounting-not-admitted", "ratio", "membership", r.ID(), "a target not admitted (%s) has ratio %q", row.Admission, d.Ratio)
			}
			bd.b.Membership = append(bd.b.Membership, row)
			continue
		}
		if bd.targetRow(r.ID()) == nil {
			// Admitted by the runner and refused here (checks 5–8).
			row.Accounting = "not counted: see findings"
			bd.b.Membership = append(bd.b.Membership, row)
			continue
		}
		compared := row.ComparisonRecords == 1 && verdictKnown(row.ComparisonOutcome)
		exception := r.Repo == "cert-manager" && row.ComparisonOutcome == "undefined" && row.ComparisonRecords == 0
		classC := repo != nil && repo.Class == "C" && row.ComparisonOutcome == "not_applicable" && row.ComparisonRecords == 0
		row.Accounting = "unexplained"
		if classC {
			row.Accounting = "no checker run: class C, outside §14.6's application comparison"
		}
		if exception {
			row.Accounting = "no checker run: cert-manager's §14.5 exception"
		}
		if compared {
			row.Accounting = "compared: one checker run"
		}
		if row.Accounting == "unexplained" {
			bd.find("accounting-unexplained", "unexplained", "membership", r.ID(), "an admitted target with %d checker records and disposition %q is not accounted for", row.ComparisonRecords, row.ComparisonOutcome)
		}
		bd.b.Membership = append(bd.b.Membership, row)
	}
}

func verdictKnown(o string) bool { return o == "unchanged" || o == "changed" || o == "unscored" }
