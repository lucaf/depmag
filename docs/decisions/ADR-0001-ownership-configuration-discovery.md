# ADR-0001 — Ownership configuration discovery and precedence

**Status:** Accepted
**Date:** 2026-08-27
**Accepted:** 2026-08-27, by explicit human instruction
**Amended:** 2026-09-18 — the matched/reachable distinction defers to §8's
`MatchedPackages`, not `DepOnly` alone; 2026-09-24 — the analysis root (below); 2026-11-26 — the absolute-path rule's scope, and targets outside the analysis root (ADR-0011); 2026-12-18 — the acquisition order, a path in a `...` pattern's label, and a cached module's configuration (ADR-0013); 2026-12-19 — the name of an explicit configuration outside the analysis root that DepMag has not read or cannot read (the owner's decisions on DEFECTS.md D29; the second-last section below); 2026-12-19 — which side of the analysis root an explicit configuration DepMag cannot accept is on (the owner's decisions on DEFECTS.md D70, filed as N5; the last section below).

Resolves **O1** in `PENDING-DECISIONS.md`.

## Decision question

Where does the ownership configuration live, how is it located, and what
happens when more than one candidate exists or `--config` disagrees with what
was found?

## Context

§4.6 defines the configuration format, its pattern language and its conflict
rules. It does not say how a configuration is *located*. `.depmag.json` appears
only in two output examples and `--config` only in the flag list.

The gap blocks workspace and monorepo analysis. Ownership is not trivial in a
single-module repository either — a local `replace` or a privately published
module raises the same question — but the ambiguity about *which file speaks*
is far more frequent where several module roots are in play.

The substantive half of the question is not mechanical. A configuration that
lives in the analysed repository is shared, reviewable and reproducible; one
supplied per invocation is invisible to everyone else and unreproducible. §14.4
records ownership assertions per corpus observation, so the corpus needs the
first kind.

## Minimal counterexample or motivating case

A workspace whose target lives in one member module, while another member
carries its own configuration:

```text
work/
  go.work                    use ./app, ./sibling
  .depmag.json               (A)
  app/
    go.mod
    .depmag.json             (B)
    cmd/app/main.go          <- the target
  sibling/
    go.mod
    .depmag.json             (C)
```

`depmag surface ./app/cmd/app`

Under "workspace root wins", **B is ignored in silence**: the module that owns
the analysed code has stated its ownership and the tool disregards it. Under
"every workspace member is a candidate", **C conflicts** even though `sibling`
contributes nothing to this target.

Neither is acceptable. The first hides an assertion; the second blocks an
analysis over a file that is irrelevant to it.

The distinction that resolves it is between packages **matched** by the target
and packages **reachable** from it. `go list -deps` returns both. On a load
without `-test` the reachable-only kind is exactly the records marked
`DepOnly`; under `-test` it is not, because a test variant can carry `Match`
with `DepOnly` (specification §9). Measured on the workspace fixture:

```text
go list -deps -json ./app/...
  modules owning matched packages: [example.com/ws/app]

go list -deps -json ./cmd/alpha        (single-module fixture)
  matched:  1 record
  DepOnly: 63 records
```

Deriving candidates from reachable packages would make every dependency's
configuration a candidate — including modules in the module cache, which the
user does not control.

## Decision

The candidate set is

```text
C =  .depmag.json at the root of the active workspace, if any
  ∪  .depmag.json at the root of each module owning a package matched by the
     target
```

"Matched" means `MatchedPackages` as specification §8 defines it. Reachable
dependencies are never candidates.

Candidates are canonicalised with `realpath` and deduplicated. Then:

| Situation | Outcome |
|---|---|
| zero candidates, no `--config` | no configuration |
| exactly one candidate, no `--config` | select it |
| more than one distinct candidate | conflict, exit 2 |
| zero candidates, `--config` given and readable | select `--config` |
| one candidate, `--config` resolving to the same real path | accepted |
| one candidate, `--config` resolving elsewhere | conflict, exit 2 |
| more than one candidate, `--config` matching one of them | conflict anyway |
| `--config` missing, unreadable or malformed | exit 2 |
| a discovered configuration that is unreadable | exit 2 |
| a discovered configuration that is a directory | exit 2 |
| a discovered configuration with invalid JSON or schema | exit 2 |
| a discovered configuration with a malformed pattern | exit 2 |
| a discovered candidate resolving outside its own candidate root | exit 2 |
| distinct candidate paths resolving to one real path | deduplicated to one |

A discovered configuration that cannot be read is an error, never "no
configuration". Silently continuing would report a surface computed without an
assertion the project made — the same failure as ignoring a candidate.

No merging and no precedence. There is no rule by which one configuration
overrides another, because a silently overridden ownership assertion is the
failure this ADR exists to prevent.

A configuration is **read once**. The digest and the parse use the same bytes,
so the file cannot change between being hashed and being parsed.

The guarantee has to survive the boundary between discovery and
classification: classification consumes the representation discovery already
produced, and never re-reads the file. Re-reading would reopen exactly the gap
reading once was meant to close.

### Declared is not applied

Discovery establishes which file speaks. It does not make the file mean
anything. The two must not be conflated in the record:

```text
declared_rules      the assertions the selected configuration states
                    (discovery: this ADR)

applied_rules       the assertions that actually classified a module
classification.DecidedBy
classification.Rule (classification: a later decision)
```

Discovery may reject a configuration that is not a configuration — invalid
JSON, a schema violation, a malformed pattern — because those are properties of
the file. It may not report that a pattern matched nothing, that two patterns
overlap, or that a module was reclassified: those are properties of the graph,
which discovery has not consulted.

For the same reason a configuration is *selected* or *loaded*, never *used*.

### The analysis root

Every recorded path is relative to the **analysis root**: the directory of
`go.work` when a workspace is active, otherwise the main module's root.

It cannot be derived from `go env GOMOD`. In a workspace GOMOD reports the
module enclosing the working directory, which may be a module with nothing to
do with the analysis — measured on this repository's own fixtures, running in
`testdata/workspace` reports DepMag's own `go.mod`. A root taken from there
would compute every relative path against the wrong directory, silently.

### Portable locators

"Relative to the analysis root" is not defined for every candidate. A workspace
`use` directive may name a module outside the `go.work` directory, verified:

```text
go.work at work/            use ./app, ../outside/lib
example.com/app             inside the analysis root   (app)
example.com/outsidelib      OUTSIDE it                 (../outside/lib)
```

Both are legitimate candidates, and only one has a meaningful relative path. A
configuration is therefore identified by what it *is*, not only by where it
sits:

```text
sources        every origin the selected file was reached by, ordered
                 { kind: workspace | module | explicit, owner?: module path }
path           relative to the analysis root, only when the file is inside it
digest         full sha256 of the bytes read
```

**One file, possibly several origins.** Deduplication collapses candidate
*paths*, not provenance. The same file is reached twice in cases the rule
treats as normal:

```text
go.work containing `use .` in a single-module repository
  -> the analysis root and the module root are the same directory,
     so its .depmag.json is both a workspace and a module candidate

--config resolving to the same real path as the discovered candidate
  -> the table above calls this accepted, so it is a designed case,
     not an edge one
```

`sources` is a list for that reason. The alternative — collapsing to one origin
by a deterministic rule — would have to elect a winner, and electing a winner
is the shape this decision rejects everywhere else. Even labelled as provenance
normalisation rather than precedence, it would put a precedence-shaped rule
into a document whose spine is that there is none.

Ordering is fixed so the record stays deterministic: `workspace` first, then
`module` origins sorted by module path, then `explicit`.

Diagnostics name a configuration by locator, never by directory, though an error the operating system reports about the file may show its path (ADR-0011):

```text
workspace:.depmag.json
module:example.com/app:.depmag.json
--config:<relative path, or the digest when outside the analysis root>
```

A result shows a path DepMag found or resolved on this machine only relatively: relative to the analysis root, inside it wherever the specification provides and outside it only as the relative path written beside the label of a target that lies outside the root, however far it climbs, to the filesystem root included; or, as a suggested command's target, relative to the directory it was typed in (§9.4); an error message may show any path (ADR-0011). Text the user wrote that DepMag does not treat as a path, such as a build tag or a configuration pattern, comes back as written.

An explicit configuration outside the analysis root is permitted, and stays
permitted: a person may keep one anywhere and the analysis is valid.

DepMag has no corpus mode and cannot know why it was run, so this is not a
runtime refusal. It is an **admission criterion** for §14.4: an observation
enters the corpus only once the bytes of its configuration are committed
alongside the analysed repository, or archived with the observation and
verified against the recorded digest. An analysis whose configuration cannot be
reproduced is a valid analysis and an inadmissible observation.

### Ordering within discovery

Containment and deduplication can disagree about the same file, so their order
is part of the decision:

```text
for each candidate root:
    canonicalise the candidate root
    resolve the candidate file
    reject if the resolved file lies outside that root      <- containment

then, over the surviving candidates only:
    deduplicate by resolved real path                        <- deduplication
```

Containment first. A file that escapes its own root is rejected on its own
terms; it never reaches deduplication, where it could otherwise be silently
merged with a legitimate candidate it happens to resolve onto.

Deduplication therefore applies only to candidates that each passed
containment: two roots that legitimately reach the same file, such as a
workspace root and a module root that are the same directory, or two
`use` entries reaching one directory through different spellings.

### Ordering within acquisition

Discovery needs the module roots of matched packages, which are known only
after `go list` has run — and needs `Module.Dir`, which collection strips.
It therefore sits inside acquisition:

```text
go list raw
  -> zero-match check
  -> identify matched packages and their module roots
  -> discover configuration candidates
  -> read and hash the configuration, once
  -> strip machine-local paths
  -> ownership classification
```

No second collection is required. This constrains the collector's internal
order but changes nothing already accepted.

## Alternatives considered

### A — workspace root only

Simple and predictable. Rejected: it silently ignores a configuration written
by the module that owns the analysed code, which §4.1 treats as the worse
direction of error.

### B — every workspace member is a candidate

Rejected: `sibling` blocks an analysis of `app` over a file that has no bearing
on it. Correct in the same way a broken build is correct.

### C — nearest ancestor wins

The conventional tool-configuration rule. Rejected because it is a precedence
rule: it resolves a disagreement by picking a winner, which is exactly what
§2.2.1 refuses to do for graph-affecting inputs. Ownership assertions change
reported surface, so they deserve the same treatment.

### D — merge configurations

Rejected: merging two `first_party` lists produces a third list nobody wrote,
and the resulting surface reduction could not be attributed to a rule anyone
approved. §4.6 already requires every classification to name the rule that
decided it.

## Consequences

### Positive

- No ownership assertion is ignored in silence.
- An irrelevant workspace member cannot block an unrelated target.
- Deduplication by real path means a symlinked checkout does not manufacture a
  conflict.
- Reading once removes a time-of-check-to-time-of-use gap between the digest
  and the classification.

### Negative / tradeoffs

- A genuine multi-module analysis with two intentional configurations cannot
  run until a human resolves it. That is deliberate, but it is friction.
- Discovery depends on `Match`, `ForTest` and `DepOnly`, the `go list` fields
  §8's `MatchedPackages` reads. If their meaning changed, candidate selection
  could change with it. What fails loudly is the test-aware seed fixture of
  specification §11, whose test asserts all three fields on real `go list`
  records, `Match` by value. The matched-vs-reachable fixture asserts only the
  module-level outcome on a load without `-test`.
- Candidates are known only after acquisition, so a malformed configuration is
  reported after `go list` has run rather than before.

### Compatibility / migration

Nothing to migrate: no configuration is read today.

## Specification impact

- **§4.6** — add the discovery rule, the candidate set, the conflict table and
  the read-once requirement.
- **§9** — record that acquisition establishes matched packages and their
  module roots before canonicalization.
- **§8 data model** — add `ConfigRef` and the `Config` field on the result.
  The specification has no §17; the result contract lives in §8. `ConfigRef`
  must fix: how "no configuration" is represented, the type and cardinality of
  `sources`, when `owner` and `path` are omitted, the exact encoding of the
  digest, and the deterministic ordering of `declared_rules`.
- **§2.2 / §9** — define the analysis root as the workspace root when active,
  otherwise the main-module root.
- **§11** — fixtures below.
- **`PENDING-DECISIONS.md`** — move O1 to Resolved, citing this ADR.

## Required fixtures

- workspace, config at the analysis root only → selected
- workspace, config in the target's owning module only → selected
- workspace, config at workspace root **and** in the owning module → conflict
- workspace, config only in a non-owning member → not a candidate, no conflict
- single module, no config → no configuration
- `--config` equal to the single discovered candidate by real path → accepted
- `--config` different from the discovered candidate → conflict
- two candidates plus a matching `--config` → conflict anyway
- `--config` missing / unreadable / malformed JSON → exit 2 each
- discovered `.depmag.json` unreadable → exit 2
- discovered `.depmag.json` that is a directory → exit 2
- discovered `.depmag.json` with invalid JSON → exit 2
- discovered `.depmag.json` with a malformed pattern → exit 2
- discovered candidate symlinked outside its own candidate root → exit 2,
  and rejected before deduplication rather than merged
- `go.work` containing `use .`, so the analysis root and the module root are
  one directory → one candidate, and `sources` records both the workspace and
  the module origin
- `--config` resolving to the discovered candidate → one candidate, and
  `sources` records both the discovered and the explicit origin
- a workspace `use` naming a module outside the analysis root → a candidate
  with no `path`, identified by its `sources` entry and digest
- `--config` outside the analysis root → no `path` and no `owner`; identified
  by kind and digest alone
- config outside the analysis root → origin and digest recorded, no path
- matched vs reachable: a dependency carrying `.depmag.json` in the module
  cache is never a candidate

## Implementation notes

`Match`, `ForTest` and `DepOnly` are the structured signals for "matched"
(specification §8); the bracketed display form of a package is never parsed.

Containment is checked with `realpath` against the candidate root, not by
string prefix — the same normalisation the repository's own guard needed after
substring matching proved bypassable there.

The analysis root must come from `GOWORK` when set, not from `GOMOD`. This is
not hypothetical: the collector derived it from `GOMOD` and computed relative
paths against the enclosing repository's root whenever a workspace was
analysed. A fixture now asserts the root itself, because asserting only that
"workspace mode was detected" did not catch it.

## Acceptance

Accepted by explicit human instruction, together with the normative update to
`spec/depmag_spec.md` §2.2, §4.6, §8, §9.1.1, §11, §13.1 and §14.4, and the
move of O1 from Open to Resolved in `PENDING-DECISIONS.md`. All applied in one
commit, so no session sees the decision accepted without the specification that
carries it.

## Amendment — the analysis root, not the repository

Two sites named the repository where this record otherwise names the analysis
root, which is also where §9.4 draws its boundary (`DEFECTS.md` D25):
*Portable locators* opened with "Repository-relative" although its fixture
shows a module outside the analysis root, not outside a repository; and one
fixture read "config outside the repository". Both now name the analysis root.

Under that one boundary the fixture at line 367 is subsumed by those at lines
363-366: a configuration outside the analysis root is reached either through a
workspace `use` or through `--config`, and each has its own fixture. The
redundancy is not new. In its locators and fixtures this record used "the
repository" and "the analysis root" for one boundary from its acceptance, so
the difference in words hid a redundancy rather than marking a distinction.
The fixture is reworded, not removed: it records a decision that was made.

"An absolute path never appears in output, on any path, success or failure"
is kept as the rule. Read as covering all output, it does not hold at
`de3c880`: `DEFECTS.md` D1 puts an absolute pattern into the `Target` block
and D26 puts one into a `GOFLAGS` diagnostic. §9.4 says the path of a
`replace` target outside the analysis root "appears only in diagnostics".
Read as permitting that path in a diagnostic, it conflicts with this rule read
as covering all output; read as a limit, it does not. This amendment leaves
both questions open: this rule's scope, and whether §9.4's clause permits or
only limits (`PENDING-DECISIONS.md` O8).

## Amendment — the absolute-path rule's scope

The rule at line 215, "An absolute path never appears in output, on any path, success or failure.",
and the locator sentence at line 207, are replaced by their scope as the
owner ruled it on 2026-11-25 and decided it for targets on 2026-11-26
(ADR-0011): results, not error messages, with a
filesystem-path target outside the analysis root recorded by a label and
its relative path written beside it. The previous amendment left that scope open, and
whether §9.4's diagnostics clause permits or limits; ADR-0011 answers both,
and the paragraph above stays as the record of what was open until then.

## Amended by ADR-0013

2026-12-18.

ADR-0013 amends this record in three places. The acquisition order
gains, before configuration discovery, the check of the cache stop,
whose rule is §9.4's and whose place is §9.1.1's; after discovery, the naming of each pattern outside the analysis root, with
the stop for a matched package the Go command places in a module its
import path is not within; and, last before a result is returned, the
check of every other listed package. A path outside the analysis root can also appear
in a label, as the part of a `...` pattern below the folder that names
it. And a dependency's `.depmag.json` in the module cache is never a
candidate while the dependency is only reachable; a cached module a
target matched is a candidate, as it was, in a run the cache stop does
not end first.

## Amendment — an explicit configuration outside the analysis root that DepMag has not read

On the owner's decisions of 2026-12-19 on DEFECTS.md D29. The locator block
under *Decision* stands as written. Below it:

The digest in the last locator is `digest` in the record above, a hash of the bytes DepMag
read, so it names an explicit configuration outside the analysis root only
once DepMag has read it. A conflict between `--config` and a discovered
candidate is reported before either file is read, and a file that cannot be
read has no digest. In those two cases the file outside the analysis root is
named by its file name, the last element of the argument as typed, after
`--config` and a space, so that the name does not read as a file at the
analysis root. When the file cannot be read, the error follows; as above, an
error the operating system reports may show the file's path:

```text
--config c.json
--config c.json: permission denied
```

## Amendment — which side of the analysis root an explicit configuration DepMag cannot accept is on

On the owner's decisions of 2026-12-19 on DEFECTS.md D70, filed as N5. The
locator block under *Decision* and the amendment above stand as written. An
explicit configuration that is missing, whose stat or resolution fails, or
that is a directory is named as any configuration is: inside the analysis
root by `--config:<relative path>`, and outside it by the file name typed
after `--config` and a space. Inside or outside is judged, and the file
named, by where the path given to `--config` resolves. When that path does
not fully resolve, it is judged and named by the argument as typed and
cleaned; a relative argument is joined to the directory the analysis root
resolves to. It is inside when it lies under the analysis root as DepMag was
given it or under the directory that root resolves to, and is named relative
to the one it lies under; a path under both spellings is named relative to
the directory the analysis root resolves to. Under neither it is outside,
whatever other spelling would reach the root. §4.6 states this below
its locator block, in the commit that applies this text:

```text
--config:sub/c.json: no such file
--config c.json: no such file
--config link is a directory, not a configuration
--config:link/c.json: no such file
```
