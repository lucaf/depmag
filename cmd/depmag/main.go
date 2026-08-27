// Command depmag analyses the third-party dependency surface of a Go build
// target: which direct dependency owns it, what is shared, and what would
// disappear if the target stopped importing it.
//
// This build collects the target-scoped package graph. Ownership, direct roots
// and impact are later milestones, so the summary deliberately reports only
// what collection can establish.
//
// See spec/depmag_spec.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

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

func run(args []string, stdout, stderr io.Writer) int {
	var (
		f             buildctx.Flags
		asJSON        bool
		allowDownload bool
		configPath    string
	)
	fs := flag.NewFlagSet("depmag", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.StringVar(&f.GOOS, "goos", "", "GOOS for the analysis context")
	fs.StringVar(&f.GOARCH, "goarch", "", "GOARCH for the analysis context")
	fs.StringVar(&f.Tags, "tags", "", "build tags")
	fs.StringVar(&f.CGO, "cgo", "", "CGO_ENABLED (0 or 1)")
	fs.StringVar(&f.Tests, "tests", "", "exclude | include | only")
	fs.StringVar(&configPath, "config", "", "ownership configuration file")
	fs.BoolVar(&asJSON, "json", false, "emit the full structured result")
	fs.BoolVar(&allowDownload, "allow-download", false,
		"permit module and toolchain downloads; the default path performs no network access")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: depmag [flags] TARGET...\n\nflags:\n")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return exitError
	}
	if fs.NArg() == 0 {
		fs.Usage()
		return exitError
	}

	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "depmag:", err)
		return exitError
	}

	res, err := collect.Collect(collect.Options{
		Dir: dir, Patterns: fs.Args(), Flags: f,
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

	if asJSON {
		if err := report.JSON(stdout, res); err != nil {
			fmt.Fprintln(stderr, "depmag:", err)
			return exitError
		}
		return exitOK
	}

	report.Summary(stdout, res)
	return exitOK
}
