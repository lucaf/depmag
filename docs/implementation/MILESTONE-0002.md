# MILESTONE-0002 — Ownership configuration discovery

**This record has left active work.** A file it names that the records
migration removed, in the corpus candidate or in the one that adds this note,
is read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`, which holds it. A
citation that names another commit keeps that commit. The citation check did
not bind this record.

**Date:** 2026-08-27
**Status:** completed

Implements ADR-0001, accepted 2026-08-27.

## Scope

Locate, read and record the ownership configuration, per ADR-0001. This is the
discovery half of step 4 in §13.1; classification itself is MILESTONE-0003.

Splitting them is deliberate. Discovery is a decision about *which file speaks*
and has a conflict table that can be tested exhaustively without any
classification existing. Classification is a decision about *what the file
means*. Building both at once would make a failure ambiguous between them.

### Out of scope

No classification of modules into first-party, external or local. No
first-party closure, no direct roots, no impact.

The configuration is located, read, hashed and recorded as `declared_rules`.
`applied_rules`, `classification.DecidedBy` and `classification.Rule` belong to
MILESTONE-0003, because they are properties of the graph and this milestone
does not consult it.

Validation splits along the same line. This milestone may reject a file that is
not a configuration — invalid JSON, a schema violation, a malformed pattern —
because those are properties of the file. It may not report that a pattern
matched nothing, that two patterns overlap, or that a module was reclassified.

A configuration is *selected* or *loaded* here, never *used*.

## Normative sources

| Section | What it governs |
|---|---|
| ADR-0001 | candidate set, conflict table, read-once, recorded fields |
| §4.6 | configuration format, pattern language, conflict rules |
| §6.1 | exit codes |
| §9 | acquisition; discovery sits inside it, before canonicalization |
| §9.4 | no machine-local path in output |

## Deliverable

```
internal/ownership/config.go     Config, Discover, Load
internal/collect                 discovery wired into acquisition
internal/model                   ConfigRef on the result
```

The summary reports which configuration was **selected**, by locator. `--json`
carries `sources`, `path`, `digest` and `declared_rules`.

**The `--json` half of that sentence describes output no build produces from
§13.1 step 10's commit onward**, for the reason MILESTONE-0001's transcripts
carry above and D1 and D6 carry in `DEFECTS.md`: step 10 refuses `--json` by
name pending step 16. The four fields are unchanged in `model.ConfigRef` and
`internal/report`'s `JSON`; nothing emits them today. The human screens do
report the selection — `internal/report/scope.go`'s `configuration` prints the
locator, the digest and the declared-rule count on both `surface` and
`impact`.

## Acceptance criteria

Each verifiable by a test.

1. Candidates derive from modules owning **matched** packages — the `go list`
   records not marked `DepOnly` — and never from reachable dependencies. A
   dependency carrying `.depmag.json` in the module cache is not a candidate.
2. A workspace target whose owning module carries a configuration selects it;
   a configuration in a non-owning member is not a candidate and causes no
   conflict.
3. Two distinct candidates are a conflict with exit 2, naming both by locator
   — `workspace:.depmag.json`, `module:example.com/app:.depmag.json` — never by
   directory.
4. `--config` resolving to the same real path as the single candidate is
   accepted; resolving elsewhere is a conflict.
5. Two candidates plus a matching `--config` is a conflict anyway.
6. `--config` missing, unreadable or malformed exits 2, with a diagnostic that
   distinguishes the three.
7. A discovered configuration that is unreadable, is a directory, or contains
   invalid JSON, an invalid schema or a malformed pattern exits 2 — never "no
   configuration". Each case is distinguished in the diagnostic.
8. A discovered candidate resolving outside its own candidate root exits 2, and
   is rejected *before* deduplication rather than merged into a legitimate
   candidate it happens to resolve onto.
9. Two candidate roots that are the same directory deduplicate to one
   candidate, both having passed containment first.
10. The file is read once: digest and parse use the same bytes.
11. The result records `sources`, `path`, `digest` and `declared_rules`. A
    configuration outside the analysis root records no `path`, and is
    identified by its `sources` entries and digest — an explicit one has no
    `owner` either.
12. One file reached by several origins records them all. Deduplication
    collapses candidate paths, not provenance: `go.work` with `use .`, and
    `--config` resolving to the discovered candidate, both yield one candidate
    with two `sources` entries.
13. The analysis root is the workspace root when a workspace is active, not the
    module reported by `go env GOMOD`.
14. No machine-local path in any output, success or failure.
15. `make check` green.

Criterion 1 carries the design. A test asserting only "a configuration was
found" would pass while candidates were drawn from the whole reachable set.

Criterion 12 is not hypothetical. The collector derived the analysis root from
`go env GOMOD`, which in a workspace reports whatever module encloses the
working directory. A test asserting only that workspace mode was detected did
not catch it; a test asserting the root itself does.

## Fixtures

The list in ADR-0001 under *Required fixtures*, built under
`internal/ownership/testdata/`. The workspace cases reuse the shape of
`internal/collect/testdata/workspace`.

## Estimate

Roughly 250–400 production lines and a comparable amount of fixture and test
code. The code is small; the conflict table is what takes the time, and it is
the part that must be exhaustive.

## Risks

- Discovery must run after `go list` and before canonicalization strips
  `Module.Dir`. That constrains the collector's internal order and is easy to
  break later without noticing. A test should assert that discovery sees a
  module root, not merely that it produced a result.
- Containment must use `realpath`, not a string prefix. Substring containment
  is exactly what proved bypassable in this repository's own guard.
- Containment runs before deduplication. Reversed, a candidate that escapes its
  root could be silently merged with a legitimate one it resolves onto, and the
  rejection would never fire.
- "Relative to the analysis root" does not exist for every candidate: a
  workspace `use` may name a module outside it. Such a configuration is
  identified by its `sources` entries and digest, with no path at all; an
  explicit one outside the root has no owner either.
- Deduplication collapses paths, not origins. A result recording one origin for
  a file reached two ways would be losing information the rule deliberately
  keeps.
- "Conflict" must not become a synonym for "hard to analyse". Every conflict in
  the table is a case where two humans asserted different things; a case where
  nobody asserted anything is not a conflict.

## Verification

```text
make check:  OK
```

Five packages under test: `buildctx`, `collect`, `gotool`, `ownership`,
`cmd/depmag`.

End to end on the `matchednotreachable` fixture, whose dependency is reachable,
carries a configuration, and is not matched by the target:

```text
depmag ./cmd/app        no configuration selected
depmag . (in dep/)      ownership configuration selected: .depmag.json
                          reached as: module:example.com/dep
                          declares:   1 rule(s), not yet applied
```

The same file, selected in one analysis and not the other, on the matched
versus reachable distinction alone.

## Two defects the tests found

**Ambient path canonicalisation.** Candidate files were resolved with
`EvalSymlinks` while the analysis root was not, so every relative path looked
as though it had escaped the root and no `path` was ever recorded. On macOS
`/var` is a symlink to `/private/var`; a symlinked checkout does the same
anywhere. The root is now canonicalised once, before any comparison.

**A test that could pass vacuously.** Asserting that a reachable-but-unmatched
configuration is *not* selected would also pass against a collector that never
discovers anything. It is paired with a test analysing the dependency directly,
where the same file *is* matched and *is* selected.

**A second one, worse.** The read-once test changed the file between two
independent discoveries and compared the results. That passes identically
against an implementation reading twice *inside* one discovery, which is the
property the test was named for. It demonstrated a tautology.

The property lives at the read itself, so the read is now the seam: a test
substitutes a reader returning different bytes on a second call. Reading once
yields a digest and a parse that agree with the first content; reading twice
cannot. Verified by making `load` read twice — the test reports both the count
and the disagreement.

**Platform-accidental coverage.** The analysis-root canonicalisation was only
exercised because macOS puts `t.TempDir()` under `/var`, a symlink to
`/private/var`. On Linux it is not a symlink, so the regression would have
passed CI unnoticed. A test now constructs the symlinked root explicitly on any
platform, and skips only where symlinks are unavailable.
