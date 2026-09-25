// Command depmag analyses the third-party dependency surface of a Go build
// target: which direct dependency owns it, what is shared, and what would
// disappear if the target stopped importing it.
//
// The grammar is §6.1's, subcommands only: "Positional-only forms are not
// mixed with subcommand forms". The bare `depmag TARGET...` form earlier
// builds accepted is gone with this one, and so is the `--json` collection
// dump it printed. Machine-readable output is §8.4's documents, `surface` only.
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
	"github.com/lucaf/depmag/internal/model"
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
// All three are answered. `who` takes one TARGET and one subject, as `impact`
// does: telling several target patterns apart from a subject is the open §6.1
// question DEFECTS.md D17 records, which this table does not settle. --packages
// and --all-paths are accepted by the parser and refused by name - see who().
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
		// who's own flags (§6.1). --module and --package name the subject's
		// kind (§6.4). --packages and --all-paths are registered so that a
		// grammatical invocation is refused by name, not as an unknown flag,
		// since neither is built - see who().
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
	fs.BoolVar(&asJSON, "json", false, "machine-readable output (surface only in this build)")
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

	// §6.1 declares --json on every command, so it is accepted by the parser.
	// `surface` answers it (§8.4). `impact` and `who` refuse it by name until
	// their payloads exist, the rest of §13.1 step 16. Reporting it as an
	// unknown flag would make the grammar a lie, and writing a document
	// without the command's payload would break §8.4's "exactly one payload".
	// Refused before collection, so a refusal runs no `go list`.
	if asJSON && name != "surface" {
		fmt.Fprintf(stderr, "depmag: --json is not available for %s in this build.\n", name)
		fmt.Fprintln(stderr, "\nMachine-readable output is implemented for surface only; the flag is part")
		fmt.Fprintln(stderr, "of the command grammar, which is why it is refused by name here rather than")
		fmt.Fprintf(stderr, "reported as unknown. Re-run without --json, or use `depmag surface --json TARGET`.\n")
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
		if err := surface(stdout, res, asJSON); err != nil {
			fmt.Fprintln(stderr, "depmag:", err)
			return exitError
		}
		return exitOK
	case "impact":
		if err := report.Impact(stdout, res, fs.Arg(1)); err != nil {
			fmt.Fprintln(stderr, "depmag:", err)
			return exitError
		}
		return exitOK
	case "who":
		return who(stdout, stderr, res, fs.Arg(1), asModule, asPackage, perPackage, allPaths)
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

// who answers §6.4 for one subject, through report.Who.
//
// --packages and --all-paths are §6.1's and are refused by name, as --json is:
// per-package detail and exhaustive path enumeration are not built, and a
// result that silently ignored either flag would answer a different question
// from the one asked. They are checked here, after collection, rather than
// beside --json above, so that the dispatcher keeps one line per command.
//
// --module and --package together name no kind at all, and are refused.
//
// The target on this screen is Result.Target: §9.4 requires it normalized at
// the collection boundary, where every filesystem pattern is re-based to the
// analysis root (D1). A printed command renders the typed argument against the working
// directory (Result.CommandTarget, D30); nothing else on this screen reads it.
func who(stdout, stderr io.Writer, r *collect.Result, subject string,
	asModule, asPackage, perPackage, allPaths bool) int {
	for _, f := range []struct {
		set  bool
		name string
	}{{perPackage, "--packages"}, {allPaths, "--all-paths"}} {
		if !f.set {
			continue
		}
		fmt.Fprintf(stderr, "depmag: %s is not available in this build.\n", f.name)
		fmt.Fprintln(stderr, "\nThe flag is part of the `who` grammar, which is why it is refused by name")
		fmt.Fprintln(stderr, "here rather than reported as unknown; it is planned but not implemented yet.")
		fmt.Fprintf(stderr, "Re-run without %s for one shortest path per owner.\n", f.name)
		return exitError
	}
	if asModule && asPackage {
		fmt.Fprintln(stderr, "depmag: --module and --package name different kinds of subject; give at most one")
		return exitError
	}
	kind := ""
	switch {
	case asModule:
		kind = model.SubjectModule
	case asPackage:
		kind = model.SubjectPackage
	}
	if err := report.Who(stdout, r, subject, kind); err != nil {
		fmt.Fprintln(stderr, "depmag:", err)
		return exitError
	}
	return exitOK
}

// surface writes §6.2's screen, or with --json §8.4's `surface` document.
func surface(w io.Writer, r *collect.Result, asJSON bool) error {
	if asJSON {
		return report.SurfaceJSON(w, r)
	}
	return report.Surface(w, r)
}
