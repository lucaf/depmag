package buildctx

import "regexp"

// applied are the GOFLAGS entries DepMag applies itself, as §2.2.1 says:
// parseGoflags reads their values, Resolve records them, and GoFlags and
// ListArgs pass them on.
var applied = map[string]bool{"tags": true, "mod": true, "modfile": true, "overlay": true}

// Unapplied is what §2.2.1's warning reports of the inherited GOFLAGS: the
// flags of the entries DepMag dropped, or, for -pgo, overrode (ADR-0014).
type Unapplied struct {
	// Names are the flags that may be printed, each once, with one dash, in
	// the order GOFLAGS first sets it.
	Names []string
	// Withheld is how many distinct flag names may not be printed: an unknown
	// flag's name can spell anything, a path included.
	Withheld int
}

// UnappliedEntries reads the unapplied entries of o.GOFLAGS, which Resolve has
// accepted: every entry neither in applied nor in preserved, the two sets
// GoFlags and parseGoflags go by. The ten in refused are not told apart,
// Resolve having refused them.
func UnappliedEntries(o Observed) (Unapplied, error) {
	entries, err := goflagsEntries(o.GOFLAGS)
	if err != nil {
		return Unapplied{}, err
	}
	var u Unapplied
	seen := map[string]bool{}
	for _, tok := range entries {
		name := goflagName(tok)
		if applied[name] || preserved[name] || seen[name] {
			continue
		}
		seen[name] = true
		if printableFlagName.MatchString(name) {
			u.Names = append(u.Names, "-"+name)
		} else {
			u.Withheld++
		}
	}
	return u, nil
}

// printableFlagName is §2.2.1's rule for a flag name the warning may print.
var printableFlagName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)
