package collect

import (
	"testing"

	"github.com/lucaf/depmag/internal/gotool"
)

// The regression fixture for the replace bug, at the line where it lived.
//
// `go list` reports Replace as a full Module, and a module-to-module
// replacement resolves to the module cache, so it carries a Dir like
//
//	/Users/…/go/pkg/mod/go.yaml.in/yaml/v3@v3.0.5
//
// Verified against a real replacement rather than assumed. That directory is
// outside any analysis root, so canonicalisation marked it External, and
// classification then read "has a directory" as replace-local: an ordinary
// versioned dependency left the external surface without a word. Under-
// reporting the third-party surface is the defect this project exists to
// prevent, so it gets a test at the boundary where the fact is decided.
//
// The reproduction itself cannot be a fixture: it needs a populated module
// cache, and the default path performs no network access. This asserts the
// canonicalisation on the record `go list` produces instead.
func TestAModuleReplacementKeepsItsVersionAndDropsTheCacheDirectory(t *testing.T) {
	const root = "/repo"

	cases := []struct {
		name       string
		raw        *gotool.RawModule
		wantVer    string
		wantRelDir string
		wantExt    bool
	}{
		{
			name: "module replacement resolved in the module cache",
			raw: &gotool.RawModule{
				Path: "go.yaml.in/yaml/v3", Version: "v3.0.4",
				Replace: &gotool.RawModule{
					Path:    "go.yaml.in/yaml/v3",
					Version: "v3.0.5",
					Dir:     "/home/u/go/pkg/mod/go.yaml.in/yaml/v3@v3.0.5",
				},
			},
			wantVer: "v3.0.5",
		},
		{
			name: "directory replacement inside the repository",
			raw: &gotool.RawModule{
				Path: "example.com/x", Version: "v1.0.0",
				Replace: &gotool.RawModule{Path: "./third_party/x", Dir: root + "/third_party/x"},
			},
			wantRelDir: "third_party/x",
		},
		{
			name: "directory replacement outside the repository",
			raw: &gotool.RawModule{
				Path: "example.com/x", Version: "v1.0.0",
				Replace: &gotool.RawModule{Path: "../x", Dir: "/elsewhere/x"},
			},
			wantExt: true,
		},
		// A name that begins with `..` is not a step out of the root
		// (DEFECTS.md D24).
		{
			name: "directory replacement inside the analysis root whose name begins with ..",
			raw: &gotool.RawModule{
				Path: "example.com/x", Version: "v1.0.0",
				Replace: &gotool.RawModule{Path: "./..cache/x", Dir: root + "/..cache/x"},
			},
			wantRelDir: "..cache/x",
		},
		{
			name: "directory replacement by the parent of the analysis root",
			raw: &gotool.RawModule{
				Path: "example.com/x", Version: "v1.0.0",
				Replace: &gotool.RawModule{Path: "..", Dir: "/"},
			},
			wantExt: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := canonicalModule(tc.raw, root)
			if got.Replace == nil {
				t.Fatal("the replacement was dropped")
			}
			r := got.Replace

			if r.Version != tc.wantVer {
				t.Errorf("Version = %q, want %q", r.Version, tc.wantVer)
			}
			if r.RelDir != tc.wantRelDir {
				t.Errorf("RelDir = %q, want %q", r.RelDir, tc.wantRelDir)
			}
			if r.External != tc.wantExt {
				t.Errorf("External = %v, want %v", r.External, tc.wantExt)
			}

			// A versioned replacement is not a local one, whatever directory it
			// happened to resolve to.
			if wantLocal := tc.wantVer == ""; r.IsLocal() != wantLocal {
				t.Errorf("IsLocal() = %v, want %v", r.IsLocal(), wantLocal)
			}
		})
	}
}

// No cache path may survive canonicalisation, in either direction: it names
// this machine and nothing else (§9.4).
func TestACacheDirectoryNeverReachesTheRecord(t *testing.T) {
	const cache = "/home/u/go/pkg/mod/go.yaml.in/yaml/v3@v3.0.5"

	got := canonicalModule(&gotool.RawModule{
		Path: "go.yaml.in/yaml/v3", Version: "v3.0.4",
		Replace: &gotool.RawModule{Path: "go.yaml.in/yaml/v3", Version: "v3.0.5", Dir: cache},
	}, "/repo")

	if got.Replace.RelDir != "" || got.Replace.External {
		t.Errorf("the cache directory left a trace: %+v", got.Replace)
	}
}
