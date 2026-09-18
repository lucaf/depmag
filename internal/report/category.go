package report

import (
	"fmt"

	"github.com/lucaf/depmag/internal/model"
	pattern "github.com/lucaf/depmag/internal/ownership"
)

// groupPattern is §5.2's one grouped category, matched by §4.6's pattern rule
// (ownership.MatchesPattern): the prefix itself or the prefix followed by `/`,
// never mid-element, so golang.org/xyz is not in it. Exactly one prefix: §5.2,
// §11's fixture row and principle 20 name this one and no other.
const groupPattern = "golang.org/x/*"

// otherExternal labels the rest of the modules a grouped count counts.
const otherExternal = "other external"

// categorySplit is one module count broken down for interpretation (§5.2).
type categorySplit struct{ group, other int }

// splitModules groups mods, the set whose size a screen prints as total, into
// groupPattern and the rest.
//
// Grouping changes presentation only and never a count (§5.2), so the split
// must sum to the figure printed above it. That is asserted here, on every
// run, in the manner §3.4 requires of REACH = LOST + SHARED: a split that does
// not balance is an implementation fault, and the likeliest one is a split
// computed over a different set from the printed count - under --tests=only,
// the analysed modules rather than the projected ones (§10.2), which would
// print two plausible numbers that do not add up. The split is counted over
// DISTINCT members, so a count that included a module twice fails here too.
//
// Returned as an error, never a panic, for the reason internal/collect's F0
// assertion gives: a panic trace prints a machine-local path (§9.4,
// DEFECTS.md D1), and cmd/depmag maps a returned error to exit 2.
func splitModules(what string, total int, mods []model.ModuleID) (categorySplit, error) {
	seen := make(map[model.ModuleID]bool, len(mods))
	var s categorySplit
	for _, m := range mods {
		if seen[m] {
			continue
		}
		seen[m] = true
		if pattern.MatchesPattern(groupPattern, string(m)) {
			s.group++
		} else {
			s.other++
		}
	}
	if s.group+s.other != total {
		return categorySplit{}, fmt.Errorf("internal invariant violated (not a user error): "+
			"%s: %s %d + %s %d = %d distinct modules, but the count printed is %d",
			what, groupPattern, s.group, otherExternal, s.other, s.group+s.other, total)
	}
	return s, nil
}
