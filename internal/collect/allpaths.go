package collect

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/lucaf/depmag/internal/model"
)

// reportPaths is `who --all-paths`' paths at the reporting boundary (§6.4,
// §8.4, §10.3): reach.AllPaths' routes, at node identity, as each owner's
// listed paths. A route is printed as its nodes' package paths; an owner's
// routes that print alike are one listed path; and the list is ordered by
// number of package paths, then, at the first position where two differ, by
// the package paths there, byte by byte. The order is of printed paths, never
// of node IDs, whose bracketed variant suffixes say nothing about it.
//
// o is the reported result, already aggregated by package path, and its
// owners' shortest paths are held to §6.4's two cross-checks: each is one of
// its owner's listed paths, and as long as the first of them. Equality with
// the first is not required: the breadth-first walk breaks ties by node ID,
// and §8.4 orders printed paths. A failure is an internal error, as Assert's
// are. None of this runs without the flag.
func reportPaths(o model.OwnershipResult, routes map[model.ModuleID][][]model.PackageID,
	pathOf map[model.PackageID]string) (map[model.ModuleID][][]model.PackageID, error) {
	printed := func(id model.PackageID) model.PackageID {
		if p := pathOf[id]; p != "" {
			return model.PackageID(p)
		}
		return id
	}
	out := make(map[model.ModuleID][][]model.PackageID, len(o.Owners))
	for _, ow := range o.Owners {
		paths := listedPaths(routes[ow.Root], printed)
		if len(paths) == 0 {
			return nil, fmt.Errorf("internal invariant violated (not a user error): who %s: owner %s "+
				"has no listed path", o.Subject, ow.Root)
		}
		member := slices.ContainsFunc(paths, func(p []model.PackageID) bool { return slices.Equal(p, ow.ShortestPath) })
		if !member || len(ow.ShortestPath) != len(paths[0]) {
			return nil, fmt.Errorf("internal invariant violated (not a user error): who %s: owner %s's "+
				"shortest path %v is not one of its listed paths of the least length, %v",
				o.Subject, ow.Root, ow.ShortestPath, paths)
		}
		out[ow.Root] = paths
	}
	if len(routes) != len(out) {
		return nil, fmt.Errorf("internal invariant violated (not a user error): who %s: paths for %d "+
			"roots, %d owners", o.Subject, len(routes), len(out))
	}
	return out, nil
}

// listedPaths prints one owner's routes, merges those that print alike and
// orders the rest (§6.4, §8.4).
func listedPaths(routes [][]model.PackageID, printed func(model.PackageID) model.PackageID) [][]model.PackageID {
	seen := map[string]bool{}
	out := make([][]model.PackageID, 0, len(routes))
	for _, route := range routes {
		p := make([]model.PackageID, len(route))
		key := make([]string, len(route))
		for i, id := range route {
			p[i] = printed(id)
			key[i] = string(p[i])
		}
		// A package path holds no NUL, so the joined key is unambiguous.
		if k := strings.Join(key, "\x00"); !seen[k] {
			seen[k] = true
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return pathLess(out[i], out[j]) })
	return out
}

// pathLess is §8.4's order within one `paths` list: fewer package paths first,
// then the first differing position's package paths in ascending byte order.
func pathLess(a, b []model.PackageID) bool {
	if len(a) != len(b) {
		return len(a) < len(b)
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
