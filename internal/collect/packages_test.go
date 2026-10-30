package collect

import (
	"strings"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// TestWhoReportLeavesA3ToTheDetailScreen: A3 is evaluated for the terminal
// `who --packages` screen only (report.WhoPackages), so WhoReport - which
// plain `who`, `--json` with or without --packages and Who read - answers an
// inconsistent attribution, and CheckRows refuses the same report.
// On onlysurvive under --tests=include, module corp.example/m is complete
// with rows m {m, r} and m/m2 {m}. Erasing the owners of m/m2's variants
// leaves m owned, so OwnershipResult.Assert still holds, and Complete does
// not read owner sets: only CheckRows can see the ownerless row.
func TestWhoReportLeavesA3ToTheDetailScreen(t *testing.T) {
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
	rep, err = res.WhoReport("corp.example/m", model.SubjectModule)
	if err != nil {
		t.Fatalf("WhoReport evaluated A3, or failed otherwise: %v", err)
	}
	if _, err := res.Who("corp.example/m", model.SubjectModule); err != nil {
		t.Errorf("Who, which impact's hint reads, failed: %v", err)
	}
	if err := rep.CheckRows(); err == nil || !strings.Contains(err.Error(), "lists corp.example/m/m2 as ownerless") {
		t.Errorf("CheckRows did not refuse an ownerless row on a complete subject: %v", err)
	}
}

// TestProjectWhoOrdersRowsAndOwnersByteByByte: §6.4's rows are "in
// ascending order of package path and the owners within a row in ascending
// order of root path, both compared byte by byte". No fixture path has a
// capital or a hyphen, so the order is held on constructed paths that
// separate it from case-folded order (x/B sorts first) and from a
// segment-wise comparison (x/a-b before x/a/b, '-' being 0x2d and '/' 0x2f).
func TestProjectWhoOrdersRowsAndOwnersByteByByte(t *testing.T) {
	o := model.OwnershipResult{
		DistinctPackages: []model.PackageID{"x/a/b", "x/a-b", "x/B"},
		Owners:           []model.OwnerResult{{Root: "Z"}, {Root: "a"}},
	}
	owners := map[model.PackageID][]model.ModuleID{
		"x/a/b": {"a", "Z"}, "x/a-b": {"a"}, "x/B": {"Z"},
	}
	_, _, rows := projectWho(o, map[model.PackageID]string{}, owners, nil)
	var got []string
	for _, r := range rows {
		got = append(got, string(r.Package)+":"+joinModules(r.Owners))
	}
	want := []string{"x/B:Z", "x/a-b:a", "x/a/b:Z a"}
	if strings.Join(got, " | ") != strings.Join(want, " | ") {
		t.Errorf("rows %q, want %q", got, want)
	}
}

func joinModules(ms []model.ModuleID) string {
	s := make([]string, len(ms))
	for i, m := range ms {
		s[i] = string(m)
	}
	return strings.Join(s, " ")
}
