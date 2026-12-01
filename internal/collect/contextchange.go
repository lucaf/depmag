package collect

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/lucaf/depmag/internal/buildctx"
)

// contextChanged is runtimeSurface's refusal when the context resolved for
// the load without tests differs from the one resolved for the load with
// them. Each load resolves the context afresh, from files of the module or
// workspace (go.mod, go.work, an -overlay, a -modfile) and from the Go
// environment file, and no field other than the test mode, which is blanked
// before the comparison, depends on the mode; so an input changed while the
// two are resolved reaches it, and it is not a programming error (DEFECTS.md
// D67). The refusal stands: one result cannot carry two contexts.
func contextChanged(withTests, without buildctx.Context) error {
	return fmt.Errorf("the build context was resolved twice, for the load with tests "+
		"and for the load without them that --tests=only also takes, and the two differ: %s. "+
		"That happens when an input it is resolved from, such as go.mod, go.work, an -overlay, "+
		"a -modfile or the Go environment file, changes while DepMag runs; one result cannot "+
		"carry two contexts, so there is no result", contextDifferences(withTests, without))
}

// contextDifferences names each field of buildctx.Context whose values in
// the two contexts are not reflect.DeepEqual, the equality runtimeSurface
// refuses on, so that where the two contexts are not equal it names at least
// one field. A field is named as the document names it in effective_context
// (§8.4), by its `doc` tag, which the report package's tests hold to the
// document's keys. Each value is written so that values the equality tells
// apart read apart: a nil list as unset and an empty one as [], and a
// -modfile or an -overlay by its relative path and digest, never by a
// pointer's address.
func contextDifferences(withTests, without buildctx.Context) string {
	a, b := reflect.ValueOf(withTests), reflect.ValueOf(without)
	var out []string
	for i := range a.NumField() {
		if reflect.DeepEqual(a.Field(i).Interface(), b.Field(i).Interface()) {
			continue
		}
		out = append(out, fmt.Sprintf("%s is %s with tests and %s without",
			a.Type().Field(i).Tag.Get("doc"), contextValue(a.Field(i)), contextValue(b.Field(i))))
	}
	return strings.Join(out, ", ")
}

// contextValue writes one field of a buildctx.Context.
func contextValue(v reflect.Value) string {
	switch x := v.Interface().(type) {
	case *buildctx.FileRef:
		if x == nil {
			return "none"
		}
		path := "no path recorded"
		if x.RelPath != "" {
			path = fmt.Sprintf("%q", x.RelPath)
		}
		return fmt.Sprintf("{path %s, digest %s}", path, x.Digest)
	case []string:
		if x == nil {
			return "unset"
		}
		return fmt.Sprintf("%q", x)
	}
	switch v.Kind() {
	case reflect.String:
		return fmt.Sprintf("%q", v.String())
	}
	return fmt.Sprintf("%v", v.Interface())
}
