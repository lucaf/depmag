package collect

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// canary is a module proxy that answers nothing and counts what it was asked.
//
// Reading `go env GOPROXY` proves the offline contract was propagated. It does
// not prove no request is made: a value can be set and ignored, or a code path
// can reach the network by another route. Only something on the far end can
// show that.
func canary(t *testing.T) (url string, hits func() int64) {
	t.Helper()
	// A restricted sandbox may refuse a loopback listener. httptest.NewServer
	// panics there, which would report a portability limit as a product
	// failure; skipping says what actually happened.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Skipf("cannot open a loopback listener here, so the canary cannot run: %v", err)
	}
	var n int64
	srv := &httptest.Server{
		Listener: ln,
		Config: &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			atomic.AddInt64(&n, 1)
			http.NotFound(w, r)
		})},
	}
	srv.Start()
	t.Cleanup(srv.Close)
	return srv.URL, func() int64 { return atomic.LoadInt64(&n) }
}

// The control and the subject differ in exactly one thing: whether the offline
// contract is applied. Same tool, same fixture, and the same server, counted
// across both runs - two servers would leave "the canary works" as a second
// variable. Without the control the subject would prove only that the fixture
// cannot resolve.
func TestOfflineContractPreventsRequests(t *testing.T) {
	// Both runs are in the default readonly mode, on a copy of missingdep with
	// a go.sum: under readonly the Go command refuses a module missing from
	// go.sum without fetching it, so without one the control could not reach
	// the canary. An inherited -mod=mod, which got past that before, is
	// refused (DEFECTS.md D48). The module does not exist, so its checksums
	// are well-formed placeholders: the fetch fails at the canary before
	// anything could be verified against them.
	dir := copyFixture(t, "missingdep")
	writeFiles(t, dir, map[string]string{"go.sum": "" +
		"example.com/absent/pkg v1.4.2 h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n" +
		"example.com/absent/pkg v1.4.2/go.mod h1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=\n"})
	proxy, hits := canary(t)

	// A module cache of the test's own, which starts empty, so neither run
	// can be served from a cache: not the subject from anything the control
	// or another run left, and not either from the user's.
	cache := t.TempDir()
	t.Setenv("GOMODCACHE", cache)
	t.Setenv("GOPROXY", proxy)
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GONOSUMDB", "*")
	// An ambient GOPRIVATE or GONOPROXY would route the fetch around the
	// canary on someone else's machine, and the control would silently stop
	// controlling anything.
	t.Setenv("GOPRIVATE", "")
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GOTOOLCHAIN", "local")
	t.Setenv("GOFLAGS", "")
	t.Setenv("GOWORK", "")
	files := moduleFiles(t, dir, "go.mod", "go.sum")

	// Control: with downloads permitted, the fetch must reach the canary.
	before := hits()
	res, err := Collect(Options{Dir: dir, Patterns: []string{"."}, AllowDownload: true})
	if err == nil {
		t.Fatal("the module does not exist; resolution must fail")
	}
	if res != nil || !strings.Contains(err.Error(), "example.com/absent/pkg") {
		t.Fatalf("control: want resolution of example.com/absent/pkg to fail at the proxy, got %v", err)
	}
	reached := hits() - before
	if reached == 0 {
		t.Fatalf("the canary was never asked with downloads permitted: "+
			"this control proves nothing about the subject (%v)", err)
	}
	t.Logf("control: %d request(s) reached the canary; %v", reached, err)
	unchanged(t, "control", files, moduleFiles(t, dir, "go.mod", "go.sum"))

	// Nothing the control did may serve the subject.
	const cached = "cache/download/example.com/absent/pkg/@v/v1.4.2."
	if left := moduleFiles(t, cache, cached+"mod", cached+"zip"); left[cached+"mod"] != absentFile ||
		left[cached+"zip"] != absentFile {
		t.Fatal("the control left example.com/absent/pkg in the module cache; the subject could be served from it")
	}

	// Subject: the same run under the offline contract must ask nothing.
	before = hits()
	_, err = Collect(Options{Dir: dir, Patterns: []string{"."}})
	if err == nil {
		t.Fatal("expected the analysis to fail")
	}
	if got := hits() - before; got != 0 {
		t.Errorf("the default path made %d request(s) to the module proxy "+
			"(the control made %d, so the canary is reachable)", got, reached)
	}
	if !strings.Contains(err.Error(), "no network access") {
		t.Errorf("the diagnostic must say why it stopped: %v", err)
	}
	unchanged(t, "subject", files, moduleFiles(t, dir, "go.mod", "go.sum"))
}

// §11 "`go.mod` requiring a newer toolchain": no toolchain download under
// GOTOOLCHAIN=local (§9.2). newtoolchain's go.mod requires go 1.99, which no
// toolchain in the check matrix is. The ambient environment asks for
// GOTOOLCHAIN=auto, as a user's may, with GOPROXY=off and GONOPROXY=none:
// a non-empty GONOPROXY takes GOPRIVATE's place, from the environment or a
// go env file, and "none" routes no path direct around the proxy. A toolchain
// is fetched as a module, so neither run can reach a network whatever it
// attempts.
//
// Control: with downloads permitted the inherited GOTOOLCHAIN=auto stands,
// and the Go command sets out to download go1.99, which is what the contract
// must prevent. Subject: on the default path Collect refuses with the local
// toolchain's own refusal, naming the required version and GOTOOLCHAIN=local,
// with no download begun, and says why it stopped.
func TestANewerToolchainIsRefusedNotDownloaded(t *testing.T) {
	dir := fixture(t, "newtoolchain")
	t.Setenv("GOTOOLCHAIN", "auto")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GOFLAGS", "")

	res, err := Collect(Options{Dir: dir, Patterns: []string{"./..."}, AllowDownload: true})
	if err == nil {
		t.Fatalf("collection succeeded with %d modules; go 1.99 cannot be satisfied", len(res.Modules))
	}
	if !strings.Contains(err.Error(), "downloading go1.99") {
		t.Fatalf("control: with downloads permitted and GOTOOLCHAIN=auto, want a toolchain download begun; got %v", err)
	}

	res, err = Collect(Options{Dir: dir, Patterns: []string{"./..."}})
	wantNoResult(t, res, err)
	msg := err.Error()
	if !strings.Contains(msg, "go.mod requires go >= 1.99 (running go ") || !strings.Contains(msg, "; GOTOOLCHAIN=local)") {
		t.Errorf("error = %q, want the local toolchain's refusal of go 1.99 under GOTOOLCHAIN=local", msg)
	}
	if strings.Contains(msg, "downloading") || strings.Contains(msg, "toolchain not available") {
		t.Errorf("error = %q, want no toolchain download begun", msg)
	}
	if !strings.Contains(msg, "no network access") {
		t.Errorf("error = %q, want the diagnostic to say why it stopped", msg)
	}
}
