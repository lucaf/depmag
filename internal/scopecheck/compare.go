package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"sort"
	"strings"
)

// schemaVersion is the §8.4 `schema_version` this checker reads. A document
// of another version may carry the same field names with another meaning, so
// it is refused rather than read.
const schemaVersion = 1

// rawDocument is the part of a `surface` document the comparison reads. Every
// field is a pointer so that an absent or null field is told apart from a
// zero one: §8.4 emits every list, `[]` when empty, so a missing one means the
// file is not what it claims to be.
type rawDocument struct {
	SchemaVersion     *int            `json:"schema_version"`
	Target            *[]string       `json:"target"`
	EffectiveContext  json.RawMessage `json:"effective_context"`
	OwnershipComplete *bool           `json:"ownership_complete"`
	// Config is omitted from a document produced with no configuration
	// (§8's ConfigRef, emitted with omitempty).
	Config *struct {
		Digest *string `json:"digest"`
	} `json:"config"`
	Surface *struct {
		Roots *[]struct {
			Root              *string   `json:"root"`
			ReachablePackages *[]string `json:"reachable_packages"`
			RetainedViaLocal  *[]string `json:"retained_via_local"`
		} `json:"roots"`
	} `json:"surface"`
}

// document is one surface document, reduced to what the comparison needs.
type document struct {
	target string // the `target` field, re-encoded as compact JSON
	// context is `effective_context`, each key's value canonical (see
	// canonical); compareContexts reads it.
	context  map[string]string
	complete bool // `ownership_complete`
	// config is the configuration's `digest`, or "" where the document
	// carries no configuration.
	config string
	// relation is the per-root `reachable_packages` relation as (root,
	// package) pairs.
	relation map[pair]bool
	// retainingLocal counts the roots whose `retained_via_local` is
	// non-empty: the roots with a non-empty S_X^local (§3.4).
	retainingLocal int
}

type pair struct{ root, pkg string }

func readDocument(path string) (*document, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseDocument(b)
}

func parseDocument(b []byte) (*document, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	var raw rawDocument
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("not a JSON document: %v", err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("more than one JSON value; a file holds one document")
	}

	if raw.SchemaVersion == nil {
		return nil, errors.New("no schema_version")
	}
	if *raw.SchemaVersion != schemaVersion {
		return nil, fmt.Errorf("schema_version %d; this checker reads %d", *raw.SchemaVersion, schemaVersion)
	}
	if raw.Surface == nil || raw.Surface.Roots == nil {
		return nil, errors.New("no surface.roots array; not a `surface` document")
	}
	if raw.Target == nil || len(*raw.Target) == 0 {
		return nil, errors.New("no target")
	}
	if raw.OwnershipComplete == nil {
		return nil, errors.New("no ownership_complete")
	}
	ctx, err := contextOf(raw.EffectiveContext)
	if err != nil {
		return nil, fmt.Errorf("effective_context: %v", err)
	}
	target, err := json.Marshal(*raw.Target)
	if err != nil {
		return nil, err
	}

	d := &document{
		target:   string(target),
		context:  ctx,
		complete: *raw.OwnershipComplete,
		relation: map[pair]bool{},
	}
	if raw.Config != nil {
		if raw.Config.Digest == nil || *raw.Config.Digest == "" {
			return nil, errors.New("config has no digest")
		}
		d.config = *raw.Config.Digest
	}
	roots := map[string]bool{}
	for i, row := range *raw.Surface.Roots {
		if row.Root == nil || *row.Root == "" {
			return nil, fmt.Errorf("surface.roots[%d] has no root", i)
		}
		root := *row.Root
		if roots[root] {
			return nil, fmt.Errorf("root %s has more than one row", root)
		}
		roots[root] = true
		if row.ReachablePackages == nil {
			return nil, fmt.Errorf("root %s has no reachable_packages list", root)
		}
		if row.RetainedViaLocal == nil {
			return nil, fmt.Errorf("root %s has no retained_via_local list", root)
		}
		for _, p := range *row.ReachablePackages {
			k := pair{root, p}
			if d.relation[k] {
				return nil, fmt.Errorf("root %s lists package %s twice in reachable_packages", root, p)
			}
			d.relation[k] = true
		}
		if len(*row.RetainedViaLocal) > 0 {
			d.retainingLocal++
		}
	}
	return d, nil
}

// contextOf reads `effective_context` as an object, each value canonical.
func contextOf(raw json.RawMessage) (map[string]string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, errors.New("absent")
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, errors.New("not an object")
	}
	out := map[string]string{}
	for k, v := range fields {
		c, err := canonical(v)
		if err != nil {
			return nil, fmt.Errorf("%s: %v", k, err)
		}
		out[k] = c
	}
	return out, nil
}

// canonical re-encodes a JSON value with object keys sorted at every level,
// so that two documents written with the same context compare equal whatever
// their key order or whitespace.
func canonical(raw json.RawMessage) (string, error) {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", err
	}
	b, err := json.Marshal(v) // encoding/json sorts map keys
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// The context keys compareContexts reads by a rule of their own. Every other
// key, one this checker does not know included, must match.
//
// §2.2.2: "Two results are comparable only when every graph-affecting input
// above matches", and of the toolchain, "A difference is reported as a
// warning rather than a hard incompatibility". So `toolchain` differing is a
// warning. `declared_go` and `declared_toolchain`, the directives of the
// analysis root's file, are not compared. That is this checker's choice under
// §2.2, which closes its list by its own words, "Graph-affecting inputs, all
// of which belong to the result identity"; the declared directives are not
// on it, while the running toolchain version is. It is not a claim that the
// two analyses read the same files: a multi-module target and its aggregate
// can read different go.mod files at the same pin.
//
// `tool_tags` must match too, but under two toolchains a difference in Go
// experiments alone is a second warning. A document can lack `tool_tags` or
// `gofips140`, which is not reporting it and not an empty list or `off`: where
// only one document lacks it the two are not comparable, and where both do
// they are compared on the rest. `gofips140` otherwise has every other key's
// rule.
//
// That the corpus protocol requires a result under its registered toolchain
// before it is used is a separate rule, not checked here: this compares two
// documents with each other, not either with a registration.
const (
	contextToolchain = "toolchain"
	contextToolTags  = "tool_tags"
	contextGOFIPS140 = "gofips140"
)

var contextNotCompared = map[string]bool{"declared_go": true, "declared_toolchain": true}

// compareContexts returns the warnings two comparable contexts carry, the
// toolchain's first, or an error naming every key in which they are not
// comparable.
func compareContexts(t, a map[string]string) ([]string, error) {
	keys := map[string]bool{}
	for k := range t {
		keys[k] = true
	}
	for k := range a {
		keys[k] = true
	}
	var differ []string
	var warnings []string
	tv, tok := t[contextToolchain]
	av, aok := a[contextToolchain]
	twoToolchains := tv != av || tok != aok
	if twoToolchains {
		warnings = append(warnings, fmt.Sprintf("the documents' toolchains differ, %s and %s; "+
			"§2.2.2 reports this as a warning, not an incompatibility", orAbsent(tv, tok), orAbsent(av, aok)))
	}
	for k := range keys {
		tv, tok := t[k]
		av, aok := a[k]
		if tok && aok && tv == av || contextNotCompared[k] || k == contextToolchain {
			continue
		}
		if (k == contextToolTags || k == contextGOFIPS140) && tok != aok {
			by := "target"
			if tok {
				by = "aggregate"
			}
			differ = append(differ, k+" (not reported by the "+by+" document)")
			continue
		}
		if k == contextToolTags && twoToolchains {
			if w, ok := experimentsWarning(tv, av); ok {
				warnings = append(warnings, w)
				continue
			}
		}
		differ = append(differ, k)
	}
	if len(differ) > 0 {
		sort.Strings(differ)
		return nil, fmt.Errorf("the two documents' effective_context differ in %s", strings.Join(differ, ", "))
	}
	return warnings, nil
}

// experimentsWarning is §2.2.2's second warning, for two `tool_tags` that are
// not equal, in documents made with two toolchains: it names the tags only one
// of them has. ok is false where the difference is not one in tags beginning
// `goexperiment.` alone: another tag differs, the two hold the same tags and
// still are not equal lists, or either is not a list of strings.
func experimentsWarning(target, aggregate string) (warning string, ok bool) {
	var t, a *[]string
	if json.Unmarshal([]byte(target), &t) != nil || json.Unmarshal([]byte(aggregate), &a) != nil || t == nil || a == nil {
		return "", false
	}
	var sides []string
	for _, side := range []struct {
		name       string
		has, lacks []string
	}{{"target", *t, *a}, {"aggregate", *a, *t}} {
		var only []string
		for _, tag := range side.has {
			if slices.Contains(side.lacks, tag) {
				continue
			}
			if !strings.HasPrefix(tag, "goexperiment.") {
				return "", false
			}
			only = append(only, tag)
		}
		if len(only) > 0 {
			sides = append(sides, strings.Join(only, ", ")+" in the "+side.name+" document only")
		}
	}
	if len(sides) == 0 {
		return "", false
	}
	return fmt.Sprintf("the documents' Go experiments differ, %s; §2.2.2 reports this beside a toolchain difference "+
		"as a second warning, not an incompatibility: the default experiments can change between releases, and the "+
		"tool tags do not tell that from an experiment that was set or switched off", strings.Join(sides, "; ")), true
}

// compareConfigs refuses a pair whose configuration identities differ: "Any
// result produced under an ownership assertion is not comparable to one
// produced without" (§4.7), and §8.4 puts the configuration's digest in a
// result's identity. Configuration on one side only is a difference.
func compareConfigs(t, a string) error {
	switch {
	case t == a:
		return nil
	case t == "":
		return errors.New("only the aggregate document carries an ownership configuration")
	case a == "":
		return errors.New("only the target document carries an ownership configuration")
	default:
		return fmt.Errorf("the two documents' configuration digests differ, %s and %s", t, a)
	}
}

func orAbsent(v string, ok bool) string {
	if !ok {
		return "absent"
	}
	return v
}

type verdict string

const (
	verdictUnchanged verdict = "unchanged"
	verdictChanged   verdict = "changed"
	verdictUnscored  verdict = "unscored"
)

// comparison is the report: both sides' status, the pairs found on one side
// only, and the verdict.
type comparison struct {
	target, aggregate *document
	onlyInTarget      []pair
	onlyInAggregate   []pair
	verdict           verdict
}

// compare tests the two relations for a difference in both directions.
//
// A comparison in which either side's ownership is incomplete, or the
// aggregate has a root that retains surface through no other direct root,
// is not scored changed or unchanged (ADR-0005, *The boolean is not the ratio*;
// O11's ruling 1 for the aggregate's ownership). Its pairs are still computed
// and reported: they are what a reader needs to see why.
func compare(target, aggregate *document) comparison {
	c := comparison{
		target:          target,
		aggregate:       aggregate,
		onlyInTarget:    difference(target.relation, aggregate.relation),
		onlyInAggregate: difference(aggregate.relation, target.relation),
	}
	switch {
	case !target.complete || !aggregate.complete || aggregate.retainingLocal > 0:
		c.verdict = verdictUnscored
	case len(c.onlyInTarget) > 0 || len(c.onlyInAggregate) > 0:
		c.verdict = verdictChanged
	default:
		c.verdict = verdictUnchanged
	}
	return c
}

// difference is a − b, sorted by root and then package in byte order.
func difference(a, b map[pair]bool) []pair {
	var out []pair
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].root != out[j].root {
			return out[i].root < out[j].root
		}
		return out[i].pkg < out[j].pkg
	})
	return out
}

// write prints the report, one tab-separated record per line, in the order
// ADR-0005's *Implementation notes* specify.
func (c comparison) write(w io.Writer) error {
	bw := bufio.NewWriter(w)
	fmt.Fprintf(bw, "target\t%s\n", c.target.target)
	fmt.Fprintf(bw, "aggregate\t%s\n", c.aggregate.target)
	fmt.Fprintf(bw, "ownership_complete\ttarget=%t\taggregate=%t\n", c.target.complete, c.aggregate.complete)
	fmt.Fprintf(bw, "toolchain\ttarget=%s\taggregate=%s\n",
		toolchainField(c.target), toolchainField(c.aggregate))
	fmt.Fprintf(bw, "retaining_via_local\ttarget=%d\taggregate=%d\n", c.target.retainingLocal, c.aggregate.retainingLocal)
	fmt.Fprintf(bw, "pairs\ttarget=%d\taggregate=%d\n", len(c.target.relation), len(c.aggregate.relation))
	for _, p := range c.onlyInTarget {
		fmt.Fprintf(bw, "only_in_target\t%s\t%s\n", p.root, p.pkg)
	}
	for _, p := range c.onlyInAggregate {
		fmt.Fprintf(bw, "only_in_aggregate\t%s\t%s\n", p.root, p.pkg)
	}
	fmt.Fprintf(bw, "verdict\t%s\n", c.verdict)
	return bw.Flush()
}

// toolchainField is a document's `toolchain` for the report: the string
// unquoted, or null.
func toolchainField(d *document) string {
	v, ok := d.context[contextToolchain]
	if !ok {
		return "absent"
	}
	var s string
	if json.Unmarshal([]byte(v), &s) == nil {
		return s
	}
	return v
}
