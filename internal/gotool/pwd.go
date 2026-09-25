package gotool

import (
	"path/filepath"
	"strings"
)

// withPWD sets PWD to dir, as a shell does on cd, so the Go command sees its
// working directory as spelled here. Inherited, PWD names the parent's
// directory; the Go command then finds it does not match and reports paths
// under the symlink-resolved directory instead, while every path this tool
// builds from dir keeps dir's spelling.
func withPWD(env []string, dir string) []string {
	if dir == "" {
		return env
	}
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if !strings.HasPrefix(kv, "PWD=") {
			out = append(out, kv)
		}
	}
	return append(out, "PWD="+dir)
}
