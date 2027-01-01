# DepMag Decision Records

`spec/depmag_spec.md` remains normative. Accepted ADRs explain why. If an ADR changes semantics, update the spec in the same change.

Statuses: Proposed / Accepted / Superseded / Rejected.

A decision becomes `Accepted` only by explicit human approval, together with the
corresponding normative update to the specification.

## Index

The index lists every record, whatever its status. Listing a `Proposed` ADR
neither accepts it nor makes it normative; omitting it hides that a decision is
pending.

| ADR | Decision | Status |
|---|---|---|
| [ADR-0001](ADR-0001-ownership-configuration-discovery.md) | Ownership configuration discovery and precedence | Accepted |
| [ADR-0002](ADR-0002-classification-contract.md) | Classification contract | Accepted |
| [ADR-0003](ADR-0003-matched-packages.md) | The target's matched packages — the seed of `F0` | Accepted |
| [ADR-0004](ADR-0004-frontier-stopping-traversal.md) | Frontier-stopping traversal for `R_X`, and the §3.4 identity's guard | Accepted |
| [ADR-0005](ADR-0005-corpus-sample-unit.md) | The corpus sampling unit for §14.4's sample clause, and §14.6's target-scoping test | Accepted |
| [ADR-0006](ADR-0006-package-loads-without-pgo.md) | Package loads disable profile-guided optimization | Accepted |
| [ADR-0007](ADR-0007-who-packages.md) | `who --packages`: package-keyed owner detail for an external subject | Accepted |
| [ADR-0008](ADR-0008-who-all-paths.md) | `who --all-paths`: every path per owner | Accepted |
| [ADR-0009](ADR-0009-no-heuristic-suggestion.md) | No heuristic ownership suggestion, and no scaffolding requirement | Accepted |
| [ADR-0010](ADR-0010-producer-identification.md) | Producer identification in every result | Accepted |
| [ADR-0011](ADR-0011-machine-local-paths-in-output.md) | Which paths output may show, and how a target outside the analysis root is recorded | Accepted |
| [ADR-0012](ADR-0012-vendor-labels.md) | How a `...` pattern into an outside workspace member's vendor directory is labelled | Accepted |
| [ADR-0013](ADR-0013-outside-target-naming.md) | How a `...` pattern outside the analysis root is named, and when a run stops instead | Accepted |
| [ADR-0014](ADR-0014-unapplied-goflags-warning.md) | A warning for inherited `GOFLAGS` entries DepMag drops or overrides | Accepted |
| [ADR-0015](ADR-0015-output-that-cannot-be-written.md) | What a run does when its result or its warning cannot be written | Accepted |
| [ADR-0016](ADR-0016-paths-no-direct-root-controls.md) | Owner sets, and where a path that no direct root controls comes from | Accepted |
| [ADR-0017](ADR-0017-sole-owner-removal-condition.md) | The removal condition of a sole owner names every path | Accepted |
| [ADR-0018](ADR-0018-tool-tags-in-the-build-context.md) | The build context records the Go command's tool tags and GOFIPS140 | Accepted |

See [Status](../STATUS.md) for what is still open.

The corpus and pilot files no longer in the tree (`internal/corpusownership`,
`internal/corpusreport`, the `CORPUS-*`, `PILOT-*`, `corpus-*` and `pilot-*`
files of `docs/implementation/`, `scripts/clone-pilot.sh` and
`scripts/derive-corpus.sh`), where an ADR names them without a commit of its
own, are read at `99c929fa51b328d686a76be721a3ce42c9dfe4c5`; other historical
files an ADR cites may need other revisions. `DEFECTS.md`, of
`docs/implementation/`, and `PENDING-DECISIONS.md`, of this directory, have
been removed too: look up an entry of theirs by its ID at that same commit.
Where an ADR cites a line of one of them and names no commit, verify the cited
passage in Git history before relying on the line number, since both files
changed after such citations were written.

Accepted ADRs are the records in this directory whose status reads
`**Status:** Accepted`. Open product and process questions are in
[Status](../STATUS.md), each with its next step.
