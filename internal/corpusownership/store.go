package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Result is what one process did: its exact output and real exit status.
// Exit is -1 when the process could not be started, StartError saying why.
type Result struct {
	Stdout, Stderr []byte
	Exit           int
	StartError     string
	Started, Ended time.Time
}

// Executor runs a process. The tests substitute one; the runner never calls
// os/exec except through execReal.
type Executor interface {
	Run(argv []string) Result
}

type execReal struct{}

func (execReal) Run(argv []string) Result {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	r := Result{Started: time.Now().UTC()}
	err := cmd.Run()
	r.Ended = time.Now().UTC()
	r.Stdout, r.Stderr = stdout.Bytes(), stderr.Bytes()
	var exit *exec.ExitError
	switch {
	case err == nil:
	case errors.As(err, &exit):
		r.Exit = exit.ExitCode()
	default:
		r.Exit, r.StartError = -1, err.Error()
	}
	return r
}

// The evidence store is append-only. A directory is created exclusively and
// a file once; nothing in it is rewritten, so an earlier attempt can be read
// but never replaced.
//
//	sessions/<stamp>/       one per runner invocation: runner bytes, manifest,
//	                        tool identities, image inspection, stage reports
//	attempts/<target>/<n>/  one per target analysis
//	aggregates/<repo>/<n>/  one per aggregate analysis
//	configs/<sha256>/       archived configuration bytes and their evidence
//	comparisons/<target>/<n>/ one per scopecheck invocation
type Store struct{ Root string }

func (s Store) path(elem ...string) string {
	return filepath.Join(append([]string{s.Root}, elem...)...)
}

// writeNew writes a file that must not exist.
func writeNew(name string, b []byte) error {
	// gate:R16 evidence files are created once, never overwritten.
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o444)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func writeJSON(name string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeNew(name, append(b, '\n'))
}

func readJSON(name string, v any) error {
	b, err := os.ReadFile(name)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

func sha256Hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func fileSHA256(name string) (string, error) {
	b, err := os.ReadFile(name)
	if err != nil {
		return "", err
	}
	return sha256Hex(b), nil
}

// newNumbered creates the next numbered directory under dir, exclusively,
// and returns its number. Numbers are never reused.
func newNumbered(dir string) (string, int, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", 0, err
	}
	n := len(numbered(dir)) + 1
	for {
		p := filepath.Join(dir, fmt.Sprintf("%03d", n))
		err := os.Mkdir(p, 0o755)
		if err == nil {
			return p, n, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return "", 0, err
		}
		n++
	}
}

// numbered lists the numbered subdirectories of dir in order.
func numbered(dir string) []int {
	entries, _ := os.ReadDir(dir)
	var out []int
	for _, e := range entries {
		if n, err := strconv.Atoi(e.Name()); err == nil && e.IsDir() {
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return out
}

// Attempt is attempt.json: what was run for a target or an aggregate, with
// what, why, and what it referred to. The raw output sits beside it.
type Attempt struct {
	ID      string `json:"id"`
	Kind    string `json:"kind"` // target | aggregate
	Subject string `json:"subject"`
	Session string `json:"session"`
	// ManifestSHA256 is the manifest the attempt was planned from.
	ManifestSHA256 string `json:"manifest_sha256"`
	Purpose        string `json:"purpose"` // initial | rerun | configured
	Reason         string `json:"reason,omitempty"`
	// Previous is every earlier attempt of the same subject, referred to and
	// never replaced.
	Previous            []string `json:"previous_attempts"`
	AcquisitionEvidence string   `json:"acquisition_evidence,omitempty"`
	// Config is "none" or the SHA-256 of archived configuration bytes, the
	// ones mounted for this run.
	Config     string             `json:"config"`
	Discovered []DiscoveredConfig `json:"discovered_configuration"`
	Tool       ToolIdentity       `json:"depmag"`
	Argv       []string           `json:"argv"`
	Started    time.Time          `json:"started_utc"`
	Ended      time.Time          `json:"ended_utc"`
	Exit       int                `json:"exit"`
	StartError string             `json:"start_error,omitempty"`
	Before     CheckoutState      `json:"checkout_before"`
	After      CheckoutState      `json:"checkout_after"`
	// Copy is the disposable copy's integrity, where one was used.
	Copy *CopyIntegrity `json:"copy_integrity,omitempty"`
	// Outcome is "document", "no_document" or "malformed: <why>".
	Outcome string `json:"outcome"`
	// Acquisition separates a diagnosed cache gap from other failures.
	Acquisition       string   `json:"acquisition"` // ok | cache_gap | execution_failure
	CacheGapModules   []string `json:"cache_gap_modules,omitempty"`
	ConfigDigestCheck string   `json:"config_digest_check"`
}

// CheckoutState is a host-side read of a source checkout.
type CheckoutState struct {
	Head        string `json:"head"`
	Status      string `json:"status_porcelain_ignored"`
	GitExitHead int    `json:"git_exit_head"`
	GitExitStat int    `json:"git_exit_status"`
	OK          bool   `json:"ok"`
}

// CopyIntegrity is the hash comparison of the disposable copy's module and
// workspace files, before and after the analysis, against the record.
type CopyIntegrity struct {
	Before map[string]string `json:"before"`
	After  map[string]string `json:"after"`
	OK     bool              `json:"ok"`
	Why    string            `json:"why,omitempty"`
}

// DiscoveredConfig is a `.depmag.json` found at a §4.6 candidate root of the
// checkout, archived with its bytes' digest.
type DiscoveredConfig struct {
	Locator  string `json:"locator"`
	RepoPath string `json:"repo_path"`
	SHA256   string `json:"sha256,omitempty"`
	Mode     string `json:"mode"`
}

// loadAttempts reads every attempt of one subject, in order. A directory
// without attempt.json is an interrupted attempt and is returned as such.
func (s Store) loadAttempts(kind, subject string) []*Attempt {
	dir := s.path(kindDir(kind), subject)
	var out []*Attempt
	for _, n := range numbered(dir) {
		id := fmt.Sprintf("%s/%03d", subject, n)
		a := &Attempt{ID: id, Kind: kind, Subject: subject, Outcome: "interrupted"}
		if err := readJSON(filepath.Join(dir, fmt.Sprintf("%03d", n), "attempt.json"), a); err != nil {
			a = &Attempt{ID: id, Kind: kind, Subject: subject, Outcome: "interrupted: " + err.Error()}
		}
		out = append(out, a)
	}
	return out
}

func (s Store) attemptDir(a *Attempt) string {
	return s.path(kindDir(a.Kind), a.ID)
}

// kindDir is where attempts of a kind are kept: targets' under attempts/,
// aggregates' under aggregates/.
func kindDir(kind string) string {
	if kind == "aggregate" {
		return "aggregates"
	}
	return "attempts"
}

// attemptDocument reads an attempt's document, if it produced one.
func (s Store) attemptDocument(a *Attempt) (*Document, []byte, error) {
	if a.Outcome != "document" {
		return nil, nil, fmt.Errorf("attempt %s: %s", a.ID, a.Outcome)
	}
	b, err := os.ReadFile(filepath.Join(s.attemptDir(a), "stdout"))
	if err != nil {
		return nil, nil, err
	}
	d, err := parseDocument(b)
	return d, b, err
}

func ids(as []*Attempt) []string {
	out := []string{}
	for _, a := range as {
		out = append(out, a.ID)
	}
	return out
}

func splitList(s string) []string {
	var out []string
	for _, f := range strings.Split(s, ",") {
		if f = strings.TrimSpace(f); f != "" {
			out = append(out, f)
		}
	}
	return out
}
