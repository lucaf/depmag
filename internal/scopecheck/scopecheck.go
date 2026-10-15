// Command scopecheck is the target-scoping comparison ADR-0005 proposes for
// §14.6's "target scoping changes attribution", run outside the analyzer by
// the owner's ruling on O12 of 2026-10-15
// (docs/decisions/PENDING-DECISIONS.md). It reads two completed
// `depmag surface --json` documents, a target's and its repository
// aggregate's, and tests their per-root `reachable_packages` relations for a
// difference in both directions: §8.4 reads `owners(p)` as the roots whose
// `reachable_packages` contain `p`, so the relation and the owner sets are
// the same thing.
//
// ADR-0005 is Proposed. That this program exists puts no part of its method
// in force and authorises no measurement.
//
// It is a reporting checker outside the analyzer: it imports no analyzer
// package and is not a depmag subcommand, so it does not belong in
// cmd/depmag (ADR-0005, *Implementation notes*).
//
// Usage, from the module root, building the program and running the binary:
//
//	go build -o BIN ./internal/scopecheck
//	BIN TARGET.json AGGREGATE.json
//
// Not `go run`: it reports every non-zero status of the program it runs as 1,
// so exits 2 and 3 would read as 1, "changed".
//
// The documents are its only input, decoded here, so the check is
// independent of the code that wrote them. The
// invocation, output and exit status are specified in ADR-0005's
// *Implementation notes*.
//
// The files are not named main.go and main_test.go: the records cite
// cmd/depmag's by bare name, and a second file of either name would make
// those citations ambiguous to internal/docs's check.
package main

import (
	"fmt"
	"io"
	"os"
)

// Exit codes. 0 and 1 follow diff(1): equal, different. 2 is depmag's own
// "could not analyse" (§6.1), here "made no comparison". 3 is a comparison
// that was made and is not scored.
const (
	exitUnchanged = 0
	exitChanged   = 1
	exitError     = 2
	exitUnscored  = 3
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: scopecheck TARGET.json AGGREGATE.json")
	fmt.Fprintln(w, "\nEach file holds one complete `depmag surface --json` document: the")
	fmt.Fprintln(w, "target's first, its repository aggregate's second.")
	fmt.Fprintln(w, "\nexit 0 unchanged, 1 changed, 3 unscored, 2 no comparison made")
}

// run validates both documents completely before it prints anything, so that
// exit 2 never leaves a partial report on standard output.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintf(stderr, "scopecheck: takes exactly 2 arguments, TARGET.json AGGREGATE.json; got %d\n", len(args))
		usage(stderr)
		return exitError
	}
	var docs [2]*document
	for i, name := range []string{"target", "aggregate"} {
		d, err := readDocument(args[i])
		if err != nil {
			fmt.Fprintf(stderr, "scopecheck: %s document: %v\n", name, err)
			return exitError
		}
		docs[i] = d
	}
	target, aggregate := docs[0], docs[1]
	warnings, err := compareContexts(target.context, aggregate.context)
	if err != nil {
		fmt.Fprintf(stderr, "scopecheck: %v; a comparison across contexts would mix a context change "+
			"with the scope change it measures, so none is made\n", err)
		return exitError
	}
	if err := compareConfigs(target.config, aggregate.config); err != nil {
		fmt.Fprintf(stderr, "scopecheck: %v; results under different ownership configurations "+
			"are not comparable, so none is made\n", err)
		return exitError
	}
	for _, w := range warnings {
		fmt.Fprintln(stderr, "scopecheck: warning:", w)
	}

	c := compare(target, aggregate)
	if err := c.write(stdout); err != nil {
		fmt.Fprintln(stderr, "scopecheck:", err)
		return exitError
	}
	switch c.verdict {
	case verdictUnchanged:
		return exitUnchanged
	case verdictChanged:
		return exitChanged
	default:
		return exitUnscored
	}
}
