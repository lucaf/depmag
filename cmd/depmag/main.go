// Command depmag analyses the third-party dependency surface of a Go build
// target: which direct dependency owns it, what is shared, and what would
// disappear if the target stopped importing it.
//
// The grammar is §6.1's, subcommands only: "Positional-only forms are not
// mixed with subcommand forms". The bare `depmag TARGET...` form earlier
// builds accepted is gone with this one, and so is the `--json` collection
// dump it printed. Machine-readable output is §8.4's documents.
//
// See spec/depmag_spec.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/lucaf/depmag/internal/buildctx"
	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
	"github.com/lucaf/depmag/internal/ownership"
	"github.com/lucaf/depmag/internal/report"
)

// Exit codes are part of the public contract (§6.1). depmag issues no
// verdicts, so it has no failure code: 2 means it could not analyse, or could
// not write its result in full.
const (
	exitOK    = 0
	exitError = 2
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, errorStream{os.Stderr})) }

// errorStream is standard error. A write to it that fails changes no exit code
// (§6.1), with a broken pipe or any other error, but Go ends a program by
// SIGPIPE when a write to standard error gives EPIPE. So SIGPIPE is ignored
// from the first write to it on.
//
// Not earlier: a broken pipe on standard output must still end the run by
// SIGPIPE, and a Go command started after it would inherit the ignored signal.
// run writes to standard error only when neither can follow (ADR-0015).
type errorStream struct{ f *os.File }

func (e errorStream) Write(p []byte) (int, error) {
	signal.Ignore(syscall.SIGPIPE)
	return e.f.Write(p)
}

// commands is §6.1's grammar as data, so the dispatcher cannot answer a
// command the grammar does not declare, and cannot refuse one it does.
//
// All three are answered, and each takes a TARGET of one or more patterns
// (§2.1, §4.3.1, ADR-0003). `surface` has no other parameter, so every
// argument is one of its patterns. `impact` and `who` also take a subject, and
// §6.1 assigns the roles by position: "the last is the subject and all
// preceding arguments are patterns of `TARGET`". Nothing here reads a role off
// an argument's spelling. who's --packages and --all-paths are both answered,
// alone or together - see who().
var commands = map[string]struct {
	args []string // positional parameter names, §6.1's spelling
	// subject is true where the last positional argument, args[1], is the
	// subject and every argument before it a pattern of TARGET, args[0]. Where
	// it is false TARGET is the only parameter.
	subject bool
	short   string
}{
	"surface": {[]string{"TARGET"}, false, "rank direct roots by marginal package surface"},
	"impact":  {[]string{"TARGET", "DIRECT_ROOT"}, true, "marginal effect of dropping one direct root"},
	"who":     {[]string{"TARGET", "MODULE_OR_PACKAGE"}, true, "trace an indirect subject back to its direct roots"},
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: depmag <command> [flags] ARGS")
	fmt.Fprintln(w, "\ncommands:")
	for _, name := range []string{"surface", "impact", "who"} {
		c := commands[name]
		fmt.Fprintf(w, "  depmag %-7s %-26s %s\n", name, strings.Join(c.args, " "), c.short)
	}
	fmt.Fprintln(w, "\nTARGET is one or more patterns. Flags follow the command. Run `depmag <command> -h` for them.")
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
		// kind (§6.4); --packages adds owner detail and --all-paths every path
		// per owner, not only one shortest (§6.4, ADR-0008). Neither selects a
		// kind.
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
	fs.BoolVar(&asJSON, "json", false, "machine-readable output: one document, on exit 0 only")
	fs.BoolVar(&allowDownload, "allow-download", false,
		"permit module and toolchain downloads; the default path performs no network access")
	if name == "who" {
		fs.BoolVar(&asModule, "module", false, "resolve the subject as a module path")
		fs.BoolVar(&asPackage, "package", false, "resolve the subject as a package path")
		fs.BoolVar(&perPackage, "packages", false, "per-package owner detail for the subject")
		fs.BoolVar(&allPaths, "all-paths", false, "every path per owner, not only one shortest")
	}
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: depmag %s [flags] %s\n\n", name, strings.Join(spec.args, " "))
		if spec.subject {
			fmt.Fprintf(stderr, "TARGET is one or more patterns, and the last argument is %s.\n\n", spec.args[1])
		} else {
			fmt.Fprint(stderr, "TARGET is one or more patterns.\n\n")
		}
		fmt.Fprintln(stderr, "flags:")
		fs.PrintDefaults()
		// §4.6. The flag's own line stays as §6.1 lists it.
		fmt.Fprint(stderr, "\nA relative --config path starts at the analysis root, not at the directory you\n"+
			"run in. The analysis root is the directory that holds the go.work in use or,\n"+
			"where none is in use, the main module's go.mod.\n")
	}
	if err := fs.Parse(args[1:]); err != nil {
		return exitError
	}

	// Go's flag package stops at the first non-flag argument, so a flag typed
	// after the positional arguments silently becomes one of them: a pattern,
	// or for `impact` and `who` possibly the subject. Named for what it is.
	for _, a := range fs.Args() {
		if strings.HasPrefix(a, "-") {
			fmt.Fprintf(stderr, "depmag: %q looks like a flag but follows the arguments; "+
				"flags must precede %s\n", a, strings.Join(spec.args, " "))
			return exitError
		}
	}
	// §6.1: "at least two positional arguments are required" for `impact` and
	// `who`. With fewer there is no subject and no pattern to be told apart,
	// so nothing is collected and no default stands in for either.
	switch {
	case !spec.subject && fs.NArg() == 0:
		fmt.Fprintf(stderr, "depmag: %s takes one or more target patterns, %s; got none\n",
			name, strings.Join(spec.args, " "))
		fs.Usage()
		return exitError
	case spec.subject && fs.NArg() < 2:
		fmt.Fprintf(stderr, "depmag: %s takes one or more target patterns and then %s, "+
			"at least 2 arguments, %s; got %d\n",
			name, spec.args[1], strings.Join(spec.args, " "), fs.NArg())
		fs.Usage()
		return exitError
	}

	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "depmag:", err)
		return exitError
	}

	// A TARGET is one or more patterns, each resolving to many packages
	// (§2.1, §4.3.1, ADR-0003). `surface` passes every argument as a pattern.
	// `impact` and `who` pass every argument but the last, which is the
	// subject (§6.1) and never reaches Collect, so §2.1's refusal of a
	// reserved or unanchored spelling applies to the patterns and not to it.
	patterns, subject := fs.Args(), ""
	if spec.subject {
		n := len(patterns)
		patterns, subject = patterns[:n-1:n-1], patterns[n-1]
	}
	res, err := collect.Collect(collect.Options{
		Dir: dir, Patterns: patterns, Flags: f,
		Config: configPath, AllowDownload: allowDownload,
	})
	if err != nil {
		fmt.Fprintln(stderr, "depmag:", err)
		if errors.Is(err, collect.ErrNoMatch) {
			fmt.Fprintln(stderr,
				"\nanalysis is scoped to the target you name; it does not fall back to the repository")
		}
		// The error names the file by its §4.6 locator. This line names, by
		// the file name as typed and with no directory, the other file that
		// the same argument reads as from here.
		var missing *ownership.MissingError
		if errors.As(err, &missing) && missing.InWorkingDir {
			fmt.Fprintf(stderr, "hint: the argument does name a file, %s, from the directory you ran in, "+
				"but a relative --config starts at the analysis root; to select that file, "+
				"give --config its absolute path\n", missing.Typed)
		}
		return exitError
	}

	switch name {
	case "surface":
		if err := surface(stdout, programProducer(), res, asJSON); err != nil {
			fmt.Fprintln(stderr, "depmag:", err)
			return exitError
		}
	case "impact":
		if err := impact(stdout, programProducer(), res, subject, asJSON); err != nil {
			fmt.Fprintln(stderr, "depmag:", err)
			return exitError
		}
	case "who":
		if code := who(stdout, stderr, programProducer(), res, subject, asJSON, asModule, asPackage, perPackage, allPaths); code != exitOK {
			return code
		}
	default:
		// Unreachable while `commands` and this switch agree, and that is the
		// point of writing it out: `who` used to be answered from the default
		// branch, so a fourth entry added to the grammar would have printed
		// the `who` diagnostic for it instead of being noticed.
		fmt.Fprintf(stderr, "depmag: internal error (not a user error): %q is declared in the "+
			"§6.1 grammar but this build dispatches no implementation for it\n", name)
		return exitError
	}
	// Only here is it known that the run exits 0, the one kind of run §2.2.1
	// lets write the warning. Its delivery is best-effort: an error of this
	// write is not read, and the result stands.
	if w := goflagsWarning(res.UnappliedGoflags()); w != "" {
		fmt.Fprintln(stderr, w)
	}
	return exitOK
}

// who answers §6.4 for one subject, through report.Who, or with --json §8.4's
// `who` document.
//
// --packages adds the per-package owner detail to an external subject's
// screen (§6.4, ADR-0007). It selects no subject kind, so an ambiguous subject
// stays ambiguous, and it changes no other answer. With --json it changes
// nothing: the document is the same, and a package's owners are read through
// §8.4's distinct_packages join.
//
// --all-paths lists every path per owner, not only one shortest, on the
// screen and in the document (§6.4, ADR-0008). It too selects no subject kind
// and changes no other answer, and it composes with --packages. The paths are
// enumerated in full before anything is written.
//
// --module and --package together name no kind at all, and are refused.
//
// The target on this screen is Result.Target, with the relative paths of
// Result.TargetLocations beside its labels: §9.4 requires it normalized at
// the collection boundary, where every filesystem pattern is re-based to the
// analysis root, and one outside the root is labelled (D1, ADR-0011). A
// printed command renders the typed argument against the working directory
// (Result.CommandTarget, D30); nothing else on this screen reads it.
func who(stdout, stderr io.Writer, p report.Producer, r *collect.Result, subject string,
	asJSON, asModule, asPackage, perPackage, allPaths bool) int {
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
	opt := report.WhoOptions{Packages: perPackage, AllPaths: allPaths}
	render := report.WhoWith
	if asJSON {
		render = report.WhoJSONWith
	}
	if err := render(stdout, p, r, subject, kind, opt); err != nil {
		fmt.Fprintln(stderr, "depmag:", err)
		return exitError
	}
	return exitOK
}

// surface writes §6.2's screen, or with --json §8.4's `surface` document.
func surface(w io.Writer, p report.Producer, r *collect.Result, asJSON bool) error {
	if asJSON {
		return report.SurfaceJSON(w, p, r)
	}
	return report.Surface(w, p, r)
}

// impact writes §6.3's screen, or with --json §8.4's `impact` document. Either
// way a subject that is not a direct root is an error, exit 2, and with --json
// no document (§8.4).
func impact(w io.Writer, p report.Producer, r *collect.Result, subject string, asJSON bool) error {
	if asJSON {
		return report.ImpactJSON(w, p, r, subject)
	}
	return report.Impact(w, p, r, subject)
}
