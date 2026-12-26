package report

import (
	"bytes"
	"math/rand"
	"slices"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// ADR-0016's F17: which origins a screen lists, and in what order (§4.8).
// The order a list is given in, the order by path alone and the order
// that ignores case each cut the list somewhere else.

func origins(kind model.OriginKind, paths ...string) []model.Origin {
	out := make([]model.Origin, len(paths))
	for i, p := range paths {
		out[i] = model.Origin{Kind: kind, Path: p}
	}
	return out
}

var (
	twoLocals   = origins(model.OriginLocal, "example.com/a", "example.com/z")
	sixMatched  = origins(model.OriginMatched, "bytes", "cmd/go", "errors", "io", "os", "zz/last")
	fiveStd     = origins(model.OriginStandard, "Zfirst", "crypto/tls", "fmt", "net", "testing")
	thirteen    = slices.Concat(twoLocals, sixMatched, fiveStd)
	matchedRows = []string{
		"matched package bytes, which belongs to no module", "matched package cmd/go, which belongs to no module",
		"matched package errors, which belongs to no module", "matched package io, which belongs to no module",
		"matched package os, which belongs to no module", "matched package zz/last, which belongs to no module",
	}
	stdRows = []string{"standard-library package Zfirst", "standard-library package crypto/tls",
		"standard-library package fmt", "standard-library package net"}
)

// shuffled is origins in an order that is not theirs, in which the last
// given of those that are not `local` is not the one the ten leave out,
// and in which two `local` ones or more are out of order too.
func shuffled(o []model.Origin) []model.Origin {
	out := slices.Clone(o)
	r := rand.New(rand.NewSource(16))
	for {
		r.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
		last := ""
		for _, g := range out {
			if g.Kind != model.OriginLocal {
				last = g.Path
			}
		}
		locals := model.LocalOrigins(out)
		if last != "testing" && !slices.Equal(out, o) && (len(locals) < 2 || !slices.IsSorted(locals)) {
			return out
		}
	}
}

// linesUnder is the lines of out from the one after heading to the next empty
// line, without their indentation.
func linesUnder(t *testing.T, out, heading string) []string {
	t.Helper()
	_, rest, ok := strings.Cut(out, heading+"\n")
	if !ok {
		t.Fatalf("no %q in:\n%s", heading, out)
	}
	rest, _, _ = strings.Cut(rest, "\n\n")
	var lines []string
	for _, l := range strings.Split(strings.TrimRight(rest, "\n"), "\n") {
		lines = append(lines, strings.TrimSpace(l))
	}
	return lines
}

func prefixed(p string, lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = p + l
	}
	return out
}

func rowOf(root string, o []model.Origin) model.ImpactResult {
	p := []model.PackageID{model.PackageID(root)}
	return model.ImpactResult{Root: model.ModuleID(root), ReachablePackages: p, RetainedViaLocal: p, RetainedOrigins: o}
}

// originScreens prints o in each of the four lists a screen can hold, and gives
// each list's lines in one form, so that the four can be compared:
// the attribution block's `local` modules gain the words "local module",
// and `who`'s lines lose their "through" or "from".
func originScreens(t *testing.T, o []model.Origin) (screens map[string]string, lists map[string][]string) {
	t.Helper()
	screens, lists = map[string]string{}, map[string][]string{}
	var w bytes.Buffer
	take := func(name string) string {
		screens[name] = w.String()
		w.Reset()
		return screens[name]
	}

	attribution(&w, collect.Reported{OwnerlessPackages: []model.PackageID{"p"}, OwnerlessOrigins: o, AnalysedOwnerlessOrigins: o},
		func(model.ModuleID) string { return "  [go.work]" })
	s := take("attribution")
	lists["attribution"] = slices.Concat(prefixed("local module ", linesUnder(t, s, "Unresolved local boundaries")),
		linesUnder(t, s, "Non-local origins of paths no direct root controls"))
	for i, l := range lists["attribution"] {
		lists["attribution"][i] = strings.TrimSuffix(l, "  [go.work]")
	}

	im := rowOf("corp.example/r", o)
	table(&w, collect.Reported{Impact: []model.ImpactResult{im}})
	lists["table"] = linesUnder(t, take("table"), "reachable\n    corp.example/r")

	retainedSplit(&w, collect.Reported{Impact: []model.ImpactResult{im}}, &im, func(string, int) {})
	lists["split"] = linesUnder(t, take("split"), "Origins of the paths no direct root controls")

	who := model.OwnershipResult{Subject: "corp.example/r", UnownedPathOrigins: o,
		UnresolvedBoundaries: model.LocalOrigins(model.SortedOrigins(o)), Owners: []model.OwnerResult{{Root: "corp.example/r"}}}
	incompleteness(&w, who)
	s = take("who")
	lists["who"] = linesUnder(t, s, "is controlled by no direct root:")
	for i, l := range lists["who"] {
		l = strings.TrimPrefix(l, "through ")
		if strings.Contains(l, "matched package") {
			l = strings.TrimPrefix(l, "from ")
		}
		lists["who"][i] = l
	}
	removalCondition(&w, who, "./...", nil)
	take("condition")
	return screens, lists
}

func TestOriginListsShowTenThatAreNotLocal(t *testing.T) {
	locals := []string{"local module example.com/a", "local module example.com/z"}
	screens, lists := originScreens(t, shuffled(thirteen))
	want := slices.Concat(locals, matchedRows, stdRows, []string{"... and 1 more"})
	for name, got := range lists {
		if !slices.Equal(got, want) {
			t.Errorf("%s lists\n%s\nwant\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	if s := "\nResolve ownership in .depmag.json before relying on root-level rankings.\n" +
		"Paths from the other origins may still have no direct root.\n"; !strings.HasSuffix(screens["attribution"], s) {
		t.Errorf("the attribution block does not close with F7's two sentences:\n%s", screens["attribution"])
	}
	const closing = "Resolve ownership of example.com/a, example.com/z first; paths from the other origins may remain."
	if got := strings.Join(strings.Fields(screens["condition"]), " "); !strings.HasSuffix(got, closing) || strings.Contains(got, "package") {
		t.Errorf("who closes with\n%s\nwant\n%s", got, closing)
	}
	// The document lists them all.
	var doc []model.Origin
	for _, d := range originDocs(shuffled(thirteen)) {
		doc = append(doc, model.Origin{Kind: d.Kind, Path: d.Path})
	}
	if !slices.Equal(doc, thirteen) {
		t.Errorf("the document lists %v, want %v", doc, thirteen)
	}

	// Ten that are not `local` are all shown, and so are eleven `local` ones.
	_, lists = originScreens(t, shuffled(slices.Concat(twoLocals, sixMatched, fiveStd[:4])))
	for name, got := range lists {
		if want := slices.Concat(locals, matchedRows, stdRows); !slices.Equal(got, want) {
			t.Errorf("%s of twelve lists\n%s", name, strings.Join(got, "\n"))
		}
	}
	var eleven []model.Origin
	var elevenRows []string
	for _, c := range "abcdefghijk" {
		eleven = append(eleven, model.Origin{Kind: model.OriginLocal, Path: "example.com/" + string(c)})
		elevenRows = append(elevenRows, "local module example.com/"+string(c))
	}
	_, lists = originScreens(t, shuffled(append(slices.Clone(eleven), fiveStd[0])))
	for name, got := range lists {
		if want := append(slices.Clone(elevenRows), stdRows[0]); !slices.Equal(got, want) {
			t.Errorf("%s of eleven local modules and one package lists\n%s", name, strings.Join(got, "\n"))
		}
	}

	// Each root's list has its own ten.
	var w bytes.Buffer
	table(&w, collect.Reported{Impact: []model.ImpactResult{
		rowOf("corp.example/a", shuffled(sixMatched)),
		rowOf("corp.example/b", shuffled(append(slices.Clone(fiveStd), model.Origin{Kind: model.OriginStandard, Path: "time"}))),
	}})
	got := linesUnder(t, w.String(), "reachable")
	six := append(slices.Clone(stdRows), "standard-library package testing", "standard-library package time")
	if want := slices.Concat([]string{"corp.example/a"}, matchedRows, []string{"corp.example/b"}, six); !slices.Equal(got, want) {
		t.Errorf("two roots of six origins list\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
