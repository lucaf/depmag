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

// NoCommand replaces a block of suggested commands when the target cannot be
// written relative to the working directory (collect.Result.CommandTarget):
// no runnable command exists, and a result shows a suggested command's target
// only relative to the directory it was typed in (§9.4; ADR-0001's rule as
// ADR-0011 amends it).
const NoCommand = "(No command can be suggested here: the target cannot be written " +
	"relative to this directory.)"

// CommandRecorder, when set, receives the argument vector of every command a
// screen or diagnostic prints, after the word `depmag`. It exists so that
// cmd/depmag's tests run what was printed without parsing the printed line,
// which is quoted for a shell (CommandLine) and so is not split on whitespace
// into the vector it shows. Nil outside those tests.
var CommandRecorder func(argv []string)

// suggest renders a block of suggested commands, one per line under indent,
// followed by CommandCaveat once. It is the only caller of command, so a
// command cannot be printed without the caveat beside it.
func suggest(r *collect.Result, indent string, specs ...cmdSpec) string {
	target, ok := r.CommandTarget()
	if !ok {
		return indent + NoCommand
	}
	var b strings.Builder
	for _, s := range specs {
		argv := command(r, target, s.name, s.flags, s.operands...)
		if CommandRecorder != nil {
			CommandRecorder(append([]string(nil), argv...))
		}
		b.WriteString(indent + CommandLine(argv) + "\n")
	}
	b.WriteString(indent + CommandCaveat)
	return b.String()
}

// command assembles the argument vector of a depmag command that a screen or
// diagnostic tells the user to run, and it is the ONLY place one is assembled
// (§16 principle 24: one source of truth per fact, the views derived from
// it). Called only by suggest. The printed line is derived from the vector
// for display only (CommandLine).
//
// It carries the result's EFFECTIVE build context (§2.2.1, §7.6) as flags -
// buildctx.Context.Flags, derived from the context the result records, not
// the flags the user happened to type - then any flags the caller adds, then
// the target rendered against the working directory (Result.CommandTarget),
// then the operands.
//
// Not Result.Target: an absolute pattern there is rendered against the
// analysis root, so from any other directory the command names a different
// path and exits 2 (DEFECTS.md D30), and a pattern outside the root is a
// label there, which is not a pattern at all: a command never carries a label
// (§9.4). A printed command is the one rendering someone executes, so it is
// rendered against where they stand.
//
// cmd/depmag's TestEveryPrintedCommandRunsAsPromised runs every command the
// tool prints, as recorded by CommandRecorder, in several contexts.
func command(r *collect.Result, target []string, name string, flags []string, operands ...string) []string {
	argv := []string{name}
	argv = append(argv, r.Context.Flags().Args()...)
	argv = append(argv, flags...)
	argv = append(argv, target...)
	return append(argv, operands...)
}

// CommandLine is the printed form of a command's argument vector: `depmag`
// and each argument, single-quoted for a POSIX shell where it holds anything
// beyond the characters a shell leaves alone. Display only; nothing parses it.
func CommandLine(argv []string) string {
	parts := []string{"depmag"}
	for _, a := range argv {
		parts = append(parts, shellQuote(a))
	}
	return strings.Join(parts, " ")
}

func shellQuote(a string) string {
	if a != "" && strings.Trim(a, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_@%+=:,./-") == "" {
		return a
	}
	return "'" + strings.ReplaceAll(a, "'", `'\''`) + "'"
}
