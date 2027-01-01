# Screens with `local` origins, from before ADR-0016

`TestScreensWithLocalOriginsAreTheBase` (`cmd/depmag/origins_test.go`) runs each
invocation below through `run()` and requires the screen in the file named. In
each, every path that no direct root controls comes from a `local` module, or
there is none, so ADR-0016 leaves the screen as it was: these are the check that
its new words do not reach it.

| File | In `internal/collect/testdata` | Arguments |
|---|---|---|
| `ownerless.surface.stdout` | `ownerless/app` | `surface ./cmd/app` |
| `localboundary.surface.stdout` | `localboundary/app` | `surface ./cmd/app` |
| `localboundary.impact.stdout` | `localboundary/app` | `impact ./cmd/app corp.example/e` |
| `onlyownerless.impact.stdout` | `onlyownerless/app` | `impact --tests=include ./lib2 corp.example/e` |

Each also carries `--goos=linux --goarch=amd64 --cgo=0`, directly after the
command, so the context lines do not follow the host.

The expected bytes were not produced by a build that has ADR-0016's change. They
were printed on 2026-12-26 by a binary built from
`a8417baedef1d3edb6a7b44a31e8a52dcb8fde50`, the commit that accepted the ADR and
changed no code, with go1.27.1 on darwin/arm64, run under `GOTOOLCHAIN=local`,
`GOENV=off` and `GOPROXY=off`, with `GOFLAGS` unset and `GOWORK` empty.

Three things differ from what that binary printed. The line that names the build,
`  produced by DepMag ...`, is taken out, and the test inserts its own. The Go
version is `{{GOVERSION}}`, and the test puts back `go env GOVERSION`. The count of
standard-library packages, which follows the platform and the toolchain, is
`{{STDLIB}}`, and the test writes that in place of the count in the screen it
compares, so the count is not checked. Two of the four screens hold that line.

Do not edit an expected file to agree with a newer build: a difference is either an
unintended change or a decision that the file no longer describes, which the
commit that makes it records here.

## The tool tags and GOFIPS140 (2027-01-01, ADR-0018)

ADR-0018 adds two lines to every screen's build context, `tool tags:` and
`GOFIPS140:`, which here follow its first line, since no invocation gives a tag. The
four files predate them and are kept as they are: none was edited or re-captured for
it. So a fourth thing differs from what that binary printed: the test inserts the
two lines into each expected screen (`insertToolTags`,
`cmd/depmag/tooltags_test.go`). The values are not stated here, since they follow
the toolchain. The test asks the Go command for them, with `GOOS=linux`,
`GOARCH=amd64` and `GOTOOLCHAIN=local` in its environment: `go list -pgo=off -deps
-f '{{context.ToolTags}}' unsafe`, each tag once and in ascending byte order, and
`go env GOFIPS140`. Neither comes from the program under test.

A file that already has either line, or a `tags:` line, or no build context, fails
the insertion.
