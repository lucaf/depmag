package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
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
	Surface           *struct {
		Roots *[]struct {
			Root              *string   `json:"root"`
			ReachablePackages *[]string `json:"reachable_packages"`
			RetainedViaLocal  *[]string `json:"retained_via_local"`
		} `json:"roots"`
	} `json:"surface"`
}

// document is one surface document, reduced to what the comparison needs.
type document struct {
	target   string // the `target` field, re-encoded as compact JSON
	context  string // `effective_context`, canonical: see canonical
	complete bool   // `ownership_complete`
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
	ctx, err := canonical(raw.EffectiveContext)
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

// canonical re-encodes a JSON object with its keys sorted at every level, so
// that two documents written with the same context compare equal whatever
// their key order or whitespace.
func canonical(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", errors.New("absent")
	}
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return "", err
	}
	if _, ok := v.(map[string]any); !ok {
		return "", errors.New("not an object")
	}
	b, err := json.Marshal(v) // encoding/json sorts map keys
	if err != nil {
		return "", err
	}
	return string(b), nil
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
// aggregate retains surface through an unresolved `local` boundary, is not
// scored changed or unchanged (ADR-0005, *The boolean is not the ratio*; O11's
// ruling 1 for the aggregate's ownership). Its pairs are still computed and
// reported: they are what a reader needs to see why.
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
