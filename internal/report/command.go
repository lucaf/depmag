package report

import (
	"strings"

	"github.com/lucaf/depmag/internal/collect"
)

// CommandCaveat is printed once beneath every block of commands the tool
// suggests. A printed command is a hint, not a contract: it carries the build
// context that has a flag (command, below), but module mode, -modfile,
// -overlay, workspace mode, the ownership configuration and the download
// permission have none, or none the tool will print - a configuration path
// would put a machine-local path into output (§9.4), and a network permission
// is never granted on the user's behalf. So the caveat says what the command
// assumes instead of patching one flag at a time.
//
// Exported so cmd/depmag's printed-command test can require it and check that
// it is not itself taken for a command.
const CommandCaveat = "(Run from this directory, under the same build context and configuration: " +
	"not all of either can be passed as a flag.)"

// cmdSpec is one command a screen or diagnostic suggests: the subcommand, any
// flags beyond the build context, and the operands after the target.
type cmdSpec struct {
	name     string
	flags    []string
	operands []string
}

// suggest renders a block of suggested commands, one per line under indent,
// followed by CommandCaveat once. It is the only caller of command, so a
// command cannot be printed without the caveat beside it.
func suggest(r *collect.Result, indent string, specs ...cmdSpec) string {
	var b strings.Builder
	for _, s := range specs {
		b.WriteString(indent + command(r, s.name, s.flags, s.operands...) + "\n")
	}
	b.WriteString(indent + CommandCaveat)
	return b.String()
}

// command renders a depmag command line that a screen or diagnostic tells the
// user to run, and it is the ONLY place one is assembled (§16 principle 24: one
// source of truth per fact, the views derived from it). Called only by
// suggest.
//
// It carries the result's EFFECTIVE build context (§2.2.1, §7.6) as flags -
// buildctx.Context.Flags, derived from the context the result records, not
// the flags the user happened to type - then any flags the caller adds, then
// the target as the user typed it (Result.Invoked), then the operands.
//
// Not Result.Target: an absolute pattern there is rendered against the
// analysis root, so from any other directory the command names a different
// path and exits 2 (DEFECTS.md D30). A printed command is help for the person
// reading it; Target is result identity. Whether a printed command on a
// stdout screen may carry a typed machine-local path is open (D30).
//
// cmd/depmag's TestEveryPrintedCommandRunsAsPromised runs every command the
// tool prints, found by pattern, in several contexts.
func command(r *collect.Result, name string, flags []string, operands ...string) string {
	parts := []string{"depmag", name}
	parts = append(parts, r.Context.Flags().Args()...)
	parts = append(parts, flags...)
	parts = append(parts, r.Invoked()...)
	parts = append(parts, operands...)
	return strings.Join(parts, " ")
}
