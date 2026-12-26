package report

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// §4.8's display rules for a path that no direct root controls. Two questions,
// kept apart:
//
//   - which WORDS a block uses. blameLocal decides, on the origins
//     of every path the block concerns: the words that blame a `local`
//     module alone are used only where every one is in such a module,
//     and advice to classify only where at least one is (hasLocalOrigin).
//   - which origins a block NAMES: its own field's, which under --tests=only,
//     or on `impact` for one root of several, can be fewer.
//
// The one exception is what `who` says of a subject that no direct root owns,
// and `who --packages` of such a package: the word is "owns",
// whatever the origins are (ADR-0016).

// blameLocal reports whether a block that concerns origins keeps
// the words that name an unresolved local boundary as the cause.
// With no origin the block concerns no such path, and keeps them too.
func blameLocal(origins []model.Origin) bool {
	for _, o := range origins {
		if o.Kind != model.OriginLocal {
			return false
		}
	}
	return true
}

// hasLocalOrigin reports whether classifying a module can settle anything.
func hasLocalOrigin(origins []model.Origin) bool {
	return len(model.LocalOrigins(origins)) > 0
}

// retentionOrigins are the origins that the table, its cross-check
// and `impact`'s split concern: every root's reported retained_origins,
// for the whole target.
func retentionOrigins(rep collect.Reported) []model.Origin {
	var out []model.Origin
	for _, im := range rep.Impact {
		out = append(out, im.RetainedOrigins...)
	}
	return out
}

// maxOtherOrigins is how many origins that are not `local` modules one list
// on a screen shows (§4.8). The document lists every one.
const maxOtherOrigins = 10

// shownOrigins is one screen list of origins in §8.4's order: every `local`
// module, the first ten of the others, and how many it leaves out.
func shownOrigins(origins []model.Origin) (local, other []model.Origin, more int) {
	for _, o := range model.SortedOrigins(origins) {
		if o.Kind == model.OriginLocal {
			local = append(local, o)
		} else {
			other = append(other, o)
		}
	}
	if len(other) > maxOtherOrigins {
		more = len(other) - maxOtherOrigins
		other = other[:maxOtherOrigins]
	}
	return local, other, more
}

// originLines prints one list of origins, each as name gives it.
func originLines(w *bytes.Buffer, indent string, origins []model.Origin, name func(model.Origin) string) {
	local, other, more := shownOrigins(origins)
	for _, o := range append(local, other...) {
		fmt.Fprintf(w, "%s%s\n", indent, name(o))
	}
	if more > 0 {
		fmt.Fprintf(w, "%s... and %d more\n", indent, more)
	}
}

// originName is an origin as a list names it.
func originName(o model.Origin) string {
	switch o.Kind {
	case model.OriginLocal:
		return "local module " + o.Path
	case model.OriginMatched:
		return "matched package " + o.Path + ", which belongs to no module"
	default:
		return "standard-library package " + o.Path
	}
}

// originRoute is an origin as `who` says a path takes it: a path begins
// at a matched package, and passes through the others.
func originRoute(o model.Origin) string {
	if o.Kind == model.OriginMatched {
		return "from " + originName(o)
	}
	return "through " + originName(o)
}

// resolveFirst is `who`'s advice where a `local` module is one of several
// origins. It says "may": a classification can settle the other origins' paths
// too, or leave them (ADR-0016, *What classification can settle*).
func resolveFirst(w *bytes.Buffer, origins []model.Origin) {
	locals := model.LocalOrigins(model.SortedOrigins(origins))
	if len(locals) == 0 {
		return
	}
	fmt.Fprintf(w, "  Resolve ownership of %s first; paths from the other origins\n", joinIDs(locals))
	fmt.Fprintln(w, "  may remain.")
}

// joinIDs lists module paths in a sentence.
func joinIDs(ids []model.ModuleID) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = string(id)
	}
	return strings.Join(s, ", ")
}
