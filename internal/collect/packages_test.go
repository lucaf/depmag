package collect

import (
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// TestWhoReportRefusesAnOwnerlessRowOnACompleteSubject is A3 through
// WhoReport, so the check is held to being called, not only to being right.
// On onlysurvive under --tests=include, module corp.example/m is complete
// with rows m {m, r} and m/m2 {m}. Erasing the owners of m/m2's variants
// leaves m owned, so OwnershipResult.Assert still holds, and Complete does
// not read owner sets: only checkRows can see the ownerless row.
func TestWhoReportRefusesAnOwnerlessRowOnACompleteSubject(t *testing.T) {
	res := collectTests(t, "onlysurvive", "./app", "include")
	rep, err := res.WhoReport("corp.example/m", model.SubjectModule)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.Complete {
		t.Fatal("fixture drifted: corp.example/m is no longer complete under --tests=include")
	}
	erased := 0
	for _, p := range res.Packages {
		if p.Path == "corp.example/m/m2" {
			delete(res.attribution.Owners, p.ID)
			erased++
		}
	}
	if erased == 0 {
		t.Fatal("fixture drifted: corp.example/m/m2 is not in the graph")
	}
	_, err = res.WhoReport("corp.example/m", model.SubjectModule)
	if err == nil || !strings.Contains(err.Error(), "lists corp.example/m/m2 as ownerless") {
		t.Errorf("WhoReport did not refuse an ownerless row on a complete subject: %v", err)
	}
}
