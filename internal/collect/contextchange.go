package collect

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/lucaf/depmag/internal/buildctx"
)

// contextChanged is runtimeSurface's refusal when the context resolved for
// the load without tests differs from the one resolved for the load with
// them. Each load resolves the context afresh, from files of the module or
// workspace (go.mod, go.work, an -overlay, a -modfile), so a file changed
// between the two loads reaches it; it is not a programming error
// (DEFECTS.md D67). The refusal stands: one result cannot carry two contexts.
func contextChanged(withTests, without buildctx.Context) error {
	return fmt.Errorf("the build context was resolved twice, for the load with tests "+
		"and for the load without them that --tests=only also takes, and the two differ: %s. "+
		"A file it is resolved from, such as go.mod, go.work, an -overlay or a -modfile, "+
		"changed between the two loads, and one result cannot carry two contexts, so there "+
		"is no result", contextDifferences(withTests, without))
}

// contextDifferences names each field in which two build contexts differ, by
// the name the document gives it (§8.4), with its value in each, written as
// JSON: a -modfile or an -overlay by its relative path and digest, never by
// a pointer's address.
func contextDifferences(withTests, without buildctx.Context) string {
	a, b := contextFields(withTests), contextFields(without)
	names := map[string]bool{}
	for k := range a {
		names[k] = true
	}
	for k := range b {
		names[k] = true
	}
	var out []string
	for _, k := range slices.Sorted(maps.Keys(names)) {
		if bytes.Equal(a[k], b[k]) {
			continue
		}
		out = append(out, fmt.Sprintf("%s is %s with tests and %s without", k, valueOrAbsent(a[k]), valueOrAbsent(b[k])))
	}
	return strings.Join(out, ", ")
}

// contextFields is a context's fields as the document writes them.
func contextFields(c buildctx.Context) map[string]json.RawMessage {
	var m map[string]json.RawMessage
	b, err := json.Marshal(c)
	if err == nil {
		err = json.Unmarshal(b, &m)
	}
	if err != nil {
		return map[string]json.RawMessage{"(context)": json.RawMessage(fmt.Sprintf("%q", err.Error()))}
	}
	return m
}

// valueOrAbsent writes a field the document omits as absent.
func valueOrAbsent(v json.RawMessage) string {
	if v == nil {
		return "absent"
	}
	return string(v)
}
