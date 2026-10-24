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

// vendorMode mirrors the Go command rather than guessing.
//
// Workspace vendoring is opted into by the `## workspace` marker that
// `go work vendor` writes as the first line of modules.txt. Without it the Go
// command ignores the directory entirely - verified: the same fixture with the
// marker removed fails to resolve offline - so DepMag must ignore it too, or
// it would impose vendor mode on a build that is not in vendor mode. Outside
// a workspace the marker likewise turns vendor mode off, a vendor directory
// without modules.txt turns it on, and below go 1.14 or with no go version
// declared the directory is not used (DEFECTS.md D16; the Go command's
// behaviour in each is measured in vendormode_test.go).
func TestWorkspaceVendorIsRecognisedByItsMarker(t *testing.T) {
	cases := []struct {
		name       string
		modulesTxt string // "" means no vendor directory at all
		workspace  bool
		goVersion  string // "1.24" when empty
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
		{
			name:       "module mode, vendor directory without modules.txt",
			modulesTxt: noModulesTxt,
			want:       true,
		},
		{
			name:       "workspace, vendor directory without modules.txt",
			modulesTxt: noModulesTxt,
			workspace:  true,
			want:       false,
		},
		{
			name:       "module mode, workspace vendor directory",
			modulesTxt: "## workspace\n# corp.example/auth v1.0.0\n## explicit; go 1.24\ncorp.example/auth\n",
			want:       false,
		},
		{
			name:       "module mode, go 1.13",
			modulesTxt: "# corp.example/auth v1.0.0\ncorp.example/auth\n",
			goVersion:  "1.13",
			want:       false,
		},
		{
			name:       "module mode, no go version declared",
			modulesTxt: "# corp.example/auth v1.0.0\ncorp.example/auth\n",
			goVersion:  noGoVersion,
			want:       false,
		},
		{
			name:       "module mode, go 1.14",
			modulesTxt: "# corp.example/auth v1.0.0\ncorp.example/auth\n",
			goVersion:  "1.14",
			want:       true,
		},
		{
			name:       "workspace, no go version declared",
			modulesTxt: "## workspace\n# corp.example/auth v1.0.0\n## explicit; go 1.24\ncorp.example/auth\n",
			workspace:  true,
			goVersion:  noGoVersion,
			want:       false,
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
				if tc.modulesTxt != noModulesTxt {
					if err := os.WriteFile(filepath.Join(dir, "modules.txt"),
						[]byte(tc.modulesTxt), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			read := false
			got, err := vendorMode(root, tc.workspace, func() (string, error) {
				read = true
				switch tc.goVersion {
				case "":
					return "1.24", nil
				case noGoVersion:
					return "", nil
				}
				return tc.goVersion, nil
			})
			if err != nil || got != tc.want {
				t.Errorf("vendorMode = %v, %v; want %v", got, err, tc.want)
			}
			// The go version is read only where a vendor directory is.
			if read != (tc.modulesTxt != "") {
				t.Errorf("go version read: %v, want %v", read, tc.modulesTxt != "")
			}
		})
	}
}

// Case markers for TestWorkspaceVendorIsRecognisedByItsMarker.
const (
	noModulesTxt = "<a vendor directory without modules.txt>"
	noGoVersion  = "<no go version declared>"
)
