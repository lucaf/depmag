package collect

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lucaf/depmag/internal/model"
)

// A workspace can be vendored, and DepMag refused to see it.
//
// vendorPresent reported false whenever GOWORK was set, so a vendored
// workspace was analysed with -mod=readonly. The Go command then tried to
// resolve modules it already had on disk and failed offline with
//
//	corp.example/auth@v1.0.0: module lookup disabled by GOPROXY=off
//
// which DepMag turns into advice to re-run with --allow-download - for a
// repository that vendored everything precisely so it would not need the
// network. A wrong build context does not merely lose an analysis; it sends
// the reader after a network that was never the problem.
//
// Verified against the Go command before being fixed here: with no flags
// `go list` resolves this shape offline, and with -mod=readonly it does not.
func TestAVendoredWorkspaceIsAnalysedFromItsVendorDirectory(t *testing.T) {
	res := collectFixture(t, "wsvendor", Options{Patterns: []string{"./app/cmd/app"}})

	if !res.Context.InWorkspace() {
		t.Fatal("go.work present but workspace not recorded")
	}
	if res.Context.Mode != "vendor" {
		t.Fatalf("mode = %q, want vendor: the workspace vendors its dependencies",
			res.Context.Mode)
	}

	var auth *model.Module
	for i := range res.Modules {
		if res.Modules[i].Path == "corp.example/auth" {
			auth = &res.Modules[i]
		}
	}
	if auth == nil {
		t.Fatal("the vendored module is not in the graph")
	}
	if auth.Version != "v1.0.0" {
		t.Errorf("version = %q, want v1.0.0", auth.Version)
	}
	// It is an ordinary versioned dependency: being reached through a
	// workspace vendor directory changes where the code came from, not who
	// owns it.
	if auth.DecidedBy != model.ByVersion || auth.Ownership != model.External {
		t.Errorf("decided_by=%q class=%q, want version/external",
			auth.DecidedBy, auth.Ownership)
	}
}

// vendorPresent mirrors the Go command rather than guessing.
//
// Workspace vendoring is opted into by the `## workspace` marker that
// `go work vendor` writes as the first line of modules.txt. Without it the Go
// command ignores the directory entirely - verified: the same fixture with the
// marker removed fails to resolve offline - so DepMag must ignore it too, or
// it would impose vendor mode on a build that is not in vendor mode.
func TestWorkspaceVendorIsRecognisedByItsMarker(t *testing.T) {
	cases := []struct {
		name       string
		modulesTxt string // "" means no vendor directory at all
		workspace  bool
		want       bool
	}{
		{
			name:       "workspace vendored by go work vendor",
			modulesTxt: "## workspace\n# corp.example/auth v1.0.0\n## explicit; go 1.24\ncorp.example/auth\n",
			workspace:  true,
			want:       true,
		},
		{
			name:       "workspace with a module vendor directory, no marker",
			modulesTxt: "# corp.example/auth v1.0.0\n## explicit; go 1.24\ncorp.example/auth\n",
			workspace:  true,
			want:       false,
		},
		{
			name:      "workspace with no vendor directory",
			workspace: true,
			want:      false,
		},
		{
			name:       "module mode, ordinary vendor directory",
			modulesTxt: "# corp.example/auth v1.0.0\n## explicit; go 1.24\ncorp.example/auth\n",
			want:       true,
		},
		{
			name: "module mode, no vendor directory",
			want: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			if tc.modulesTxt != "" {
				dir := filepath.Join(root, "vendor")
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "modules.txt"),
					[]byte(tc.modulesTxt), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			gowork := ""
			if tc.workspace {
				gowork = filepath.Join(root, "go.work")
			}
			if got := vendorPresent(root, gowork); got != tc.want {
				t.Errorf("vendorPresent = %v, want %v", got, tc.want)
			}
		})
	}
}
