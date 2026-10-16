package main

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// AggregateStatus is the diagnostic state of a repository aggregate under
// one configuration. It is never an admission status: §14.5 says "§14.4's
// target admission gate does not apply to it".
type AggregateStatus struct {
	Repository  string   `json:"repository"`
	Config      string   `json:"config"`
	Attempt     string   `json:"attempt,omitempty"`
	Status      string   `json:"status"`
	Acquisition string   `json:"acquisition,omitempty"`
	CacheGap    []string `json:"cache_gap_modules,omitempty"`
	Why         string   `json:"why,omitempty"`
	// OwnershipComplete and RetainingViaLocal are recorded beside the
	// figures, as §14.5 and §14.6 require.
	OwnershipComplete *bool    `json:"ownership_complete,omitempty"`
	RetainingViaLocal []string `json:"roots_retaining_via_local,omitempty"`
	ExternalPackages  *int     `json:"external_packages,omitempty"`
	doc               *Document
	docPath           string
}

// aggregateStatus reads the latest aggregate attempt for a repository under
// the configuration a target used. Pairing is by the configuration the
// runner archived and mounted, not by reading the documents: whether two
// documents are comparable is scopecheck's decision.
func (s *Session) aggregateStatus(r *Repository, config string) AggregateStatus {
	st := AggregateStatus{Repository: r.Name, Config: config}
	if r.Class == "C" {
		st.Status, st.Why = "not_applicable", "class C: §14.6's comparison applies to application repositories"
		return st
	}
	if r.Aggregate == nil {
		st.Status, st.Why = "undefined", r.AggregateException
		return st
	}
	var latest *Attempt
	for _, a := range s.Store.loadAttempts("aggregate", r.Name) {
		if a.Config == config {
			latest = a
		}
	}
	if latest == nil {
		st.Status, st.Why = "unavailable", "no aggregate attempt under this configuration; obtain one"
		return st
	}
	st.Attempt, st.Acquisition, st.CacheGap = latest.ID, latest.Acquisition, latest.CacheGapModules
	doc, _, err := s.Store.attemptDocument(latest)
	switch {
	// gate:R9d the aggregate was planned from this manifest and produced by
	// the verified depmag of -tools-commit, as a target's attempt must be.
	case latest.ManifestSHA256 != s.ManifestSHA256 || latest.Tool.SHA256 == "" ||
		checkTool(latest.Tool, "github.com/lucaf/depmag/cmd/depmag", s.M.Platform, s.Opt.ToolsCommit) != nil:
		st.Status, st.Why = "unavailable", "the aggregate was not produced by the verified depmag of -tools-commit from this manifest"
		return st
	case latest.Acquisition == "cache_gap":
		st.Status, st.Why = "unavailable", "cache gap: the offline analysis could not load its dependency closure"
		return st
	case err != nil || latest.Exit != 0:
		st.Status, st.Why = "unavailable", fmt.Sprintf("execution failure requiring inspection: exit %d, %s", latest.Exit, latest.Outcome)
		return st
	// gate:R9a the aggregate's checkout and copy evidence hold.
	case !latest.Before.OK || !latest.After.OK || r.DisposableCopy != nil && (latest.Copy == nil || !latest.Copy.OK):
		st.Status, st.Why = "unavailable", "the checkout or the disposable copy was not verified"
		return st
	// gate:R9b the aggregate's configuration is the bytes its run used.
	case !strings.HasPrefix(configDigestCheck(latest, doc, s.configBytes(latest)), "ok"):
		st.Status, st.Why = "unavailable", configDigestCheck(latest, doc, s.configBytes(latest))
		return st
	}
	// gate:R9c the aggregate is this repository's registered aggregate.
	if why := s.aggregateIdentity(r, doc); why != "" {
		st.Status, st.Why = "unavailable", "not this repository's registered aggregate: "+why
		return st
	}
	c, n := doc.OwnershipComplete, doc.externalPackages()
	st.Status, st.OwnershipComplete, st.RetainingViaLocal, st.ExternalPackages = "available", &c, doc.retainingLocal(), &n
	st.doc, st.docPath = doc, filepath.Join(s.Store.attemptDir(latest), "stdout")
	return st
}

// configBytes is the configuration an attempt used: its archived bytes, or
// the copy of what discovery found in the checkout; nil for none.
func (s *Session) configBytes(at *Attempt) []byte {
	if at.Config != "none" {
		_, b, _ := s.Store.loadConfig(at.Config)
		return b
	}
	return discoveredBytes(s.Store.attemptDir(at), at.Discovered)
}

// aggregateIdentity checks the aggregate against what was fixed for it: its
// command's target, the registered context, and the in-scope modules.
func (s *Session) aggregateIdentity(r *Repository, d *Document) string {
	want, err := expectedAggregateTarget(*r)
	if err != nil {
		return err.Error()
	}
	if !equalStrings(d.Target, want) {
		return fmt.Sprintf("target %q, the aggregate command's %q", d.Target, want)
	}
	if why := contextMismatch(r.Context, d.Context); why != "" {
		return why
	}
	if mods := s.M.aggregateModules(r.Name); !equalStrings(d.FirstPartyModules, mods) {
		return fmt.Sprintf("first_party_modules %q, in-scope %q", d.FirstPartyModules, mods)
	}
	return ""
}

// Comparison is one target's §14.6 outcome, with the §14.5 ratio beside it.
type Comparison struct {
	Target    string          `json:"target"`
	Admission string          `json:"admission"`
	Aggregate AggregateStatus `json:"aggregate"`
	// Outcome is unchanged, changed or unscored when scopecheck's exit status
	// and its output's final verdict line agree; refused when it made no
	// comparison (exit 2, no stdout, and every stderr line its own
	// non-warning `scopecheck: ` diagnostic); checker_failure for anything
	// else; otherwise why no comparison was attempted.
	Outcome  string   `json:"outcome"`
	Record   string   `json:"record,omitempty"`
	Exit     *int     `json:"scopecheck_exit,omitempty"`
	Warnings []string `json:"scopecheck_warnings,omitempty"`
	// Ratio is aggregate / target external packages, or why it is N/A or
	// undefined.
	Ratio string `json:"ratio"`
}

var verdictForExit = map[int]string{0: "unchanged", 1: "changed", 3: "unscored"}

// compareTarget runs the built scopecheck on an admitted target and its
// aggregate. It reimplements none of scopecheck's decisions: the exit status
// is the outcome, 2 is a refusal and never an unchanged verdict.
func (s *Session) compareTarget(ad Admission) (Comparison, error) {
	t, _ := s.M.target(ad.Target)
	r := s.M.repo(t.Repository)
	c := Comparison{Target: ad.Target, Admission: ad.Status}
	if ad.Status != statusEligible {
		c.Outcome, c.Ratio = "not_compared: target not admitted ("+ad.Status+")", "N/A: target not admitted"
		c.Aggregate = AggregateStatus{Repository: r.Name}
		return c, nil
	}
	at := s.Store.loadAttempts("target", ad.Target)
	latest := at[len(at)-1]
	c.Aggregate = s.aggregateStatus(r, latest.Config)
	switch c.Aggregate.Status {
	case "not_applicable":
		c.Outcome, c.Ratio = "not_applicable", "not_applicable"
		return c, nil
	case "undefined":
		c.Outcome, c.Ratio = "undefined: "+c.Aggregate.Why, "undefined: "+c.Aggregate.Why
		return c, nil
	case "unavailable":
		c.Outcome, c.Ratio = "unavailable: "+c.Aggregate.Why, "unavailable: "+c.Aggregate.Why
		return c, nil
	}
	// §14.6: "The §14.5 ratio is reported beside a scored comparison but is
	// not its test", for single-target application repositories as for
	// multi-target ones.
	c.Ratio = ratio(ad.Observation.ExternalPackages, c.Aggregate)

	dir, _, err := newNumbered(s.Store.path("comparisons", ad.Target))
	if err != nil {
		return c, err
	}
	c.Record = dir
	argv := []string{s.Scopecheck.Path, filepath.Join(s.Store.attemptDir(latest), "stdout"), c.Aggregate.docPath}
	res := s.Exec.Run(argv)
	files := map[string][]byte{"stdout": res.Stdout, "stderr": res.Stderr, "exit": []byte(strconv.Itoa(res.Exit) + "\n")}
	for name, b := range files {
		if err := writeNew(filepath.Join(dir, name), b); err != nil {
			return c, err
		}
	}
	exit := res.Exit
	c.Exit = &exit
	for _, l := range strings.Split(string(res.Stderr), "\n") {
		if strings.HasPrefix(l, "scopecheck: warning:") {
			c.Warnings = append(c.Warnings, l)
		}
	}
	lines := strings.Split(strings.TrimSuffix(string(res.Stdout), "\n"), "\n")
	switch v, scored := verdictForExit[exit]; {
	// gate:R10 a verdict is the exit status and the output agreeing; exit 2
	// with no output and only scopecheck's own non-warning diagnostics on
	// stderr is a refusal; anything else is a checker failure.
	case scored && lines[len(lines)-1] == "verdict\t"+v:
		c.Outcome = v
	case exit == 2 && len(res.Stdout) == 0 && onlyRefusal(res.Stderr):
		c.Outcome = "refused: " + strings.TrimSpace(string(res.Stderr))
	default:
		c.Outcome = fmt.Sprintf("checker_failure: exit %d %s", exit, res.StartError)
	}
	err = writeJSON(filepath.Join(dir, "comparison.json"), map[string]any{
		"argv": argv, "started_utc": res.Started, "ended_utc": res.Ended, "target_attempt": latest.ID,
		"aggregate_attempt": c.Aggregate.Attempt, "scopecheck": s.Scopecheck, "outcome": c.Outcome,
		"written_utc": time.Now().UTC()})
	return c, err
}

// onlyRefusal reports whether stderr holds scopecheck's own diagnostics and
// nothing else: at least one line, every line written by scopecheck, none a
// warning. A runtime panic or abort writes lines that are not its own.
func onlyRefusal(stderr []byte) bool {
	lines := strings.Split(strings.TrimRight(string(stderr), "\n"), "\n")
	if len(stderr) == 0 {
		return false
	}
	for _, l := range lines {
		if !strings.HasPrefix(l, "scopecheck: ") || strings.HasPrefix(l, "scopecheck: warning:") {
			return false
		}
	}
	return true
}

// ratio is §14.5's aggregate / target, with its undefined cases: a target or
// aggregate with zero external surface, or an aggregate whose ownership is
// incomplete, has ratio N/A.
func ratio(target int, a AggregateStatus) string {
	switch {
	case !*a.OwnershipComplete:
		return "N/A: aggregate ownership incomplete; excluded from the ratio denominator"
	case *a.ExternalPackages == 0:
		return "N/A: aggregate has zero external package surface"
	case target == 0:
		return "N/A: target has zero external package surface"
	}
	return fmt.Sprintf("%d/%d", *a.ExternalPackages, target)
}

func (s *Session) compare(targets []Target) ([]Comparison, error) {
	var out []Comparison
	for _, t := range targets {
		c, err := s.compareTarget(s.admitTarget(t))
		if err != nil {
			return out, err
		}
		s.logf("%s\t%s\t%s", c.Target, c.Outcome, c.Ratio)
		out = append(out, c)
	}
	return out, writeJSON(filepath.Join(s.Dir, "comparisons.json"), out)
}
