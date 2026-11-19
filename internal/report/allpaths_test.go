package report

import (
	"bytes"
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/collect"
	"github.com/lucaf/depmag/internal/model"
)

// TestWhoAllPathsKeepsA3OnThePackagesScreenOnly is ADR-0007's A3 placement
// with --all-paths beside it: the terminal `--packages --all-paths` screen
// refuses rows WhoReport would never build, one ownerless on a complete
// subject, and writes nothing, while the --all-paths screen without
// --packages prints from the same report. The document never calls
// CheckRows. The report is a real --all-paths result (onlysurvive under --tests=include,
// corp.example/m, complete) with one row's owners erased on the way, as in
// TestWhoPackagesRefusesInconsistentRowsBeforePrinting.
func TestWhoAllPathsKeepsA3OnThePackagesScreenOnly(t *testing.T) {
	res := collectMode(t, "onlysurvive", []string{"./app"}, "include")
	t.Cleanup(func() { whoReportAllPathsOf = (*collect.Result).WhoReportAllPaths })
	whoReportAllPathsOf = func(r *collect.Result, subject, kind string) (collect.WhoReport, error) {
		rep, err := r.WhoReportAllPaths(subject, kind)
		if err != nil || !rep.Complete || rep.Paths == nil {
			t.Fatalf("fixture drifted: corp.example/m is not answered as complete with paths: %v", err)
		}
		erased := false
		for i := range rep.Rows {
			if rep.Rows[i].Package == "corp.example/m/m2" {
				rep.Rows[i].Owners, erased = nil, true
			}
		}
		if !erased {
			t.Fatal("fixture drifted: corp.example/m/m2 has no row")
		}
		return rep, nil
	}

	var b bytes.Buffer
	err := WhoWith(&b, renderProducer, res, "corp.example/m", model.SubjectModule, WhoOptions{Packages: true, AllPaths: true})
	if err == nil || !strings.Contains(err.Error(), "lists corp.example/m/m2 as ownerless") {
		t.Errorf("--packages --all-paths did not refuse an ownerless row on a complete subject: %v", err)
	}
	if b.Len() != 0 {
		t.Errorf("--packages --all-paths wrote a partial screen before refusing:\n%s", b.String())
	}
	b.Reset()
	if err := WhoWith(&b, renderProducer, res, "corp.example/m", model.SubjectModule, WhoOptions{AllPaths: true}); err != nil ||
		!strings.Contains(b.String(), "every path:") {
		t.Errorf("the --all-paths screen without --packages evaluated A3, or printed no paths: %v\n%s", err, b.String())
	}
}
