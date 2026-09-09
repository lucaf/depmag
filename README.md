# DepMag

A target-scoped Go dependency surface, ownership, and reverse-attribution analyzer.

> **Status: early implementation.** Target-scoped graph collection, ownership
> configuration discovery, module classification, and the `surface` and
> `impact` analyses are implemented and answer today (§13.1 step 10).
> `who` is declared by the §6.1 grammar and produces no result yet: §6.4
> requires every `who` result to state its removal condition, and
> removal-condition reporting is §13.1 step 12. Output is human-readable only;
> machine-readable output is step 16. `spec/depmag_spec.md` is normative.

## The problem

`go.mod` lists the modules your repository requires. It does not tell you what a
particular binary actually reaches, which dependency is responsible for it, or
what you would get back by dropping one.

Those are different questions, and the difference is large. In a measured
six-dependency probe, one binary reached 18 external modules while the
repository as a whole reached 78 — a flat manifest reading would be wrong by
more than 4× for that target.

Ranking the same six dependencies by module count and by package count gives
almost opposite answers:

```
by modules fully removed          by packages lost
  client-go      32                 client-go     301
  consul/api     17                 grpc           71
  s3             11                 s3             66
  otel            5                 otel           22
  prometheus      4                 consul/api     18
  grpc            2                 prometheus      7
```

`grpc` moves from last to second. Counted in modules it looks like the most
trivial dependency in the project; counted in packages it is the sole owner of
71 packages of third-party code.

## What it does

```
depmag surface TARGET                    rank direct dependencies by the surface
                                         they own
depmag impact  TARGET DIRECT_ROOT        what disappears, and what stays, if the
                                         target stops importing this dependency
depmag who     TARGET MODULE_OR_PACKAGE  which dependencies keep this indirect
                                         module reachable, and whether removing
                                         one is enough
```

Three properties distinguish it from reading the manifest:

**Target-scoped.** Analysis is scoped to a build target, not a repository.
`./cmd/server` and `./cmd/migrate` have different answers.

**Marginal, not subtree.** Removing a dependency means cutting the imports your
own code makes, then recomputing what is still reachable — not pretending the
module never existed. A dependency that another dependency also pulls in costs
you nothing to drop, and the tool says so.

**Ownership is explicit.** Every row is a partition: `REACH = LOST + SHARED`.
Where a dependency's surface is currently paid for by something else, that shows
as `LOST 0 / SHARED 71`, which is a very different statement from *this is free*.

## What it is not

Not a vulnerability scanner, a binary-size analyzer, a dependency updater, a
license scanner, or a health-score service. Mature tools exist for each, and
DepMag consumes their output rather than reimplementing it.

It issues no scores and no verdicts. Whether a dependency is worth its surface
is a human decision.

## Running locally

```
make check     gofmt, go vet, go test
make help      list targets
```

No network access on the default path, no account, no API key. The only external
process invoked is the Go toolchain.

## Layout

```
spec/depmag_spec.md          normative specification
docs/decisions/              decision records; open questions
docs/implementation/         milestone records
```

`GOVERNANCE.md` is the vendor-neutral agent contract. Canonical roles,
workflows, and shared enforcement live under `ai-governance/`. `AGENTS.md`,
`CLAUDE.md`, `.codex/`, and `.claude/` are client discovery adapters only.

## License

See `LICENSE`.

## Status of open decisions

One decision remains open and is recorded in
`docs/decisions/PENDING-DECISIONS.md`:

- **O2** — which repositories form the validation corpus. Blocks the pilot study.

ADR-0003 — which packages matched by a target seed the first-party closure —
was listed here as open after it was accepted. It is **Accepted**
(`docs/decisions/ADR-0003-matched-packages.md`, `**Status:** Accepted`) and is
recorded as resolved in `PENDING-DECISIONS.md`.
