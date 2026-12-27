package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// escapes matches each escape of a JSON text in turn: a surrogate pair whole,
// half of one, which alone is six bytes long, and of any other the first two.
var escapes = regexp.MustCompile(`\\(?:u[dD][89abAB][0-9a-fA-F]{2}\\u[dD][c-fC-F][0-9a-fA-F]{2}|u[dD][89a-fA-F][0-9a-fA-F]{2}|.)`)

// members reads a JSON object whose keys are among allowed, spelled exactly so
// and each there at most once.
func members(b []byte, allowed ...string) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	if open, err := dec.Token(); err != nil || open != json.Delim('{') {
		return nil, fmt.Errorf("%.40s is not an object", b)
	}
	out := map[string]json.RawMessage{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return nil, err
		}
		key, _ := t.(string)
		if _, again := out[key]; again || !slices.Contains(allowed, key) {
			return nil, fmt.Errorf("the key %q is unknown or repeated", key)
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		out[key] = v
	}
	return out, nil
}

// parseConfigRules reads §4.6's configuration as depmag's discovery does, with
// a reader of its own, and returns its rules in §8's canonical rule order:
// every first_party rule in array order, then every external rule. The
// document's `config.declared_rules` must equal it.
//
// The shape is exact, as depmag's is: UTF-8, one JSON value, no half of a
// surrogate pair, no key unknown, repeated or in another case, and no null.
func parseConfigRules(b []byte) ([]Rule, error) {
	if !utf8.Valid(b) {
		return nil, errors.New("not UTF-8")
	}
	var one json.RawMessage
	if err := json.Unmarshal(b, &one); err != nil {
		return nil, err
	}
	for _, e := range escapes.FindAll(b, -1) {
		if len(e) == len(`\ud800`) {
			return nil, fmt.Errorf("the escape %s is half of a character", e)
		}
	}
	top, err := members(b, "ownership")
	if err != nil {
		return nil, err
	}
	lists := map[string]json.RawMessage{}
	if o, ok := top["ownership"]; ok {
		if lists, err = members(o, "first_party", "external"); err != nil {
			return nil, err
		}
	}
	patterns := map[string][]string{}
	for class, list := range lists {
		var ps []*string // nil for a null, which would otherwise read as ""
		if err := json.Unmarshal(list, &ps); err != nil {
			return nil, err
		}
		if ps == nil || slices.Contains(ps, nil) {
			return nil, fmt.Errorf("%s is or holds null", class)
		}
		for _, p := range ps {
			patterns[class] = append(patterns[class], *p)
		}
	}
	rules := []Rule{}
	seen := map[string]bool{}
	for _, class := range []string{"first_party", "external"} {
		for _, p := range patterns[class] {
			// §4.6's pattern language, as depmag enforces it.
			if star := strings.Count(p, "*"); p == "" || star > 1 || star == 1 && !strings.HasSuffix(p, "/*") {
				return nil, fmt.Errorf("pattern %q is not an exact module path or a terminal /* prefix", p)
			}
			if seen[p] {
				return nil, fmt.Errorf("pattern %q is declared twice", p)
			}
			seen[p] = true
			rules = append(rules, Rule{class, p})
		}
	}
	return rules, nil
}

// assertionStrings maps declared rules to §14.4's `ownership_assertions`
// form, "<pattern> -> <class>", one per rule in canonical rule order.
func assertionStrings(rules []Rule) []string {
	out := []string{}
	for _, r := range rules {
		out = append(out, r.Pattern+" -> "+r.Class)
	}
	return out
}

// Evidence is the owner's evidence file for a configuration: why each
// assertion is reproducible from the repository at its pin, and whether the
// configuration was planned or written in response to collection results.
type Evidence struct {
	Repository string `json:"repository"`
	// Origin is "planned" or "response".
	Origin string `json:"origin"`
	// TriggeredBy is the attempts whose results revealed the need; required
	// for a response.
	TriggeredBy []string `json:"triggered_by"`
	// Authority is the owner's ruling or decision the assertions rest on.
	Authority  string              `json:"authority"`
	Assertions []AssertionEvidence `json:"assertions"`
}

// AssertionEvidence supports one declared rule with lines of the pinned tree.
type AssertionEvidence struct {
	Class    string      `json:"class"`
	Pattern  string      `json:"pattern"`
	Evidence []PinnedRef `json:"evidence"`
}

// PinnedRef is one line of one file at the repository's pin, quoted exactly.
type PinnedRef struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// ConfigRecord is configs/<sha256>/record.json.
type ConfigRecord struct {
	Repository string    `json:"repository"`
	SHA256     string    `json:"sha256"`
	Archived   time.Time `json:"archived_utc"`
	Session    string    `json:"session"`
	Origin     string    `json:"origin"`
	Rules      []Rule    `json:"declared_rules"`
	// Verified lists each evidence line as read at the pin.
	Verified []string `json:"evidence_verified_at_pin"`
}

func (s Store) loadConfig(sum string) (*ConfigRecord, []byte, error) {
	if !sha256Re.MatchString(sum) {
		return nil, nil, fmt.Errorf("%q is not a configuration SHA-256", sum)
	}
	var rec ConfigRecord
	if err := readJSON(s.path("configs", sum, "record.json"), &rec); err != nil {
		return nil, nil, fmt.Errorf("configuration %s is not archived: %v", sum, err)
	}
	b, err := os.ReadFile(s.path("configs", sum, "config.json"))
	if err != nil {
		return nil, nil, err
	}
	// gate:R7b archived bytes still hash to their name.
	if sha256Hex(b) != sum || rec.SHA256 != sum {
		return nil, nil, fmt.Errorf("configuration %s: the archived bytes no longer hash to their name; "+
			"they are the evidence and are not replaced", sum)
	}
	return &rec, b, nil
}

// showAtPin reads a file of the repository at its registered pin from the
// git object store, without touching the work tree.
func (s *Session) showAtPin(r *Repository, file string) ([]byte, error) {
	res := s.Exec.Run([]string{"git", "--no-optional-locks", "-C", s.checkout(r.Name), "show", r.Pin + ":" + file})
	if res.Exit != 0 {
		return nil, fmt.Errorf("git show %s:%s exited %d: %s%s", r.Pin, file, res.Exit, res.Stderr, res.StartError)
	}
	return res.Stdout, nil
}

// verifyRef checks that a cited line is what the evidence quotes, at the pin.
func (s *Session) verifyRef(r *Repository, ref PinnedRef) error {
	b, err := s.showAtPin(r, ref.Path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	if ref.Line < 1 || ref.Line > len(lines) {
		return fmt.Errorf("%s has no line %d at %s", ref.Path, ref.Line, r.Pin)
	}
	if lines[ref.Line-1] != ref.Text {
		return fmt.Errorf("%s line %d at %s is %q, not %q", ref.Path, ref.Line, r.Pin, lines[ref.Line-1], ref.Text)
	}
	return nil
}

// configure archives configuration bytes with their SHA-256 and evidence,
// once. The machine checks are that the file is a configuration, that every
// declared rule has evidence and no evidence names an undeclared rule, that
// each cited line is at the pin as quoted, and that a response names the
// attempts that triggered it. Whether the evidence establishes ownership is
// the owner's judgement, which this does not make.
func (s *Session) configure(repo, configFile, evidenceFile string) (*ConfigRecord, error) {
	r := s.M.repo(repo)
	if r == nil {
		return nil, fmt.Errorf("unknown repository %q", repo)
	}
	cfg, err := os.ReadFile(configFile)
	if err != nil {
		return nil, err
	}
	rules, err := parseConfigRules(cfg)
	if err != nil {
		return nil, fmt.Errorf("%s is not an ownership configuration: %v", configFile, err)
	}
	evb, err := os.ReadFile(evidenceFile)
	if err != nil {
		return nil, err
	}
	var ev Evidence
	dec := json.NewDecoder(bytes.NewReader(evb))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&ev); err != nil {
		return nil, fmt.Errorf("evidence: %v", err)
	}
	// gate:R6a the evidence is for this repository, planned or a response
	// naming its trigger, under a stated authority.
	switch {
	case ev.Repository != repo:
		return nil, fmt.Errorf("evidence is for %q, not %q", ev.Repository, repo)
	case ev.Origin != "planned" && ev.Origin != "response":
		return nil, fmt.Errorf("evidence origin %q is neither planned nor response", ev.Origin)
	case ev.Origin == "response" && len(ev.TriggeredBy) == 0:
		return nil, errors.New("a configuration written in response to collection names the attempts that revealed the need")
	case strings.TrimSpace(ev.Authority) == "":
		return nil, errors.New("evidence names no owner ruling or decision as its authority")
	}
	// gate:R6b each triggering attempt is in the store.
	for _, id := range ev.TriggeredBy {
		subject := strings.SplitN(id, "/", 2)[0]
		t, isTarget := s.M.target(subject)
		if !attemptID.MatchString(id) || !(isTarget && t.Repository == repo || subject == repo) {
			return nil, fmt.Errorf("triggering attempt %q is not an attempt of %s", id, repo)
		}
		if !s.Store.attemptExists(id) {
			return nil, fmt.Errorf("triggering attempt %q is not in the store", id)
		}
	}
	byRule := map[Rule]AssertionEvidence{}
	for _, a := range ev.Assertions {
		k := Rule{a.Class, a.Pattern}
		if _, dup := byRule[k]; dup {
			return nil, fmt.Errorf("evidence lists %s %s twice", a.Class, a.Pattern)
		}
		byRule[k] = a
	}
	var verified []string
	for _, rule := range rules {
		a, ok := byRule[rule]
		// gate:R6c every declared rule has evidence.
		if !ok || len(a.Evidence) == 0 {
			return nil, fmt.Errorf("declared rule %s %s has no evidence", rule.Class, rule.Pattern)
		}
		delete(byRule, rule)
		for _, ref := range a.Evidence {
			// gate:R6d every cited line is at the pin as quoted.
			if err := s.verifyRef(r, ref); err != nil {
				return nil, fmt.Errorf("evidence for %s %s: %v", rule.Class, rule.Pattern, err)
			}
			verified = append(verified, fmt.Sprintf("%s %s: %s:%d %q", rule.Class, rule.Pattern, ref.Path, ref.Line, ref.Text))
		}
	}
	// gate:R6e no evidence names an undeclared rule.
	for k := range byRule {
		return nil, fmt.Errorf("evidence names %s %s, which the configuration does not declare", k.Class, k.Pattern)
	}
	sum := sha256Hex(cfg)
	dir := s.Store.path("configs", sum)
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return nil, err
	}
	// gate:R7a archived configuration bytes are never re-archived.
	if err := os.Mkdir(dir, 0o755); err != nil {
		return nil, fmt.Errorf("configuration %s is already archived; use it by its digest rather than archiving it again: %v", sum, err)
	}
	rec := &ConfigRecord{Repository: repo, SHA256: sum, Archived: time.Now().UTC(), Session: s.Name,
		Origin: ev.Origin, Rules: rules, Verified: verified}
	for name, b := range map[string][]byte{"config.json": cfg, "evidence.json": evb} {
		if err := writeNew(filepath.Join(dir, name), b); err != nil {
			return nil, err
		}
	}
	if err := writeJSON(filepath.Join(dir, "record.json"), rec); err != nil {
		return nil, err
	}
	return rec, nil
}

var attemptID = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]*/[0-9]{3,}$`)

func (s Store) attemptExists(id string) bool {
	if !attemptID.MatchString(id) {
		return false
	}
	for _, kind := range []string{"attempts", "aggregates"} {
		if _, err := os.Stat(filepath.Join(s.path(kind, filepath.FromSlash(id)), "attempt.json")); err == nil {
			return true
		}
	}
	return false
}
