package report

import (
	"strings"

	"github.com/lucaf/depmag/internal/collect"
)

// command renders a depmag command line that a screen or diagnostic tells the
// user to run, and it is the ONLY place one is assembled (§16 principle 24: one
// source of truth per fact, the views derived from it).
//
// The command is promised to answer, so it must analyse what this result
// analysed. It therefore carries the result's EFFECTIVE build context (§2.2.1,
// §7.6) as flags - buildctx.Context.Flags, derived from the context the result
// records, not the flags the user happened to type - then any flags the caller
// adds, then the target as Result.Target records it, then the operands.
//
// cmd/depmag's TestEveryPrintedCommandRunsAsPromised is the guarantee: it runs
// every command the tool prints, found by pattern, in several contexts.
func command(r *collect.Result, name string, flags []string, operands ...string) string {
	parts := []string{"depmag", name}
	parts = append(parts, r.Context.Flags().Args()...)
	parts = append(parts, flags...)
	parts = append(parts, r.Target...)
	parts = append(parts, operands...)
	return strings.Join(parts, " ")
}
