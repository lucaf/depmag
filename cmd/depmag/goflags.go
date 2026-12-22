package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/lucaf/depmag/internal/buildctx"
)

// goflagsWarning is §2.2.1's warning about the inherited GOFLAGS entries
// DepMag dropped or overrode, one line in ADR-0014's wording, or empty where
// there are none. It says which entries were not applied, not that any of
// them changes the graph, which DepMag does not determine.
func goflagsWarning(u buildctx.Unapplied) string {
	if len(u.Names) == 0 && u.Withheld == 0 {
		return ""
	}
	sets := "flags"
	if len(u.Names) > 0 {
		sets = strings.Join(u.Names, ", ") + ","
	}
	w := "depmag: warning: GOFLAGS sets " + sets +
		" which DepMag did not pass to the Go commands that load packages"
	if slices.Contains(u.Names, "-test") {
		w += "; -test was ignored, and --tests chooses whether tests are included"
	}
	if slices.Contains(u.Names, "-pgo") {
		w += "; for -pgo, DepMag always loads packages with its own -pgo=off"
	}
	switch {
	case u.Withheld == 1:
		w += "; 1 flag name withheld"
	case u.Withheld > 1:
		w += fmt.Sprintf("; %d flag names withheld", u.Withheld)
	}
	return w
}
