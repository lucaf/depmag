package reach

import (
	"fmt"

	"github.com/lucaf/depmag/internal/model"
)

// AllPaths is `who --all-paths` (§6.4): every path of every owner of o, at
// node identity, keyed by root. o is Who(in)'s result, read for its subject
// nodes and its owners and not changed: subject resolution, the owners, each
// shortest path and completeness are Who's, computed as without the flag. Its
// caller calls it only when the flag is given, so without the flag none of
// this runs.
//
// The strategy is ADR-0008 AC1's:
//
//  1. reverse adjacency for the permitted graph, the import edges R_X's walk
//     may follow: neither end in F0;
//  2. the subject's co-reachable set B, by one backward walk from the subject
//     nodes over that adjacency, tracking processed nodes globally, so each
//     node's reverse adjacency is processed at most once, and never entering
//     F0. B is shared by every owner, since all of them walk the same graph
//     from the same F0 (§6.4);
//  3. per owner, a forward enumeration from its heads that reads a node's
//     imports only when the node is in B and is not a subject node, and ends a
//     path at the first subject node it reaches (§6.4).
//
// The printed form, the merge of paths that print alike and their order are
// the reporting boundary's (internal/collect), since they are by underlying
// package path (§10.3).
//
// A head is expanded like any other node outside F0: reaching another head,
// of this root or another, does not end a path or move it to that head's root
// (§6.4). Paths start at heads only; a matched package outside F0 begins a
// route no root controls, which completeness already reports (§4.8).
func AllPaths(in WhoInput, o model.OwnershipResult) (map[model.ModuleID][][]model.PackageID, error) {
	rootOf := make(map[model.ModuleID]model.DirectRoot, len(in.Roots))
	for _, r := range in.Roots {
		rootOf[r.Module] = r
	}
	isSubject := make(map[model.PackageID]bool, len(o.DistinctPackages))
	for _, p := range o.DistinctPackages {
		isSubject[p] = true
	}
	rev := reverseAdjacency(in.Edges, in.F0)
	b := coReachable(o.DistinctPackages, rev, in.F0)
	out := make(map[model.ModuleID][][]model.PackageID, len(o.Owners))
	for _, ow := range o.Owners {
		r, ok := rootOf[ow.Root]
		if !ok {
			return nil, fmt.Errorf("internal invariant violated (not a user error): %s owns a "+
				"package of subject %s but is not a direct root", ow.Root, o.Subject)
		}
		paths, err := ownerPaths(ow.Root, r, in.Edges, in.F0, b, isSubject)
		if err != nil {
			return nil, err
		}
		if len(paths) == 0 {
			return nil, fmt.Errorf("internal invariant violated (not a user error): %s owns subject %s, "+
				"but enumerating its paths found none; its shortest path is one (§6.4)", ow.Root, o.Subject)
		}
		out[ow.Root] = paths
		if observe != nil && observe.ownerEnumerated != nil {
			if err := observe.ownerEnumerated(ow.Root); err != nil {
				return nil, err
			}
		}
	}
	return out, nil
}

// reverseAdjacency maps each node to its importers, over the edges whose two
// ends are both outside F0: R_X's walk never expands a node of F0 and never
// enters one, so no other edge lies on a path (§3.4).
func reverseAdjacency(edges map[model.PackageID][]model.PackageID,
	f0 map[model.PackageID]bool) map[model.PackageID][]model.PackageID {
	if observe != nil && observe.reverseBuilt != nil {
		observe.reverseBuilt()
	}
	rev := map[model.PackageID][]model.PackageID{}
	for from, tos := range edges {
		if f0[from] {
			continue
		}
		for _, to := range tos {
			if !f0[to] {
				rev[to] = append(rev[to], from)
			}
		}
	}
	return rev
}

// coReachable is B: the subject nodes, and every node outside F0 from which a
// subject node can be reached without entering F0. b is the one processed-node
// set for the whole walk, so a node is queued once and its reverse adjacency
// processed once, however many backward routes reach it, at whatever depths,
// and from however many subject nodes. Processing includes inspecting an
// adjacency that is empty.
func coReachable(subject []model.PackageID, rev map[model.PackageID][]model.PackageID,
	f0 map[model.PackageID]bool) map[model.PackageID]bool {
	b := map[model.PackageID]bool{}
	var queue []model.PackageID
	for _, s := range subject {
		if f0[s] || b[s] {
			continue
		}
		b[s] = true
		queue = append(queue, s)
	}
	for i := 0; i < len(queue); i++ {
		id := queue[i]
		if observe != nil && observe.reverseProcessed != nil {
			observe.reverseProcessed(id)
		}
		for _, from := range rev[id] {
			if !b[from] {
				b[from] = true
				queue = append(queue, from)
			}
		}
	}
	return b
}

// ownerPaths enumerates root's paths forward from its heads through B. A node
// outside B is not entered, so its imports are never read: no subject node is
// reachable from it without entering F0. A subject node ends the path. The
// rest are expanded.
//
// A path is a sequence of distinct nodes (§6.4). The Go command rejects import
// cycles and a rejected load is not analysed (§9), so a node already on the
// path is not a case to handle but an internal error, reported rather than
// looped on.
func ownerPaths(root model.ModuleID, r model.DirectRoot, edges map[model.PackageID][]model.PackageID,
	f0, b, isSubject map[model.PackageID]bool) ([][]model.PackageID, error) {
	heads := make([]model.PackageID, 0, len(r.EntryEdges))
	seen := map[model.PackageID]bool{}
	for _, e := range r.EntryEdges {
		if !seen[e.To] {
			seen[e.To] = true
			heads = append(heads, e.To)
		}
	}
	model.SortIDs(heads)

	var (
		out  [][]model.PackageID
		path []model.PackageID
		on   = map[model.PackageID]bool{}
	)
	var visit func(id model.PackageID) error
	visit = func(id model.PackageID) error {
		if on[id] {
			return fmt.Errorf("internal invariant violated (not a user error): %s's path %v "+
				"returns to %s; the import graph has a cycle", root, path, id)
		}
		path = append(path, id)
		on[id] = true
		defer func() { path = path[:len(path)-1]; on[id] = false }()
		if isSubject[id] {
			out = append(out, append([]model.PackageID(nil), path...))
			return nil
		}
		if observe != nil && observe.importsRead != nil {
			observe.importsRead(root, id)
		}
		for _, next := range edges[id] {
			if f0[next] || !b[next] {
				continue
			}
			if err := visit(next); err != nil {
				return err
			}
		}
		return nil
	}
	for _, h := range heads {
		if f0[h] || !b[h] {
			continue
		}
		if err := visit(h); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// observe, when set, watches the --all-paths computation from outside its
// result: which work it does, rather than what it reports. It is nil in
// production; only this package's tests set it (export_test.go), to check
// ADR-0008 AC1's runtime conditions and to inject a failure after an owner's
// paths are enumerated (AC6).
var observe *observer

type observer struct {
	reverseBuilt     func()                                        // reverse adjacency was built
	reverseProcessed func(id model.PackageID)                      // id's reverse adjacency was processed
	importsRead      func(root model.ModuleID, id model.PackageID) // enumeration read id's imports
	ownerEnumerated  func(root model.ModuleID) error               // root's paths are complete
}
