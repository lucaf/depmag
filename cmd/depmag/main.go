// Command depmag analyses the third-party dependency surface of a Go build
// target: which direct dependency owns it, what is shared, and what would
// disappear if the target stopped importing it.
//
// The grammar is §6.1's, subcommands only: "Positional-only forms are not
// mixed with subcommand forms". The bare `depmag TARGET...` form earlier
// builds accepted is gone with this one, and so is the `--json` collection
// dump it printed - machine-readable output is §13.1 step 16.
//
// See spec/depmag_spec.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/report"
)

// Exit codes are part of the public contract (§6.1). depmag issues no
// verdicts, so it has no failure code: 2 means it could not analyse.
const (
	exitOK    = 0
	exitError = 2
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// commands is §6.1's grammar as data, so the dispatcher cannot answer a
// command the grammar does not declare, and cannot refuse one it does.
//
// `who` is here with the other two deliberately. §6.1 declares three
// subcommands; making `who` an unknown subcommand would make the specification's
// own grammar a lie about the binary that implements it. What it does instead
// is validate its invocation, resolve the target and the build context, and
// then report that this build produces no `who` result - see whoNotBuilt.
var commands = map[string]struct {
	args  []string // positional parameter names, §6.1's spelling
	short string
}{
	"surface": {[]string{"TARGET"}, "rank direct roots by marginal package surface"},
	"impact":  {[]string{"TARGET", "DIRECT_ROOT"}, "marginal effect of dropping one direct root"},
	"who":     {[]string{"TARGET", "MODULE_OR_PACKAGE"}, "trace an indirect subject back to its direct roots"},
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: depmag <command> [flags] ARGS")
	fmt.Fprintln(w, "\ncommands:")
	for _, name := range []string{"surface", "impact", "who"} {
		c := commands[name]
		fmt.Fprintf(w, "  depmag %-7s %-26s %s\n", name, strings.Join(c.args, " "), c.short)
	}
	fmt.Fprintln(w, "\nFlags follow the command. Run `depmag <command> -h` for them.")
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return exitError
	}
	name := args[0]
	spec, known := commands[name]
	if !known {
		if strings.HasPrefix(name, "-") {
			fmt.Fprintf(stderr, "depmag: %q is a flag, not a command; flags follow the command\n", name)
		} else {
			fmt.Fprintf(stderr, "depmag: unknown command %q\n", name)
		}
		usage(stderr)
		return exitError
	}

	var (
		f             buildctx.Flags
		asJSON        bool
		allowDownload bool
		configPath    string
		// who's own flags (§6.1). Registered so a grammatical `who`
		// invocation is not refused as an unknown flag, which would be a
		// rejected invocation - the thing whoNotBuilt exists to be
		// distinguishable from. Nothing reads them in this build.
		asModule, asPackage, perPackage, allPaths bool
	)
	fs := flag.NewFlagSet("depmag "+name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&f.GOOS, "goos", "", "GOOS for the analysis context")
	fs.StringVar(&f.GOARCH, "goarch", "", "GOARCH for the analysis context")
	fs.StringVar(&f.Tags, "tags", "", "build tags")
	fs.StringVar(&f.CGO, "cgo", "", "CGO_ENABLED (0 or 1)")
	fs.StringVar(&f.Tests, "tests", "", "exclude | include | only")
	fs.StringVar(&configPath, "config", "", "ownership configuration file")
	fs.BoolVar(&asJSON, "json", false, "machine-readable output (not implemented yet)")
	fs.BoolVar(&allowDownload, "allow-download", false,
		"permit module and toolchain downloads; the default path performs no network access")
	if name == "who" {
		fs.BoolVar(&asModule, "module", false, "resolve the subject as a module path")
		fs.BoolVar(&asPackage, "package", false, "resolve the subject as a package path")
		fs.BoolVar(&perPackage, "packages", false, "per-package detail for a module subject")
		fs.BoolVar(&allPaths, "all-paths", false, "every path per owner instead of one shortest")
	}
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: depmag %s [flags] %s\n\nflags:\n", name, strings.Join(spec.args, " "))
		fs.PrintDefaults()
	}
	if err := fs.Parse(args[1:]); err != nil {
		return exitError
	}

	// Go's flag package stops at the first non-flag argument, so a flag typed
	// after the positional arguments silently becomes one of them and would
	// otherwise surface as a confusing arity error. Named for what it is.
	for _, a := range fs.Args() {
		if strings.HasPrefix(a, "-") {
			fmt.Fprintf(stderr, "depmag: %q looks like a flag but follows the arguments; "+
				"flags must precede %s\n", a, strings.Join(spec.args, " "))
			return exitError
		}
	}
	if fs.NArg() != len(spec.args) {
		fmt.Fprintf(stderr, "depmag: %s takes exactly %d argument(s), %s; got %d\n",
			name, len(spec.args), strings.Join(spec.args, " "), fs.NArg())
		fs.Usage()
		return exitError
	}

	// §6.1 declares --json on every command, so it is accepted by the parser
	// and refused here by name. Reporting it as an unknown flag would make the
	// grammar a lie; producing today's collection dump instead would publish a
	// document that does not answer the command's question as a de facto
	// interface, which step 16 would then have to break.
	if asJSON {
		fmt.Fprintln(stderr, "depmag: --json is not available in this build.")
		fmt.Fprintln(stderr, "\nMachine-readable output is planned but not implemented yet. The flag is")
		fmt.Fprintln(stderr, "part of the command grammar, which is why it is refused by name here")
		fmt.Fprintln(stderr, "rather than reported as unknown. Human-readable output is what this")
		fmt.Fprintln(stderr, "build produces; re-run without --json.")
		return exitError
	}

	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "depmag:", err)
		return exitError
	}

	// One TARGET pattern, not one package (ADR-0003): §6.1's grammar takes a
	// single TARGET and collect.Options.Patterns stays a slice because one
	// pattern still resolves to many packages.
	res, err := collect.Collect(collect.Options{
		Dir: dir, Patterns: []string{fs.Arg(0)}, Flags: f,
		Config: configPath, AllowDownload: allowDownload,
	})
	if err != nil {
		fmt.Fprintln(stderr, "depmag:", err)
		if errors.Is(err, collect.ErrNoMatch) {
			fmt.Fprintln(stderr,
				"\nanalysis is scoped to the target you name; it does not fall back to the repository")
		}
		return exitError
	}

	switch name {
	case "surface":
		report.Surface(stdout, res)
		return exitOK
	case "impact":
		if err := report.Impact(stdout, res, fs.Arg(1)); err != nil {
			fmt.Fprintln(stderr, "depmag:", err)
			return exitError
		}
		return exitOK
	case "who":
		whoNotBuilt(stderr, res, fs.Arg(1))
		return exitError
	default:
		// Unreachable while `commands` and this switch agree, and that is the
		// point of writing it out: `who` used to be answered from the default
		// branch, so a fourth entry added to the grammar would have printed
		// the `who` diagnostic for it instead of being noticed.
		fmt.Fprintf(stderr, "depmag: internal error (not a user error): %q is declared in the "+
			"§6.1 grammar but this build dispatches no implementation for it\n", name)
		return exitError
	}
}

// whoNotBuilt says that this build produces no `who` result, in terms a reader
// cannot mistake for a rejected invocation.
//
// The two share exit code 2 - §6.1 has no third code, and inventing one would
// be a verdict - so the difference has to be carried by the words. The
// invocation was accepted: the grammar matched, the arity matched, the target
// resolved and the build context resolved. What is missing is the capability.
//
// Why nothing partial is printed instead: §6.4 requires that "Every `who`
// result states [the removal condition] explicitly", and removal-condition
// reporting is §13.1 step 12, with subject auto-detection step 11. A partial
// `who` result - owners without the condition - would violate §6.4. A `who`
// that produces no result does not violate it, so producing none is the only
// conforming behaviour available to a build that stops at step 10.
//
// It takes the collect.Result, not the raw arguments, and that is the whole
// reason for the signature. §9.4 requires the target to be normalized at the
// collection boundary; DEFECTS.md D1 records that it is not yet. Result.Target
// is the ONE field that boundary populates, so every sink reading it is closed
// by one repair there, while a sink reading the argument vector back would be a
// second instance the repair does not reach. The step-10 commit ac0a593 passed
// fs.Arg(0) here while its message claimed otherwise; measured at that commit
// on internal/collect/testdata/twotargets,
// `who "$PWD/x/../cmd/alpha" example.com/subject` echoed the uncleaned
// argument. The two strings coincide today - internal/collect's Collect copies
// Options.Patterns into Target verbatim at collect.go's `Collect` - so the
// defect was never visible in the output, only in which value was read.
func whoNotBuilt(w io.Writer, r *collect.Result, subject string) {
	fmt.Fprintln(w, "depmag: `who` is not built in this build. This is a missing capability,")
	fmt.Fprintln(w, "not a rejected invocation: your command line was accepted, and the target")
	fmt.Fprintln(w, "and build context resolved successfully.")
	fmt.Fprintln(w, "\n  target:")
	for _, t := range r.Target {
		fmt.Fprintf(w, "    %s\n", t)
	}
	fmt.Fprintf(w, "  subject: %s\n", subject)
	fmt.Fprintln(w, "\nEvery `who` result must state its removal condition: what would have to")
	fmt.Fprintln(w, "stop happening for the subject to become unreachable from the target.")
	fmt.Fprintln(w, "Subject auto-detection and removal-condition reporting are planned but")
	fmt.Fprintln(w, "not implemented yet, and a `who` result without its removal condition")
	fmt.Fprintln(w, "would mislead. So this build produces none rather than a misleading one.")
	fmt.Fprintln(w, "\n`depmag surface` and `depmag impact` are built and answer today.")
}
