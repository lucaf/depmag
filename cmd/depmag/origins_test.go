package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// ADR-0016's required fixtures, in the built program's documents and screens:
// where a path that no direct root controls comes from (§4.8).
// F9's mutants are not committed; F15 is in the three readers' own tests,
// and F17 in internal/report's. Four screens on three of F16's targets
// are compared with the base's in TestScreensWithLocalOriginsAreTheBase.
//
// Every expected set below is written from its target's graph:
// the one that internal/collect/testdata/mixed/mixed/mixed.go draws,
// testmodes', those of F16's controls, or that of variantOnlyFiles.

// originRun is one run of the program, as a screen and as a document.
type originRun struct {
	name string
	// adds is what the overlay makes the standard library's testing import,
	// "" for no overlay.
	adds string
	// dir is a fixture, "mixed" when empty; "lone" is testmodes
	// with the package lone.
	dir  string
	args string
	// facts are the document's sets, as originFacts writes them.
	// "" where the run is made for its screen alone.
	facts string
	// has are texts the screen holds, line breaks included, and hasNot texts
	// it does not hold.
	has, hasNot []string
	// refused is the diagnostic of a run that exits 2, "" where it exits 0.
	refused string
	// sameScreen are other arguments that print the same screen, byte for byte.
	sameScreen string
}

const (
	noAdvice     = "Resolve ownership"
	localWay     = "through a local module"
	localThrough = "through an unresolved"
	localHeading = "\nUnresolved local boundaries\n"
	otherHeading = "\nNon-local origins of paths no direct root controls\n"
	noneTestOnly = "  none on the test-only surface\n"
	adviceFirst  = "\nResolve ownership in .depmag.json before relying on root-level rankings.\n"
	adviceRest   = "Paths from the other origins may still have no direct root.\n"

	toolsBoundary = localHeading + "  example.com/mx/tools  [replace -> ./tools]\n"
	stdTesting    = "standard-library package testing\n"
	matchTesting  = "matched package testing, which belongs to no module\n"

	// The attribution block's count and the empty ranking in the words of a target
	// with an origin that is not a `local` module.
	noRootCount   = "  (no direct root controls any path to them)\n"
	noRootRanking = "any of it:\n  no direct root controls any path to it. The origins of those paths are\n  named above.\n"

	// The table, the cross-check and impact's split, likewise.
	noRootColumn = "   REACH   LOST  RETAINED    NO-ROOT   AFF  FULL\n"
	noRootLegend = "  NO-ROOT    packages that remain reachable through no direct root\n"
	noRootSums   = "REACH = LOST + RETAINED + NO-ROOT.\n"
	noRootCheck  = "  these roots have surface that survives only on paths no direct root controls:\n"
	noRootModule = "\n    also reachable on a path no direct root controls\n"
	tableOrigins = "\n  Origins of the paths that keep each root's NO-ROOT packages reachable\n"
	splitOrigins = "\n  Origins of the paths no direct root controls\n"

	// who, by owner and by origin.
	noOwner        = "\nDirect-root owners\n  none: no direct root owns this subject.\n\n"
	noOwnerLocal   = "\nDirect-root owners\n  none: no direct root owns this subject. Every path to it leaves\n  first-party code your target reaches on its own through a local module.\n\n"
	controlledBy   = "  INCOMPLETE — at least one path to this subject is controlled by no direct root:\n"
	notRemoved     = "\nRemoval condition\n  No direct root owns this subject, so cutting the direct-root entry edges alone\n  cannot remove it. Every path through the origins above must be eliminated.\n"
	notRemovedHere = "\nRemoval condition\n  No direct root owns this subject, so cutting the direct-root entry edges alone\n  cannot remove it.\n"
	notSufficient  = "\nRemoval condition\n  Eliminating the listed root paths is necessary but not sufficient: every path\n  through the origins above must be eliminated as well.\n"
	resolveTools   = "  Resolve ownership of example.com/mx/tools first; paths from the other origins\n  may remain.\n"
	rowUnowned     = "\n    ownerless: no direct root owns it\n"
	oldOwner       = "direct root reaches this subject"
	oldRow         = "no direct root reaches"
)

// split is impact's split in the words of a target where some root's packages
// are retained from an origin that is not a `local` module.
func split(byRoot, noRoot int) string {
	return fmt.Sprintf("\n    through another direct root         %d\n    through no direct root              %d\n", byRoot, noRoot)
}

// blames are the words that name a `local` module as the cause, and the labels
// that go with them.
var blames = []string{localWay, localThrough, "VIA-LOCAL", "unresolved local", "local boundary", "Other origins"}

func not(more ...string) []string { return append(slices.Clone(blames), more...) }

const withTools = "--config=assert-tools.json " // tools first-party

var originRuns = []originRun{
	// F1: testing is the only route to aaa.
	{name: "F1 surface", adds: "corp.example/aaa", dir: "lone", args: "surface --tests=include ./lone",
		facts:  "ownerless 1 aaa; boundaries -; origins std:testing; complete false",
		has:    []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting + "\nOwnerless external packages\n  1" + noRootCount, noRootRanking},
		hasNot: not(noAdvice, localHeading)},
	{name: "F1 who", adds: "corp.example/aaa", dir: "lone", args: "who --tests=include --module ./lone corp.example/aaa",
		facts:  "aaa; owners -; rooted false; boundaries -; origins std:testing",
		has:    []string{noOwner, controlledBy + "    through " + stdTesting, notRemoved},
		hasNot: not(noAdvice, oldOwner)},
	{name: "F1 without the overlay", dir: "lone", args: "surface --tests=include ./lone",
		facts: "ownerless 0 -; boundaries -; origins -; complete true"},

	// F2: the target imports aaa too.
	{name: "F2 surface", adds: "corp.example/aaa", dir: "lone", args: "surface --tests=include ./app",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | aaa: R aaa; L -; root -; local aaa; origins std:testing" +
			" | both: R both,both/testkit; L both; root both/testkit; local -; origins -" +
			" | only: R both/testkit,only; L only; root both/testkit; local -; origins -" +
			" | tdep: R tdep; L tdep; root -; local -; origins - | x: R x; L x; root -; local -; origins -",
		has: []string{"\nTotals cross-check not run, because:\n" + noRootCheck + "    corp.example/aaa\n", noRootColumn, noRootLegend, noRootSums,
			"LOST and NO-ROOT sets", tableOrigins + "    corp.example/aaa\n      " + stdTesting},
		hasNot: not()},
	{name: "F2 impact", adds: "corp.example/aaa", dir: "lone", args: "impact --tests=include ./app corp.example/aaa",
		facts:  "aaa: R aaa; L -; root -; local aaa; origins std:testing; survives true by -; complete true",
		has:    []string{split(0, 1) + splitOrigins + "    " + stdTesting, noRootModule},
		hasNot: not()},
	{name: "F2 surface without the overlay", dir: "lone", args: "surface --tests=include ./app",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | aaa: R aaa; L aaa; root -; local -; origins -" +
			" | both: R both,both/testkit; L both; root both/testkit; local -; origins -" +
			" | only: R both/testkit,only; L only; root both/testkit; local -; origins -" +
			" | tdep: R tdep; L tdep; root -; local -; origins - | x: R x; L x; root -; local -; origins -",
		has: []string{"   REACH   LOST  SHARED   AFF  FULL\n"}, hasNot: []string{"NO-ROOT", "cross-check"}},

	// F3: an unowned path beside an owner.
	{name: "F3 who", adds: "corp.example/aaa", dir: "lone", args: "who --tests=include --module ./app corp.example/aaa",
		facts:  "aaa; owners aaa; rooted false; boundaries -; origins std:testing",
		has:    []string{controlledBy + "    through " + stdTesting + notSufficient + "\nDirect root\n"},
		hasNot: not(noAdvice)},
	{name: "F3 a root-owned subject", adds: "corp.example/aaa", dir: "lone", args: "who --tests=include --module ./app corp.example/tdep",
		facts: "tdep; owners tdep; rooted true; boundaries -; origins -", hasNot: []string{"INCOMPLETE"}},

	// F4: testing is a matched package, and nothing else leads to aaa.
	{name: "F4 surface", adds: "corp.example/aaa", dir: "lone", args: "surface testing ./lone",
		facts: "ownerless 1 aaa; boundaries -; origins matched:testing; complete false",
		has: []string{"\n  external packages:     1\n", "\n  INCOMPLETE\n" + otherHeading + "  " + matchTesting +
			"\nOwnerless external packages\n  1" + noRootCount, noRootRanking},
		hasNot: not(noAdvice, localHeading)},
	{name: "F4 who", adds: "corp.example/aaa", dir: "lone", args: "who --module testing ./lone corp.example/aaa",
		facts:  "aaa; owners -; rooted false; boundaries -; origins matched:testing",
		has:    []string{noOwner, controlledBy + "    from " + matchTesting, notRemoved},
		hasNot: not(noAdvice, oldOwner)},
	{name: "F4 without the overlay", dir: "lone", args: "surface testing ./lone",
		facts: "ownerless 0 -; boundaries -; origins -; complete true"},
	{name: "F4 who without the overlay", dir: "lone", args: "who --module testing ./lone corp.example/aaa",
		refused: "no module named corp.example/aaa is reachable from ./lone testing"},

	// F5: and the target imports aaa.
	{name: "F5 surface", adds: "corp.example/aaa", dir: "lone", args: "surface testing ./app",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | aaa: R aaa; L -; root -; local aaa; origins matched:testing" +
			" | both: R both; L both; root -; local -; origins -",
		has: []string{noRootColumn, noRootLegend, noRootSums, noRootCheck + "    corp.example/aaa\n", tableOrigins + "    corp.example/aaa\n      " + matchTesting}, hasNot: not()},
	{name: "F5 impact", adds: "corp.example/aaa", dir: "lone", args: "impact testing ./app corp.example/aaa",
		facts: "aaa: R aaa; L -; root -; local aaa; origins matched:testing; survives true by -; complete true",
		has:   []string{split(0, 1) + splitOrigins + "    " + matchTesting, noRootModule}, hasNot: not()},
	{name: "F5 without the overlay", dir: "lone", args: "surface testing ./app",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | aaa: R aaa; L aaa; root -; local -; origins -" +
			" | both: R both; L both; root -; local -; origins -"},

	// F6: testing by two routes, and its external test package.
	{name: "F6", adds: "corp.example/aaa", dir: "lone", args: "surface --tests=include testing ./lone",
		facts: "ownerless 1 aaa; boundaries -; origins matched:testing,matched:testing_test,std:testing; complete false",
		has: []string{otherHeading + "  " + matchTesting + "  matched package testing_test, which belongs to no module\n  " + stdTesting +
			"\nOwnerless external packages\n  1" + noRootCount, noRootRanking},
		hasNot: not(noAdvice, localHeading)},

	// F7: a `local` module on one path and testing on another.
	{name: "F7 surface", adds: "corp.example/e/sub", args: "surface ./mixed",
		facts: "ownerless 2 e,e/sub; boundaries tools; origins local:tools,std:testing; complete false",
		has: []string{"\n  INCOMPLETE\n" + toolsBoundary + otherHeading + "  " + stdTesting + "\nOwnerless external packages\n  2" + noRootCount +
			adviceFirst + adviceRest, noRootRanking},
		hasNot: []string{localWay, "Other origins"}},
	{name: "F7 who --module", adds: "corp.example/e/sub", args: "who --module ./mixed corp.example/e",
		facts: "e,e/sub; owners -; rooted false; boundaries tools; origins local:tools,std:testing",
		has: []string{noOwner + "Ownership\n  no direct-root owner\n" + controlledBy + "    through local module example.com/mx/tools\n    through " + stdTesting +
			notRemoved + resolveTools}, hasNot: []string{localWay, localThrough, oldOwner}},
	{name: "F7 who --all-paths", adds: "corp.example/e/sub", args: "who --all-paths --module ./mixed corp.example/e",
		sameScreen: "who --module ./mixed corp.example/e",
		facts:      "e,e/sub; owners -; rooted false; boundaries tools; origins local:tools,std:testing",
		has: []string{noOwner + "Ownership\n  no direct-root owner\n" + controlledBy + "    through local module example.com/mx/tools\n    through " + stdTesting +
			notRemoved + resolveTools}, hasNot: []string{localWay, localThrough, oldOwner, "every path:"}},
	{name: "F7 who --package e", adds: "corp.example/e/sub", args: "who --package ./mixed corp.example/e",
		facts: "e; owners -; rooted false; boundaries tools; origins local:tools",
		has: []string{noOwnerLocal, "  INCOMPLETE — at least one path to this subject passes through an unresolved\n  local boundary (example.com/mx/tools)\n",
			notRemovedHere + "  Resolve ownership of example.com/mx/tools to determine the removal condition.\n"},
		hasNot: []string{oldOwner, "standard-library package"}},
	{name: "F7 who --package e/sub", adds: "corp.example/e/sub", args: "who --package ./mixed corp.example/e/sub",
		facts: "e/sub; owners -; rooted false; boundaries -; origins std:testing",
		has:   []string{noOwner, controlledBy + "    through " + stdTesting + notRemoved + "\n"}, hasNot: not(noAdvice, oldOwner)},
	{name: "F7 with tools first-party", adds: "corp.example/e/sub", args: withTools + "surface ./mixed",
		facts:  "ownerless 1 e/sub; boundaries -; origins std:testing; complete false | e: R e; L e; root -; local -; origins -",
		has:    []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting + "\nOwnerless external packages\n  1" + noRootCount},
		hasNot: not(noAdvice, localHeading)},

	// F8: both origins keep one package of a root.
	{name: "F8 surface", adds: "corp.example/e", args: "surface ./both",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | e: R e; L -; root -; local e; origins local:tools,std:testing",
		has: []string{noRootLegend, noRootCheck + "    corp.example/e\n",
			tableOrigins + "    corp.example/e\n      local module example.com/mx/tools\n      " + stdTesting}, hasNot: not()},
	{name: "F8 impact", adds: "corp.example/e", args: "impact ./both corp.example/e",
		facts: "e: R e; L -; root -; local e; origins local:tools,std:testing; survives true by -; complete true",
		has:   []string{split(0, 1) + splitOrigins + "    local module example.com/mx/tools\n    " + stdTesting, noRootModule}, hasNot: not()},
	{name: "F8 who", adds: "corp.example/e", args: "who --package ./both corp.example/e",
		facts: "e; owners e; rooted false; boundaries tools; origins local:tools,std:testing",
		has: []string{"  sole owner: corp.example/e   (ownership cardinality 1)\n" + controlledBy +
			"    through local module example.com/mx/tools\n    through " + stdTesting + notSufficient + resolveTools}, hasNot: not()},
	{name: "F8 with tools first-party", adds: "corp.example/e", args: withTools + "surface ./both",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | e: R e; L -; root -; local e; origins std:testing"},

	// F10: a module's packages have different origins.
	{name: "F10 surface", adds: "corp.example/e/sub", args: "surface ./twopk",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | e: R e,e/sub; L -; root -; local e,e/sub; origins local:tools,std:testing",
		has:   []string{noRootLegend, tableOrigins + "    corp.example/e\n      local module example.com/mx/tools\n      " + stdTesting}, hasNot: not()},
	{name: "F10 impact", adds: "corp.example/e/sub", args: "impact ./twopk corp.example/e",
		facts: "e: R e,e/sub; L -; root -; local e,e/sub; origins local:tools,std:testing; survives true by -; complete true",
		has:   []string{split(0, 2) + splitOrigins + "    local module example.com/mx/tools\n    " + stdTesting, noRootModule}, hasNot: not()},
	{name: "F10 who", adds: "corp.example/e/sub", args: "who --package ./twopk corp.example/e/sub",
		facts: "e/sub; owners e; rooted false; boundaries -; origins std:testing", hasNot: not(noAdvice)},
	{name: "F10 without the overlay", args: "surface ./twopk",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | e: R e,e/sub; L e/sub; root -; local e; origins local:tools",
		has:   []string{"  VIA-LOCAL "}, hasNot: []string{"NO-ROOT"}},

	// F11: testing imports the `local` module.
	{name: "F11", adds: "example.com/mx/tools", args: "surface ./stdlocal",
		facts:  "ownerless 1 e; boundaries -; origins std:testing; complete false",
		has:    []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting, "\nUnclassified local modules: 1 "},
		hasNot: []string{localHeading, localWay, noAdvice}},
	{name: "F11 with tools first-party", adds: "example.com/mx/tools", args: withTools + "surface ./stdlocal",
		facts: "ownerless 1 e; boundaries -; origins std:testing; complete false",
		has:   []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting}, hasNot: not(noAdvice, localHeading)},
	{name: "F11 without the overlay", args: "surface ./mixed",
		facts: "ownerless 1 e; boundaries tools; origins local:tools; complete false",
		has:   []string{toolsBoundary, localWay + ", so no direct root owns them)\n" + adviceFirst}, hasNot: []string{otherHeading, adviceRest}},

	// F12: the path re-enters F0.
	{name: "F12 surface", adds: "example.com/mx/fpdown", args: "surface testing ./fpdown",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | e: R e/sub; L e/sub; root -; local -; origins -"},
	{name: "F12 who", adds: "example.com/mx/fpdown", args: "who --package testing ./fpdown corp.example/e/sub",
		facts: "e/sub; owners e; rooted true; boundaries -; origins -", hasNot: []string{"INCOMPLETE"}},
	{name: "F12 fpdown outside F0", adds: "example.com/mx/fpdown", args: "surface testing ./noext",
		facts: "ownerless 1 e/sub; boundaries -; origins matched:testing; complete false",
		has:   []string{"\n  INCOMPLETE\n" + otherHeading + "  " + matchTesting}, hasNot: not(noAdvice, localHeading)},
	{name: "F12 who, fpdown outside F0", adds: "example.com/mx/fpdown", args: "who --package testing ./noext corp.example/e/sub",
		facts: "e/sub; owners -; rooted false; boundaries -; origins matched:testing",
		has:   []string{noOwner, controlledBy + "    from " + matchTesting, notRemoved}, hasNot: not(noAdvice, oldOwner)},

	// F13: an ownerless package of a root's module.
	{name: "F13 surface", adds: "corp.example/e/sub", args: "surface ./direct",
		facts: "ownerless 1 e/sub; boundaries -; origins std:testing; complete false | e: R e; L e; root -; local -; origins -",
		has: []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting + "\nOwnerless external packages\n  1" + noRootCount,
			"   REACH   LOST  SHARED   AFF  FULL\n"},
		hasNot: not(noAdvice, localHeading, "NO-ROOT")},
	{name: "F13 impact", adds: "corp.example/e/sub", args: "impact ./direct corp.example/e",
		facts: "e: R e; L e; root -; local -; origins -; survives true by -; complete false",
		has: []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting + "\nOwnerless external packages\n  1" + noRootCount,
			"\n    through other roots                 0\n    via unresolved local                0\n"},
		hasNot: []string{localWay, localThrough, noAdvice, localHeading, "through no direct root", splitOrigins}},
	{name: "F13 the root's own package", adds: "corp.example/e", args: "surface ./direct",
		facts:  "ownerless 0 -; boundaries -; origins -; complete true | e: R e; L -; root -; local e; origins std:testing",
		hasNot: not("\n  INCOMPLETE\n", otherHeading)},
	{name: "F13 shared", adds: "corp.example/e/sub", args: "surface ./shared",
		facts: "ownerless 1 e/sub; boundaries -; origins std:testing; complete false" +
			" | g: R g; L -; root g; local -; origins - | h: R g,h; L h; root g; local -; origins -",
		has: []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting, "   REACH   LOST  SHARED   AFF  FULL\n",
			"\ncorp.example/g       1      0       1 ", "\ncorp.example/h       2      1       1 "},
		hasNot: not(noAdvice, localHeading, "NO-ROOT")},

	// F14: nothing ownerless is on the test-only surface.
	{name: "F14 surface", adds: "corp.example/aaa", dir: "lone", args: "surface --tests=only testing ./lone",
		facts: "ownerless 0; boundaries -; origins -; complete false",
		has: []string{"  The origins and the count below are for the test-only surface.\n" + otherHeading + noneTestOnly +
			"\nOwnerless external packages\n  0" + noRootCount, "This target reaches no test-only external package"},
		hasNot: not(noAdvice, localHeading, "The boundaries and the count below", "package testing")},
	{name: "F14 who", adds: "corp.example/aaa", dir: "lone", args: "who --tests=only --module testing ./lone corp.example/aaa",
		facts: "-; owners -; rooted false; boundaries -; origins matched:testing,matched:testing_test,std:testing",
		has: []string{noOwner, controlledBy + "    from " + matchTesting + "    from matched package testing_test, which belongs to no module\n    through " + stdTesting,
			notRemoved, "\nReachable packages in this module on the test-only surface\n  0\n"},
		hasNot: not(noAdvice, oldOwner)},
	{name: "F14 a local origin", dir: "ownerless/app", args: "surface --tests=only ./cmd/app",
		facts:  "ownerless 0; boundaries -; origins -; complete false",
		has:    []string{"  The boundaries and the count below are for the test-only surface.\n" + localHeading + noneTestOnly, localWay, adviceFirst},
		hasNot: []string{otherHeading, adviceRest, "The origins and the count"}},
	{name: "F14 who, a local origin", dir: "ownerless/app", args: "who --tests=only --module ./cmd/app corp.example/e",
		facts: "-; owners -; rooted false; boundaries example.com/ol/tools; origins local:example.com/ol/tools",
		has: []string{noOwnerLocal, "\n  local boundary (example.com/ol/tools)\n",
			notRemovedHere + "  Resolve ownership of example.com/ol/tools to determine the removal condition.\n"}, hasNot: []string{oldOwner}},

	// F18: the package F0 imports, not the one that imports external code.
	{name: "F18", adds: "corp.example/e/sub", args: "surface ./viaslog",
		facts: "ownerless 1 e/sub; boundaries -; origins std:testing/slogtest; complete false",
		has:   []string{"\n  INCOMPLETE\n" + otherHeading + "  standard-library package testing/slogtest\n\n"}, hasNot: not(noAdvice, localHeading, stdTesting)},
	{name: "F18 testing itself", adds: "corp.example/e/sub", args: "surface ./stdlocal",
		facts: "ownerless 1 e/sub; boundaries -; origins std:testing; complete false",
		has:   []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting}, hasNot: not(noAdvice, localHeading)},

	// F19: a row's origins are those of its reported packages.
	{name: "F19", adds: "corp.example/e/sub", args: "surface --tests=only ./projret",
		facts: "ownerless 0; boundaries -; origins -; complete true | e: R e/sub; L -; root -; local e/sub; origins std:testing",
		has:   []string{noRootLegend, tableOrigins + "    corp.example/e\n      " + stdTesting}, hasNot: not("module example.com/mx/tools")},
	{name: "F19 include", adds: "corp.example/e/sub", args: "surface --tests=include ./projret",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | e: R e,e/sub; L -; root -; local e,e/sub; origins local:tools,std:testing"},
	{name: "F19 the mirror", adds: "corp.example/e/sub", args: "surface --tests=only ./projmir",
		facts: "ownerless 0; boundaries -; origins -; complete true | e: R e; L -; root -; local e; origins local:tools",
		has:   []string{"  VIA-LOCAL "}, hasNot: []string{"NO-ROOT", tableOrigins, "standard-library package testing"}},

	// F20: each block has its own words.
	{name: "F20", adds: "corp.example/e/sub", args: "surface ./mixed ./fpdown",
		facts: "ownerless 1 e; boundaries tools; origins local:tools; complete false | e: R e/sub; L -; root -; local e/sub; origins std:testing",
		has: []string{"\n  INCOMPLETE\n" + toolsBoundary + "\nOwnerless external packages\n  1  (every path to them leaves", localWay, adviceFirst, noRootLegend,
			noRootCheck + "    corp.example/e\n", tableOrigins + "    corp.example/e\n      " + stdTesting},
		hasNot: []string{otherHeading, adviceRest, "VIA-LOCAL", "across an unresolved local"}},
	{name: "F20 the reverse", adds: "corp.example/e/sub", args: "surface ./both",
		facts: "ownerless 1 e/sub; boundaries -; origins std:testing; complete false | e: R e; L -; root -; local e; origins local:tools",
		has: []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting + "\nOwnerless external packages\n  1" + noRootCount, "  VIA-LOCAL ",
			"  these roots have surface that survives only across an unresolved local boundary:\n    corp.example/e\n"},
		hasNot: []string{localHeading, noAdvice, "NO-ROOT", tableOrigins, localWay}},

	// F21: each root names its own origins.
	{name: "F21 surface", adds: "corp.example/g", args: "surface ./tworoots",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | e: R e; L -; root -; local e; origins local:tools | g: R g; L -; root -; local g; origins std:testing",
		has: []string{noRootLegend, tableOrigins + "    corp.example/e\n      local module example.com/mx/tools\n    corp.example/g\n      " + stdTesting}, hasNot: not()},
	{name: "F21 impact e", adds: "corp.example/g", args: "impact ./tworoots corp.example/e",
		facts: "e: R e; L -; root -; local e; origins local:tools; survives true by -; complete true",
		has:   []string{split(0, 1) + splitOrigins + "    local module example.com/mx/tools\n\n", noRootModule}, hasNot: not("package testing")},
	{name: "F21 impact g", adds: "corp.example/g", args: "impact ./tworoots corp.example/g",
		facts: "g: R g; L -; root -; local g; origins std:testing; survives true by -; complete true",
		has:   []string{split(0, 1) + splitOrigins + "    " + stdTesting + "\n", noRootModule}, hasNot: not("local module example.com/mx/tools")},
	{name: "F21 without the overlay", args: "surface ./tworoots",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | e: R e; L -; root -; local e; origins local:tools | g: R g; L g; root -; local -; origins -"},

	// F22: a root that retains nothing outside the other roots.
	{name: "F22", adds: "corp.example/aaa", dir: "lone", args: "impact --tests=include ./app corp.example/both",
		facts: "both: R both,both/testkit; L both; root both/testkit; local -; origins -; survives true by only; complete true",
		has:   []string{split(1, 0)}, hasNot: not(splitOrigins, "package testing")},
	{name: "F22 without the overlay", dir: "lone", args: "impact --tests=include ./app corp.example/both",
		facts: "both: R both,both/testkit; L both; root both/testkit; local -; origins -; survives true by only; complete true",
		has:   []string{"\n    through other roots                 1\n    via unresolved local                0\n"}},

	// F23: testing imports the `local` module, which the target imports too.
	{name: "F23 surface", adds: "example.com/mx/tools", args: "surface ./mixed",
		facts: "ownerless 1 e; boundaries tools; origins local:tools,std:testing; complete false",
		has: []string{"\n  INCOMPLETE\n" + toolsBoundary + otherHeading + "  " + stdTesting + "\nOwnerless external packages\n  1" + noRootCount +
			adviceFirst + adviceRest}, hasNot: []string{localWay}},
	{name: "F23 who", adds: "example.com/mx/tools", args: "who --package ./mixed corp.example/e",
		facts: "e; owners -; rooted false; boundaries tools; origins local:tools,std:testing",
		has: []string{noOwner + "Ownership\n  no direct-root owner\n" + controlledBy + "    through local module example.com/mx/tools\n    through " + stdTesting +
			notRemoved + resolveTools}, hasNot: []string{localWay, localThrough, oldOwner}},
	{name: "F23 with tools first-party", adds: "example.com/mx/tools", args: withTools + "surface ./mixed",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | e: R e; L e; root -; local -; origins -"},
	{name: "F23 who with tools first-party", adds: "example.com/mx/tools", args: withTools + "who --package ./mixed corp.example/e",
		facts: "e; owners e; rooted true; boundaries -; origins -"},

	// F24: two owners and an unowned path.
	{name: "F24 surface", adds: "corp.example/g", args: "surface ./shared",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | g: R g; L -; root g; local -; origins - | h: R g,h; L h; root g; local -; origins -",
		has: []string{"   REACH   LOST  SHARED   AFF  FULL\n"}, hasNot: not("NO-ROOT", "package testing")},
	{name: "F24 impact", adds: "corp.example/g", args: "impact ./shared corp.example/g",
		facts: "g: R g; L -; root g; local -; origins -; survives true by h; complete true",
		has:   []string{"\n    through other roots                 1\n"}, hasNot: []string{splitOrigins, "package testing", "through no direct root"}},
	{name: "F24 who", adds: "corp.example/g", args: "who --package ./shared corp.example/g",
		facts:  "g; owners g,h; rooted false; boundaries -; origins std:testing",
		has:    []string{"  shared by 2 direct roots\n" + controlledBy + "    through " + stdTesting + notSufficient},
		hasNot: not(noAdvice)},
	{name: "F24 who --all-paths", adds: "corp.example/g", args: "who --all-paths --package ./shared corp.example/g",
		facts:  "g; owners g,h; rooted false; boundaries -; origins std:testing",
		has:    []string{"  shared by 2 direct roots\n" + controlledBy + "    through " + stdTesting + notSufficient},
		hasNot: not(noAdvice)},
	{name: "F24 single surface", adds: "corp.example/g", args: "surface ./single",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | g: R g; L -; root -; local g; origins std:testing",
		has:   []string{noRootLegend, tableOrigins + "    corp.example/g\n      " + stdTesting}, hasNot: not()},
	{name: "F24 single who", adds: "corp.example/g", args: "who --package ./single corp.example/g",
		facts: "g; owners g; rooted false; boundaries -; origins std:testing"},
	{name: "F24 single without the overlay", args: "surface ./single",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | g: R g; L g; root -; local -; origins -"},
	{name: "F24 who without the overlay", args: "who --package ./shared corp.example/g",
		facts: "g; owners g,h; rooted true; boundaries -; origins -"},

	// F25: a `local` module that a direct root reaches too.
	{name: "F25 surface", args: "surface ./twice",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | k: R e,k; L k; root -; local e; origins local:tools",
		has:   []string{"  VIA-LOCAL "}, hasNot: []string{"NO-ROOT"}},
	{name: "F25 who", args: "who --package ./twice corp.example/e",
		facts: "e; owners k; rooted false; boundaries tools; origins local:tools"},
	{name: "F25 behind", args: "surface ./behind",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | k: R e,k; L e,k; root -; local -; origins -"},
	{name: "F25 behind who", args: "who --package ./behind corp.example/e",
		facts: "e; owners k; rooted true; boundaries -; origins -"},

	// F26: a root reaches g by re-entering F0, and does not own it.
	{name: "F26 surface", adds: "corp.example/g", args: "surface ./reenter",
		facts: "ownerless 1 g; boundaries -; origins std:testing; complete false | m: R m; L m; root -; local -; origins -",
		has:   []string{"\n  INCOMPLETE\n" + otherHeading + "  " + stdTesting}, hasNot: not(noAdvice, localHeading)},
	{name: "F26 who", adds: "corp.example/g", args: "who --packages --package ./reenter corp.example/g",
		facts:  "g; owners -; rooted false; boundaries -; origins std:testing",
		has:    []string{noOwner, "\n  corp.example/g" + rowUnowned, controlledBy + "    through " + stdTesting, notRemoved},
		hasNot: not(noAdvice, oldOwner, oldRow)},
	{name: "F26 outer", adds: "corp.example/g", args: "surface ./outer",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | m: R g,m; L g,m; root -; local -; origins -"},
	{name: "F26 outer who", adds: "corp.example/g", args: "who --package ./outer corp.example/g",
		facts: "g; owners m; rooted true; boundaries -; origins -"},

	// F27: the same through a `local` module, whose words do not change
	// but for "owns".
	{name: "F27 surface", args: "surface ./reloc",
		facts: "ownerless 1 e; boundaries tools; origins local:tools; complete false | n: R n; L n; root -; local -; origins -",
		has:   []string{toolsBoundary, localWay}, hasNot: []string{otherHeading}},
	{name: "F27 who", args: "who --packages --package ./reloc corp.example/e",
		facts: "e; owners -; rooted false; boundaries tools; origins local:tools",
		has: []string{noOwnerLocal, "\n  corp.example/e" + rowUnowned, "\n  local boundary (example.com/mx/tools)\n",
			notRemovedHere + "  Resolve ownership of example.com/mx/tools to determine the removal condition.\n"},
		hasNot: []string{oldOwner, oldRow, "eliminating root paths"}},
	{name: "F27 outerl", args: "surface ./outerl",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | n: R e,n; L e,n; root -; local -; origins -"},
	{name: "F27 outerl who", args: "who --package ./outerl corp.example/e",
		facts: "e; owners n; rooted true; boundaries -; origins -"},

	// F28: the words are the run's, the names the test-only surface's.
	{name: "F28", adds: "corp.example/e/sub", args: "surface --tests=only ./projown",
		facts: "ownerless 1; boundaries -; origins std:testing; complete false",
		has: []string{"  The origins and the count below are for the test-only surface.\n" + localHeading + noneTestOnly + otherHeading + "  " + stdTesting +
			"\nOwnerless external packages\n  1" + noRootCount + adviceFirst + adviceRest,
			"\n  none. Test-only external surface is reachable, but no direct root owns " + noRootRanking},
		hasNot: []string{localWay}},
	{name: "F28 the test-only package", adds: "corp.example/e/sub", args: "who --packages --tests=only --module ./projown corp.example/e",
		facts: "e/sub; owners -; rooted false; boundaries tools; origins local:tools,std:testing",
		has:   []string{"\n  corp.example/e/sub" + rowUnowned}, hasNot: []string{"\n  corp.example/e" + rowUnowned}},
	{name: "F28 include", adds: "corp.example/e/sub", args: "surface --tests=include ./projown",
		facts: "ownerless 2 e,e/sub; boundaries tools; origins local:tools,std:testing; complete false",
		has:   []string{toolsBoundary + otherHeading + "  " + stdTesting}, hasNot: []string{noneTestOnly, localWay}},
	{name: "F28 nothing test-only", adds: "corp.example/e/sub", args: "surface --tests=only ./mixed",
		facts: "ownerless 0; boundaries -; origins -; complete false",
		has: []string{localHeading + noneTestOnly + otherHeading + noneTestOnly, "  0" + noRootCount + adviceFirst + adviceRest,
			"This target reaches no test-only external package"}, hasNot: []string{localWay, "package testing"}},
	{name: "F28 the mirror", adds: "corp.example/e/sub", args: "surface --tests=only ./projrev",
		facts: "ownerless 1; boundaries tools; origins local:tools; complete false",
		has: []string{toolsBoundary + otherHeading + noneTestOnly + "\nOwnerless external packages\n  1" + noRootCount + adviceFirst + adviceRest,
			"\n  none. Test-only external surface is reachable, but no direct root owns " + noRootRanking}, hasNot: []string{localWay}},

	// F16: the controls. Every origin is a `local` module, and no overlay is used.
	{name: "F16 ownerless", dir: "ownerless/app", args: "surface ./cmd/app",
		facts: "ownerless 2 e,e/sub; boundaries example.com/ol/tools; origins local:example.com/ol/tools; complete false"},
	{name: "F16 localboundary", dir: "localboundary/app", args: "surface ./cmd/app",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | e: R e; L -; root -; local e; origins local:example.com/lb/tools"},
	{name: "F16 mixedreading", dir: "mixedreading/app", args: "surface ./cmd/app",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | a: R a,p; L a; root -; local p; origins local:example.com/mr/tools | b: R b; L b; root -; local -; origins -"},
	{name: "F16 localvariant", dir: "localvariant/app", args: "surface ./...",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | x: R e,x; L x; root -; local e; origins local:example.com/lv/l"},
	{name: "F16 localvariant include", dir: "localvariant/app", args: "surface --tests=include ./...",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | x: R e,x; L x; root e; local -; origins - | y: R e,y; L y; root e; local -; origins -"},
	{name: "F16 whoincomplete", dir: "whoincomplete/app", args: "surface ./cmd/app",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | a: R a,y/p1; L a; root y/p1; local -; origins - | b: R b,y/p1,y/p2; L b,y/p2; root y/p1; local -; origins -"},
	{name: "F16 whoincomplete who", dir: "whoincomplete/app", args: "who --module ./cmd/app corp.example/y",
		facts: "y/p1,y/p2; owners a,b; rooted false; boundaries example.com/wi/tools; origins local:example.com/wi/tools"},
	{name: "F16 impactlocal", dir: "impactlocal/app", args: "surface ./cmd/app",
		facts: "ownerless 1 o; boundaries example.com/il/tools; origins local:example.com/il/tools; complete false" +
			" | x: R x/xa,x/xb,x/xc; L x/xa; root x/xc; local x/xb; origins local:example.com/il/tools | y: R x/xc,y; L y; root x/xc; local -; origins -"},
	{name: "F16 impactlocal impact", dir: "impactlocal/app", args: "impact ./cmd/app corp.example/x",
		facts: "x: R x/xa,x/xb,x/xc; L x/xa; root x/xc; local x/xb; origins local:example.com/il/tools; survives true by y; complete false"},
	{name: "F16 localdownstream", dir: "localdownstream/app", args: "surface ./cmd/app",
		facts: "ownerless 0 -; boundaries -; origins -; complete true | x: R e,x; L e,x; root -; local -; origins -"},
	{name: "F16 onlyownerless", dir: "onlyownerless/app", args: "surface --tests=only ./...",
		facts: "ownerless 1; boundaries example.com/oo/tt; origins local:example.com/oo/tt; complete false | e: R e/et; L e/et; root -; local -; origins -"},
	{name: "F16 onlyownerless lib2", dir: "onlyownerless/app", args: "surface --tests=only ./lib2",
		facts: "ownerless 0; boundaries -; origins -; complete false | e: R e/et; L e/et; root -; local -; origins -"},
	{name: "F16 onlyownerless include", dir: "onlyownerless/app", args: "surface --tests=include ./...",
		facts: "ownerless 2 e,t; boundaries example.com/oo/tools,example.com/oo/tt; origins local:example.com/oo/tools,local:example.com/oo/tt; complete false" +
			" | e: R e/et; L e/et; root -; local -; origins -"},

	// §4.8: the origins reported for a package are those of the unowned paths
	// to any of its variants. y is reached only as y [example.com/vo/app.test].
	{name: "a package reached as a variant only", dir: "variantonly", args: "surface --tests=include ./app",
		facts: "ownerless 1 y; boundaries example.com/vo/l; origins local:example.com/vo/l; complete false"},
	{name: "a package reached as a variant only, who", dir: "variantonly", args: "who --tests=include --package ./app corp.example/y",
		facts: "y; owners -; rooted false; boundaries example.com/vo/l; origins local:example.com/vo/l"},
	// y is reached in both nodes, from l3 as itself and from l as the variant.
	{name: "an ownerless package with an origin for each variant", dir: "variantonly", args: "surface --tests=include ./app ./c",
		facts: "ownerless 1 y; boundaries example.com/vo/l,example.com/vo/l3; origins local:example.com/vo/l,local:example.com/vo/l3; complete false"},
	// z is reached in both nodes, from l1 as itself and from l2 as the variant.
	{name: "a root's package with an origin for each variant", dir: "variantonly", args: "surface --tests=include ./own ./b",
		facts: "ownerless 0 -; boundaries -; origins -; complete true" +
			" | z: R z; L -; root -; local z; origins local:example.com/vo/l1,local:example.com/vo/l2"},
	{name: "a subject with an origin for each variant", dir: "variantonly", args: "who --tests=include --package ./own ./b corp.example/z",
		facts: "z; owners z; rooted false; boundaries example.com/vo/l1,example.com/vo/l2; origins local:example.com/vo/l1,local:example.com/vo/l2"},

	// F16: who --packages for want of an owner.
	{name: "F16 who ownerless", dir: "ownerless/app", args: "who --packages --module ./cmd/app corp.example/e",
		facts:  "e,e/sub; owners -; rooted false; boundaries example.com/ol/tools; origins local:example.com/ol/tools",
		has:    []string{noOwnerLocal, notRemovedHere, "\n  corp.example/e" + rowUnowned, "\n  corp.example/e/sub" + rowUnowned},
		hasNot: []string{oldOwner, oldRow}},
	{name: "F16 who ownerless package", dir: "ownerless/app", args: "who --packages --package ./cmd/app corp.example/e/sub",
		facts:  "e/sub; owners -; rooted false; boundaries example.com/ol/tools; origins local:example.com/ol/tools",
		has:    []string{noOwnerLocal, notRemovedHere, "\n  corp.example/e/sub" + rowUnowned},
		hasNot: []string{oldOwner, oldRow}},
	{name: "F16 who ownerless only", dir: "ownerless/app", args: "who --packages --tests=only --module ./cmd/app corp.example/e",
		facts: "-; owners -; rooted false; boundaries example.com/ol/tools; origins local:example.com/ol/tools",
		has:   []string{noOwnerLocal, notRemovedHere}, hasNot: []string{oldOwner, "ownerless:"}},
	{name: "F16 who ownerless package only", dir: "ownerless/app", args: "who --packages --tests=only --package ./cmd/app corp.example/e/sub",
		facts: "-; owners -; rooted false; boundaries example.com/ol/tools; origins local:example.com/ol/tools",
		has:   []string{noOwnerLocal, notRemovedHere}, hasNot: []string{oldOwner, "ownerless:"}},
	{name: "F16 who impactlocal", dir: "impactlocal/app", args: "who --packages --module ./cmd/app corp.example/o",
		facts: "o; owners -; rooted false; boundaries example.com/il/tools; origins local:example.com/il/tools",
		has:   []string{noOwnerLocal, notRemovedHere, "\n  corp.example/o" + rowUnowned}, hasNot: []string{oldOwner, oldRow}},
	{name: "F16 who onlyownerless only", dir: "onlyownerless/app", args: "who --packages --tests=only --module ./... corp.example/t",
		facts: "t; owners -; rooted false; boundaries example.com/oo/tt; origins local:example.com/oo/tt",
		has:   []string{noOwnerLocal, notRemovedHere, "\n  corp.example/t" + rowUnowned}, hasNot: []string{oldOwner, oldRow}},
	{name: "F16 who onlyownerless include", dir: "onlyownerless/app", args: "who --packages --tests=include --module ./... corp.example/e",
		facts:  "e,e/et; owners e; rooted false; boundaries example.com/oo/tools; origins local:example.com/oo/tools",
		has:    []string{"\n  corp.example/e" + rowUnowned, "  Eliminating the listed root paths is necessary but may not be sufficient.\n"},
		hasNot: []string{oldRow, "\n  corp.example/e/et" + rowUnowned}},
}

// argv is r's command line, with the document's flag where doc is set.
// The configuration, written first, is put where the command takes it.
func (r originRun) argv(doc bool) []string {
	fs := strings.Fields(r.args)
	var flags []string
	if strings.HasPrefix(fs[0], "--") {
		flags, fs = fs[:1], fs[1:]
	}
	if doc {
		flags = append(slices.Clone(flags), "--json")
	}
	return slices.Concat(fs[:1], flags, fs[1:])
}

// variantOnlyFiles are a module whose external test imports a `local` module l,
// which imports corp.example/y, which imports the package under test.
// That package has an in-package test file, so the go command recompiles l
// and y for the test, and y is in the graph as that variant alone; with c,
// which imports y through the `local` module l3, it is there as itself too. own
// and l2 stand to corp.example/z as app and l do to y, but own's test imports
// z too, and b imports z itself and through l1, so z is in the graph as itself
// and as a variant, each with an owner and a `local` origin of its own.
var variantOnlyFiles = map[string]string{
	"go.mod": "module example.com/vo\n\ngo 1.24\n\nrequire (\n\tcorp.example/y v1.0.0\n\tcorp.example/z v1.0.0\n" +
		"\texample.com/vo/l v0.0.0\n\texample.com/vo/l1 v0.0.0\n\texample.com/vo/l2 v0.0.0\n\texample.com/vo/l3 v0.0.0\n)\n\n" +
		"replace example.com/vo/l => ./l\n\nreplace example.com/vo/l1 => ./l1\n\nreplace example.com/vo/l2 => ./l2\n\nreplace example.com/vo/l3 => ./l3\n",
	"app/app.go":                    "package app\n",
	"app/in_test.go":                "package app\n",
	"app/ext_test.go":               "package app_test\n\nimport _ \"example.com/vo/l\"\n",
	"own/own.go":                    "package own\n",
	"own/in_test.go":                "package own\n",
	"own/ext_test.go":               "package own_test\n\nimport (\n\t_ \"corp.example/z\"\n\t_ \"example.com/vo/l2\"\n)\n",
	"b/b.go":                        "package b\n\nimport (\n\t_ \"corp.example/z\"\n\t_ \"example.com/vo/l1\"\n)\n",
	"c/c.go":                        "package c\n\nimport _ \"example.com/vo/l3\"\n",
	"l3/go.mod":                     "module example.com/vo/l3\n\ngo 1.24\n",
	"vendor/example.com/vo/l3/l.go": "package l3\n\nimport _ \"corp.example/y\"\n",
	"l/go.mod":                      "module example.com/vo/l\n\ngo 1.24\n",
	"l1/go.mod":                     "module example.com/vo/l1\n\ngo 1.24\n",
	"l2/go.mod":                     "module example.com/vo/l2\n\ngo 1.24\n",
	"vendor/modules.txt": "# corp.example/y v1.0.0\n## explicit; go 1.24\ncorp.example/y\n" +
		"# corp.example/z v1.0.0\n## explicit; go 1.24\ncorp.example/z\n" +
		"# example.com/vo/l v0.0.0 => ./l\n## explicit; go 1.24\nexample.com/vo/l\n" +
		"# example.com/vo/l1 v0.0.0 => ./l1\n## explicit; go 1.24\nexample.com/vo/l1\n" +
		"# example.com/vo/l2 v0.0.0 => ./l2\n## explicit; go 1.24\nexample.com/vo/l2\n" +
		"# example.com/vo/l3 v0.0.0 => ./l3\n## explicit; go 1.24\nexample.com/vo/l3\n" +
		"# example.com/vo/l => ./l\n# example.com/vo/l1 => ./l1\n# example.com/vo/l2 => ./l2\n# example.com/vo/l3 => ./l3\n",
	"vendor/corp.example/y/y.go":    "package y\n\nimport _ \"example.com/vo/app\"\n",
	"vendor/corp.example/z/z.go":    "package z\n\nimport _ \"example.com/vo/own\"\n",
	"vendor/example.com/vo/l/l.go":  "package l\n\nimport _ \"corp.example/y\"\n",
	"vendor/example.com/vo/l1/l.go": "package l1\n\nimport _ \"corp.example/z\"\n",
	"vendor/example.com/vo/l2/l.go": "package l2\n\nimport _ \"corp.example/z\"\n",
}

func TestOriginsOfUnownedPaths(t *testing.T) {
	inheritNoGoflags(t)
	env := os.Environ()
	bin := buildDepmag(t, env)
	lone := filepath.Join(t.TempDir(), "testmodes")
	if err := os.CopyFS(lone, os.DirFS(fixtureDir(t, "testmodes"))); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(lone, "lone", "lone.go"), "package lone\n")
	writeFile(t, filepath.Join(lone, "lone", "lone_test.go"), "package lone\n\nimport _ \"testing\"\n")
	variantOnly := filepath.Join(t.TempDir(), "variantonly")
	for name, text := range variantOnlyFiles {
		writeFile(t, filepath.Join(variantOnly, filepath.FromSlash(name)), text)
	}
	overlays := map[string]string{}
	for _, r := range originRuns {
		if r.adds != "" && overlays[r.adds] == "" {
			overlays[r.adds] = testingImports(t, r.adds)
		}
	}

	// The programs run beside one another, at most this many at a time.
	slots := make(chan struct{}, max(1, runtime.GOMAXPROCS(0)/2))
	t.Run("runs", func(t *testing.T) {
		for _, r := range originRuns {
			t.Run(r.name, func(t *testing.T) {
				t.Parallel()
				slots <- struct{}{}
				defer func() { <-slots }()
				var dir string
				switch r.dir {
				case "lone":
					dir = lone
				case "variantonly":
					dir = variantOnly
				case "":
					dir = fixtureDir(t, "mixed")
				default:
					dir = fixtureDir(t, r.dir)
				}
				env := append(slices.Clone(env), gotool.Offline...)
				if r.adds != "" {
					env = append(env, "GOWORK=off", "GOFLAGS="+overlays[r.adds])
				}
				if r.refused != "" {
					for _, doc := range []bool{true, false} {
						res := runChild(t, bin, dir, env, r.argv(doc)...)
						if res.exit != exitError || len(res.stdout) != 0 || !strings.Contains(string(res.stderr), r.refused) {
							t.Errorf("depmag %q: exit %d, stdout:\n%s\nstderr:\n%s\nwant exit %d and %q",
								r.argv(doc), res.exit, res.stdout, res.stderr, exitError, r.refused)
						}
					}
					return
				}
				ask := func(args []string) string {
					res := runChild(t, bin, dir, env, args...)
					if res.exit != exitOK || len(res.stderr) != 0 {
						t.Fatalf("depmag %q: exit %d, stderr:\n%s", args, res.exit, res.stderr)
					}
					return string(res.stdout)
				}
				if got := originFacts(t, ask(r.argv(true)), strings.Contains(r.args, "--tests=only")); r.facts != "" && got != r.facts {
					t.Errorf("the document says\n%s\nwant\n%s", got, r.facts)
				}
				screen := ask(r.argv(false))
				if r.sameScreen != "" {
					if other := ask(strings.Fields(r.sameScreen)); other != screen {
						t.Errorf("the screen is\n%s\nand %q prints\n%s", screen, r.sameScreen, other)
					}
				}
				for _, s := range r.has {
					if !strings.Contains(screen, s) {
						t.Errorf("the screen lacks\n%s\nscreen:\n%s", s, screen)
					}
				}
				for _, s := range r.hasNot {
					if strings.Contains(screen, s) {
						t.Errorf("the screen holds %q:\n%s", s, screen)
					}
				}
			})
		}
	})
}

// originFacts are the sets a document states, by package path: for `surface`,
// the ownerless packages, the boundaries and origins of the paths to them,
// and each root's row; for `impact`, the root's; for `who`,
// the subject's packages and owners. "-" is the empty list. The names lose
// the prefixes they share. projected marks a document of --tests=only,
// whose packages are the whole graph's, so that the ownerless ones cannot
// be told from it and only their count is written.
func originFacts(t *testing.T, blob string, projected bool) string {
	t.Helper()
	type origin struct{ Kind, Path string }
	type rowFacts struct {
		Root      string
		Reachable []string `json:"reachable_packages"`
		Lost      []string `json:"lost_packages"`
		ByRoot    []string `json:"retained_by_root"`
		ViaLocal  []string `json:"retained_via_local"`
		Origins   []origin `json:"retained_origins"`
		Survives  bool     `json:"root_still_reachable"`
		After     []string `json:"root_owners_after"`
	}
	var d struct {
		Modules    []struct{ Module, Class string }
		Complete   bool     `json:"ownership_complete"`
		Boundaries []string `json:"unresolved_local_boundaries"`
		Ownerless  int      `json:"ownerless_external_packages"`
		Origins    []origin `json:"ownerless_origins"`
		Surface    *struct {
			Packages []struct{ Path, Module string }
			Roots    []rowFacts
		}
		Impact *rowFacts
		Who    *struct {
			Packages   []string `json:"distinct_packages"`
			Owners     []struct{ Root string }
			Rooted     bool     `json:"all_paths_root_owned"`
			Boundaries []string `json:"unowned_path_boundaries"`
			Origins    []origin `json:"unowned_path_origins"`
		}
	}
	if err := json.Unmarshal([]byte(blob), &d); err != nil {
		t.Fatalf("decoding a document: %v\n%s", err, blob)
	}
	list := func(names []string) string {
		if len(names) == 0 {
			return "-"
		}
		short := make([]string, len(names))
		for i, n := range names {
			short[i] = strings.TrimPrefix(strings.TrimPrefix(n, "corp.example/"), "example.com/mx/")
		}
		return strings.Join(short, ",")
	}
	from := func(origins []origin) string {
		kinds := map[string]string{"local_module": "local:", "matched_package": "matched:", "standard_package": "std:"}
		names := make([]string, len(origins))
		for i, o := range origins {
			if kinds[o.Kind] == "" {
				t.Fatalf("an origin of kind %q", o.Kind)
			}
			names[i] = kinds[o.Kind] + strings.TrimPrefix(o.Path, "example.com/mx/")
		}
		return list(names)
	}
	row := func(r rowFacts) string {
		return fmt.Sprintf("%s: R %s; L %s; root %s; local %s; origins %s", list([]string{r.Root}),
			list(r.Reachable), list(r.Lost), list(r.ByRoot), list(r.ViaLocal), from(r.Origins))
	}
	switch {
	case d.Surface != nil:
		external, owned := map[string]bool{}, map[string]bool{}
		for _, m := range d.Modules {
			external[m.Module] = m.Class == "external"
		}
		for _, r := range d.Surface.Roots {
			for _, p := range r.Reachable {
				owned[p] = true
			}
		}
		var ownerless []string
		for _, p := range d.Surface.Packages {
			if external[p.Module] && !owned[p.Path] && !slices.Contains(ownerless, p.Path) {
				ownerless = append(ownerless, p.Path)
			}
		}
		slices.Sort(ownerless)
		out := fmt.Sprintf("ownerless %d", d.Ownerless)
		if !projected {
			out += " " + list(ownerless)
		}
		out += fmt.Sprintf("; boundaries %s; origins %s; complete %v", list(d.Boundaries), from(d.Origins), d.Complete)
		for _, r := range d.Surface.Roots {
			out += " | " + row(r)
		}
		return out
	case d.Impact != nil:
		return row(*d.Impact) + fmt.Sprintf("; survives %v by %s; complete %v", d.Impact.Survives, list(d.Impact.After), d.Complete)
	case d.Who != nil:
		var owners []string
		for _, o := range d.Who.Owners {
			owners = append(owners, o.Root)
		}
		return fmt.Sprintf("%s; owners %s; rooted %v; boundaries %s; origins %s",
			list(d.Who.Packages), list(owners), d.Who.Rooted, list(d.Who.Boundaries), from(d.Who.Origins))
	}
	t.Fatalf("a document with no payload:\n%s", blob)
	return ""
}

// recordedOrigins are the origins of one recorded document that has any:
// each a `local` module's path, "" for none. No recorded document has a row
// that retains a package outside the direct roots.
type recordedOrigins struct{ ownerless, unownedPath string }

// insertOrigins puts ADR-0016's lists into a capture that predates them,
// each on its own lines after the member §8.4's order puts it after:
// ownerless_origins once, retained_origins, empty, in every row or `impact`
// payload, and unowned_path_origins in an `owners` answer. It refuses a capture
// that already carries one, one without the member that ownerless_origins
// follows, and origins given for a `who` answer the capture does not hold.
func insertOrigins(capture string, o recordedOrigins) (string, error) {
	for _, name := range []string{"ownerless_origins", "retained_origins", "unowned_path_origins"} {
		if strings.Contains(capture, `"`+name+`"`) {
			return "", fmt.Errorf("the capture already carries %s", name)
		}
	}
	var out []string
	inserted := map[string]int{}
	lines := strings.Split(capture, "\n")
	for i := 0; i < len(lines); i++ {
		name, indent, path := "", "", ""
		body := strings.TrimLeft(lines[i], " ")
		indent = lines[i][:len(lines[i])-len(body)]
		switch key, _, _ := strings.Cut(body, ": "); key {
		case `"ownerless_external_packages"`:
			name, path = "ownerless_origins", o.ownerless
		case `"retained_via_local"`:
			name = "retained_origins"
		case `"unowned_path_boundaries"`:
			name, path = "unowned_path_origins", o.unownedPath
		}
		out = append(out, lines[i])
		if name == "" {
			continue
		}
		if strings.HasSuffix(lines[i], "[") { // the member's list, to its end
			for i++; !strings.HasPrefix(lines[i], indent+"]"); i++ {
				out = append(out, lines[i])
			}
			out = append(out, lines[i])
		}
		last := !strings.HasSuffix(lines[i], ",")
		if last {
			out[len(out)-1] += ","
		}
		list := indent + `"` + name + `": []`
		if path != "" {
			list = indent + `"` + name + "\": [\n" + indent + "  {\n" + indent + "    \"kind\": \"local_module\",\n" +
				indent + `    "path": "` + path + "\"\n" + indent + "  }\n" + indent + "]"
		}
		if !last {
			list += ","
		}
		out = append(out, list)
		inserted[name]++
	}
	if inserted["ownerless_origins"] != 1 {
		return "", fmt.Errorf("the capture has %d ownerless_external_packages members", inserted["ownerless_origins"])
	}
	if o.unownedPath != "" && inserted["unowned_path_origins"] != 1 {
		return "", errors.New("the capture has no unowned_path_boundaries member")
	}
	return strings.Join(out, "\n"), nil
}

// mustInsertOrigins is insertOrigins for a test: a refusal fails it.
func mustInsertOrigins(t *testing.T, name, capture string, o recordedOrigins) string {
	t.Helper()
	out, err := insertOrigins(capture, o)
	if err != nil {
		t.Fatalf("inserting the origins into %s: %v", name, err)
	}
	return out
}

// TestInsertOrigins holds the insertion to its places and its refusals.
func TestInsertOrigins(t *testing.T) {
	const capture = "{\n  \"ownerless_external_packages\": 1,\n  \"who\": {\n    \"unowned_path_boundaries\": [\n      \"a\"\n    ]\n  }\n}\n"
	got, err := insertOrigins(capture, recordedOrigins{ownerless: "a"})
	want := "{\n  \"ownerless_external_packages\": 1,\n  \"ownerless_origins\": [\n    {\n      \"kind\": \"local_module\",\n      \"path\": \"a\"\n    }\n  ],\n" +
		"  \"who\": {\n    \"unowned_path_boundaries\": [\n      \"a\"\n    ],\n    \"unowned_path_origins\": []\n  }\n}\n"
	if err != nil || got != want {
		t.Errorf("inserted:\n%s\n%v\nwant:\n%s", got, err, want)
	}
	for _, c := range []struct {
		capture string
		origins recordedOrigins
	}{
		{got, recordedOrigins{}},
		{"{}", recordedOrigins{}},
		{"{\n  \"ownerless_external_packages\": 0\n}", recordedOrigins{unownedPath: "a"}},
	} {
		if out, err := insertOrigins(c.capture, c.origins); err == nil {
			t.Errorf("the insertion took\n%s\nand gave\n%s", c.capture, out)
		}
	}
}

// stdlibCount is the count of standard-library packages a screen states,
// which follows the platform and the toolchain.
var stdlibCount = regexp.MustCompile(`(?m)^(  stdlib packages loaded: )\d+ `)

// TestScreensWithLocalOriginsAreTheBase is ADR-0016's second acceptance
// criterion, kept: where every origin is a `local` module, these screens
// are the ones a build of the commit before it printed. testdata/unownedpaths'
// README says how they were captured and what is substituted, and ADR-0018's
// two lines are inserted (insertToolTags).
func TestScreensWithLocalOriginsAreTheBase(t *testing.T) {
	inheritNoGoflags(t)
	cmd := exec.Command("go", "env", "GOVERSION")
	cmd.Env = append(os.Environ(), "GOTOOLCHAIN=local")
	v, err := cmd.Output()
	version := strings.TrimSpace(string(v))
	if err != nil || version == "" {
		t.Fatalf("go env GOVERSION = %q, %v", version, err)
	}
	build := captureBuild(t)
	for _, c := range []struct{ file, dir, args string }{
		{"ownerless.surface", "ownerless/app", "surface CONTEXT ./cmd/app"},
		{"localboundary.surface", "localboundary/app", "surface CONTEXT ./cmd/app"},
		{"localboundary.impact", "localboundary/app", "impact CONTEXT ./cmd/app corp.example/e"},
		{"onlyownerless.impact", "onlyownerless/app", "impact CONTEXT --tests=include ./lib2 corp.example/e"},
	} {
		t.Run(c.file, func(t *testing.T) {
			blob, err := os.ReadFile(filepath.Join("testdata", "unownedpaths", c.file+".stdout"))
			if err != nil {
				t.Fatal(err)
			}
			if n := strings.Count(string(blob), versionPlaceholder); n != 1 {
				t.Fatalf("the capture holds the version's placeholder %d times", n)
			}
			want := mustInsertProducer(t, c.file, strings.Replace(string(blob), versionPlaceholder, version, 1), false, testBinaryProducer(t))
			want = mustInsertToolTags(t, c.file, want, false, build)
			t.Chdir(fixtureDir(t, c.dir))
			got := runOK(t, strings.Fields(strings.Replace(c.args, "CONTEXT", "--goos=linux --goarch=amd64 --cgo=0", 1))...)
			if got = stdlibCount.ReplaceAllString(got, "${1}{{STDLIB}} "); got != want {
				t.Errorf("the screen is\n%s\nthe base's\n%s", got, want)
			}
		})
	}
}
