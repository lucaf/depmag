# Known defects

Verified defects in the implementation, each reproduced before being recorded.

This file exists because ADR-0003 r7 scoped two defects out of its own change
as "filed separately" when no filing existed anywhere in the repository. A
defect scoped out on the strength of a filing that does not exist is a defect
lost. Recording one here is what "filed separately" is allowed to mean.

An entry states what was measured, not what was inferred. When a defect is
fixed, move it to **Fixed** with the commit that fixed it and the test that
pins it; a defect list that outlives its fixes misleads the next session
exactly as a stale pending-decisions list does.

---

## Open

### D1 — Absolute path reaches the canonical `target` field

Violates `spec/depmag_spec.md` §9.4 — *"`go list -json` emits machine-local
absolute paths … These must be stripped or normalized at the collection
boundary and must never reach canonical output."*

Re-measured at `6204c93`, the last commit to touch the product, from the
repository root. The stamp this entry used to carry named a commit that is not
in this repository - the transcript below was taken against a predecessor tree
- so it has been re-taken here rather than restored:

```text
$ depmag --json /Users/luca/Desktop/depmag-fixed/internal/model
  target: ["/Users/luca/Desktop/depmag-fixed/internal/model"]
```

The pattern is echoed verbatim into the canonical output. §9.4 is about
`Dir`, `Root`, `GoMod` and `Replace.Dir` — the fields `go list` emits — and the
target field is a separate path into the same canonical document, which the
normalization at the collection boundary does not cover.

**Severity:** the canonical output is not machine-independent, so two runs of
the same analysis on different machines differ. Anything comparing canonical
documents across machines is affected.

**Not in scope for ADR-0003.** That ADR neither creates nor widens this:
`matched_packages` carries import paths only, and `Match` reports absolute
patterns in *cleaned* form — measured, `<abs>/x/../cmd/...` yields
`Match=["<abs>/cmd/..."]` — so rule 5's comparison is unaffected either way.

### D2 — The tool cannot run from a pure workspace root

`(*gotool.Runner).Directives` invokes `go mod edit -json` unconditionally
(`internal/gotool/gotool.go:190`). That subcommand requires a `go.mod`, which
a pure workspace root — a directory holding `go.work` and no `go.mod` — does
not have.

Measured: from such a root, the tool fails with `go mod edit -json: go.mod
file not found`. From a member directory it runs normally.

Related toolchain behaviour, measured on go1.26.3, and *not* itself a defect:

```text
$ cd <workspace root> && go list ./...
pattern ./...: directory prefix . does not contain modules listed in go.work
or their selected dependencies
```

so `./...` does not span a workspace from its root regardless of this defect.

**Severity:** the workspace geometry the spec describes is unusable from its
natural working directory.

**Shapes two arguments in ADR-0003** — Alternative D's pricing argument, and
the §4.3.1 example respell — both of which assume the workspace root is not a
usable working directory today. If this is fixed, both must be revisited.

### D4 — The gate's signal-handling case never signals during verification

A governance-suite defect rather than a product one, recorded here because
this file is what "filed separately" is allowed to mean.

`ai-governance/scripts/test.sh` has a case whose purpose is that a signal
arriving while `accept.sh` runs `make check` must not leave `main` moved. Its
killer loop fires as soon as the target process exists, which is before the
gate reaches its check.

Measured by writing a sentinel from the slow fixture's own check script and
looking for it afterwards:

```text
VACUITY: the signal arrived BEFORE make check started   (three runs of three)
```

So what the case exercises is the trap during the precondition phase, where
`main` has not moved for reasons unrelated to the trap. It passes without
measuring the property in its heading.

Found while adding the decision-ledger freeze, which shifted the suite's
timing enough to expose a second, separate defect in the same case: the signal
was sent to the wrapper subshell rather than to the gate, so the gate survived
it, finished its check and merged after the assertion had already read `main`
and passed. That half is fixed — the background job now `exec`s the gate, so
the recorded pid is the gate itself — and it accounted for an intermittent
failure of roughly one run in twenty-five.

**Severity:** the boundary it claims to test is real and is tested elsewhere by
the acceptance gate's own re-checks; what is missing is coverage of the signal
window specifically. No product behaviour is affected.

**Fix designed, deliberately deferred.** The killer must wait for evidence
that the check started — the same sentinel used to measure this — before
signalling, rather than for the process to exist. Deferred because it is a
different case from the one being changed, and because a fix written in the
same breath as the measurement would not have been reviewed against anything.

---

### D5 — Declared network egress is not enforced, and the procedure that would catch it has no network probe

`GOVERNANCE.md` lists *"subprocess network access is off by default"* under
**Non-negotiable boundaries**, and `.claude/settings.json` declares:

```json
"network": { "allowedDomains": [], "strictAllowlist": true }
```

Measured on Claude Code 2.1.260, from a sandboxed `Bash` call in a governed
candidate session:

```text
$ git ls-remote https://github.com/cli/cli
400c0844954c8f42507b1d967c5bdcb1ee958a77   HEAD
exit=0
```

Git over HTTPS to github.com resolves and returns refs. Reproduced twice, on
separate turns of the same session.

**The measurement gap is the more serious half.** The requirement in
`ai-governance/enforcement/README.md` is stated for paths: *"For every path an
adapter declares read-only or unreadable, that the installed client refuses
it."* Network is declared in the same adapter and is not covered by that
sentence, and `ai-governance/enforcement/claude.md`'s probe list contains no
network probe at all — measured, zero occurrences of `network`, `egress`,
`curl` or `https` in that file. So `claude.measured`, which attests 2.1.260 on
2026-09-04, could not have caught this, and `make check-enforcement` stays
green while the boundary is open.

Per `GOVERNANCE.md`, *"enforcement claims require a deterministic mechanism and
a measured test on the installed client version"*. This boundary currently has
neither.

**Severity:** a boundary the contract calls non-negotiable does not hold. The
practical exposure is bounded — the model can be instructed not to use it, and
was not used for any work in the session that found it — but "off by default"
is a claim about a mechanism, and the mechanism is absent. It also means the
`--allow-download` offline contract of §9.2 rests on the Go environment
variables alone, not on a sandbox that would stop a download regardless.

**Not a product defect.** Nothing in `internal/` or `cmd/` is implicated; this
is the client adapter and its conformance evidence.

**Fix has two parts, and the second is the one that lasts.** Establish whether
the declared allowlist is honoured by the installed client at all, and if it is
not, stop declaring it as enforcement. Then add a network probe to
`claude.md`'s procedure and to `codex.sh`, so the next version bump re-measures
it. Deriving the probe from the declared allowlist — as
`ai-governance/scripts/test.sh` already does for paths — is what keeps the two
from drifting apart.


### D6 — `--tests=include` and `only` report unaggregated variant counts, and `only` does not project

Introduced by the ADR-0003 implementation and filed rather than fixed, because
the repair is the next milestone's work and scoping it out on an unfiled
promise is what D1 and D2 exist to prevent.

Rule 7 requires the test-aware load, so `internal/collect/collect.go` now
selects `ListDepsTest` whenever the mode is not `exclude`. Before that change
both modes silently analysed `G_runtime`, which was worse. What the change
exposes is that the two reporting rules downstream of it do not exist yet.

Measured on `internal/collect/testdata/testseeds/app`, target `./a`:

```text
--tests=include   packages_reachable: 127   packages_with_module: 6
--tests=only      packages_reachable: 127   packages_with_module: 6
```

Byte-identical, and the six count `a`, `a [a.test]`, `b [a.test]`,
`s [a.test]`, `a_test [a.test]` and `a.test` as separate packages.

Two normative rules are unimplemented:

- **§10.3** — variants *"are aggregated by underlying package path only when a
  count or set is reported"*. These are reported counts and they are not
  aggregated. Confirmed by inspection: `internal/report` references neither
  `ForTest` nor any aggregation.
- **§10.2** — under `only`, reported sets are *"projected to `P_test_only`"*.
  No projection exists anywhere in `internal/` or `cmd/`, so `only` and
  `include` are the same code path from the load selection onward.

`matched_packages` is correct in both modes and is not affected: §8 exempts it
from aggregation and §10.2 exempts it from projection, which is exactly what
fixtures 14 and 15 pin. Those two fixtures are **regression guards** today —
with no projection or aggregation code to get wrong, neither can fail — and
they are labelled as such where they are written.

Related, same cause: `excludedSets` in `internal/ownership/classify.go` keys by
variant ID, so `excluded_total` overcounts in the same way once an asserted
module is matched with tests enabled.

**Severity:** counts reported under `include` and `only` are wrong against
§10.3, and `only` does not do what §10.2 says it does. No wrong ownership
results; the graph and the matched set are correct. §16 principle 7 favours
the current direction — nothing is hidden, some things are counted twice.

**Fix belongs with the reporting boundary**, which is where both rules live and
where §6.2/§6.3 surfaces are still unbuilt. Fixtures 14 and 15 fail loudly if
either rule is added and applied to `matched_packages` by mistake.


### D7 — §3.4's "exactly once" lemma is false, and `R_X`'s behaviour on re-entry is undecided

Pre-existing in the specification since `7b40d43`. Not introduced by the `F0`
implementation, which merely built the first fixture whose graph exhibits it.
Raised as an AMBIGUITY by the semantic review of `candidate/f0-closure` and
filed here because it cannot be repaired from a candidate: the spec is
read-only, and both halves are the owner's.

§3.4 supports its disjointness proof with:

> Every path from the target to an external package crosses out of `F0`
> exactly once — at its *first* external edge. Later re-entries into
> first-party code do not produce further entry edges, because the re-entered
> packages are not in `F0`.

**Measured false** on `internal/collect/testdata/reentry` under `./cmd/direct`,
a legal graph the Go command accepts (a module-level cycle, no package cycle).
Toolchain-derived edges:

```text
direct -> {x, f}    x -> f    f -> y    y -> z
direct, f  example.com/re      first-party (target)
x, y, z    corp.example/{x,y,z}  external
F0 = {direct, f}        entry edges: direct->x, f->y
```

The path `direct -> x -> f -> y` leaves `F0` at `x`, **re-enters at `f`**, and
leaves again at `y` — two crossings. `f` is in `F0` not because of this path
but because the independent first-party edge `direct -> f` reaches it. So the
quoted sentence's premise, *the re-entered packages are not in `F0`*, does not
hold in general.

**The theorem survives; the proof does not.** `L_A ∩ L_B = ∅` still holds by a
**last-crossing** argument: for `p ∈ L_A` and any path π to `p`, take π's last
edge `(u→v)` with `u ∈ F0`; since `u ∈ F0` there is a first-party-only path
from a seed to `u`, so splicing gives a path to `p` whose only edge leaving
`F0` is `(u→v)`, forcing `v ∈ A` — and `v ∈ B` too if `p ∈ L_B`, which modules
partitioning packages forbids. The first-crossing argument the spec gives is
the step that fails.

**The second half is a live product decision.** §3.4 does not say what `R_X`'s
traversal does when it re-enters `F0`, and the two readings disagree.
Recomputed on the same graph:

| | plain reachability | stopping at `F0` |
|---|---|---|
| `R_x`, `R_y` | `{x,y,z}`, `{y,z}` | `{x}`, `{y,z}` |
| `L_x`, `L_y` | `{x}`, `{y,z}` | `{x}`, `{y,z}` |
| `owners(y)`, `owners(z)` | `{x,y}` both | `{y}` both |
| identity `3 − (1+2) = 0` vs cardinality ≥ 2 | **0 vs 2 — fails** | 0 vs 0 — holds |

The literal reading fails the §3.4 identity with `ownership_complete == true`,
which is exactly the state §4.8 says the identity is checked in, and `who y`
would contradict `impact y` on the same graph. Stopping on re-entry makes it
consistent but changes what `REACH` means. `REACH = LOST + SHARED` balances
under both.

An abstract graph in the step-5 working notes shows the same failure with
different figures — `app -> lib -> y`, `app -> x -> lib`, giving `2 − 2 = 0`
against **one** package of cardinality ≥ 2. Both are correct for their own
graph; the numbers above belong to `reentry` and should not be quoted for any
other.

**Does not block `F0`.** Measured and independently confirmed at review: `F0`
is identical under both readings, because §2.4 defines it by first-party
reachability alone and references neither `R_X` nor entry edges. Step 5 was
unblocked for that reason and is implemented; step 7 (entry-edge derivation) is
likewise unaffected. **Steps 6 and 8 are blocked**, since owner sets and
edge-removal impact are both defined on `R_X`.

**Fix has two parts.** Replace §3.4's first-crossing proof with the
last-crossing argument, and decide `R_X`'s traversal on re-entry through a
Proposed ADR the owner accepts. Filing this resolves neither; per
`GOVERNANCE.md` a defect record carries the question, it does not answer it.


## Fixed

### D3 — Symlinked analysis roots were compared inconsistently

**Fixed.** One side of an analysis-root comparison was canonicalized through
symbolic links and the other was not. On macOS this appeared under `/tmp`, but
the defect applied to any checkout reached through a symlink.

Both operands are now canonicalized. The regression test
`TestAnalysisRootIsFoundThroughASymlinkedWorkingDirectory` creates its own
symlink, so the property is tested independently of host directory layout.
