# Corpus pre-registration (§14.3, §14.4) — draft, batches 1 to 4 of 4

**Status: DRAFT. This file is not a registration, and it is not
accepted.** All twenty sections are now drafted: batch 1, etcd, fzf, restic,
viper and testify; batch 2, containerd, caddy, goreleaser, nats-server and
flannel; batch 3, argo-cd, gitea, helm, gatekeeper and external-secrets; and
batch 4, rook, loki, nomad, cert-manager and jaeger. Complete sections do
not make it a registration: it becomes one only when the owner has approved
the proposals in them. Drafting all twenty approves no proposal, validates
no pin against its remote default-branch HEAD, and fixes no
effective-context value. The owner has ruled on much of batches 1 and 2;
what is approved, what is held and what still stands as this draft's
proposal is listed in the [approval ledger](#approval-ledger). The owner's
corrections C1–C6 to batch 3, among them a ruling on gitea's toolchain line,
change no approval status. The Nomad rulings N1 and N2 settle nomad's class,
its launcher reading, its B-over-A reason and the omission of its `tools`
module; they are owner rulings, not approvals of the draft's proposals,
which had proposed class A. The owner's ruling of 2026-10-10 clarifies
step 2 of the documented-main test, and with it the rulings L1 and L2 settle
two of loki's individual readings; the owner's ruling of 2026-10-11, L3,
settles a third. The owner's ruling of 2026-10-11 on the precedence among
plausible classes applies §14.3's preference of D, then B, then A, and
approves no repository-specific reading; the owner's ruling of the same day
on the three class A comparisons settles restic's comparison and gitea's
and rook's classes and comparisons, and its ruling on containerd's three
re-check readings and cert-manager's `acmesolver` settles those four
readings. No proposal in batches 3 and 4 is approved.

The commits that carry this draft on its candidate branch are drafting
commits, not the registration commit. The one-commit rule attaches to "the
twenty and their evidence, which do not exist yet and are the owner's to
produce" (`docs/decisions/PENDING-DECISIONS.md:#`): the registration is
committed once, as a single commit the owner approves.

No analysis has been run. Nothing in this file was produced by running
`depmag`, `go list`, `go build` or `go env` against any corpus repository,
following the pilot's practice: "Nothing in this file was produced by running"
(`docs/implementation/PILOT-REGISTRATION.md:#`) those commands against
its repositories. Under §14.4, "The registration itself runs no Go command"
(`spec/depmag_spec.md:3123`). Buildability and pattern resolution are
collection-time checks under §14.4 and are not pre-empted here. No
effective-context value is recorded as measured anywhere in this file.

## How to read this file

Three kinds of statement appear, and each is marked.

- **The owner's.** The twenty names, each composition row, the alternative
  row where two could fit, and the origin pool for the five repositories that
  appear in both pools. These are fixed and not open. Also the owner's: the
  rulings on batches 1 and 2, the confirmed reading of the documented-main
  test, and the approval ledger. Their labels, always in bold:
  **Approved by the owner**, for a proposal the owner accepted; **Held by
  the owner**, for one neither approved nor refused; **Ruled by the owner**,
  for a rule the owner gave rather than a proposal accepted; and **Struck by
  the owner**, for a reason the owner removed, kept in the record as struck.
  All of these reached this draft relayed, in the session briefs for batches
  1, 2, 3 and 4, for the Nomad correction pass, for the step-2
  clarification, for the following correction cycle, which relayed the
  general negative added to step 2, for the cycle that relayed the
  owner's ruling L3 of 2026-10-11, and for the brief that relayed the
  owner's ruling of 2026-10-11 on the precedence among plausible classes;
  they are not read from a committed record of the owner's own words.
- **Observed.** Facts read from the owner's clone of each repository at its
  pinned commit, reported as read: the `go.mod` files and where they sit,
  module paths, `go` and `toolchain` directives, `go.work` and its `use`
  list, `vendor/modules.txt`, in-repo `replace` directives, the directories
  declaring `package main`, and the repository's own words.
- **Proposed.** This draft's readings for the owner to approve or refuse: the
  §14.3 class and the comparative reason for it, the targets, each module's
  in-scope or omitted status, each target's working directory, pattern and
  expected module set, and the sentence on why this repository and not
  another for its row. Selection is the owner's under ruling 4, which records
  per repository "one sentence on why it and not another for that row"
  (`docs/decisions/PENDING-DECISIONS.md:#`). Each proposal is
  labelled *Proposed*, always in italics, and carries the form the owner's
  brief asks for, which this project's records have used once before, for a
  reading the owner then refused: the reading is the author's, "recorded for
  the owner to confirm or refuse"
  (`docs/implementation/MATRIX-READINGS.md:#`).

A proposal stays a proposal until the owner rules on it expressly. Approval
of a class does not approve a target pattern, a module status or an
expected module set; each carries its own label. Where the owner has ruled,
the ruling replaces the proposal's label and the section says so.

The stated purpose is quoted, never paraphrased in its place: "the quote is
the repository's own, never the deriver's judgement unquoted"
(`docs/decisions/PENDING-DECISIONS.md:#`). Where this draft
characterises a repository beyond its quoted words, that characterisation is
marked as a proposal.

### Conventions

**Citations into this repository.** A backticked path with a line number, or
`path:#` for a record, names a file in **this** repository, and the citation
check under `make check` resolves it against this repository: "A citation is
a backticked `path:N`, `path:N–M`, or a bare `:N` continuing whichever file
citation precedes it" (`internal/docs/citations_test.go:61–62`). That form is
therefore reserved for files in this repository. A backticked path to a
corpus file would be resolved against this repository's file of the same
name, and could pass against unrelated text.

**Evidence from the corpus repositories.** Every quotation from one of the
twenty is written in prose: the repository, the short SHA, the file in
backticks with no line number, and the line as a bare number, as in
*etcd at f061acd0, `README.md`, line 21: "…"*. Within a section, once the
repository and SHA are named, later evidence may give only the file and the
line. A backticked path with no line number is not a citation to the
scanner, and a bare number in prose is never one, so this evidence is not
checked by `make check`. It is checked by a reviewer against the pinned
trees.

**The documented-main test — Ruled by the owner, confirmed with batch 3;
step 2 clarified by the owner's ruling of 2026-10-10.** §14.3 now states
the test, and this file cites it rather than restating it: "A `main`
package qualifies in two steps" (`spec/depmag_spec.md:2979`). Where this
file's sections say a `main` counts, or does not count separately, they
mean that it qualifies, or does not, under this test.

1. Step 1 excludes a `main` where "the repository's own evidence
   establishes" it as one of §14.3's four categories
   (`spec/depmag_spec.md:2980`), and that evidence "must speak to the
   package's role" (`:2981–2982`). As this file applies it, a repository
   script that verifies or generates, named as such, speaks to an
   internal-tooling role, and a README calling something the project's
   benchmarking tool speaks to a benchmark role.
2. **Ruled by the owner, 2026-10-10.** Step 2 is §14.3's text from "Second,
   where no such category is established" (`spec/depmag_spec.md:2983`) to
   "The registration records both the evidence and the judgement"
   (`:2990`), including the general negative, "Invocation by another
   process, alone, does not establish a subordinate role" (`:2988–2989`).
   It is what this file's sections call the clarified step 2.

Two approved readings illustrate step 2: `etcdctl` is short-lived and
counts; flannel's one-shot configuration copy, `install-conf`, run before
`flanneld` starts, does not. The ruling approves no other repository's
reading. The rulings and these illustrations reached this file relayed in
session briefs; the decision register now records the ruling and both
illustrations, as the maintenance note below cites.

A category established in step 1 excludes that `main` from counting even
where its README gives installation instructions; that is why etcd's
benchmarks stay excluded. Step 2 is what includes etcd's three dump
commands. What qualification decides is limited by §14.3: "it does not by
itself decide the class, and it does not select targets"
(`spec/depmag_spec.md:2992–2993`); "Each class's own rule fixes those"
(`:2993`), B's being "every buildable `main` package over the in-scope
modules whether or not it qualified" (`:2994–2995`), and D's "the documented
application targets per component, which may be a subset under a recorded
selection rule" (`:2996–2997`). "Class D is assigned by owner judgement on
recorded evidence" (`:2999`).

**The precedence among plausible classes — Ruled by the owner,
2026-10-11.** §14.3's "Among plausible classes, prefer D, then B, then A"
(`spec/depmag_spec.md:2974`) applies as written: an argument that another
plausible class fits better cannot override it. Whether a class is
plausible is owner judgement on recorded repository evidence; module
count, a workspace file and the repository's own label are evidence, not
automatic tests. The ruling approves no repository-specific reading. It
reached this file relayed in a session brief.

**The three class A comparisons — Ruled by the owner, 2026-10-11.** For
restic, B is not plausible, and its approved class A is unchanged. For
gitea, class A, and B is not plausible. For rook, class A, and neither B
nor D is plausible; the workspace file is weighed as §14.3 directs, "a root
`go.work` is evidence for D rather than a decision"
(`spec/depmag_spec.md:3000–3001`), and the ruling does not rest on D's
target being the same as A's: target identity decides no class. Each
section states the ruled conclusion and its ground. The ruling settles no
module scope, target pattern, expected module set or "why it and not
another" sentence in the three sections, testify's proposed C-over-B
comparison, or the four remaining precedence flags. It reached this file
relayed in a session brief.

**containerd's three re-check readings and cert-manager's `acmesolver` —
Ruled by the owner, 2026-10-11.** containerd's `ctr` qualifies at step 2,
`containerd-stress` is excluded at step 1, and the shim qualifies at step 2;
cert-manager's `acmesolver` does not qualify. Neither the shim nor
`acmesolver` is ruled on being started by another process: "Invocation by
another process, alone, does not establish a subordinate role"
(`spec/depmag_spec.md:2988–2989`). What distinguishes them is that the
shim's documented responsibilities and policy are its own, while
`acmesolver`'s are a step the controller performs by creating a pod. Each
ground, with the contrary evidence, is recorded where the reading is. The
ruling resolves the exposure that `containerd` might be the only qualifying
one of its four shipped commands; it does not approve containerd's proposed
B-over-A comparison, since qualification "does not by itself decide the
class" (`:2992–2993`). It settles nothing else: not containerd's B-over-D
comparison, its class-B target set or its root module's scope, nor
cert-manager's `startupapicheck` and `acmeprobe` readings, its class or the
rest of its proposals. It reached this file relayed in a session brief.

**Maintenance note, 2026-10-10 — completed owner-side, 2026-10-11.** §14.3
now states all three. The precedence ordering is "Among plausible classes,
prefer D, then B, then A" (`spec/depmag_spec.md:2974`), with class C
reserved for where "no `main` package in the pinned repository qualifies"
(`:2975`). The two-step test is written as "A `main` package qualifies in
two steps" (`:2979`), carrying the general negative, "Invocation by another
process, alone, does not establish a subordinate role" (`:2988–2989`). And
the limit on what qualification decides is "Qualification informs
classification; it does not by itself decide the class, and it does not
select targets" (`:2992–2993`). The decision register records it under "the
second step of the documented-`main` test is clarified"
(`docs/decisions/PENDING-DECISIONS.md:#`). The citations this file makes
into §14.3 and §14.4 were rebased in that change.

**Re-check under the clarified step 2, 2026-10-10.** Every recorded
`package main` in all twenty sections was re-read against its pinned tree,
each clone first confirmed at its recorded pin. Each section that changed
records the new evidence and judgement. In summary:

| Repository | Outcome |
|---|---|
| etcd | unchanged; the eleven approved category readings rest on positive role evidence and the six universe members are tools or components in their own right |
| fzf, restic, viper, testify, caddy, goreleaser, nats-server, rook, gitea, helm, gatekeeper, external-secrets | unchanged |
| containerd | the shim, re-grounded on its documented responsibilities, qualifies at step 2 by the owner's later ruling, 2026-10-11; `containerd-stress`, a test helper, is excluded at step 1 by the same ruling; `ctr` qualifies at step 2 by the same ruling; class, primary and provisional inventory unchanged |
| flannel | the approved ground re-expressed at step 2; class A unchanged |
| argo-cd | unchanged; the re-check is recorded in the section |
| nomad | the reading of `drivers/docker/cmd` re-grounded on its documented role, an alternative packaging of a driver the agent builds in; class B and the provisional inventory unchanged |
| loki | L1 and L2 recorded; `querytee`, `dataobj-inspect` and `querycomparator` proposed to qualify; `passthrough-gateway` qualifies by the owner's later ruling L3, 2026-10-11; proposed universe seventeen; selection rule, scope and targets unchanged |
| cert-manager | `acmesolver` does not qualify by the owner's later ruling, 2026-10-11, and `startupapicheck` is proposed not to qualify, each re-grounded on its documented role rather than on being started by another process; universe, selection, scope and targets re-derived from five to three |
| jaeger | `tracegen` and `savetracetest` step-1 evidence re-assessed; class B and the provisional inventory unchanged |

### Provenance of the observed facts

Every observed fact about a corpus repository was read from the owner's
clones, one directory per repository, cloned at depth 1, with
`git rev-parse`, `git status`, `git remote`, `find`, `grep`, `sed`, `head`,
`ls`, `cat`, `readlink` and `test`. Per repository, from its root:

```sh
git rev-parse HEAD
git status --porcelain
test -f vendor/modules.txt
test -f go.work
find . -name go.mod -not -path '*/vendor/*' -not -path './.git/*'
grep -nE '^(module|go|toolchain) ' <each go.mod>
grep -nE '=>[[:space:]]*(\.|/)' <each go.mod>
grep -rlE '^package main([[:space:]]|$)' --include='*.go' . | grep -v /vendor/ | xargs -n1 dirname | sort -u
find . -type l -not -path './.git/*'
```

`git status --porcelain` printed nothing in any of the twenty, so every
file cited below was read at the pinned commit from an unmodified working
tree.

The `package main` count inherits the pilot's caveat: it counts directories
holding a file whose line begins `package main`, whatever its build
constraints, and it is not §14.3's "buildable" count. Buildability is
established at collection, not here.

The pool positions in the summary were read from this repository's committed
pools, `docs/implementation/corpus-basis/pool-landscape.txt` and
`docs/implementation/corpus-basis/pool-awesome-go.txt`, with `grep -nix`.
They agree with the owner's statement of which repositories appear in both.

## Summary

| # | Repository | Composition row (owner's) | Alternative row (owner's) | Origin pool (owner's) | Pinned SHA (provisional) | Section |
|---|---|---|---|---|---|---|
| 1 | `caddyserver/caddy` | services / APIs | — | landscape; appears in both, landscape is the owner's choice | `d588d5c8f0a48a44851a218bbfc3d6edc0e4be17` | [drafted, batch 2](#caddyservercaddy) |
| 2 | `etcd-io/etcd` | services / APIs | — | landscape; appears in both, landscape is the owner's choice | `f061acd0902d489041448cdd19d71a345d27b9f5` | [drafted, batch 1](#etcd-ioetcd) |
| 3 | `go-gitea/gitea` | services / APIs | — | awesome-go (only pool) | `251e697b0a0f02118b9f167fa41095a626050786` | [drafted, batch 3](#go-giteagitea) |
| 4 | `nats-io/nats-server` | services / APIs | — | landscape; appears in both, landscape is the owner's choice | `64dda80fdd87b41b2afcdc5faf5d846db6c189b0` | [drafted, batch 2](#nats-ionats-server) |
| 5 | `junegunn/fzf` | CLI tools | — | awesome-go (only pool) | `33a3456921a17c53f42f8610783b6d379d652d3e` | [drafted, batch 1](#junegunnfzf) |
| 6 | `restic/restic` | CLI tools | — | awesome-go (only pool) | `5127c4abf921857fde4ae51f566c86028c8c2911` | [drafted, batch 1](#resticrestic) |
| 7 | `goreleaser/goreleaser` | CLI tools | — | awesome-go (only pool) | `ccaac66e8d36f5ce989ea129314af17bc26e650e` | [drafted, batch 2](#goreleasergoreleaser) |
| 8 | `helm/helm` | CLI tools | — | landscape (only pool) | `dc56a44fee5ac036807348bc48653bc93d714953` | [drafted, batch 3](#helmhelm) |
| 9 | `cert-manager/cert-manager` | controller / operator | — | landscape (only pool) | `14cdf1b0a89afc5501b132e9265a90564fef91ee` | [drafted, batch 4](#cert-managercert-manager) |
| 10 | `open-policy-agent/gatekeeper` | controller / operator | — | landscape (only pool) | `1c9f9b6ed1b3d1bc6a9b22a044f520cc43c8f454` | [drafted, batch 3](#open-policy-agentgatekeeper) |
| 11 | `external-secrets/external-secrets` | controller / operator | — | landscape (only pool) | `088f9e5ff057d35bd9f68779893b691abb948b33` | [drafted, batch 3](#external-secretsexternal-secrets) |
| 12 | `rook/rook` | controller / operator | cloud / infrastructure agents | landscape (only pool) | `b50d3d86efa83e7d2ddecac3c2b400fa1f11aa58` | [drafted, batch 4](#rookrook) |
| 13 | `jaegertracing/jaeger` | observability | — | landscape; appears in both, landscape is the owner's choice | `200047e6ccc68535b283714237f5621df67b9b97` | [drafted, batch 4](#jaegertracingjaeger) |
| 14 | `grafana/loki` | observability | multi-binary or monorepo | landscape (only pool) | `7be2bb61a18df309321d351305e4b3066f0a3445` | [drafted, batch 4](#grafanaloki) |
| 15 | `hashicorp/nomad` | cloud / infrastructure agents | CLI tools | landscape (only pool) | `802823357fbaeb12d80d5407bcc04a914bdaa0fb` | [drafted, batch 4](#hashicorpnomad) |
| 16 | `flannel-io/flannel` | cloud / infrastructure agents | — | landscape; appears in both, landscape is the owner's choice | `0f70536f15f281279dab39fb9d575c646c7eea34` | [drafted, batch 2](#flannel-ioflannel) |
| 17 | `spf13/viper` | libraries | — | awesome-go (only pool) | `528f7416c4b56a4948673984b190bf8713f0c3c4` | [drafted, batch 1](#spf13viper) |
| 18 | `stretchr/testify` | libraries | — | awesome-go (only pool) | `87a7b9d57689f6579db2da795ab8deeab29cb724` | [drafted, batch 1](#stretchrtestify) |
| 19 | `containerd/containerd` | multi-binary or monorepo | — | landscape (only pool) | `3ea5bdbfbd9f25dd1720dd28552510c50bc85ca9` | [drafted, batch 2](#containerdcontainerd) |
| 20 | `argoproj/argo-cd` | multi-binary or monorepo | — | landscape (only pool) | `7f7a9dcf24b467f184e6194649977913028c6528` | [drafted, batch 3](#argoprojargo-cd) |

No section is PENDING: all twenty are drafted. A drafted section is not an
approved one; each label in it says what the owner has ruled.

**The origin pool is bookkeeping about the draw, not a property of the
repository.** A landscape origin is not a claim about what the repository
is. It fixes the substitution path under ruling 6 of the sixth rulings, as
amended by the eighth. For the five repositories in both pools — caddy, etcd,
nats-server, jaeger and flannel — each appears in both, and landscape is the
owner's choice. Every other repository's origin is fixed by its appearing in
one pool only. Pool positions read from the committed pools, for all
twenty: etcd at landscape line 446 and awesome-go line 1378; caddy at
landscape 384 and awesome-go 1163; nats-server at landscape 277 and
awesome-go 912; flannel at landscape 308 and awesome-go 993; containerd at
landscape 799 only; argo-cd at landscape 873 only; helm at landscape 821
only; gatekeeper at landscape 667 only; external-secrets at landscape 757
only; fzf at awesome-go 1937; restic at awesome-go 1922; goreleaser at
awesome-go 1772; viper at awesome-go 1781; testify at awesome-go 1965; gitea
at awesome-go 2346 only; jaeger at landscape 684 and awesome-go 2008; rook
at landscape 910 only; loki at landscape 463 only; nomad at landscape 62
only; cert-manager at landscape 241 only.

### The pins, and their standing

**Every SHA in the summary is provisional.** The registered revision is "the
default branch's HEAD at registration, recorded as a full SHA"
(`docs/decisions/PENDING-DECISIONS.md:#`). Revalidating a pin means
comparing it with the **remote** default-branch HEAD, not rereading the
clone: rereading an unchanged clone proves only its local SHA. That
comparison needs network and is the owner's step before the registration
commit lands. It has not been made by this draft.

If the remote comparison finds that a repository's default-branch HEAD has
moved, that section's evidence is re-read at the new SHA and reviewed again
before the registration commit. A pin is not corrected in place over
evidence gathered at the old one.

*Observed, batch 1.* `git rev-parse HEAD` in each of batch 1's five clones
returned exactly the SHA in the summary: etcd
`f061acd0902d489041448cdd19d71a345d27b9f5`, fzf
`33a3456921a17c53f42f8610783b6d379d652d3e`, restic
`5127c4abf921857fde4ae51f566c86028c8c2911`, viper
`528f7416c4b56a4948673984b190bf8713f0c3c4`, testify
`87a7b9d57689f6579db2da795ab8deeab29cb724`. No disagreement.

*Observed, batch 2.* The same command in each of batch 2's five clones
returned exactly the SHA in the summary: containerd
`3ea5bdbfbd9f25dd1720dd28552510c50bc85ca9`, caddy
`d588d5c8f0a48a44851a218bbfc3d6edc0e4be17`, goreleaser
`ccaac66e8d36f5ce989ea129314af17bc26e650e`, nats-server
`64dda80fdd87b41b2afcdc5faf5d846db6c189b0`, flannel
`0f70536f15f281279dab39fb9d575c646c7eea34`. No disagreement. Each clone is
shallow, and its `origin` remote names the repository in the summary.

*Observed, batch 3.* The same command in each of batch 3's five clones
returned exactly the SHA in the summary: argo-cd
`7f7a9dcf24b467f184e6194649977913028c6528`, gitea
`251e697b0a0f02118b9f167fa41095a626050786`, helm
`dc56a44fee5ac036807348bc48653bc93d714953`, gatekeeper
`1c9f9b6ed1b3d1bc6a9b22a044f520cc43c8f454`, external-secrets
`088f9e5ff057d35bd9f68779893b691abb948b33`. No disagreement. Each `origin`
remote names the repository in the summary.

*Observed, batch 4.* The same command in each of batch 4's five clones
returned exactly the SHA in the summary: rook
`b50d3d86efa83e7d2ddecac3c2b400fa1f11aa58`, loki
`7be2bb61a18df309321d351305e4b3066f0a3445`, nomad
`802823357fbaeb12d80d5407bcc04a914bdaa0fb`, cert-manager
`14cdf1b0a89afc5501b132e9265a90564fef91ee`, jaeger
`200047e6ccc68535b283714237f5621df67b9b97`. No disagreement. Each clone is
shallow, and its `origin` remote names the repository in the summary.

## Approval ledger

The standing of every batch 1 and batch 2 item, as relayed in the session
brief for batch 3, and of the batch 3 and 4 items since ruled. It replaces
the ledger relayed with batch 2. The corrections C1–C6 relayed with batch 4
change no approval status; the Nomad rulings N1 and N2 settle the four nomad
items listed below as owner rulings, not approvals of the draft's
proposals. No batch 3 or batch 4 proposal is approved.

**Approved by the owner:**

- etcd: class D; its module scope; its documented application-target
  universe of six; the release-archive selection rule choosing `etcd`,
  `etcdctl` and `etcdutl`; and the eleven category readings of the
  `package main` directories outside that universe;
- fzf, restic, viper and testify: their classes and their targets;
- batch 1's five "why it and not another" sentences, and batch 1's
  anticipated ownership assertions;
- containerd: class B, its primary designation `./cmd/containerd`, and the
  omission of the `api` module;
- batch 2's five "why it and not another" sentences;
- caddy, goreleaser, nats-server and flannel: class A, for flannel including
  the recorded distinction between `flanneld` and the deployment helper
  `install-conf`;
- the target patterns and module scopes of caddy (`./cmd/caddy`), goreleaser
  (`.`), nats-server (`.`) and flannel (`.`), each, in the owner's words,
  context-independent because the repository carries no `go.work` and the
  pattern names a package in the single module that owns it;
- no ownership assertion anticipated for batch 2. containerd's versioned,
  vendored `api` module is left unasserted. That choice does not by itself
  establish admission or comparability; those are checked at collection.

**Ruled by the owner, in the Nomad correction pass:**

- **N1.** nomad's plugin launcher, `plugins/shared/cmd/launcher`, is a
  documented runnable command; nomad is class B; and B over A, on that
  evidence. The draft's A-over-B comparison is withdrawn.
- **N2.** nomad's `tools` module is omitted from scope, on the roles its
  `GNUmakefile` gives `tools/missing` and `tools/cl-entry`.

**Ruled by the owner, 2026-10-10:**

- step 2 of the documented-main test, clarified; see
  [Conventions](#conventions). Its two illustrations, `etcdctl` counting
  and flannel's `install-conf` not counting, are approved readings; the
  ruling approves no other repository's reading. flannel's approved class A
  is re-expressed on that ground, with the class unchanged;
- **L1.** loki's `cmd/logline-util` qualifies at step 2;
- **L2.** loki's `tools/tsdb/index-analyzer` does not qualify.

**Ruled by the owner, 2026-10-11:**

- **L3.** loki's `operator/cmd/passthrough-gateway` qualifies at step 2:
  the repository presents it as a component in its own right. The owner
  reads passthrough mode's delegation of authentication and authorization
  as narrowing the Gateway's duties, not as reducing the executable to a
  setup step for another target; its documented gateway role, with the
  manifest that deploys it, supports counting it. The evidence is recorded
  in loki's section.
- the precedence among plausible classes: §14.3's preference applies, and
  a better-fit argument cannot override it; plausibility is owner judgement
  on recorded evidence, of which module count, a workspace file and the
  repository's own label are part, not automatic tests. See
  [Conventions](#conventions). It approves no repository-specific reading.
  It bears on any comparison that keeps a less-preferred class while
  calling a more-preferred one plausible, whether B or A is kept where D
  is plausible, or A where B is; the sections flag the comparisons found
  under it, an approved or ruled class stands, and a comparison not
  separately ruled stays a proposal.
- the three class A comparisons: restic's B is not plausible, its approved
  class A unchanged; gitea is class A, and B is not plausible; rook is
  class A, and neither B nor D is plausible. Each ground is recorded in its
  section, and the three flags are resolved. See
  [Conventions](#conventions). Not settled: the three sections' module
  scopes, target patterns, expected module sets and "why it and not
  another" sentences; testify's C-over-B comparison; and the flags of
  containerd, nomad, jaeger and external-secrets.
- containerd's three re-check readings and cert-manager's `acmesolver`:
  `ctr` qualifies at step 2, `containerd-stress` is excluded at step 1, the
  shim qualifies at step 2, and `acmesolver` does not qualify. Each ground
  is recorded where the reading is. See [Conventions](#conventions). It
  does not approve containerd's B-over-A comparison, and containerd's
  precedence flag, on its B-over-D comparison, stands; it settles none of
  containerd's B-over-D comparison, class-B
  target set or root-module scope, nor cert-manager's `startupapicheck` and
  `acmeprobe` readings, its class or the rest of its item.

L1, L2 and L3 settle those three readings only. loki's revised universe as
a whole, its class, selection rule, module scope, targets, expected module
sets and "why this repository" sentence remain proposals.

**Held by the owner:** etcd's target patterns, until its effective-context
values are measured.

**Not expressly ruled, and so still this draft's proposals:**

- etcd's comparison of D over A, and of D over B, recorded in its class
  section. The owner approved class D on R2's reasoning; the comparisons
  were not separately ruled, and approval of D does not approve them;
- the comparative reasons recorded for the other approved classes: testify
  C over B, containerd B over A and over D, caddy A over C; restic's A over
  B is ruled, above;
- the expected module set (`first_party_modules`) recorded for every target;
- the module statuses of fzf, restic, viper and testify, including viper's
  omission of `remote` and testify's omission of `_codegen`, and
  containerd's root module being in scope;
- containerd's class-B target set: the fifteen listed directories are a
  provisional inventory of `package main` directories, not an approved
  count of buildable targets;
- flannel's proposed B comparison, recorded in its class section: whether B
  remains plausible on the full record, and, if it does, what §14.3's
  preference for B over A then requires. The approved class A is unchanged;
- every proposal in batches 3 and 4, except the nomad matters N1 and N2
  settle: nomad's class, its launcher reading, its B-over-A reason and the
  omission of its `tools` module. nomad's target set, patterns, expected
  sets, primary designation, the statuses of its other modules, its B-over-D
  comparison and its other `main` readings remain proposals. loki's L1, L2
  and L3 readings are likewise settled, and nothing else of loki's. gitea's
  and rook's classes and comparisons are settled by the ruling on the
  three class A comparisons, and nothing else of theirs. cert-manager's
  `acmesolver` reading is settled by the ruling on containerd's three
  re-check readings and `acmesolver`.

**Rulings on batch 1, as relayed with batch 2** (R1–R6, kept for the
record):

- **R1.** etcd's documented application-target universe is six, not three:
  the three dump commands count, each having a README presenting it as
  something to install and run. Location under `tools/` does not by itself
  establish the internal-tooling exclusion. This does not widen etcd's
  module scope and does not change its class.
- **R2.** etcd's class D stands, with one of its two reasons struck: "D's
  rule carries ownership configuration" is not a distinguishing reason,
  because configuration is permitted wherever §14.4 permits it, not only in
  class D, since the owner's reversal of 2026-09-25. D is the owner's
  judgement on the remaining evidence, that the release components are
  separate modules.
- **R3.** The effective context is recorded as pending, not as values; see
  [Effective context](#effective-context-the-ruled-policy-values-pending).
- **R4.** The clarifying sentence on expected module sets and assertions;
  see
  [Expected module sets and assertions](#expected-module-sets-and-assertions).
- **R5.** Fix the second review's three non-blocking points: label as not
  measured the claim that no expected set for fzf, restic, viper or testify
  depends on the effective context; rewrap the over-long lines; and date the
  D21 sentence citing "the owner's brief".
- **R6.** etcd's target patterns are held, not approved, until R3's values
  are measured.

**Rulings relayed with batch 3:** the confirmed
[documented-main test](#conventions); the ledger above; containerd's
provisional target inventory; and repository weighting left open, now
recorded in the owner's words as how §14.4's sample clause is satisfied,
below.

**Ruled by the owner, relayed with batch 4** (corrections to batch 3, which
change no approval status):

- **C1.** gitea is not ruled out by its `toolchain go1.27.2` line; see its
  effective-context section. Moving the CI entry and the corpus pin to
  go1.27.2 is a separate decision, not made.
- **C2.** Separate modules may inform the owner's judgement about D; they
  are neither necessary nor sufficient for D. Another repository's reason
  is not controlling precedent: each comparison rests on its own
  repository's evidence.
- **C3.** argo-cd's class stays proposed, with A and B kept as plausible
  alternatives; B does not require documented `main` packages to share a
  module.
- **C4.** external-secrets' forty-two tag-constrained items are
  registration files, not modules or a measured surface.
- **C5.** fzf's outside-workspace caveat is kept and clarified; the
  context-independence approvals for caddy, goreleaser, nats-server and
  flannel are repository-specific. A possible mismatch in their approved
  wording is reported under
  [Open for the owner](#open-for-the-owner-not-proposals).
- **C6.** Presentation repairs.

### §14.4's sample clause — open

**Approved by the owner** as the note's wording, relayed with the Nomad
correction pass; the question it states stays open.

**Open: how §14.4's sample clause is satisfied.** §14.4 requires that
"Corpus statistics must prevent one monorepo from dominating the sample"
(`spec/depmag_spec.md:3097`). The mechanism is not chosen, and it is not
necessarily a weighting formula. §14.2's rates are a separate matter and
already specified: the pooled rate, the individual ratios, and the median,
whose resistance to "one large repository dominating"
(`spec/depmag_spec.md:2950`) answers §14.2's own rate-skew concern rather
than §14.4's sample concern, which the owner's fourth rulings distinguish.
Narrower points also open: a repository whose admitted targets have no
roots has no §14.2 ratio; that the per-repository sums run over admitted
targets follows from admission being per target but is not stated; and
§14.5's repository-aggregate package surface (`spec/depmag_spec.md:3137`)
has no specified combination method for a multi-target repository.
Provisional target counts are neither quotas nor weights. The method for
each is fixed before any result is seen, and where §14.4's answer bears on
admission it is fixed before admission begins.

## What each drafted section records

Ruling 4's nine items, as it states them: the name; the full 40-character
SHA; the §14.3 class A–D; the target under that class's rule; the
composition row; the repository's own stated purpose quoted verbatim; where
its `go.mod` sits; whether it vendors; and one sentence on why it and not
another for that row. Then what the rulings of 2026-10-09 add: the reason
for the proposed class over each other plausible class, where there is
more than one; the module inventory; per target the pattern, its working
directory and its expected module set; class C's designated module; class
D's documented target universe, subset and selection rule; the shape facts;
and anticipated ownership configuration. Then, by R3, the effective-context
policy with its values pending.

Two rules of §14.3 bear on every section. "Class D is assigned by owner
judgement on recorded evidence" (`spec/depmag_spec.md:2999`), and where more
than one class is plausible the registration records "the reason for
choosing it over each other plausible class"
(`spec/depmag_spec.md:3003–3004`).
A historical formulation, kept for the record: the third rulings counted a
`main` package for class purposes only where the repository's own
documentation "presents it as something to run; examples, benchmarks,
test helpers and internal tooling do not"
(`docs/decisions/PENDING-DECISIONS.md:#`). The owner's ruling of 2026-10-10
clarified and superseded that as the general test. The current rule is the
two-step test under [Conventions](#conventions), and only that.

**Ownership configuration is recorded only as anticipated.** In-repository
`require` and `replace` lines do not establish that a package is reached, or
that a module classifies `local`, because §3.1 is headed "The package graph is
authoritative" (`spec/depmag_spec.md:336`). Each section therefore records
the assertions this draft anticipates with the static evidence that suggests
them, and states that the need is not established. No configuration file is
written and no digest is recorded: a digest is recorded when bytes exist,
and under the third rulings "a configuration may be written after
measurement reveals the need" (`docs/decisions/PENDING-DECISIONS.md:#`).
The class defaults the anticipations rest on are §4.3's: a module that is
another workspace member is `local` by default, "workspace membership ≠
ownership" (`spec/depmag_spec.md:622`), and so is a `replace` to a
"directory inside the analysis root" (`spec/depmag_spec.md:623`).

### Expected module sets and assertions

**Approved by the owner (R4).** The expected module set recorded for a
target is its `first_party_modules`, "§4.3.1's set, the modules owning a
matched package" (`spec/depmag_spec.md:2076–2077`). An assertion for a
sibling module owning no matched package of that target can change that
module's classification but cannot change the target's
`first_party_modules` set. A `first-party` assertion for a module owning
matched target packages changes nothing; an `external` assertion for it is
invalid, the transition table giving "exit 2" (`spec/depmag_spec.md:673`),
because "the module owns packages this target matched, and no assertion
makes that untrue" (`spec/depmag_spec.md:675–676`). Neither changes which
modules own the matched packages. In every section, the expected set and any
anticipated assertions are therefore recorded separately.

### Effective context: the ruled policy, values pending

**Ruled by the owner (R3).** §2.2 defines a result by its target and "the
context after merging command-line flags with the inherited environment,
not the flags alone" (`spec/depmag_spec.md:140–141`), and lists workspace
mode as "go.work in effect" (`:153`), not as a `go.work` being present. So
neither vendoring nor the presence of a `go.work` fixes a value, and no
value is read here with `go env`.

The ruled default policy, applied to every target in every drafted section:

| Input | Ruled default policy |
|---|---|
| `GOOS`, `GOARCH` | the collection host's |
| cgo | as the toolchain defaults it |
| build tags | none |
| test policy | `tests=exclude` |
| toolchain | pinned at go1.27.1 |
| module mode | from the build context |
| workspace mode | the workspace setting in effect |

**The values themselves are pending the owner's measurement on the
collection host.** No value in this file is measured. Each section records
beside the policy, as observed, the shape facts bearing on it: whether the
repository vendors, and whether a `go.work` exists, with its `use` list.
Where a repository's own build uses build tags or a toolchain line that
differs from the policy, the section records that too, as observed. Where a
section says what an expected set or a target list would be under a
particular value, that is an inference about the Go command's rules, not a
measurement.

## etcd-io/etcd

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `etcd-io/etcd` | owner's |
| SHA | `f061acd0902d489041448cdd19d71a345d27b9f5` (provisional) | observed locally |
| §14.3 class | D — monorepo / workspace | **Approved by the owner** |
| Targets | `./server`, `./etcdctl`, `./etcdutl`, each from the repository root | *Proposed*; **Held by the owner** |
| Composition row | services / APIs | owner's |
| Origin pool | landscape; appears in both pools, landscape is the owner's choice | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | fourteen, root included; root `go.mod` at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** etcd at f061acd0, `README.md`, line 21: "etcd
is a distributed reliable key-value store for the most critical data of a
distributed system, with a focus on being:". Line 23 of the same file, the
first item of that list: "* *Simple*: well-defined, user-facing API (gRPC)".
The row is the owner's; these are the repository's words bearing on it, and
they support a service exposing an API.

**Why it and not another — Approved by the owner.** etcd states its purpose
as a store serving a user-facing gRPC API, and ships that service as three
release binaries in three modules of one workspace, so it brings a class-D
shape into the services row in the repository's own build terms.

### Shape facts (observed)

- **`go.work`: present** at the repository root. Line 1 reads
  `// This is a generated file. Do not edit directly.`; line 3 `go 1.27`;
  line 5 `toolchain go1.27.1`. Its `use` block, lines 7–22, names fourteen
  directories: `.`, `./api`, `./cache`, `./client/pkg`, `./client/v3`,
  `./etcdctl`, `./etcdutl`, `./pkg`, `./server`, `./tests`,
  `./tests/antithesis/pkg`, `./tools/mod`, `./tools/rw-heatmaps`,
  `./tools/testgrid-analysis`. That list is the same fourteen directories as
  the `go.mod` files below.
- **Workspace escape (§14.3).** Every `use` entry is a relative path inside
  the tree. `find . -type l` finds eleven symbolic links, all of them
  `example*_test.go` files under `client/v3` and `client/v3/concurrency`;
  none is a `use` directory or an ancestor of one. On these facts no `use`
  module lies outside the pinned tree, which is the condition under which
  §14.3 rules a candidate out: "a path that escapes the tree through a
  symbolic link" (`spec/depmag_spec.md:3008–3009`) included. This was read
  with `find` and the `use` block, not resolved by the Go command.
- **Vendoring: none.** `vendor/modules.txt` is absent.
- **`go` directives.** Every one of the fourteen `go.mod` files has `go 1.27`
  at line 3 and `toolchain go1.27.1` at line 5.
- **In-repo `replace` directives**, by
  `grep -nE '=>[[:space:]]*(\.|/)'`, at the lines of each file:
  - root `go.mod`, lines 8–16: `api`, `cache`, `client/pkg`, `client/v3`,
    `etcdctl`, `etcdutl`, `pkg`, `server`, `tests` (nine);
  - `server/go.mod`, lines 78–81: `api`, `client/pkg`, `client/v3`, `pkg`;
  - `etcdctl/go.mod`, lines 51–54: `api`, `client/pkg`, `client/v3`, `pkg`;
  - `etcdutl/go.mod`, lines 8–12: `api`, `client/pkg`, `client/v3`, `pkg`,
    `server`;
  - `client/v3/go.mod`, lines 42–43: `api`, `client/pkg`;
  - `cache/go.mod`, lines 33–35: `api`, `client/pkg`, `client/v3`;
  - `pkg/go.mod`, line 32: `client/pkg`;
  - `tests/go.mod`, lines 8–15: `api`, `cache`, `client/pkg`, `client/v3`,
    `etcdctl`, `etcdutl`, `pkg`, `server`;
  - `api`, `client/pkg`, `tests/antithesis/pkg`, `tools/mod`,
    `tools/rw-heatmaps`, `tools/testgrid-analysis`: none.
- **Directories declaring `package main`: seventeen**, assigned to the
  nearest enclosing `go.mod`:
  - root module (nine): `contrib/lock/client`, `contrib/lock/storage`,
    `tools/benchmark`, `tools/check-grpc-experimental`,
    `tools/etcd-dump-db`, `tools/etcd-dump-logs`, `tools/etcd-dump-metrics`,
    `tools/local-tester/bridge`, `tools/proto-annotations`;
  - `server` module: `server`;
  - `etcdctl` module: `etcdctl`;
  - `etcdutl` module: `etcdutl`;
  - `tests` module (three): `tests/antithesis/test-template/entrypoint`,
    `tests/antithesis/test-template/robustness/finally`,
    `tests/antithesis/test-template/robustness/traffic`;
  - `tools/rw-heatmaps` module: `tools/rw-heatmaps`;
  - `tools/testgrid-analysis` module: `tools/testgrid-analysis`.

  The repository root itself declares no `package main`: its one Go file,
  `dummy.go`, declares `package main_test`, and lines 17–18 give its
  purpose: "MainTest package makes sure these packages stay as dependencies
  of the root module (e.g. for sake of 'bom' generation)." (etcd at
  f061acd0, `dummy.go`, lines 17–18, the `//` markers dropped).

### Module inventory

Observed: the fourteen `go.mod` files, module paths and directives. Status
and reason: **Approved by the owner** (etcd's module scope). Each group is
defined by a path rule or an explicit list checkable from the pinned tree,
and the groups reconcile to fourteen.

| Group | Rule defining it | Count | `go.mod` location → module path | Status | Reason |
|---|---|---|---|---|---|
| Release binaries | the three modules whose directory is a `cd` target of `etcd_build` in `scripts/build_lib.sh` | 3 | `server/go.mod` → `go.etcd.io/etcd/server/v3`; `etcdctl/go.mod` → `go.etcd.io/etcd/etcdctl/v3`; `etcdutl/go.mod` → `go.etcd.io/etcd/etcdutl/v3` | in scope | each owns one of the three selected targets |
| Libraries | explicit list; each holds no directory declaring `package main` | 5 | `api/go.mod` → `go.etcd.io/etcd/api/v3`; `cache/go.mod` → `go.etcd.io/etcd/cache/v3`; `client/pkg/go.mod` → `go.etcd.io/etcd/client/pkg/v3`; `client/v3/go.mod` → `go.etcd.io/etcd/client/v3`; `pkg/go.mod` → `go.etcd.io/etcd/pkg/v3` | omitted | no application target: no `package main` directory. Four of the five are listed in the README's API documentation list, at lines 49, 50, 51 and 53; `cache` is not listed there |
| Root | the root `go.mod` | 1 | `go.mod` → `go.etcd.io/etcd/v3` | omitted | owns no selected target. Of its nine `package main` directories, three are the dump commands, members of the universe omitted by the approved selection rule, so not targets; the other six are benchmark, verification and test tools and an executable example, outside the universe below. `dummy.go` states the module exists to keep dependencies for "'bom' generation" |
| Tests | `go.mod` files under `tests/` | 2 | `tests/go.mod` → `go.etcd.io/etcd/tests/v3`; `tests/antithesis/pkg/go.mod` → `go.etcd.io/etcd/tests/v3/pkg` | omitted | test modules; the three `main` directories under `tests/antithesis/test-template` are test harness entry points, which the third rulings exclude as test helpers. `tests/antithesis/README.md`, line 3: "This document describes the etcd test integration with [Antithesis]." |
| Tools | `go.mod` files under `tools/` | 3 | `tools/mod/go.mod` → `go.etcd.io/etcd/tools/v3`; `tools/rw-heatmaps/go.mod` → `go.etcd.io/etcd/tools/rw-heatmaps/v3`; `tools/testgrid-analysis/go.mod` → `go.etcd.io/etcd/tools/testgrid-analysis/v3` | omitted | owns no selected target: `tools/mod` holds no `package main`; `tools/rw-heatmaps` is a benchmark, its README at line 3 calling it "the mixed read/write performance evaluation tool for etcd clusters"; `tools/testgrid-analysis` is CI measurement tooling, run by `scripts/measure-testgrid-flakiness.sh`, line 26: `pushd ./tools/testgrid-analysis` |

3 + 5 + 1 + 2 + 3 = 14, the full inventory. No exceptions.

Under R1, widening the universe does not widen this scope. That the scope
rule puts each target's expected owning modules in scope, and an omitted
universe member is not a target, is this draft's reading of why; the rule
itself is the 2026-10-09 ruling's. Omission from scope is a statement about
where targets are drawn from, not an ownership classification. Four of the
omitted libraries are the modules the anticipated configuration below would
assert first-party.

### Class: D

**Approved by the owner (R2): class D**, as the owner's judgement on the
recorded evidence that the release components are separate modules.

**The evidence, observed.**

- The release ships three binaries. etcd at f061acd0,
  `scripts/build-binary.sh`, line 55: `for bin in etcd etcdctl etcdutl; do`,
  the loop copying each into the release directory. `Dockerfile`, lines 7–9,
  `ADD` the same three into `/usr/local/bin/`.
- They are built from three module directories. `scripts/build_lib.sh`,
  function `etcd_build` from line 37, enters `./server` (line 43),
  `./etcdutl` (line 57) and `./etcdctl` (line 69), and builds `.` in each,
  writing `etcd`, `etcdutl` and `etcdctl`.
- Each of the two clients is presented as a tool in its own right.
  `etcdctl/README.md`, line 6: "`etcdctl` is a command line client for
  [etcd][etcd]." `etcdutl/README.md`, line 3: "`etcdutl` is a command line
  administration utility for [etcd][etcd]." `README.md`, line 32: "See
  [etcdctl][etcdctl] for a simple command line client."
- The repository is a fourteen-module workspace with in-repo `replace`
  directives in eight of the fourteen `go.mod` files (shape facts above), and
  the README's documentation section lists its modules separately, lines
  49–55, `go.etcd.io/etcd/api/v3` through `go.etcd.io/etcd/server/v3`. Line
  54 of that list names `go.etcd.io/etcd/raft/v3`, which has no directory or
  `go.mod` in this tree.

**The comparison the draft offered — *Proposed*, not separately ruled.**
The owner approved D on R2's reasoning; approval of D does not approve this
comparison. *Over A:* the `Dockerfile`'s default command, line 17, is
`CMD ["/usr/local/bin/etcd"]`, which could single out `etcd`; but the
release archive and the image both carry three binaries, and two of them
have their own READMEs presenting them as tools to run. *Over B:* B and D
would register the same three targets, since each in-scope module holds
exactly one `package main` directory; what separates them is the component
structure, each binary being its own module in a fourteen-module workspace,
versioned and documented separately, reaching sibling modules through
in-repo `replace` directives. A root `go.work` is evidence for D and never
decides it. *C is not plausible:* the release product is the three
binaries.

**Struck by the owner (R2):** the draft gave a second reason for D over B,
that D "is the class whose rule carries ownership configuration". It is not
a distinguishing reason: configuration is permitted wherever §14.4 permits
it, not only in class D, since the owner's reversal of 2026-09-25.

### Class D: documented application-target universe, subset and rule

**Sources read.** `scripts/build-binary.sh` (release packaging, line 55);
`Dockerfile` (lines 7–9, 17); `scripts/build_lib.sh` (`etcd_build`, lines
37–88; `tools_build`, lines 90–108); `scripts/build.sh`, line 26, which runs
`etcd_build` only; `scripts/build_tools.sh`, line 21, which runs `tools_build`;
`README.md`; `etcdctl/README.md`; `etcdutl/README.md`; the README of each
`tools/` and `contrib/` directory that has one.

**Universe — Approved by the owner (R1): six documented application
targets.**

| Universe member | `package main` directory | Owning module | Selected |
|---|---|---|---|
| `etcd` | `server` | `go.etcd.io/etcd/server/v3` | yes |
| `etcdctl` | `etcdctl` | `go.etcd.io/etcd/etcdctl/v3` | yes |
| `etcdutl` | `etcdutl` | `go.etcd.io/etcd/etcdutl/v3` | yes |
| `etcd-dump-db` | `tools/etcd-dump-db` | `go.etcd.io/etcd/v3` | no — omitted by name |
| `etcd-dump-logs` | `tools/etcd-dump-logs` | `go.etcd.io/etcd/v3` | no — omitted by name |
| `etcd-dump-metrics` | `tools/etcd-dump-metrics` | `go.etcd.io/etcd/v3` | no — omitted by name |

The three dump commands are in the universe by R1, and by step 2 of the
documented-main test: no step-1 category is established for them, and each
README presents the command as something to install and run, observed:
`tools/etcd-dump-db/README.md` has `## Installation` at line 5 and
`$ go install -v ./tools/etcd-dump-db` at line 10;
`tools/etcd-dump-logs/README.md` has the same heading at line 5 and
`$ go install -v ./tools/etcd-dump-logs` at line 10;
`tools/etcd-dump-metrics/README.md` has it at line 5 and
`$ go install -v ./tools/etcd-dump-metrics` at line 10. Their purposes, line
3 of each: "`etcd-dump-db` inspects etcd db files."; "`etcd-dump-logs` dumps
the log from data directory."; "`etcd-dump-metrics` provides metrics for the
latest main branch, a given endpoint, or version.".

**Selection rule — Approved by the owner (R1).** The targets are the
binaries the release archive packages, in the repository's own words
`for bin in etcd etcdctl etcdutl` (`scripts/build-binary.sh`, line 55). The
rule selects `etcd`, `etcdctl` and `etcdutl`, and omits the three members of
the universe that the release archive does not package: `etcd-dump-db`,
`etcd-dump-logs` and `etcd-dump-metrics`. None of the three is in the
release archive; two of them, `tools/etcd-dump-db` and
`tools/etcd-dump-logs`, are built separately by `tools_build`
(`scripts/build_lib.sh`, lines 93–96), and `tools/etcd-dump-metrics`
appears in no script under `scripts/`.

**`package main` directories outside the universe — Approved by the owner
(the eleven category readings).** All seventeen directories are accounted
for: six in the universe, eleven here, each excluded at step 1 on positive
evidence of its role.

- *Benchmarks:* `tools/benchmark` — `tools/benchmark/README.md`, line 3:
  "`etcd/tools/benchmark` is the official benchmarking tool for etcd
  clusters."; `tools/rw-heatmaps` — line 3 of its README, quoted in the
  inventory. Both READMEs also carry an `## Installation` heading at line 5;
  under the documented-main test an established benchmark role excludes
  them regardless.
- *Internal tooling, verification and CI:* each is run by a repository
  script whose name states the role. `tools/check-grpc-experimental` is the
  tool of `scripts/verify_grpc_experimental.sh`, which at line 11 sets
  `TOOL_SRC="${ETCD_ROOT_DIR}/tools/check-grpc-experimental"`;
  `tools/proto-annotations` is run by `scripts/verify_proto_annotations.sh`,
  line 24, and `scripts/update_proto_annotations.sh`, line 25, each
  `go run ./tools/proto-annotations/main.go` with an `etcd_version`
  annotation argument; `tools/testgrid-analysis` is run by
  `scripts/measure-testgrid-flakiness.sh`, line 26,
  `pushd ./tools/testgrid-analysis`, the script of the workflow
  `.github/workflows/measure-testgrid-flakiness.yaml`, whose line 2 reads
  `name: Measure TestGrid Flakiness`.
- *Test helpers:* `tools/local-tester/bridge` —
  `tools/local-tester/README.md`, line 4, says the local tester "is now
  deprecated in favor of our much more comprehensive [robustness testing
  suite]"; the three `tests/antithesis/test-template` directories, harness
  entry points of the test integration `tests/antithesis/README.md`, line 3,
  describes.
- *Examples:* `contrib/lock/client` and `contrib/lock/storage` —
  `contrib/lock/README.md`, line 2: "This directory provides an executable
  example of the scenarios described in [the article by Martin
  Kleppmann][fencing]."

### Targets — *Proposed*; **Held by the owner** (R6)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `etcd` | repository root | `./server` | `go.etcd.io/etcd/server/v3` |
| `etcdctl` | repository root | `./etcdctl` | `go.etcd.io/etcd/etcdctl/v3` |
| `etcdutl` | repository root | `./etcdutl` | `go.etcd.io/etcd/etcdutl/v3` |

**Held, not approved,** until the effective-context values are measured.
Each pattern names one directory, which is the root package of the module
in the last column, so each target is expected to match packages of that
one module only.

These expectations depend on the workspace setting, whose value is pending.
They assume a workspace in effect with the root `go.work` as its file, found
from the repository root. If no workspace were in effect, the root module
would be the only main module and the three directories would belong to
other modules, so the patterns would not resolve from the root as
registered. That is an inference about the Go command's module rule, not a
measurement. The repository's own build runs `go build .` from inside each
module directory instead (`scripts/build_lib.sh`, lines 43, 57, 69). This
draft proposes the root-relative spelling because it follows the pilot and
gives three distinct `target` strings, where the build script's spelling
would record `.` three times. Resolution against these expectations is
§14.4's collection-time preflight.

### Effective context — values PENDING

Policy: R3's ruled default policy, for each of the three targets. Shape facts
bearing on it, observed: no `vendor/modules.txt`; a `go.work` at the
repository root with the fourteen-entry `use` list above. Values: **pending
the owner's measurement on the collection host.** The held patterns above
depend on the workspace value.

### Ownership configuration — ANTICIPATED, not established

**Approved by the owner** as batch 1's anticipated assertions. Approval
records the anticipation; **the need is still not established.** Whether any
target reaches these modules is decided by the package graph at collection,
not by `go.mod` lines. Under R4, none of these assertions would change any
target's expected module set: each names a module owning no matched package
of that target.

| Target | Modules anticipated to need a `first-party` assertion | Static evidence |
|---|---|---|
| `./server` | `go.etcd.io/etcd/api/v3`, `go.etcd.io/etcd/client/pkg/v3`, `go.etcd.io/etcd/client/v3`, `go.etcd.io/etcd/pkg/v3` | in-repo `replace` lines in `server/go.mod`, lines 78–81; all four are also `use` members |
| `./etcdctl` | the same four | `etcdctl/go.mod`, lines 51–54 |
| `./etcdutl` | the same four, and `go.etcd.io/etcd/server/v3` | `etcdutl/go.mod`, lines 8–12 |

Without an assertion, each of these would be `local` by §4.3's defaults if
reached, as a workspace member and as an in-repo replacement. Whether
asserting them first-party is derivable from the repository's structure,
the owner's reproducibility test, is for the owner. No configuration is
written and no digest is recorded.

## junegunn/fzf

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `junegunn/fzf` | owner's |
| SHA | `33a3456921a17c53f42f8610783b6d379d652d3e` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | **Approved by the owner** |
| Target | `.` from the repository root | **Approved by the owner** |
| Composition row | CLI tools | owner's |
| Origin pool | awesome-go (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** fzf at 33a34569, `README.md`, line 28: "fzf is
a general-purpose command-line fuzzy finder and an interactive terminal
toolkit."

**Why it and not another — Approved by the owner.** fzf calls itself a
command-line tool and is "Distributed as a single binary" (`README.md`, line
40), with one module and one `package main` directory, so it gives the CLI
row the plainest class-A shape.

### Shape facts (observed)

- **`go.mod`:** one, `go.mod` at the root; module `github.com/junegunn/fzf`
  (line 1); `go 1.23.0` (line 20); no `toolchain` line.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none; `go.mod` has no `=>` line.
- **Directories declaring `package main`:** one, the repository root
  (`main.go`).
- **Symbolic links:** none.

### Module inventory

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/junegunn/fzf` | in scope | the only module; owns the target |

One module; no groups.

### Class: A

**Approved by the owner: class A.** Only A is plausible: there is one
`package main` directory, so B has nothing to choose among; there is no
workspace and one module, so D has no components; and the repository's
product is an executable, not a library for import.

**Evidence, observed.** `README.md`, line 40: "- **Portable** // Distributed
as a single binary for easy installation". `.goreleaser.yml`, lines 9–10,
declares one build, `id: fzf`, with no `main` field; that GoReleaser then
builds the root package is the tool's default, an inference from its
documentation, not read from this repository. The `Makefile` hands release
builds to GoReleaser: its `build` target, lines 127–128, runs
`goreleaser build --clean --snapshot --skip=post-hooks`, and its `release`
target, from line 143, runs at line 174
`goreleaser --clean --release-notes tmp/release-note`. Its local builds, for
example line 190, run `$(GO) build $(BUILD_FLAGS) -o $@` from the repository
root, which builds the root package.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `fzf` | repository root | `.` | `github.com/junegunn/fzf` |

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.** That the expected set above
does not depend on those values is an inference from the shape facts, **not
measured**. The caveat, kept: whether the pattern resolves as registered
depends on the eventual effective workspace setting. A `go.work` outside the
repository in effect, for example one named by `GOWORK`, would change which
modules are main modules, and the pattern might then not resolve as
registered. The caveat is about resolution under that setting; it is not
evidence that a matched root package would belong to a different module.
The owner's context-independence approvals for caddy, goreleaser,
nats-server and flannel are repository-specific and are not extended to
fzf.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated. There is one module, no
workspace and no in-repo `replace`, so no static evidence suggests a `local`
module. Not established either way before collection.

## restic/restic

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `restic/restic` | owner's |
| SHA | `5127c4abf921857fde4ae51f566c86028c8c2911` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | **Approved by the owner** |
| Target | `./cmd/restic` from the repository root | **Approved by the owner** |
| Composition row | CLI tools | owner's |
| Origin pool | awesome-go (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** restic at 5127c4ab, `README.md`, line 7:
"restic is a backup program that is fast, efficient and secure. It supports
the three major operating systems (Linux, macOS, Windows) and a few smaller
ones (FreeBSD, OpenBSD)." Lines 18 and 27 show it run as a command,
`$ restic init --repo /tmp/backup` and
`$ restic --repo /tmp/backup backup ~/work`.

**Why it and not another — Approved by the owner.** restic is a command-line
backup program whose own build script names a single main package, and its
root module also holds release-tooling `main` packages, so it gives the CLI
row an A case in which the third rulings' tooling exclusion is exercised
rather than vacuous.

### Shape facts (observed)

- **`go.mod`:** one, at the root; module `github.com/restic/restic`
  (line 1); `go 1.25.8` (line 3); `toolchain go1.25.10` (line 5).
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none; `go.mod` has no `=>` line.
- **Directories declaring `package main`: four**, all in the root module:
  `.` (`build.go`), `cmd/restic`, `helpers/build-release-binaries`,
  `helpers/prepare-release`. `build.go` carries `//go:build ignore_build_go`
  at line 38.
- **Symbolic links:** none.

### Module inventory

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/restic/restic` | in scope | the only module; owns the target |

One module; no groups.

### Class: A, and why not B

**Approved by the owner: class A.** **Ruled by the owner, 2026-10-11: B is
not plausible.** The repository presents and ships one application:
`build.go` is a build driver for end users that builds `./cmd/restic`, and
`helpers/build-release-binaries` and `helpers/prepare-release` are release
automation in the repository's own words. The evidence:

- `build.go` is the build driver. Its comment, lines 3–4: "This program aims
  to make building Go programs for end users easier by just calling it with
  `go run`, without having to setup a GOPATH." It builds one package,
  configured at line 57: `Main:      "./cmd/restic",             // package
  name for the main package`, with the executable named `restic` at line 55.
- `helpers/build-release-binaries` and `helpers/prepare-release` are release
  tooling in the repository's own words. `doc/developer_information.rst`,
  line 96, describes the release build container's default command, "which
  starts ``helpers/build-release-binaries/main.go``", and lines 166–167 say:
  "Publishing a new release of restic requires many different steps. We've
  automated this in the Go program ``helpers/prepare-release/main.go``".

**Evidence for A, observed.** `build.go`, line 57, as above. `Makefile`,
lines 5–6: target `restic` runs `go run build.go`. `docker/Dockerfile`,
line 10, `RUN go run build.go`, and line 14 copies the one resulting
`restic` binary into `/usr/bin`. `doc/020_installation.rst`, line 322,
documents `$ go run build.go` as the build from source.

D is not plausible: one module, no workspace. C is not: the product is an
executable.

The precedence flag of 2026-10-11 on this comparison is resolved by the
owner's ruling on the three class A comparisons; see
[Conventions](#conventions).

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `restic` | repository root | `./cmd/restic` | `github.com/restic/restic` |

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.** That the expected set above
does not depend on those values is an inference from the shape facts,
**not measured**.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: one module, no workspace, no
in-repo `replace`. Not established either way before collection.

## spf13/viper

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `spf13/viper` | owner's |
| SHA | `528f7416c4b56a4948673984b190bf8713f0c3c4` (provisional) | observed locally |
| §14.3 class | C — library, `library_aggregate` | **Approved by the owner** |
| Target | `./...` from the root module's directory, the repository root | **Approved by the owner** |
| Composition row | libraries | owner's |
| Origin pool | awesome-go (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | two: the root, and `remote/go.mod` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** viper at 528f7416, `README.md`, lines 50–53:
"Viper is a complete configuration solution for Go applications including
[12-Factor apps](https://12factor.net/#the_twelve_factors). It is designed
to work within any application, and can handle all types of configuration
needs and formats." Line 20: "**Go configuration with fangs!**". Line 42,
the install instruction: `go get github.com/spf13/viper`.

**Why it and not another — Approved by the owner.** viper is a configuration
library imported by applications, with a root module the README installs and
a second, optional module for remote stores, so it exercises §14.3 C's
one-designated-module rule on a repository where the documentation itself
distinguishes the two.

### Shape facts (observed)

- **`go.mod` files: two.**
  - `go.mod`: module `github.com/spf13/viper` (line 1), `go 1.23.0`
    (line 3), no `toolchain` line, no `=>` line.
  - `remote/go.mod`: module `github.com/spf13/viper/remote` (line 1),
    `go 1.23.8` (line 3), `replace github.com/spf13/viper => ../` (line 5),
    and it requires `github.com/spf13/viper v1.21.0` (line 9).
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** one, `remote/go.mod` line 5, pointing at the root.
- **Directories declaring `package main`:** none.
- **Symbolic links:** none.

### Module inventory and class C designation

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/spf13/viper` | in scope — **designated** | the module the README installs |
| `remote/go.mod` | `github.com/spf13/viper/remote` | omitted | §14.3 C registers "one designated in-scope module per repository"; the documentation presents this module as an optional add-on, not the library |

Two modules; no groups. The approved target, `./...` from the repository
root, is run from the root module's directory; the omission of `remote` was
not separately ruled and stays *Proposed*.

**Basis for the designation, observed; the reading *Proposed*.** The
documentation distinguishes the two, so §14.3 C's tie-break is not needed. The
install section gives the root: `README.md`, line 42,
`go get github.com/spf13/viper`. The remote module is presented as optional:
line 362, "To enable remote support in Viper, do a blank import of the
`viper/remote`", continuing at line 363 "package.", and `remote.go` in the
root, line 203, returns an error telling the user to "Enable the remote
features by doing a blank import of the viper/remote package".

### Class: C

**Approved by the owner: class C.** Only C is plausible: no directory
declares `package main`, so A and B have no executable, and two modules with
no workspace, one of them an optional add-on, give D no components. Class C
analyses "`./...`, labelled `library_aggregate`".

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `library_aggregate` | repository root, the designated module's directory | `./...` | `github.com/spf13/viper` |

The expected set excludes `github.com/spf13/viper/remote`: `remote/` holds
its own `go.mod`, and `./...` does not descend into a nested module. That is
the Go command's pattern rule, not measured here; the preflight checks it.

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.** That the expected set above
does not depend on those values is an inference from the shape facts,
**not measured**.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated for the designated module: the
root `go.mod` has no `replace` and does not require
`github.com/spf13/viper/remote`, and there is no workspace. The in-repo
`replace` in `remote/go.mod` belongs to an omitted module and does not bear
on the root's build. Not established either way before collection.

## stretchr/testify

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `stretchr/testify` | owner's |
| SHA | `87a7b9d57689f6579db2da795ab8deeab29cb724` (provisional) | observed locally |
| §14.3 class | C — library, `library_aggregate` | **Approved by the owner** |
| Target | `./...` from the root module's directory, the repository root | **Approved by the owner** |
| Composition row | libraries | owner's |
| Origin pool | awesome-go (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | two: the root, and `_codegen/go.mod` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** testify at 87a7b9d5, `README.md`, line 10: "Go
code (golang) set of packages that provide many tools for testifying that
your code will behave as you intend." Line 308, the install instruction:
`go get github.com/stretchr/testify`.

**Why it and not another — Approved by the owner.** testify is a
test-assertion library consumed by import, whose second module is a code
generator that the repository runs from `go:generate` directives, so it
exercises the designated-module rule on a peer module that is tooling
rather than a second library.

### Shape facts (observed)

- **`go.mod` files: two.**
  - `go.mod`: module `github.com/stretchr/testify` (line 1), `go 1.17`
    (line 5), no `toolchain` line, no `=>` line.
  - `_codegen/go.mod`: module `github.com/stretchr/testify/_codegen`
    (line 1), `go 1.11` (line 3), no `=>` line.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none.
- **Directories declaring `package main`: two.** `_codegen`, in its own
  module; `_readme-gofmt`, which has no `go.mod` and so lies in the root
  module's tree, its `main.go` carrying `//go:build go1.21` at line 1.
- **Symbolic links:** none.

### Module inventory and class C designation

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/stretchr/testify` | in scope — **designated** | the module the README installs |
| `_codegen/go.mod` | `github.com/stretchr/testify/_codegen` | omitted | §14.3 C registers "one designated in-scope module per repository"; the repository uses this module as a code generator, not as a library |

Two modules; no groups. The approved target, `./...` from the repository
root, is run from the root module's directory; the omission of `_codegen`
was not separately ruled and stays *Proposed*.

**Basis for the designation, observed; the reading *Proposed*.** The
documentation distinguishes the two, so §14.3 C's tie-break is not needed.
`README.md`, line 308:
`go get github.com/stretchr/testify`. `_codegen` is invoked by
`go:generate` directives, for example `assert/assertions.go`, line 26:
`//go:generate sh -c "cd ../_codegen && go build && cd - && ../_codegen/_codegen -output-package=assert -template=assertion_format.go.tmpl"`.
`README.md`, line 357, says "Code generation is used."

### Class: C, and why not B

**Approved by the owner: class C.** The comparison with B below was offered
with the proposal and is *Proposed*, not separately ruled. B is plausible on
the count of two `package main` directories. It is not preferred because
step 1 of the documented-main test excludes both on positive evidence of an
internal-tooling role: `_codegen` is the code generator above, and
`_readme-gofmt` is a formatter for the README's code, in its own words at
`_readme-gofmt/main.go`, line 27: "Command readme-gofmt applies 'gofmt -s'
to all Go block in README.md.", and it is run by the repository's CI script,
`.ci.gofmt.sh`, line 11: `go run ./_readme-gofmt/main.go`. A has no
documented executable; D has no components.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `library_aggregate` | repository root, the designated module's directory | `./...` | `github.com/stretchr/testify` |

The expected set excludes `_codegen`, which is a nested module, and the
`./...` pattern also skips directories whose names begin with `_`, so it is
expected to match no package of `_codegen` or `_readme-gofmt`. Both are the
Go command's pattern rules, not measured here; the preflight checks them.

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.** That the expected set above
does not depend on those values is an inference from the shape facts,
**not measured**.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: no workspace, no in-repo
`replace`, and the designated module does not require `_codegen`. Not
established either way before collection.

## containerd/containerd

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `containerd/containerd` | owner's |
| SHA | `3ea5bdbfbd9f25dd1720dd28552510c50bc85ca9` (provisional) | observed locally |
| §14.3 class | B — multiple binaries | **Approved by the owner** |
| Targets | a provisional inventory of fifteen `package main` directories of the root module, listed below | *Proposed*; provisional |
| Primary | `./cmd/containerd` | **Approved by the owner** |
| Composition row | multi-binary or monorepo | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | two: the root, and `api/go.mod` | observed |
| Vendors | yes: `vendor/modules.txt` present | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** containerd at 3ea5bdbf, `README.md`, line 11:
"containerd is an industry-standard container runtime with an emphasis on
simplicity, robustness, and portability. It is available as a daemon for
Linux and Windows, which can manage the complete container lifecycle of its
host system: image transfer and storage, container execution and
supervision, low-level storage and network attachments, etc." Line 15:
"containerd is designed to be embedded into a larger system, rather than
being used directly by developers or end-users."

**Why it and not another — Approved by the owner.** containerd's release
archive packs several binaries built from one module, beside a second,
separately released API module, so it brings to the multi-binary row a
class-B shape whose enumeration covers shipped binaries and in-tree tooling
alike.

### Shape facts (observed)

- **`go.mod` files: two.**
  - `go.mod`: module `github.com/containerd/containerd/v2` (line 1),
    `go 1.27.0` (line 3), no `toolchain` line, no `replace` directive. It
    requires `github.com/containerd/containerd/api v1.12.0` (line 15), the
    in-repository API module's path, at a version.
  - `api/go.mod`: module `github.com/containerd/containerd/api` (line 1),
    `go 1.25.0` (line 3), no `=>` line.
- **`go.work`:** absent.
- **Vendoring: yes.** `vendor/modules.txt` is present. Lines 160–161 read
  `# github.com/containerd/containerd/api v1.12.0` and
  `## explicit; go 1.25.0`, and `vendor/github.com/containerd/containerd/api`
  exists: the root module's vendor tree carries a copy of the API module at
  v1.12.0, not the in-repository directory.
- **In-repo `replace`:** none in either `go.mod`.
- **API module released separately.** `.github/workflows/api-release.yml`,
  line 4, triggers on tags matching `"api/v*"`.
- **Directories declaring `package main`: sixteen**, all in the root module,
  none in `api`. Their build constraints are tabulated, by directory and by
  file, under the targets below.
- **Symbolic links** (outside `vendor/`): four, each resolving inside the
  tree: `cluster/gce` → `../contrib/gce`, `core/runtime/v2/README.md` →
  `../../../docs/runtime-v2.md`, `test/e2e` → `../cluster/gce/cloud-init/`,
  and a top-level `CLAUDE.md` → `AGENTS.md`. There is no `go.work`, so
  §14.3's workspace-escape rule has no `use` list to apply to.

### Module inventory

| `go.mod` location | Module path | Status | Reason |
|---|---|---|---|
| `go.mod` | `github.com/containerd/containerd/v2` | in scope — *Proposed*, not separately ruled | holds every `package main` directory and owns every target |
| `api/go.mod` | `github.com/containerd/containerd/api` | omitted — **Approved by the owner** | holds no `package main`; it is the API definitions module, released on its own `api/v*` tags and consumed by the root at `v1.12.0` through the vendor tree |

Two modules; no groups.

### Class: B

**Approved by the owner: class B.** The comparisons with A and D below were
offered with the proposal and are *Proposed*, not separately ruled.

**The evidence, observed.**

- The release archive packs several binaries. `Makefile`, line 87:
  `COMMANDS=ctr containerd containerd-stress`; `Makefile.linux`, line 19:
  `COMMANDS += containerd-shim-runc-v2`; `Makefile`, line 143,
  `BINARIES=$(addprefix bin/,$(COMMANDS))`; and `pack_release`, from line
  314, installs them at line 317, `@$(INSTALL) $(BINARIES)
  releases/$(1)/bin`, for the `release` target at line 327.
  `docs/getting-started.md`, lines 19–25, lists the binaries of an example
  release archive, `containerd-1.6.2-linux-amd64.tar.gz` (line 18), among
  them `bin/containerd-shim-runc-v2`, `bin/ctr`, `bin/containerd` and
  `bin/containerd-stress`.
- The daemon and its client are presented as the product's commands.
  `BUILDING.md`, line 26: "To build the `containerd` daemon, and the `ctr`
  simple test client, the following build system dependencies are required:".
  The README documents bash and zsh completions for `ctr`, lines 109–127,
  kept in the tree as `contrib/autocomplete/ctr` and
  `contrib/autocomplete/zsh_autocomplete`. **Ruled by the owner,
  2026-10-11: `ctr` qualifies at step 2.** The repository presents it as one
  of the command-line interface projects for interacting with containerd,
  `docs/getting-started.md`, line 159, "There are several command line
  interface (CLI) projects for interacting with containerd:", and its row at
  line 163, and packages it for end users, telling packagers to copy its
  completion script into `/etc/bash_completion.d/` (`README.md`, lines
  119–122). The adverse evidence, recorded beside it: the same row's Target
  column reads "For debugging only" (line 163); its own command describes it
  as "an unsupported debug and administrative client for interacting with
  the containerd daemon" whose "commands, options, and operations are not
  guaranteed to be backward compatible or stable" (`cmd/ctr/app/main.go`,
  lines 87–90); and `BUILDING.md` calls it "the `ctr` simple test client"
  under "## Build requirements" (lines 24 and 26) and again at line 250. The
  owner's ground: a user-driven diagnostic and administrative client is a
  tool in its own right; "debug" and "unsupported" limit its purpose and its
  guarantees, and do not make it solely an internal test helper.
- `containerd-stress`, **Ruled by the owner, 2026-10-11: excluded at step
  1**, its documented role being stress-testing a running daemon. That it
  ships and is installed by `make install` (line 298) does not decide the
  category. `BUILDING.md` places it under "## Additional tools" (line 295),
  line 298 introduces it "In addition to `go test`-based testing executed
  via the `Makefile` targets", and line 300 gives its role: "With this tool
  you can stress a running containerd daemon for a specified period of
  time, selecting a concurrency level to generate stress against the
  daemon."; the section beside it, line 309, describes the external load
  tool bucketbench. Its command says the same, `cmd/containerd-stress/main.go`,
  line 149, `Description: "stress test a containerd daemon",`. That a user
  can run it, and that it ships, do not decide the category; the stress-test
  role does. Class B's enumeration still includes it.
- The shim, **Ruled by the owner, 2026-10-11: qualifies at step 2.** The
  contrary evidence first: `docs/runtime-v2.md`, lines 62–63, "The runtime
  shim is what actually is invoked by containerd. It has minimal options on
  start beyond being provided the communications port for containerd", and
  line 65, it "listens on the socket for ttRPC commands from containerd". It
  qualifies because its own responsibilities and its own grouping policy
  are documented as its own: each instance "communicates with containerd as
  a daemon, while parenting containers via invoking independent runtimes"
  (line 86), one shim able to "invoke ten distinct containers" (lines
  87–89), with its own architecture sections (lines 58 and 60), and
  "containerd does not know or care about whether the shim to container
  relationship is one-to-one, or one-to-many. It is entirely up to the shim
  to decide" (lines 94–95). It is not ruled on being started by containerd,
  which §14.3 excludes as a test: "Invocation by another process, alone,
  does not establish a subordinate role" (`spec/depmag_spec.md:2988–2989`).
  The draft's evidence of 2026-10-10 follows.
  `docs/runtime-v2.md`, line 79: "as the executable
  `containerd-shim-runc-v2`. This is invoked by containerd and starts the
  ttRPC listener."; line 81: "The shim then invokes the actual `runc`
  binary, passing it the container configuration"; lines 86–89: "Since each
  shim instance communicates with containerd as a daemon, while parenting
  containers via invoking independent runtimes, it is possible to have one
  shim for multiple containers and invocations", one shim able to "invoke
  ten distinct containers". Serving as a daemon, parenting containers,
  invoking runtimes and serving many containers are responsibilities of its
  own, beyond any step of `containerd`'s operation. The same document also
  frames the shim within containerd's flow: containerd is a "higher-level
  manager or hub" (lines 5–8); step 3 is "containerd invokes the runtime
  over an API" (line 36); and "The runtime shim is what actually is invoked
  by containerd" and "listens on the socket for ttRPC commands from
  containerd" (lines 62–65), while how shims map to containers is "entirely
  up to the shim to decide" (line 95). Class B's approved target rule stays
  separate from this reading.
- All four shipped commands are in the root module. The second module holds
  no `package main` and is not a workspace member: there is no `go.work`.

**B over A, *Proposed*.** A is "one clear primary executable", and line 11
of the README presents containerd as "available as a daemon". But
`containerd`, `ctr` and the shim are each presented as a tool or component
in its own right, so there is not one clear primary executable.
`containerd-stress` is no longer counted here. The owner's ruling of
2026-10-11 settles the three readings this reason rests on — `ctr` and the
shim qualify, `containerd-stress` is excluded at step 1 — which resolves the
recorded exposure that `containerd` might be the only qualifying one of the
four shipped commands. It does not approve this comparison, which stays a
proposal: "Qualification informs classification; it does not by itself
decide the class" (`spec/depmag_spec.md:2992–2993`). This comparison does
not assess containerd's other `package main` directories. On Windows,
`Makefile.windows`, lines 25–26, also appends
`bin/containerd-shim-runhcs-v1.exe` to `BINARIES`; this tree holds no
`package main` for it, and it affects no target.

**B over D, *Proposed*.** From containerd's own evidence: the release archive
is one set of commands built from one module by one `Makefile` (`COMMANDS` and
`BINARIES`, above), packed by one `release` target; the documentation presents
the daemon and its client as one product's commands (`BUILDING.md`, line 26),
and its stress-testing tool under "## Additional tools" (line 295). The only
other module holds no command; it is the API definitions module, released on
its own `api/v*` tags and consumed by the root at `v1.12.0` through the vendor
tree, not a component built beside the commands. There is no `go.work`. On
that evidence the repository reads as a multi-binary product, which is B's
wording, rather than a monorepo of separately documented components. Separate
modules would neither require nor exclude D, and another repository's reasons
are not applied here as a test. That D would register a subset of the
documented commands with a selection rule, where B registers every buildable
`main` package of the in-scope module, is a consequence of the class, not a
reason for it. *Flagged for owner review under the ruling of 2026-10-11 on the
precedence among plausible classes:* this section does not state whether D is
plausible, and its reason, that the repository reads as a multi-binary product
rather than a monorepo of separately documented components, would support B
over D only as a judgement that D is not plausible, which is not recorded; the
approved class B stands and this proposed reason stays open.

**C is not plausible:** the release product is the commands; C's single
`library_aggregate` target would not analyse them.

### Targets — a provisional inventory, *Proposed*

**This target set follows class B's enumeration of every buildable `main`
package in the in-scope modules; it is not the documented-main evidence that
decided the class.** §14.3 B analyses all buildable `main` packages of the
in-scope set. The fifteen directories below are a **provisional inventory of
`package main` directories, not an approved count of buildable targets**: the
exact class-B target set remains proposed until the collection context and the
`go list` preflight establish buildability. The inventory is the fifteen
`package main` directories of the root module that a `./...` scan from the root
is expected to reach; the sixteenth, under `testdata`, is expected not to be
reached, because the Go command's wildcard skips `testdata` directories. That
is an inference about the Go command's pattern rule, not measured.

Every pattern is given from the repository root, and every expected module
set is `github.com/containerd/containerd/v2`, *Proposed*.

| Directory and pattern | Files declaring `package main`, with each file's observed constraint | Observed constraint on the directory |
|---|---|---|
| `./cmd/containerd` — **primary, Approved by the owner** | `main.go`: none | none |
| `./cmd/ctr` | `main.go`: none | none |
| `./cmd/containerd-stress` | `cri_worker.go`, `density.go`, `exec_worker.go`, `main.go`, `size.go`, `worker.go`: none; `rlimit_freebsd.go`, `rlimit_windows.go`: OS by file-name suffix; `rlimit_unix.go`: `//go:build !windows && !freebsd` | per-OS variants of one file, not a single-OS directory |
| `./cmd/containerd-shim-runc-v2` | `main.go`: `//go:build linux`; `main_tracing.go`: `//go:build shim_tracing` | Linux only, with an opt-in tag |
| `./cmd/gen-manpages` | `main.go`: none | none |
| `./cmd/go-buildtag` | `main.go`: none | none |
| `./cmd/protoc-gen-go-fieldpath` | `generator.go`, `main.go`: none | none |
| `./contrib/checkpoint` | `checkcriu.go`: none | none |
| `./core/runtime/v2/example/cmd` | `main.go`: none | none |
| `./core/runtime/v2/example/sandbox/cmd` | `main.go`: none | none |
| `./integration/failpoint/cmd/cni-bridge-fp` | `main_linux.go`: Linux by file-name suffix | Linux only |
| `./integration/failpoint/cmd/containerd-shim-runc-fp-v1` | `main_linux.go`, `plugin_linux.go`: Linux by file-name suffix | Linux only |
| `./integration/failpoint/cmd/loopback-v2` | `main.go`: none | none |
| `./integration/failpoint/cmd/runc-fp` | `delayexec.go`, `issue9103.go`, `main.go`: each `//go:build linux` | Linux only |
| `./integration/images/volume-ownership/tools` | `get_owner_windows.go`: Windows by file-name suffix | Windows only |

Not in the inventory: `pkg/imageverifier/bindir/testdata/verifiers`, nine
files each declaring `package main` under a `testdata` directory, which the
test in `pkg/imageverifier/bindir` builds from `testdata/verifiers`.

The constraints in the table above were re-read from the pinned tree for batch
3, file by file, from each non-test file's first `//go:build` line and its
file-name suffix. Five directories carry a single-OS constraint: four
Linux-only and one Windows-only. Which of the fifteen are buildable depends on
the `GOOS` value, which is pending. The registered set is resolved, where
necessary, through a recorded pre-measurement amendment: under §14.4, "A
correction made then is a recorded pre-measurement amendment"
(`spec/depmag_spec.md:3105`). A registered target left unbuildable follows
§14.4's failure mechanics: "A registered target that is not buildable is a
failing target, dropped, with its repository replaced only where it contributes
no admissible target" (`spec/depmag_spec.md:3117–3119`). Neither outcome is
assumed here for any directory; which applies is decided once the context is
measured and the preflight run.

**Primary designation — Approved by the owner.** B designates a primary
"only where documentation does". The basis recorded with the proposal,
observed: the README's line 11 presents containerd as "available as a
daemon", and `BUILDING.md`, line 26, names "the `containerd` daemon, and the
`ctr` simple test client"; line 250 calls `ctr` "the simple test client we
just built". The owner approved `./cmd/containerd` as primary on that
reading.

### Effective context — values PENDING

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: `vendor/modules.txt` is present; no `go.work` in the
repository. Values: **pending the owner's measurement on the collection
host.** Vendoring is a shape fact, not a module-mode value: the module mode
is taken from the build context. The provisional inventory above depends on
the `GOOS` value.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** no ownership assertion anticipated, and the
versioned, vendored `api` module is left unasserted. That choice does not by
itself establish admission or comparability; those are checked at
collection. There is no workspace and no in-repo `replace`, so no static
evidence suggests a `local` module; if reached, the API module would be
`external` by §4.3's version row. Under R4, an assertion for it would not
change any target's expected module set, since it owns no matched package.

## caddyserver/caddy

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `caddyserver/caddy` | owner's |
| SHA | `d588d5c8f0a48a44851a218bbfc3d6edc0e4be17` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | **Approved by the owner** |
| Target | `./cmd/caddy` from the repository root | **Approved by the owner** |
| Composition row | services / APIs | owner's |
| Origin pool | landscape; appears in both pools, landscape is the owner's choice | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** caddy at d588d5c8, `README.md`, line 14:
`<p align="center">Caddy is an extensible server platform that uses TLS by
default.</p>`. Line 177: "Caddy is most often used as an HTTPS server, but it
is suitable for any long-running Go program." Line 183: "The primary way to
configure Caddy is through [its API](https://caddyserver.com/docs/api), but
if you prefer config files, the [command-line
interface](https://caddyserver.com/docs/command-line) supports those too."

**Why it and not another — Approved by the owner.** Caddy states itself a
server platform configured primarily through its API, built from a single
module with one `package main` directory, so it gives the services row a
class-A server beside etcd's class D.

### Shape facts (observed)

- **`go.mod`:** one, at the root; module `github.com/caddyserver/caddy/v2`
  (line 1); `go 1.26.0` (line 3); no `toolchain` line; no `=>` line.
- **`go.work`:** absent.
- **Vendoring:** none. `vendor/` is absent; the release configuration
  creates one at build time, `.goreleaser.yml`, line 11, `- go mod vendor`,
  which is not in the pinned tree.
- **In-repo `replace`:** none.
- **Directories declaring `package main`:** one, `cmd/caddy`.
- **Symbolic links:** none.

### Module inventory

| `go.mod` location | Module path | Status | Reason |
|---|---|---|---|
| `go.mod` | `github.com/caddyserver/caddy/v2` | in scope — **Approved by the owner** | the only module; owns the target |

One module; no groups.

### Class: A, and why not C

**Approved by the owner: class A.** The comparison with C below was offered
with the proposal and is *Proposed*, not separately ruled. B has nothing to
choose among, with one `package main` directory, and D has no components,
with one module and no workspace. C is plausible: the README presents Caddy
as a platform others build on, line 177, "First and foremost, it is a
platform to run Go applications.", and its custom-build instructions at
line 155 tell the user to "Copy [Caddy's
main.go](https://github.com/caddyserver/caddy/blob/master/cmd/caddy/main.go)
into the empty folder. Add imports for any custom plugins you want to add."
A is preferred because the repository's own build and release produce one
executable from `cmd/caddy`:

- `README.md`, lines 116–117, the development build:
  `$ cd caddy/cmd/caddy/` then `$ go build`;
- `.goreleaser.yml`, lines 37–38, builds `binary: caddy`, from a directory
  prepared at lines 13–14 by `cp cmd/caddy/main.go caddy-build/main.go` and
  `go mod init caddy`.

C's `library_aggregate` would measure the platform's packages, not the
server the row is for.

**A difference between the release build and the registered target, observed.**
The release does not build `cmd/caddy` in place. It copies `main.go` into a new
module named `caddy` (lines 13–14) and requires
`github.com/caddyserver/caddy/v2` at the release tag (`.goreleaser.yml`, line
20,
`go mod edit -require=github.com/caddyserver/caddy/v2@{{.Env.TAG}} ./caddy-build/go.mod`).
The registered target is the in-tree package, which the README's development
build builds; its module graph is not the release build's.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `caddy` | repository root | `./cmd/caddy` | `github.com/caddyserver/caddy/v2` |

The owner approved the pattern as context-independent, because the
repository carries no `go.work` and the pattern names a package in the
single module that owns it.

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.**

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: one module, no workspace, no
in-repo `replace`. Not established either way before collection.

## goreleaser/goreleaser

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `goreleaser/goreleaser` | owner's |
| SHA | `ccaac66e8d36f5ce989ea129314af17bc26e650e` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | **Approved by the owner** |
| Target | `.` from the repository root | **Approved by the owner** |
| Composition row | CLI tools | owner's |
| Origin pool | awesome-go (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | four: the root, `www/go.mod`, and two under `testdata` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** goreleaser at ccaac66e, `README.md`, line 4:
`<p align="center">Release engineering, simplified.</p>`. Lines 16–17: "We
handle the complexities of releasing so you can focus in building what
really matters: **your software**." Lines 25–26 offer it "On your machine"
and "On CI/CD systems". `cmd/root.go`, lines 100–101, define the command:
`Use:   "goreleaser",` and `Short: "Release engineering, simplified",`.

**Why it and not another — Approved by the owner.** GoReleaser is a release
tool run as a command on a developer's machine or in CI, with one shipped
`package main` in its root module and test-fixture modules beside it, so it
gives the CLI row an A case whose inventory exercises omission of nested
fixture modules.

### Shape facts (observed)

- **`go.mod` files: four.**
  - `go.mod`: module `github.com/goreleaser/goreleaser/v2` (line 1),
    `go 1.27.1` (line 3), no `toolchain` line, no `=>` line;
  - `www/go.mod`: module `github.com/goreleaser/goreleaser/hugo-docs`
    (line 1), `go 1.27.1` (line 3), requiring only
    `github.com/imfing/hextra v0.12.3 // indirect` (line 5);
  - `internal/pipe/ko/testdata/app/go.mod`: module `testapp` (line 1),
    `go 1.26.1` (line 3);
  - `internal/pipe/universalbinary/testdata/fake/go.mod`: module `fake`
    (line 1), `go 1.26.1` (line 3).
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none in any of the four.
- **Directories declaring `package main`, by the grep: five.** `.`
  (`main.go`, line 1 `package main`, line 21 `func main() {`);
  `internal/builders/golang`, where the match is line 1258 of
  `build_test.go`, inside a Go string literal the test writes to a file, not
  a package clause; and three under `testdata`:
  `internal/pipe/docker/testdata/registry`, `internal/pipe/ko/testdata/app`
  and `internal/pipe/universalbinary/testdata/fake`.
- **Symbolic links:** two, `pkg/archive/testdata/link.txt` and
  `pkg/archive/testdata/badlink.txt`, test fixtures. No `go.work`.
- **Release configuration, observed:** `.goreleaser.yaml`, lines 17–18,
  sets `gomod:` with `proxy: true`.

### Module inventory — **Approved by the owner** (goreleaser's module scope)

| Group | Rule defining it | Count | `go.mod` location → module path | Status | Reason |
|---|---|---|---|---|---|
| Root | the root `go.mod` | 1 | `go.mod` → `github.com/goreleaser/goreleaser/v2` | in scope | owns the target |
| Documentation site | `www/go.mod` | 1 | `www/go.mod` → `github.com/goreleaser/goreleaser/hugo-docs` | omitted | the Hugo documentation site's module: no `package main`, and its only requirement is a Hugo theme |
| Test fixtures | `go.mod` files under a `testdata` directory | 2 | `internal/pipe/ko/testdata/app/go.mod` → `testapp`; `internal/pipe/universalbinary/testdata/fake/go.mod` → `fake` | omitted | test fixtures of the pipes that build them; the third rulings exclude test helpers |

1 + 1 + 2 = 4, the full inventory. No exceptions.

### Class: A

**Approved by the owner: class A.** B is not plausible: the only
`package main` outside `testdata` and test files is the root. D has no
components, and C is not plausible for a repository whose product is a
command. **Evidence, observed:** `.goreleaser.yaml`, line 30, opens a single
`builds` entry with no `main` field; `cmd/root.go`, lines 100–101, as quoted
above. That the `builds` entry, having no `main` field, builds the root
package is an inference from GoReleaser's documentation, not read from this
repository.

**The release build's module source — an inference from tool
documentation, not an observed fact of the pinned tree.** What the tree
shows is the setting at lines 17–18, quoted above. Read with GoReleaser's
documentation, which this draft did not verify, `gomod.proxy` builds the
release from the module proxy at the release tag rather than from the
working tree. The registered target is the in-tree root package.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `goreleaser` | repository root | `.` | `github.com/goreleaser/goreleaser/v2` |

The owner approved the pattern as context-independent, because the
repository carries no `go.work` and the pattern names a package in the
single module that owns it.

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.**

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: no workspace, no in-repo
`replace`, and the root requires none of the three omitted modules. Not
established either way before collection.

## nats-io/nats-server

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `nats-io/nats-server` | owner's |
| SHA | `64dda80fdd87b41b2afcdc5faf5d846db6c189b0` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | **Approved by the owner** |
| Target | `.` from the repository root | **Approved by the owner** |
| Composition row | services / APIs | owner's |
| Origin pool | landscape; appears in both pools, landscape is the owner's choice | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** nats-server at 64dda80f, `README.md`, line 5:
"[NATS](https://nats.io) is a simple, secure and performant communications
system for digital systems, services and devices." The same line continues:
"NATS has over [40 client language
implementations](https://nats.io/download/), and its server can run
on-premise, in the cloud, at the edge, and even on a Raspberry Pi."

**Why it and not another — Approved by the owner.** nats-server is the
server of a messaging system that client libraries connect to, released as
one binary from one module, so it gives the services row a single-binary
messaging service.

### Shape facts (observed)

- **`go.mod`:** one, at the root; module `github.com/nats-io/nats-server/v2`
  (line 1); `go 1.26.0` (line 3); `toolchain go1.26.9` (line 5); no `=>`
  line.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none.
- **Directories declaring `package main`, by the grep: two.** `.`
  (`main.go`), and `server`, where the only match is `errors_gen.go`, whose
  line 1 is `//go:build ignore`; the rest of `server` is a library package.
- **Symbolic links:** none.

### Module inventory

| `go.mod` location | Module path | Status | Reason |
|---|---|---|---|
| `go.mod` | `github.com/nats-io/nats-server/v2` | in scope — **Approved by the owner** | the only module; owns the target |

One module; no groups.

### Class: A

**Approved by the owner: class A.** B is not plausible: the second match is
a generator file excluded from every build by `//go:build ignore`. D has no
components. **Evidence, observed:** `.goreleaser.yml`, lines 14–16,
`builds:`, `- main: .`, `binary: nats-server`; `docker/Dockerfile.nightly`,
line 24, `RUN cd /src/nats-server && go build -trimpath \`. That nightly
image also builds `nats` and `nsc` (lines 28 and 32) from directories copied
in at lines 21–22, `./nsc/` and `./natscli/`, which are not in this tree.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `nats-server` | repository root | `.` | `github.com/nats-io/nats-server/v2` |

The owner approved the pattern as context-independent, because the
repository carries no `go.work` and the pattern names a package in the
single module that owns it.

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. The `go.mod`'s
`toolchain go1.26.9` line is below the ruled pin of go1.27.1. Values:
**pending the owner's measurement on the collection host.**

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: one module, no workspace, no
in-repo `replace`. Not established either way before collection.

## flannel-io/flannel

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `flannel-io/flannel` | owner's |
| SHA | `0f70536f15f281279dab39fb9d575c646c7eea34` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | **Approved by the owner** |
| Target | `.` from the repository root | **Approved by the owner** |
| Composition row | cloud / infrastructure agents | owner's |
| Origin pool | landscape; appears in both pools, landscape is the owner's choice | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** |

**Stated purpose, observed.** flannel at 0f70536f, `README.md`, line 8:
"Flannel is a simple and easy way to configure a layer 3 network fabric
designed for Kubernetes." Line 12: "Flannel runs a small, single binary agent
called `flanneld` on each host, and is responsible for allocating a subnet
lease to each host out of a larger, preconfigured address space."

**Why it and not another — Approved by the owner.** flannel describes itself
as an agent running on each host, which is the row's defining property in
its own words, and ships it from one module beside a small installation
helper, so it gives the infrastructure-agent row an A case.

### Shape facts (observed)

- **`go.mod`:** one, at the root; module `github.com/flannel-io/flannel`
  (line 1); `go 1.26.0` (line 3); no `toolchain` line. Line 5 is a comment,
  `// replace github.com/dgrijalva/jwt-go => github.com/golang-jwt/jwt/v4 v4.2.0`,
  not a directive.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none.
- **Directories declaring `package main`: two.** `.` (`main.go`) and
  `cmd/install_conf`.
- **Symbolic links:** none.

### Module inventory

| `go.mod` location | Module path | Status | Reason |
|---|---|---|---|
| `go.mod` | `github.com/flannel-io/flannel` | in scope — **Approved by the owner** | the only module; owns the target |

One module; no groups.

### Class: A

**Approved by the owner: class A, including the recorded distinction
between `flanneld` and the deployment helper `install-conf`.** The
container image ships both: `images/Dockerfile`, line 32, builds
`CGO_ENABLED=0 go build -o dist/install-conf ./cmd/install_conf/`, and lines
45–46 copy both `/opt/bin/flanneld` and `/opt/bin/install-conf` into the
image, whose line 55 is `ENTRYPOINT ["/opt/bin/flanneld"]`.

**Re-expressed under the clarified step 2 (2026-10-10), class unchanged.**
"Deployment helper" is not one of step 1's four categories, and the
approved distinction does not rest on one. It is a step-2 reading:
`install-conf`'s only documented role is subordinate to `flanneld`'s
operation — the shipped manifests run it as an init container to copy
configuration before `flanneld` starts — so it does not count separately.
The owner's ruling of 2026-10-10 names this reading as one of its two
approved illustrations. This re-expresses the approved ground; it is not a
new class ruling.

The recorded distinction, observed: the documentation designates one agent
and presents `install-conf` only as a step the deployment runs. The README,
line 12, names "a small, single binary agent called `flanneld`".
`install-conf` is run by the shipped manifests as an init container's
command, `Documentation/kube-flannel.yml`, line 149,
`- /opt/bin/install-conf`, and `chart/kube-flannel/templates/daemonset.yaml`,
line 55, the same; its own source, `cmd/install_conf/main.go`, line 15,
reads "This is a install tool for multus plugins"; and the README mentions
it only at line 55, as a binary that may be missing "in the image (for
example `install-conf`)".

**Evidence for A, observed.** `Makefile`, lines 63–64:
`dist/flanneld: $(shell find . -type f  -name '*.go')` and
`CGO_ENABLED=$(CGO_ENABLED) go build -o dist/flanneld \`, building the root
package.

**B comparison — *Proposed*.** The two Go binaries this repository builds
and ships, `images/Dockerfile`, line 32 and lines 45–46, and the two
`package main` directories provide evidence for B. The README, line 12, "a
small, single binary agent called `flanneld`", the image's single
entrypoint, `images/Dockerfile`, line 55, and the shipped
manifests' use of `install-conf` as an init container's command,
`Documentation/kube-flannel.yml`, line 149, present `flanneld` as the agent
and `install-conf` as its setup step, which is evidence for A. Whether B
remains plausible on the full record is for the owner. If it does, §14.3
prefers B over A; the approved class A is not changed by this proposed
comparison. *The reading is the author's, recorded for the owner to confirm
or refuse.*

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `flanneld` | repository root | `.` | `github.com/flannel-io/flannel` |

The owner approved the pattern as context-independent, because the
repository carries no `go.work` and the pattern names a package in the
single module that owns it.

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.**

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: one module, no workspace, no
in-repo `replace`. Not established either way before collection.

## argoproj/argo-cd

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `argoproj/argo-cd` | owner's |
| SHA | `7f7a9dcf24b467f184e6194649977913028c6528` (provisional) | observed locally |
| §14.3 class | D — monorepo / workspace | *Proposed* |
| Target | `./cmd` from the repository root | *Proposed* |
| Composition row | multi-binary or monorepo | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | three: the root, `gitops-engine/go.mod`, `hack/get-previous-release/go.mod` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** argo-cd at 7f7a9dcf, `README.md`, line 22:
"Argo CD is a declarative GitOps continuous delivery tool for Kubernetes."
On the shape the owner's row names, the repository's own words:
`docs/developer-guide/architecture/components.md`, lines 3–4: "Argo CD is
designed with a component based architecture. The goal is to separate the
responsibility in different deployable units in order …"; and
`gitops-engine/README.md`, line 5: "This library implements core GitOps
features:", a separate module in the same tree. The row is the owner's;
these words describe a componentised product with a library module beside
it, and nothing read contradicts the row.

**Why it and not another, *Proposed*.** argo-cd ships its many documented
components as one multi-call `main` package, beside a separately tagged
library module that carries its own documented agent, so it brings to the
multi-binary-or-monorepo row a case where components, packages and modules
do not line up one to one. *The reading is the author's, recorded for the
owner to confirm or refuse.*

### Shape facts (observed)

- **`go.mod` files: three.**
  - `go.mod`: module `github.com/argoproj/argo-cd/v3` (line 1), `go 1.27.0`
    (line 5), no `toolchain` line. Line 17 requires
    `github.com/argoproj/argo-cd/gitops-engine/v3 v3.0.0-00010101000000-000000000000 // Tagged as gitops-engine/vX.Y.Z at release time`,
    and line 369 is
    `replace github.com/argoproj/argo-cd/gitops-engine/v3 => ./gitops-engine`.
  - `gitops-engine/go.mod`: module
    `github.com/argoproj/argo-cd/gitops-engine/v3` (line 1), `go 1.27.0`
    (line 3); thirty-three `=>` lines, 112–144, each a version replace of a
    `k8s.io/*` module to v0.37.0, for example line 112,
    `k8s.io/api => k8s.io/api v0.37.0`; no in-repo `replace`.
  - `hack/get-previous-release/go.mod`: module
    `github.com/argoproj/argo-cd/get-previous-release` (line 1), `go 1.27.0`
    (line 3), no `=>` line.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** one, root `go.mod` line 369, to `./gitops-engine`.
- **The gitops-engine module is tagged at release.**
  `.github/workflows/release.yaml`, line 344, is the step
  `- name: Tag gitops-engine submodule`, whose comment at lines 347–348
  reads "Create a path-prefixed tag for gitops-engine" and "so downstream
  consumers can resolve github.com/argoproj/argo-cd/gitops-engine/v3".
- **One `main` package serves every component.** `cmd/main.go`, line 39:
  `binaryName := filepath.Base(os.Args[0])`; lines 40–41 let the
  environment variable named at line 28, `ARGOCD_BINARY_NAME`, override it;
  and the `switch binaryName` at line 46 dispatches eleven command names,
  lines 47–70: `common.CommandCLI`, `CommandServer`,
  `CommandApplicationController`, `CommandRepoServer`, `CommandCMPServer`,
  `CommandCommitServer`, `CommandDex`, `CommandNotifications`,
  `CommandGitAskPass`, `CommandApplicationSetController` and
  `CommandK8sAuth`. The image copies one binary, `Dockerfile`, line 156,
  `COPY --from=argocd-build /go/src/github.com/argoproj/argo-cd/dist/argocd* /usr/local/bin/`,
  and lines 159–167 link nine component names to it, from
  `ln -s /usr/local/bin/argocd /usr/local/bin/argocd-server` to
  `ln -s /usr/local/bin/argocd /usr/local/bin/argocd-commit-server`.
- **Directories declaring `package main`: eleven.**
  - root module (nine): `cmd`, `hack/dev-mounter`, `hack/gen-catalog`,
    `hack/gen-crd-spec`, `hack/gen-docs`, `hack/gen-resources/cmd`,
    `hack/k8s`, `hack/known_types`, `tools/cmd-docs`;
  - `gitops-engine` module: `gitops-engine/agent`;
  - `hack/get-previous-release` module: `hack/get-previous-release`.

  `cmd/main.go` and `gitops-engine/agent/main.go` carry no `//go:build`
  line.
- **Symbolic links:** twenty-six. Twenty-five are under `testdata`
  directories, test fixtures for symlink handling, among them
  `test/e2e/testdata3/symlink-out-of-bounds/out-of-bounds` → `..`; the
  other is `ui/tsconfig.json`. There is no `go.work`, so §14.3's
  workspace-escape rule has no `use` list to apply to.

### Class: D, and why not A or B — *Proposed*

*Proposed: class D.* Three classes are plausible. Class D is owner judgement
on recorded evidence; the evidence and comparison below are offered for it.

**Two documented application `main` packages, by the documented-main test.**

- `./cmd`, the `argocd` binary, which runs every component above by name.
  The operator manual documents the components separately,
  `docs/operator-manual/architecture.md`, lines 8–9, "### API Server" and
  "The API server is a gRPC/REST server which exposes the API consumed by
  the Web UI, CLI, and CI/CD", and its sections for the repository server
  and the application controller.
- `./gitops-engine/agent`, the GitOps Agent. No step-1 category is
  established for it, and its README presents it as a tool to install and
  run:
  `gitops-engine/agent/README.md`, line 3: "The GitOps Agent leverages the
  GitOps Engine and provides access to many engine features via a simple
  CLI interface."; line 20: "Install the agent with the default settings
  using the command below. Done!".

Re-checked under the clarified step 2 (2026-10-10), *Proposed*: both still
qualify. The agent is presented as a tool in its own right, with its own CLI
and installation; `./cmd` is the product itself. The eleven commands
`./cmd` dispatches are one package, so how each would read on its own
changes no target, and this draft records no reading for them.

The other nine are excluded at step 1, on positive evidence of role:

- *Internal tooling, generators:* `hack/gen-catalog` and `hack/gen-docs`,
  run by the `Makefile` targets `notification-catalog` (line 264, `go run
  ./hack/gen-catalog catalog` at line 265) and `notification-docs` (line
  268, lines 269–270); `hack/gen-crd-spec`, built and run by
  `hack/update-openapi.sh`, lines 32–33; `hack/known_types`, run from the
  `//go:generate` directive at `util/argo/normalizers/knowntypes_normalizer.go`,
  line 19; `tools/cmd-docs`, run by the `Makefile` target `clidocsgen`, line
  279, `go run tools/cmd-docs/main.go` at line 280; and
  `hack/gen-resources/cmd`, whose command at
  `hack/gen-resources/cmd/commands/cmd.go`, line 37, is
  `Short: "Generator for argocd resources",`.
- *Internal tooling, local development:* `hack/dev-mounter`, run by the
  local-development `Procfile`, line 12, and listed among the services of
  `hack/goreman-start.sh`, line 3.
- *Test helper:* `hack/k8s`, run by the `Makefile` target `start-test-k8s`,
  line 719, `go run ./hack/k8s` at line 720.
- *Internal tooling, release:* `hack/get-previous-release`, run by
  `.github/workflows/release.yaml`, line 158,
  `GORELEASER_PREVIOUS_TAG=$(go run hack/get-previous-release/get-previous-version-for-release-notes.go ${GITHUB_REF_NAME}) || exit 1`.

**A and B stay plausible.** A is plausible because argo-cd's release builds
one executable: the only build in `.goreleaser.yaml` is `argocd-cli` with
`main: ./cmd` (lines 10–12), the other entry is an archive
(`- id: argocd-archive`, line 47), and the image installs that one binary
under nine component names. B is plausible whether or not the agent counts:
B does not require documented `main` packages to share a module, and its
target rule enumerates all buildable `main` packages across the in-scope
modules — `./cmd` and the eight tool directories of the root module, and
`./gitops-engine/agent` as well if `gitops-engine` were in scope.

**D over A, *Proposed*.** argo-cd's own documentation organises the
repository as components, not as one program: `components.md`, lines 3–4,
"Argo CD is designed with a component based architecture", and the
operator manual documents the API server, the repository server and the
application controller separately. The tree also holds a second project:
`gitops-engine`, with its own README describing a library that "is mainly
designed to be used by the Argo CD project" but "can also be used by other
projects" (lines 15–17), its own `Makefile`, its own
documented agent, and its own path-prefixed release tag
(`.github/workflows/release.yaml`, lines 344–348). "One clear primary
executable" describes what the release ships, but not the components the
documentation presents or the second project the tree carries. This reason
does not turn on the agent alone: the documented components and the
in-tree library project stand without it.

**D over B, *Proposed*.** B reads the repository as a set of binaries. Its
documentation instead presents components of one product, all of which run
from one package, beside an embedded second project. D's universe and
stated selection rule record that structure, including why the second
project's documented agent is omitted, where B would register every
buildable `main` package, most of them the generators and development tools
excluded at step 1. The target D registers, `./cmd`, is the same one A
would; the classes differ in what the registration records, not in that
target. That the components and the library sit in separate modules
informs this judgement; it is neither necessary nor sufficient for D, and
no other repository's reasons are applied here as a test. Release artifacts and
separate deployments do not decide the class either: the deployable units
of `components.md`, line 4, are one package, and the release ships one
binary. This proposal is weaker than one resting on separately released
components, and whether the class is D, A or B is the owner's judgement.

**C is not plausible:** the product is the `argocd` executable;
`gitops-engine` is a library module, but it is not the repository's
product.

*The reading is the author's, recorded for the owner to confirm or refuse.*

### Class D: documented application-target universe, subset and rule — *Proposed*

**Sources read.** `cmd/main.go`; `Dockerfile` (lines 149, 156, 159–167);
`.goreleaser.yaml` (lines 10–13 and 47); `Makefile` (lines 339–340,
`argocd-all`); `gitops-engine/agent/manifests/install.yaml` and
`install-namespaced.yaml`;
`docs/operator-manual/architecture.md`;
`docs/developer-guide/architecture/components.md`;
`gitops-engine/README.md`; `gitops-engine/agent/README.md`;
`gitops-engine/Makefile`; `.github/workflows/release.yaml`.

**Universe, *Proposed*: two documented application targets.**

| Universe member | `package main` directory | Owning module | Selected |
|---|---|---|---|
| `argocd`, with its eleven component commands | `cmd` | `github.com/argoproj/argo-cd/v3` | yes |
| GitOps Agent | `gitops-engine/agent` | `github.com/argoproj/argo-cd/gitops-engine/v3` | no — omitted by name |

The components are documented separately but are one `package main`. A
target is a pattern naming packages, so every component resolves to the
same pattern, `./cmd`, and to the same matched packages; the universe counts
that package once. Registering the components as separate targets would
register one package eleven times. That reading is flagged for the owner.

**Selection rule, *Proposed*:** the targets are the `main` packages argo-cd's
own release builds. `.goreleaser.yaml`, lines 10–12, declares the single
build `id: argocd-cli` with `main: ./cmd`; the image build runs
`make argocd-all` (`Dockerfile`, line 149), whose recipe, `Makefile`, line
340, builds `./cmd`. The rule selects `./cmd` and omits the GitOps Agent by
name: argo-cd's release builds no agent. The agent's own image target,
`gitops-engine/Makefile`, lines 20–22, `agent-image`, runs
`docker build -t $(IMAGE_PREFIX)gitops-agent . -f Dockerfile`, and no
`Dockerfile` exists in `gitops-engine/`; the release's only step for the
module tags it for downstream consumers, as quoted above. The agent's own
installation instructions point outside this tree:
`gitops-engine/agent/README.md`, lines 23 and 50, apply manifests from
`https://raw.githubusercontent.com/argoproj/gitops-engine/master/agent/manifests/`,
which were not read. The in-tree manifests at
`gitops-engine/agent/manifests/` name the image
`argoproj/gitops-agent:latest` (`install.yaml`, line 56;
`install-namespaced.yaml`, line 52), which nothing in this tree builds.
*The reading is the author's, recorded for the owner to confirm or
refuse.*

### Module inventory — *Proposed*

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/argoproj/argo-cd/v3` | in scope | owns the selected target |
| `gitops-engine/go.mod` | `github.com/argoproj/argo-cd/gitops-engine/v3` | omitted | owns no selected target: its one `package main`, the GitOps Agent, is a universe member the selection rule omits. It is the library the target consumes through the in-repo `replace` |
| `hack/get-previous-release/go.mod` | `github.com/argoproj/argo-cd/get-previous-release` | omitted | release tooling, run by the release workflow at line 158 |

Three modules; no groups.

### Target — *Proposed*

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `argocd` | repository root | `./cmd` | `github.com/argoproj/argo-cd/v3` |

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.** That the expected set above
does not depend on those values is an inference from the shape facts, **not
measured**.

### Ownership configuration — ANTICIPATED, not established

*Proposed:* one assertion is anticipated. The root requires
`github.com/argoproj/argo-cd/gitops-engine/v3` (line 17) and replaces it
with the in-repo directory (line 369), so if `./cmd` reaches its packages,
it would be `local` by §4.3's `replace` row; this draft anticipates a
`first-party` assertion for it. **The need is not established**: whether the
target reaches the module is decided by the package graph at collection.
Under R4, the assertion would not change the target's expected module set.

## go-gitea/gitea

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `go-gitea/gitea` | owner's |
| SHA | `251e697b0a0f02118b9f167fa41095a626050786` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | **Ruled by the owner** (2026-10-11) |
| Target | `.` from the repository root | *Proposed* |
| Composition row | services / APIs | owner's |
| Origin pool | awesome-go (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** gitea at 251e697b, `README.md`, lines 16–19:
"The goal of Gitea is to make the easiest, fastest, and most painless way of
setting up a self-hosted all-in-one software development service, including
Git hosting, code management, code review, issue tracking, project kanban,
wiki, team collaboration, package registry and CI/CD which can reuse GitHub
Actions." Line 47: "After building, you can run `./gitea web` to start the
server, or `./gitea help` to see all available commands."

**Why it and not another, *Proposed*.** Gitea states itself a self-hosted
development service started as a server, built from one module whose other
`main` files are generators, a lint driver, a coverage merger and a test
helper, so it gives the services row
an A case whose release image builds with tags the ruled policy does not
set. *The reading is the author's, recorded for the owner to confirm or
refuse.*

### Shape facts (observed)

- **`go.mod`:** one, at the root; module `gitea.dev` (line 1), a module
  path that is not the repository's GitHub path; `go 1.27` (line 3);
  `toolchain go1.27.2` (line 5); no `=>` line.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none.
- **Directories declaring `package main`: four**, with each file's
  constraint:
  - `.`: `main.go`, none; `main_timezones.go`, `//go:build windows`;
  - `build`: five files, each `//go:build ignore`;
  - `modules/charset/generate`: `generate.go`, none;
  - `tools`: `gocovmerge.go` and `test-echo.go`, each `//go:build ignore`;
    `lint-go-all.go`, none.
- **Symbolic links:** none.
- **Build tags in the repository's own builds:** `Makefile`, line 38,
  `TAGS ?=`, an empty default; `Dockerfile`, lines 15–16, `ARG TAGS=""` and
  `ENV TAGS="bindata timetzdata $TAGS"`, so the image build sets
  `bindata timetzdata`.

### Module inventory

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `gitea.dev` | in scope | the only module; owns the target |

One module; no groups.

### Class: A, and why not B — **Ruled by the owner**

**Ruled by the owner, 2026-10-11: class A, and B is not plausible.** The
section's count of four `package main` directories overstates what B would
register: every file in `build/` carries `//go:build ignore`, so it holds no
buildable package. The two remaining extra mains are the repository's own
tools: the generated files identify the charset generator, and the
`Makefile` invokes the lint runner with `go run`. What the repository
presents is one server, built from the root with no package argument and
run as `./gitea web`. The evidence, as recorded with the proposal, with its
step-1 readings of the three directories:

- `build`: every file is `//go:build ignore`, and each is a generator by
  its name, `generate-bindata.go` through `generate-openapi.go`;
- `modules/charset/generate`: the generator of
  `modules/charset/ambiguous_gen.go`, whose line 1 reads "This file is
  generated by modules/charset/generate/generate.go DO NOT EDIT", one of the
  files the `Makefile` lists at line 117 as `GENERATED_GO_DEST`;
- `tools`: its one unconstrained file, `lint-go-all.go`, is run by the
  `Makefile` target `lint-go` (line 326, `## lint go files`) at line 327;
  its two `//go:build ignore` files are a coverage merger, run at
  `Makefile` line 406, `$(GO) run tools/gocovmerge.go …`, and a test
  helper, run as a render command by the test configuration
  `tests/sqlite.ini.tmpl`, lines 94 and 102.

**Evidence for A, observed.** `README.md`, line 47, quoted above;
`Makefile`, line 58, `EXECUTABLE ?= gitea`, built at line 509 by
`$(GO) build` with no package argument, from the repository root;
`Dockerfile`, line 77,
`COPY --from=build-env /go/src/gitea.dev/gitea /app/gitea/gitea`.
D has no components and C is not plausible for a server.

The precedence flag of 2026-10-11 on this comparison is resolved by the
owner's ruling on the three class A comparisons; see
[Conventions](#conventions).

### Target — *Proposed*

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `gitea` | repository root | `.` | `gitea.dev` |

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository; the `go.mod`'s
`toolchain go1.27.2` line, above the ruled pin of go1.27.1; and the
repository's image build sets the tags `bindata timetzdata`, where the ruled
policy sets none.

**Ruled by the owner (C1): gitea is not ruled out by its toolchain line.**
Under the registered `GOTOOLCHAIN=local` setting, `toolchain go1.27.2` does
not cause an automatic switch, and the `go 1.27` minimum is satisfied by the
go1.27.1 pin. This establishes no admission failure; the collection
preflight still determines whether the target resolves under its full
effective context. Moving the CI entry and the corpus pin to go1.27.2 is a
separate owner decision, not made, and not a condition on gitea; neither
pin is changed here. Values: **pending the owner's measurement on the
collection host.** That the expected set above does not depend on those
values is an inference from the shape facts, **not measured**. That the
tags change which files the build compiles is observed from the
`bindata` and `!bindata` constraints in the tree; what that changes in the
reached packages is not measured.

### Ownership configuration — ANTICIPATED

*Proposed:* none anticipated: one module, no workspace, no in-repo
`replace`. Not established either way before collection.

## helm/helm

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `helm/helm` | owner's |
| SHA | `dc56a44fee5ac036807348bc48653bc93d714953` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | *Proposed* |
| Target | `./cmd/helm` from the repository root | *Proposed* |
| Composition row | CLI tools | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | two: the root, and one under `testdata` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** helm at dc56a44f, `README.md`, line 10: "Helm
is a tool for managing Charts. Charts are packages of pre-configured
Kubernetes resources." Line 22: "Helm is a tool that streamlines installing
and managing Kubernetes applications."

**Why it and not another, *Proposed*.** Helm is a command-line tool for
managing Kubernetes charts, built from one `package main` in its root module
beside a test-fixture module, so it gives the CLI row an A case for the
Kubernetes ecosystem. *The reading is the author's, recorded for the owner
to confirm or refuse.*

### Shape facts (observed)

- **`go.mod` files: two.**
  - `go.mod`: module `helm.sh/helm/v4` (line 1), `go 1.26.0` (line 3), no
    `toolchain` line, no `=>` line;
  - `internal/plugin/testdata/src/extismv1-test/go.mod`: module
    `helm.sh/helm/v4/internal/plugin/src/extismv1-test` (line 1),
    `go 1.25.0` (line 3), no `=>` line.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none.
- **Directories declaring `package main`: two.** `cmd/helm` (`helm.go`, no
  `//go:build` line), and `internal/plugin/testdata/src/extismv1-test`, in
  the test-fixture module.
- **Symbolic links:** five, all under `testdata` directories.

### Module inventory

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `helm.sh/helm/v4` | in scope | owns the target |
| `internal/plugin/testdata/src/extismv1-test/go.mod` | `helm.sh/helm/v4/internal/plugin/src/extismv1-test` | omitted | a test fixture: `internal/plugin/runtime_extismv1_test.go`, line 68, builds it with `pr := buildLoadExtismPlugin(t, "testdata/src/extismv1-test")`, and its own `Makefile`, whose target `plugin.wasm` (lines 5–6) builds it at line 7 |

Two modules; no groups.

### Class: A — *Proposed*

*Proposed: class A.* B is not plausible: the only other `package main` is
the test fixture above, excluded at step 1 as a test helper. D has no
components, and C is not plausible for a command. **Evidence, observed:**
`Makefile`, line 5, `BINNAME     ?= helm`, and line 70, which builds
`./cmd/helm` into it; `.goreleaser.yaml`, line 57, `main: ./cmd/helm`. *The
reading is the author's, recorded for the owner to confirm or refuse.*

### Target — *Proposed*

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `helm` | repository root | `./cmd/helm` | `helm.sh/helm/v4` |

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values: **pending the
owner's measurement on the collection host.** That the expected set above
does not depend on those values is an inference from the shape facts, **not
measured**.

### Ownership configuration — ANTICIPATED

*Proposed:* none anticipated: no workspace, no in-repo `replace`, and the
root does not require the fixture module. Not established either way before
collection.

## open-policy-agent/gatekeeper

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `open-policy-agent/gatekeeper` | owner's |
| SHA | `1c9f9b6ed1b3d1bc6a9b22a044f520cc43c8f454` (provisional) | observed locally |
| §14.3 class | B — multiple binaries | *Proposed* |
| Targets | a provisional inventory of six `package main` directories, listed below; primary `.` | *Proposed* |
| Composition row | controller / operator | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** gatekeeper at 1c9f9b6e,
`website/docs/intro.md`, line 12: "Kubernetes allows decoupling policy
decisions from the inner workings of the API Server by means of [admission
controller
webhooks](https://kubernetes.io/docs/reference/access-authn-authz/extensible-admission-controllers/),
which are executed whenever a resource is created, updated or deleted.
Gatekeeper is a validating and mutating webhook that enforces CRD-based
policies executed by [Open Policy Agent](https://github.com/open-policy-agent/opa),
…". Line 14: "In addition to the `admission` scenario, Gatekeeper's audit
functionality allows administrators to see what resources are currently
violating any given policy." `README.md`, lines 10–11, lists "Native
Kubernetes CRDs for instantiating the policy library (aka "constraints")"
and "Native Kubernetes CRDs for extending the policy library (aka
"constraint templates")". These words support the owner's row: a
Kubernetes admission controller acting on its own CRDs.

**Why it and not another, *Proposed*.** Gatekeeper is a Kubernetes admission
controller shipped with a separately documented companion CLI, and with
sample images it publishes as examples, all from the same module, so it
gives the controller row a class-B case. *The reading is the author's,
recorded for the owner to confirm or refuse.*

### Shape facts (observed)

- **`go.mod`:** one, at the root; module
  `github.com/open-policy-agent/gatekeeper/v3` (line 1); `go 1.26.0`
  (line 3); no `toolchain` line; no `=>` line.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none.
- **Directories declaring `package main`: six**, all in the root module:
  `.` (`main.go`), `cmd/build/helmify` (`main.go`, `replacements.go`),
  `cmd/gator` (`gator.go`), `test/export/fake-reader` (`main.go`),
  `test/export/fake-subscriber` (`main.go`) and
  `test/externaldata/dummy-provider` (`provider.go`). None of these files
  carries a `//go:build` line.
- **Symbolic links:** one, `.github/copilot-instructions.md`. No `go.work`.

### Module inventory

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/open-policy-agent/gatekeeper/v3` | in scope | the only module; holds every `package main` directory |

One module; no groups.

### Class: B, and why not A or D — *Proposed*

*Proposed: class B.* A and B are plausible. D is not, on gatekeeper's own
evidence: its documentation presents one product, the admission webhook,
with a companion CLI and sample images, not separately documented
components.

**Two documented commands outside step 1's categories, by the
documented-main test.**

- The manager, the root package. Documented as something to deploy and
  run: `website/docs/install.md`, line 26, "### Deploying a Release using
  Prebuilt Image", and line 28, "If you want to deploy a released version of
  Gatekeeper in your cluster with a prebuilt image, then you can run the
  following command:"; and `website/docs/intro.md`, line 12, above. Built
  and shipped: `Dockerfile`, line 22,
  `go build -a -ldflags "${LDFLAGS}" -o manager`, and line 29,
  `ENTRYPOINT ["/manager"]`; the `Makefile` target `manager`, line 378,
  builds `bin/manager` at line 379.
- `gator`, `cmd/gator`: `website/docs/gator.md`, line 8: "The `gator` CLI is
  a tool for evaluating Gatekeeper ConstraintTemplates and"; its
  installation section, line 11, gives
  `go install github.com/open-policy-agent/gatekeeper/v3/cmd/gator@master`
  at line 21 and `brew install gator` at line 31; `gator.Dockerfile`, line
  21, builds `/gator`, and line 26 is `ENTRYPOINT ["/gator"]`.

The other four are excluded at step 1 on positive evidence of role:

- *Internal tooling, generator:* `cmd/build/helmify`, run by the `Makefile`
  target `manifests` (line 407), which at line 427 pipes kustomize output to
  `go run cmd/build/helmify/*.go`.
- *Examples:* `test/export/fake-subscriber` —
  `website/docs/export.md`, line 270, is the heading "Configure a sample
  subscriber to receive violations", line 331 deploys
  `ghcr.io/open-policy-agent/fake-subscriber:latest`, and line 336 says "The
  `fake-subscriber` image is published as part of each Gatekeeper release";
  `test/export/fake-reader` — the same file, line 449: the reader sidecar
  image "is published as part of each Gatekeeper release and is intended for
  demonstration and quickstart purposes only"; and
  `test/externaldata/dummy-provider` — `website/docs/externaldata.md`, line
  157: "Example provider implementation:", linking to its `provider.go`. The
  `Makefile` also builds all three for end-to-end tests, at the targets
  `e2e-subscriber-build-load-image` (line 356), `e2e-reader-build-image`
  (line 374) and `e2e-build-load-externaldata-image` (line 295).

Four of the six ship with their own images: the manager, `gator`, and the
two sample images, which `.github/workflows/release-sample-images.yaml`
publishes on every `v*` tag (lines 4–5; the job "Publish Sample Images",
line 11; its steps at lines 34 and 41). The sample images ship as examples,
and step 1 excludes them from deciding the class even so.

**B over A, *Proposed*.** Two commands outside step 1's categories, the
manager and `gator`, are presented as tools or components in their own
right, so there is not one clear primary executable.

**B over D, *Proposed*.** The documentation presents Gatekeeper as one
product with a companion CLI, not as components for D's rule to select
among; that it is one module with no workspace is consistent with that
reading but does not decide it.

*The reading is the author's, recorded for the owner to confirm or refuse.*

### Targets — a provisional inventory, *Proposed*

**This target set follows class B's enumeration of every buildable `main`
package in the in-scope modules; it is not the documented-main evidence that
decided the class.** As for containerd, the six directories below are a
**provisional inventory of `package main` directories, not a count of buildable
targets**: §14.3 B enumerates all buildable `main` packages of the in-scope
module, shipped or not, and buildability is established by the collection
context and the `go list` preflight. No file in them carries a build
constraint.

Every pattern is given from the repository root, and every expected module
set is `github.com/open-policy-agent/gatekeeper/v3`, *Proposed*.

| Target | Pattern |
|---|---|
| manager — **primary**, *Proposed* | `.` |
| `gator` | `./cmd/gator` |
| `helmify` | `./cmd/build/helmify` |
| `fake-reader` | `./test/export/fake-reader` |
| `fake-subscriber` | `./test/export/fake-subscriber` |
| `dummy-provider` | `./test/externaldata/dummy-provider` |

**Primary designation, *Proposed*.** B designates a primary "only where
documentation does". The introduction presents Gatekeeper itself as the
webhook (`website/docs/intro.md`, line 12, above), and the CLI's page
describes `gator` relative to it, as "a tool for evaluating Gatekeeper
ConstraintTemplates". This draft reads that as designating the manager,
`.`. *The reading is the author's, recorded for the owner to confirm or
refuse.*

### Effective context — values PENDING

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: no `vendor/modules.txt`; no `go.work` in the repository.
Values: **pending the owner's measurement on the collection host.**

### Ownership configuration — ANTICIPATED

*Proposed:* none anticipated: one module, no workspace, no in-repo
`replace`. Not established either way before collection.

## external-secrets/external-secrets

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `external-secrets/external-secrets` | owner's |
| SHA | `088f9e5ff057d35bd9f68779893b691abb948b33` (provisional) | observed locally |
| §14.3 class | B — multiple binaries | *Proposed* |
| Targets | a provisional inventory of two `package main` directories, `.` (primary) and `./cmd/esoctl` | *Proposed* |
| Composition row | controller / operator | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | sixty-five; root `go.mod` at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** external-secrets at 088f9e5f, `README.md`,
line 15 opens: "**External Secrets Operator** is a Kubernetes operator that
integrates external"; lines 20–23 close the sentence that follows the list
of providers: "The operator reads information from external APIs and
automatically injects the values into a [Kubernetes
Secret](https://kubernetes.io/docs/concepts/configuration/secret/)." These
words support the owner's row directly.

**Why it and not another, *Proposed*.** external-secrets is a Kubernetes
operator whose providers and generators are each their own module, all
replaced in-repo into one root module that holds both its commands, so it
gives the controller row a class-B case with a large, groupable module
inventory and a provider set chosen by build tags. *The reading is the
author's, recorded for the owner to confirm or refuse.*

### Shape facts (observed)

- **`go.mod` files: sixty-five**, by path rule:
  - the root, `go.mod`: module `github.com/external-secrets/external-secrets`
    (line 1), `go 1.26.6` (line 3);
  - `apis/go.mod`: `github.com/external-secrets/external-secrets/apis`;
    `runtime/go.mod`: `github.com/external-secrets/external-secrets/runtime`;
  - `e2e/go.mod`: `github.com/external-secrets/external-secrets-e2e`;
  - seventeen under `generators/v1/`, one per directory, each
    `github.com/external-secrets/external-secrets/generators/v1/<name>`;
  - forty-two under `providers/v1/`, one per directory, each
    `github.com/external-secrets/external-secrets/providers/v1/<name>`;
  - two under `hack/`: `hack/tools/go.mod`,
    `github.com/external-secrets/external-secrets/hack/tools`, and
    `hack/tools/gen-crd-api-reference-docs/go.mod`,
    `github.com/external-secrets/external-secrets/hack/tools/gen-crd-api-reference-docs`.

  Every module has its `go` directive at line 3: `go 1.26.6`, except the
  two under `hack/`, `go 1.26.4`. None has a `toolchain` line. Every
  directory under `providers/v1/` and `generators/v1/` holds a `go.mod`.
  1 + 2 + 1 + 17 + 42 + 2 = 65.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace` directives:**
  - the root, lines 6–66: sixty-one, to `./apis`, `./runtime`, each of the
    seventeen `./generators/v1/<name>` and each of the forty-two
    `./providers/v1/<name>`;
  - every `providers/v1/` and `generators/v1/` module replaces `apis` and
    `runtime` with their in-repo directories, and some also replace sibling
    providers, for example `providers/v1/vault/go.mod`, lines 175 and 177,
    to `../aws` and `../gcp`;
  - `runtime/go.mod`, line 96, replaces `apis` with `../apis`;
  - `e2e/go.mod`, lines 7 and 10, replace the root with `../`, and lines
    266–272 replace `apis`, `runtime` and two providers, `azure` (line 270)
    and `gcp` (line 272);
  - `apis` and the two `hack/` modules: none.
- **Directories declaring `package main`: two**, both in the root module:
  `.` (`main.go`) and `cmd/esoctl` (`bootstrap.go`, `main.go`, `root.go`,
  `template.go`); `cmd/esoctl` has no `go.mod`. None of these files carries a
  `//go:build` line.
- **Symbolic links:** none.
- **Build tags select the providers.** `Makefile`, line 149,
  `PROVIDER ?= all_providers`, and line 154,
  `go build -tags $(PROVIDER) -o '$(OUTPUT_DIR)/external-secrets-linux-$*' main.go`.
  Of the forty-four files in `pkg/register`, forty-two begin with a
  constraint of the form `//go:build <provider> || all_providers`, for
  example `pkg/register/webhook.go`, line 1,
  `//go:build webhook || all_providers`;
  `generators.go` and `kubernetes.go` carry none. `Dockerfile.standalone`,
  line 13, builds without tags: `RUN go build -o external-secrets main.go`.

### Module inventory — *Proposed*

Status and reason: *Proposed*, by group. Each group is defined by a path rule
or an explicit list checkable from the pinned tree, and the groups reconcile
to sixty-five.

| Group | Rule defining it | Count | Status, *Proposed* | Reason |
|---|---|---|---|---|
| Root | the root `go.mod`, `github.com/external-secrets/external-secrets` | 1 | in scope | holds both `package main` directories and owns both targets |
| Core libraries | explicit list: `apis/go.mod`, `runtime/go.mod` | 2 | omitted | hold no `package main`, so own no target |
| Providers | every `go.mod` matching `providers/v1/*/go.mod` | 42 | omitted | hold no `package main`, so own no target |
| Generators | every `go.mod` matching `generators/v1/*/go.mod` | 17 | omitted | hold no `package main`, so own no target |
| End-to-end tests | `e2e/go.mod` | 1 | omitted | the end-to-end test module, which replaces the root; no `package main` |
| Hack tools | every `go.mod` under `hack/` | 2 | omitted | hold no `package main`, so own no target |

1 + 2 + 42 + 17 + 1 + 2 = 65, the full inventory. No exceptions.

Omission from scope is not an ownership classification: the omitted
library modules are what the anticipated configuration below concerns.

### Class: B, and why not A or D — *Proposed*

*Proposed: class B.* A, B and D are plausible.

**Two documented commands, by the documented-main test.**

- The operator, the root package: `README.md`, line 15, as quoted; the
  release build at `Makefile`, line 154; `Dockerfile`, line 9, copies the
  built binary to `/bin/external-secrets`, and line 14 is
  `ENTRYPOINT ["/bin/external-secrets"]`.
- `esoctl`, `cmd/esoctl`, which has its own release workflow,
  `.github/workflows/release_esoctl.yml`, line 1,
  `name: Create Release for esoctl`. Step 1's evidence points away from
  internal tooling: `cmd/esoctl/README.md`, line 9, "The purpose is to
  give users the ability to rapidly test and iterate on templates in a
  PushSecret/ExternalSecret." Step 2: the documentation presents it as a
  tool in its own right, `docs/guides/using-esoctl-tool.md`, line 1, "# Using
  the esoctl tool", and line 10, "To run render simply execute `make build`
  in the `cmd/esoctl` folder. This will result in a binary under
  `cmd/esoctl/bin`."

**B over A, *Proposed*.** Two documented commands, so there is not one clear
primary executable.

**B over D, *Proposed*.** From external-secrets' own evidence: its
sixty-five modules, joined by in-repo `replace` directives, make D
plausible. But the repository documents one product, the operator, with one
companion command, and both are built from the root module; the other
sixty-four modules hold no `package main`. Sixty-one of them are the
providers, generators and core libraries the root requires and replaces
in-repo; three are test and tool modules the root does not require. Which of
the sixty-one a target reaches is not measured here. Of the registration
files in `pkg/register`, forty-two carry a provider tag constraint and two,
`generators.go` and `kubernetes.go`, carry none; `apis` and `runtime` are not
selected by tags. The documentation presents none
of the sixty-four as a component to deploy or run in its own right. There is
no `go.work`. The module count informs the judgement but does not decide
it, and another repository's reasons are not applied here as a test.
*Flagged for owner review under the ruling of 2026-10-11 on the precedence
among plausible classes:* this section reads D as plausible on its
sixty-five modules, and its reason is that the repository documents one
product, which is a better-fit argument that cannot override §14.3's
preference, so whether D is plausible is not established and the class
stays pending.

**Evidence bearing on D, read 2026-10-11; D's plausibility and the class
stay pending.** external-secrets at 088f9e5f. The evidence is recorded on
both sides, and this draft does not weigh one against the other.

*Pulling toward D.* The repository documents three components:
`docs/api/controller-options.md`, line 8, "The external-secrets binary
includes three components: `core controller`, `certcontroller` and
`webhook`."; `docs/api/components.md`, line 10, names them
`Core Controller`, `Webhook` and `Cert Controller`. The chart deploys each
as its own Deployment:
`deploy/charts/external-secrets/templates/deployment.yaml`,
`deploy/charts/external-secrets/templates/webhook-deployment.yaml` and
`deploy/charts/external-secrets/templates/cert-controller-deployment.yaml`,
the last two passing `- webhook` and `- certcontroller` at line 72 of each.
`esoctl` has a release of its own, `.github/workflows/release_esoctl.yml`,
run by `workflow_dispatch` (line 4) with a `version` input (line 6)
defaulting to `'v0.1.0-esoctl'` (line 9), which runs GoReleaser with
`workdir: cmd/esoctl` (line 116) and `args: release --clean` (line 115).
No `--config` is passed; that GoReleaser then reads
`cmd/esoctl/.goreleaser.yaml`, whose line 4 is `binary: esoctl`, is an
inference from the tool's default configuration lookup, not read from the
workflow.

*Bearing against D.* The three components are one Go analysis target, the
root package. Its `main.go`, line 27, runs `controller.Execute()`; the core
controller is the root command itself, `cmd/controller/root.go`, line 133,
`Use:   "external-secrets",`, and only the webhook and the cert controller
are subcommands, `cmd/controller/webhook.go`, line 60, `Use:   "webhook",`,
added at line 243, `rootCmd.AddCommand(webhookCmd)`, and
`cmd/controller/certcontroller.go`, line 47, `Use:   "certcontroller",`,
added at line 202, `rootCmd.AddCommand(certcontrollerCmd)`. The chart runs
all three from one image repository,
`deploy/charts/external-secrets/values.yaml`, lines 46, 586 and 839,
`repository: ghcr.io/external-secrets/external-secrets`; the ESO release
promotes that image, `.github/workflows/release.yml`, line 140,
`run: make docker.promote`, and the binary is built from the root by
`Makefile`, line 154. `cmd/esoctl` holds no `go.mod`, so `esoctl` stays in
the root module. The release page describes the sixty-one providers,
generators and core libraries in its own terms, quoted next;
`docs/contributing/release.md`, under "## Multi-Module Versioning" (line 5):
line 7, "External Secrets Operator uses a multi-module structure with the
following modules:", and lines 9–13, "`/apis` - CRD types and interfaces",
"`/runtime` - Shared utilities", "`/providers/v1/*` - Individual provider
modules", "`/generators/v1/*` - Individual generator modules" and "`/`
(root) - Main module with controllers and binary"; and line 15, "**All
modules share the same version tag.**" Line 1 of the same file, "ESO and
the ESO Helm Chart have two distinct lifecycles and can be released
independently.", distinguishes the operator's release from the chart's,
not one Go application component from another. The other three modules are
the test and tool modules the root does not require, as above.

The chart also declares an optional dependency on a separately built
service, `deploy/charts/external-secrets/Chart.yaml`, lines 17 and 20,
`- name: bitwarden-sdk-server` and
`condition: bitwarden-sdk-server.enabled`, disabled by default at
`values.yaml`, line 39, `enabled: false`; the Bitwarden provider's page,
`docs/provider/bitwarden-secrets-manager.md`, line 14, calls it "a second
service". An exact search for `bitwarden-sdk-server` over the pinned
tree's `.go` files finds nothing; the same line links the server to a
separate repository, `external-secrets/bitwarden-sdk-server`, and it is
outside this repository's Go target inventory.

Sources searched: `README.md`; `docs/`, for "component",
"cert-controller" and "esoctl"; the chart's templates, `Chart.yaml` and
`values.yaml`; the `Makefile`'s build and image targets; and
`.github/workflows/`. Within them, no provider or generator module is
presented as an application to deploy or run on its own; that absence is
bounded by those sources and searches. Whether this evidence makes D
plausible, and so which class applies, is for the owner.

*The reading is the author's, recorded for the owner to confirm or refuse.*

### Targets — a provisional inventory, *Proposed*

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| operator — **primary**, *Proposed* | repository root | `.` | `github.com/external-secrets/external-secrets` |
| `esoctl` | repository root | `./cmd/esoctl` | `github.com/external-secrets/external-secrets` |

**This target set follows class B's enumeration of every buildable `main`
package in the in-scope modules; it is not the documented-main evidence
that decided the class.** As for containerd and gatekeeper, the two are a
provisional inventory of `package main` directories, with buildability
established at collection.
**Primary designation, *Proposed*:** the README's line 15 names the product
"External Secrets Operator", and `esoctl`'s README describes it as a tool
for "external-secrets-operator related activities and helpers" (line 3);
this draft reads that as designating the operator, `.`. *The reading is the
author's, recorded for the owner to confirm or refuse.*

### Effective context — values PENDING

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: no `vendor/modules.txt`; no `go.work` in the repository; and
the repository's release build sets `-tags all_providers`, where the ruled
policy sets no tags. What is observed is the forty-two provider
**registration files** in `pkg/register` whose build constraints exclude
them when no tag is set. They are files, not forty-two modules and not a
measured amount of package surface; this draft does not predict what their
exclusion does to the measured graph. The repository's own
`Dockerfile.standalone` also builds without tags. Values: **pending the
owner's measurement on the collection host.** The expected sets above are
not expected to depend on the tags, since both patterns name root-module
packages; that too is an inference, **not measured**.

### Ownership configuration — ANTICIPATED, not established

*Proposed:* the root replaces sixty-one in-repo modules (lines 6–66), so any
of them a target reaches would be `local` by §4.3's `replace` row. This
draft anticipates `first-party` assertions for those the targets reach,
among them possibly `apis`, `runtime`, generator and provider modules. The
static evidence does not tie generator reach to the provider tags:
`pkg/register/generators.go` imports all seventeen generator modules and
carries no build constraint. Whether a target reaches the register package
at all is not measured. **The need is not established**: which modules are
reached is decided by the package graph at collection, under the pending
context values. Under R4, no such assertion would change either target's
expected module set.

## rook/rook

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `rook/rook` | owner's |
| SHA | `b50d3d86efa83e7d2ddecac3c2b400fa1f11aa58` (provisional) | observed locally |
| §14.3 class | A — one clear primary executable | **Ruled by the owner** (2026-10-11) |
| Target | `./cmd/rook` from the repository root | *Proposed* |
| Composition row | controller / operator; alternative cloud / infrastructure agents | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | two: the root, and `pkg/apis/go.mod` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** rook at b50d3d86, `README.md`, line 16: "Rook
is an open source **cloud-native storage orchestrator** for Kubernetes,
providing the platform, framework, and support for Ceph storage to natively
integrate with Kubernetes." Line 21: "The Rook operator does this by
building on Kubernetes resources to deploy, configure, provision, scale,
upgrade, and monitor Ceph." These words support the owner's row, a
Kubernetes operator.

**Why it and not another, *Proposed*.** Rook is a Kubernetes storage
operator shipped as one binary from a two-member workspace whose second
member is its API types, so it gives the controller row an A case in which
a workspace is present but not a component structure. *The reading is the
author's, recorded for the owner to confirm or refuse.*

### Shape facts (observed)

- **`go.work`: present** at the repository root. Line 1 is `go 1.26.4`; its
  `use` block, lines 3–6, names two directories, `.` and `./pkg/apis`,
  neither of them a symbolic link.
- **`go.mod` files: two.**
  - `go.mod`: module `github.com/rook/rook` (line 1), `go 1.26.4` (line 3),
    no `toolchain` line. Line 9 is the in-repo replace
    `github.com/rook/rook/pkg/apis => ./pkg/apis`, and line 38 requires
    `github.com/rook/rook/pkg/apis v0.0.0-20241216163035-3170ac6a0c58`.
    Lines 7–8 replace two external modules with other external versions.
  - `pkg/apis/go.mod`: module `github.com/rook/rook/pkg/apis` (line 1),
    `go 1.26.4` (line 3); lines 7–8 replace the same two external modules
    with other external versions; no in-repo `replace`.
- **Vendoring:** none.
- **Directories declaring `package main`: two**, both in the root module:
  `cmd/rook` (`discover.go`, `main.go`, `secret.go`) and `build/toolbox`.
- **Symbolic links:** twelve, each resolving inside the tree: two under
  `Documentation/Getting-Started/`, two chart `library` links under
  `deploy/charts/`, and eight under `deploy/examples/external/`, each to a
  sibling file one directory up. None is a `use` directory or an ancestor of
  one, so on these facts no `use` module lies outside the pinned tree. This
  was read with `find`, `readlink` and the `use` block, not resolved by the
  Go command.

### Module inventory — *Proposed*

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/rook/rook` | in scope | owns the target |
| `pkg/apis/go.mod` | `github.com/rook/rook/pkg/apis` | omitted | holds no `package main`, so owns no target; the API types the root requires and replaces in-repo |

Two modules; no groups.

### Class: A, and why not B or D — **Ruled by the owner**

**Ruled by the owner, 2026-10-11: class A, and neither B nor D is
plausible.** Each comparison's ground is stated below. The draft had read B
and D as plausible on the shape alone, two `package main` directories and a
root `go.work`; the ruling weighs that shape on the evidence that follows.

**Evidence for A, observed.** One application is built and shipped.
`Makefile`, line 92, `SERVER_PACKAGES = $(GO_PROJECT)/cmd/rook`;
`images/ceph/Dockerfile`, line 36,
`COPY rook toolbox.sh set-ceph-debug-level /usr/local/bin/`, and line 41, `ENTRYPOINT ["/usr/local/bin/rook"]`.

**B is not plausible — Ruled by the owner, 2026-10-11.** The only other
`package main` directory is `build/toolbox`, the toolbox manifest generator
the `Makefile` runs with `go run ./build/toolbox`, and what is built and
shipped is one Go application binary. The evidence: `Makefile`, line 121,
"# build holds the toolbox manifest generator, so it belongs in the test
and vet sweeps", and the target `gen-toolbox`, line 335,
`## Generate the inline toolbox scripts from images/ceph/toolbox.sh`, runs
it at line 336.

**D is not plausible — Ruled by the owner, 2026-10-11.** The workspace's
second member, `pkg/apis`, holds no `package main`: it supplies API types
to the one documented operator, required and replaced in-repo by the root,
so the repository documents no second independently documented application
component. §14.3 D analyses "documented application targets per component"
(`spec/depmag_spec.md:2972`), and assigns the class by "owner judgement on
recorded evidence" (`:2999`); "a root `go.work` is evidence for D rather
than a decision" (`:3000–3001`), and that is how the workspace file is
weighed here. The ruling does not rest on D's target being the same as A's:
an A-or-D case with one shared target stays live for argo-cd, and target
identity decides no class.

**C is not plausible:** the product is the operator binary. *That sentence
is the author's, recorded for the owner to confirm or refuse.*

The precedence flag of 2026-10-11 on these comparisons is resolved by the
owner's ruling on the three class A comparisons; see
[Conventions](#conventions).

### Target — *Proposed*

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `rook` | repository root | `./cmd/rook` | `github.com/rook/rook` |

### Effective context — values PENDING

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; a `go.work` at the repository root with the `use`
list `.` and `./pkg/apis`. Values: **pending the owner's measurement on the
collection host.** The root is a `use` member of the in-repository
`go.work`, so under that workspace or none the pattern is expected to
resolve to the root module; that is an inference about the Go command's
rules, **not measured**. Whether it resolves as registered under the
eventual effective workspace setting, for example an outside `go.work`
named by `GOWORK`, is left open, as in fzf's caveat.

### Ownership configuration — ANTICIPATED, not established

*Proposed:* if the target reaches `github.com/rook/rook/pkg/apis`, that
module would be `local` by §4.3's defaults, as an in-repo replacement (root
`go.mod`, line 9) and, with the workspace in effect, as a workspace member.
This draft anticipates a `first-party` assertion for it. **The need is not
established**: reach is decided by the package graph at collection. Under
R4 the assertion would not change the target's expected module set.

## grafana/loki

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `grafana/loki` | owner's |
| SHA | `7be2bb61a18df309321d351305e4b3066f0a3445` (provisional) | observed locally |
| §14.3 class | D — monorepo / workspace | *Proposed* |
| Targets | `./cmd/loki`, `./cmd/logcli`, `./cmd/loki-canary`, `./cmd/lokitool`, each from the repository root | *Proposed* |
| Composition row | observability; alternative multi-binary or monorepo | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | five, one of them a placeholder; root `go.mod` at the repository root | observed |
| Vendors | yes: `vendor/modules.txt` present | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** loki at 7be2bb61, `README.md`, line 10: "Loki
is a horizontally-scalable, highly-available, multi-tenant log aggregation
system inspired by [Prometheus](https://prometheus.io/)." Line 24: "-
[Loki](https://github.com/grafana/loki) is the main service, responsible for
storing logs and processing queries." These words support the owner's
observability row.

**Why it and not another, *Proposed*.** Loki ships a log-aggregation
service with its command-line tools, and carries in the same tree a
separately versioned Kubernetes operator and log-shipping plugins, so it
gives the observability row a case with several documented components and
two release lines. *The reading is the author's, recorded for the owner to
confirm or refuse.*

### Shape facts (observed)

- **`go.mod` files: five.**
  - `go.mod`: module `github.com/grafana/loki/v3` (line 1), `go 1.26.8`
    (line 3), no `toolchain` line. Line 114 requires
    `github.com/grafana/loki/pkg/push v0.0.0-20250630054201-94c0ba7b0952`, and
    line 426 is `replace github.com/grafana/loki/pkg/push => ./pkg/push`.
  - `pkg/push/go.mod`: module `github.com/grafana/loki/pkg/push` (line 1),
    `go 1.26.7` (line 3).
  - `operator/go.mod`: module `github.com/grafana/loki/operator` (line 1),
    `go 1.26.6` (line 3), `toolchain go1.27.2` (line 5); line 219 is
    `replace github.com/grafana/loki/operator/api/loki => ./api/loki`.
  - `operator/api/loki/go.mod`: module
    `github.com/grafana/loki/operator/api/loki` (line 1), `go 1.25.0`
    (line 3).
  - `operator/.bingo/go.mod`: a placeholder; its one line is
    `module _ // Fake go.mod auto-created by 'bingo' for go -moddir compatibility with non-Go projects. Commit this file, together with other .mod files.`,
    with no `go` directive. The directory holds the tool-pinning files
    `bingo.mod` and `controller-gen.mod`, among others.
- **`go.work`:** absent.
- **Vendoring: yes.** `vendor/modules.txt` is present; line 954 reads
  `# github.com/grafana/loki/pkg/push v0.0.0-20250630054201-94c0ba7b0952 => ./pkg/push`.
- **Two release lines.** `.release-please-manifest.json`, line 3,
  `"operator": "0.12.0"`, versions the operator separately, and the
  operator has its own release workflows, among them
  `.github/workflows/operator-release-please.yml`.
- **Directories declaring `package main`: twenty-seven.** Twenty-three in
  the root module, four in `operator`; they are accounted for in the
  universe below.
- **Symbolic links:** seventeen. There is no `go.work`, so §14.3's
  workspace-escape rule has no `use` list to apply to.

### Class: D, and why not A or B — *Proposed*

*Proposed: class D.* A, B and D are plausible.

**The evidence, observed.**

- The Loki release archive packs four commands: `Makefile`, `dist` target,
  lines 347–350, build `./cmd/loki`, `./cmd/logcli`, `./cmd/loki-canary`
  and `./cmd/lokitool` for each platform (lines 342–345 the same four with
  fewer platforms). The `images` target, line 582, builds
  `loki-image loki-canary-image helm-test-image docker-driver`.
- The operator is a second product with its own release line:
  `operator/README.md`, line 5, "This is the Kubernetes Operator for
  [Loki](https://grafana.com/docs/loki/latest/)"; its own version at
  `.release-please-manifest.json`, line 3; its own images, built from
  `operator/Dockerfile`, line 18,
  `go build … -o manager cmd/loki-operator/main.go`.
- Plugins for other programs ship from the tree: the Docker logging driver
  (`docs/sources/send-data/docker-driver/_index.md`, line 34,
  `docker plugin install grafana/loki-docker-driver:3.6.0-amd64 --alias loki --grant-all-permissions`)
  and a Fluent Bit output plugin built as a shared library (`Makefile`, line
  533, `-buildmode=c-shared -o clients/cmd/fluent-bit/out_grafana_loki.so`).

**D over A, *Proposed*.** Seventeen `main` packages qualify at step 2, below,
on this draft's proposed readings and the owner's rulings L1 and L3; the
release archive alone packs four. Either way there is not one clear primary
executable.

**D over B, *Proposed*.** B is plausible: Loki is multi-binary, and B's rule
would enumerate every buildable `main` package of the in-scope modules,
twenty-three in the root module alone. D is proposed on Loki's own
evidence: the repository documents and releases distinct components — the
Loki service and its tools, an operator on its own release line, and
plugins delivered into other programs — so analysing documented targets per
component, under a stated selection rule, fits it better than treating it
as one set of binaries. That the operator is a separate module informs this
judgement but does not decide it, and no other repository's reasons are
applied as a test. The owner's recorded alternative row for loki,
multi-binary or monorepo, is the owner's and is not used here as evidence.

**C is not plausible:** the products are services and commands.

*The reading is the author's, recorded for the owner to confirm or refuse.*

### Class D: documented application-target universe, subset and rule — *Proposed*

**Sources read.** `Makefile` (`all`, line 200; `dist`, lines 336–354;
`images`, line 582; per-command targets from line 215); the release
workflows `.github/workflows/minor-release-pr.yml` and
`.github/workflows/patch-release-pr.yml` (line 139 of each,
`make dist packages`, and line 974 of each); `.github/workflows/images.yml`;
`.github/workflows/build-loki-binary.yml`;
`.github/workflows/operator-images.yaml`; `README.md`; the `docs/sources`
pages cited below; each `main` directory's README, or its `main.go`, where
cited; `cmd/logql-analyzer/docker-compose.yaml`; `operator/README.md`,
`operator/docs`, `operator/Makefile`, the operator's Dockerfiles and
`operator/internal/manifests/gateway.go` and `var.go`;
`operator/docs/user-guides/tenancy-modes.md`;
`operator/api/loki/v1/lokistack_types.go`;
`operator/cmd/passthrough-gateway/main.go` and
`operator/internal/passthroughgateway/`; `.release-please-manifest.json`;
`CHANGELOG.md`.

**Universe, *Proposed*: seventeen application targets**, none in a step-1
category, each presented by the repository as an application, a tool or a
component in its own right under the clarified step 2. Twelve are presented by
documentation pages or READMEs (`loki`, `logcli`, `loki-canary`, `lokitool`,
`migrate`, `migrate-versions`, `deprecated-config-checker`, `dataobj-locality`,
the Docker logging driver, the Fluent Bit plugin, `loki-operator` and
`size-calculator`); three, `logline-util`, `dataobj-inspect` and
`querycomparator`, by their own source's description of the command; one,
`querytee`, by its source-defined role, its changelog, its `Makefile` build,
its Dockerfile and its image-publication evidence, with no documentation page
or README presenting it; and one, `passthrough-gateway`, by the operator's
documentation of the LokiStack Gateway's passthrough mode together with the
manifest that deploys this executable as that gateway, its qualification
**Ruled by the owner (L3)**: 12 + 3 + 1 + 1 = 17. L3 settles that one
directory's qualification; the universe as a whole stays proposed. §14.3 D
speaks of "documented application targets" (`spec/depmag_spec.md:2972`),
and the third rulings' historical formulation counted a `main` "only if the
repository's own documentation presents it as something to run"
(`docs/decisions/PENDING-DECISIONS.md:#`).
Whether `querytee`'s evidence presents a documented application target under
class D is the owner's judgement, and its place here is flagged accordingly.

| Universe member | `package main` directory | Module | Documentation, observed | Selected |
|---|---|---|---|---|
| `loki` | `cmd/loki` | root | `README.md`, line 24, quoted above | yes |
| `logcli` | `cmd/logcli` | root | `docs/sources/query/logcli/_index.md`, line 13: "LogCLI is a command-line tool for querying and exploring logs in Grafana Loki:" | yes |
| `loki-canary` | `cmd/loki-canary` | root | `docs/sources/operations/loki-canary/_index.md`, line 9: "Loki Canary is a standalone app that audits the log-capturing performance of a Grafana Loki cluster." | yes |
| `lokitool` | `cmd/lokitool` | root | `docs/sources/alert/_index.md`, line 253: "we can interact with the Loki Ruler via `lokitool`" | yes |
| `migrate` | `cmd/migrate` | root | `cmd/migrate/README.md`, line 1, "# Loki Migrate Tool", and its `## Usage` at line 25 | no — omitted by name |
| `deprecated-config-checker` | `tools/deprecated-config-checker` | root | its README, line 3: "This script can check your configuration files for deprecated and deleted options."; line 12, `go run tools/deprecated-config-checker/main.go \` | no — omitted by name |
| `dataobj-locality` | `tools/dataobj-locality` | root | its README, `## Installation` at line 12, `go build -o dataobj-locality ./tools/dataobj-locality/` at line 15, `## Usage` at line 18 | no — omitted by name |
| Docker logging driver | `clients/cmd/docker-driver` | root | `docs/sources/send-data/docker-driver/_index.md`, line 34, quoted above | no — omitted by name |
| Fluent Bit plugin | `clients/cmd/fluent-bit` | root | `docs/sources/send-data/fluentbit/community-plugin.md`, line 9, "# Fluent Bit community plugin", with its usage section | no — omitted by name |
| `loki-operator` | `operator/cmd/loki-operator` | `operator` | `operator/README.md`, line 5, quoted above; `operator/docs/prologue/quickstart.md`, line 23: "The simplest form to deploy the Loki Operator and a LokiStack for demo purposes is:" | no — omitted by name |
| `size-calculator` | `operator/cmd/size-calculator` | `operator` | `operator/docs/operator/storage_size_calculator.md`, line 1, "# Install Storage Size Calculator on OpenShift" | no — omitted by name |
| `migrate-versions` | `tools/tsdb/migrate-versions` | root | `docs/sources/reference/tsdb-index-format/_index.md`, line 29: "To rewrite existing index files into another version, use the `tools/tsdb/migrate-versions` tool" | no — omitted by name |
| `logline-util` — its qualification **Ruled by the owner (L1)** | `cmd/logline-util` | root | `cmd/logline-util/main.go`, line 1: "Package main implements the logline-util CLI for inspecting and converting logline index files."; line 3, `// Usage:`; line 5, the invocation `logline-util <command> [flags] <args>`; lines 7–11, its commands | no — omitted by name |
| `querytee` — *Proposed* qualification | `cmd/querytee` | root | no documentation page or README presents it; its role is defined in its source, step-2 judgements below. The `Makefile` names it an executable, line 276, `loki-querytee: cmd/querytee/querytee ## build loki-querytee executable`, built at line 279; `cmd/querytee/Dockerfile`, line 15, `ENTRYPOINT [ "/usr/bin/querytee" ]`; its `main.go` builds a query proxy, line 70, `querytee.NewProxy(…)`, with no package comment stating a role. The release-PR workflows build an image artifact from that Dockerfile, `.github/workflows/minor-release-pr.yml` and `.github/workflows/patch-release-pr.yml`, line 974 of each, `file: "release/cmd/querytee/Dockerfile"`, and their `create-release-pr` job (line 27) lists `"querytee"` among the jobs it needs, line 39. `.github/workflows/build-loki-binary.yml` is a pull-request compile test (line 3, `name: Test Build Loki Binaries`) | no — omitted by name |
| `dataobj-inspect` — *Proposed* qualification | `cmd/dataobj-inspect` | root | its source describes the command: `main.go`, line 16, `app := kingpin.New("dataobj-inspect", "A command-line tool to inspect data objects.")` | no — omitted by name |
| `querycomparator` — *Proposed* qualification | `tools/querycomparator` | root | its source describes the command: `main.go`, line 10, `app := kingpin.New("querycomparator", "A command-line tool to compare query results between two hosts.")` | no — omitted by name |
| `passthrough-gateway` — its qualification **Ruled by the owner (L3)** | `operator/cmd/passthrough-gateway` | `operator` | `operator/docs/user-guides/tenancy-modes.md`, line 20, the LokiStack Gateway; line 26, its passthrough row; lines 145–147, passthrough mode's features; deployed as that gateway by `operator/internal/manifests/gateway.go`, line 325, `Command: []string{"/bin/passthrough-gateway"},`; evidence below | no — omitted by name |

**Selection rule, *Proposed*:** the targets are the commands the Loki release
archive packages — `Makefile`, `dist`, lines 347–350 — which selects `loki`,
`logcli`, `loki-canary` and `lokitool` and omits the other thirteen by name:
`migrate`, `migrate-versions`, `logline-util`, `querytee`, `dataobj-inspect`,
`querycomparator`, `deprecated-config-checker`, `dataobj-locality`, the Docker
logging driver, the Fluent Bit plugin, `loki-operator`, `size-calculator` and
`passthrough-gateway`. That `dist` is the release archive is the
repository's own: the release workflow runs it,
`.github/workflows/minor-release-pr.yml`, line 139,
`make dist packages`. The rule is the repository's own line between what the
release archive carries and what it does not; it does not follow the operator's
separate release line, which a different rule could. *The reading is the
author's, recorded for the owner to confirm or refuse.* L1, L2 and L3 settle
three individual readings only; the universe as a whole, the class, the
selection rule, the module scope and the targets remain proposals.

**Step-2 judgements, re-checked 2026-10-10.** `querytee` is *Proposed* to
qualify. What the pinned tree shows:

- a named executable: `Makefile`, line 276,
  `loki-querytee: cmd/querytee/querytee ## build loki-querytee executable`,
  built at line 279 by `CGO_ENABLED=0 go build $(GO_FLAGS) -o $@ ./$(@D)`;
  an image whose entrypoint it is, `cmd/querytee/Dockerfile`, line 15;
- its role, from its source: a proxy that sends Loki queries to several
  backends and compares their responses. `cmd/querytee/main.go`, lines
  89–108, attaches a `samplesComparator` to the query routes, and
  `pkg/querytee/proxy.go`, line 126, defines the flag
  `proxy.compare-responses`, "Compare responses between preferred and
  secondary endpoints for supported routes.", with its default `false`, so
  comparison is opt-in (line 138, a sibling flag reporting metrics on those
  comparisons);
- its history: `CHANGELOG.md`, line 5708, "query tee proxy with support for
  comparison of responses", and line 772, under a `**tools:**` scope,
  "Querytee Goldfish";
- its publication: `.github/workflows/querytee-images.yml`, line 1,
  `name: Publish loki-query-tee images`, run on push to `main` for changes
  under `cmd/querytee/**`, `pkg/querytee/**` and the workflow file itself,
  line 10, and by `workflow_dispatch`, line 11;
  `.github/workflows/images.yml`, line 570, `"loki-query-tee-image":`; and the
  release-PR workflows' image artifacts, generated from
  `.github/release-workflows.jsonnet`, line 32,
  `querytee: build.image('loki-query-tee', 'cmd/querytee', …)`.

What it does not show: a documentation page or README presenting the program,
or, from the workflows' names, a completed release. The comparison role bears
both ways: it could be read as validation tooling at step 1, or as a proxy
deployed in its own right at step 2. This draft proposes the second, since
nothing records its role as subordinate to another target, and flags the
reading for the owner. Whether the evidence presents a documented application
target under class D is the owner's judgement. `dataobj-inspect` and
`querycomparator` are *Proposed* to qualify on their source's own description
of each as "A command-line tool", with subcommands registered beneath it:
`cmd/dataobj-inspect/main.go`, lines 17–20, `addDumpCommand(app)` through
`addPrintStreamsCommand(app)`, and `tools/querycomparator/main.go`, lines
11–13, `addCompareCommand(app)` through `addExecuteCommand(app)`. That is
comparable to the in-source presentation of `logline-util`, which L1 ruled
qualifies, though neither carries an explicit `Usage:` line as `logline-util`'s
comment does; flagged for the owner. The plugins, the operator's
`size-calculator` and `loki-canary` are presented as components or tools in
their own right, not subordinate to another target of this repository, and keep
their places.

**`passthrough-gateway`: qualifies at step 2, Ruled by the owner (L3),
2026-10-11.** The owner rules that the repository presents
`operator/cmd/passthrough-gateway` as a component in its own right. The
owner reads passthrough mode's delegation of authentication and
authorization as narrowing the Gateway's duties, not as reducing the
executable to a setup step for another target; its documented gateway role,
together with the deployment link below, supports counting it. The evidence,
from the pinned tree:

- *The Gateway, generally.* `operator/docs/user-guides/tenancy-modes.md`,
  line 20: "LokiStack Gateway is a component specific to LokiStack that
  handles authentication, authorization, and multi-tenant access to Loki.",
  and, in the same line, "Note that you can also run LokiStack without the
  Gateway; this is done through the `FeatureGates` configuration." This
  describes the Gateway across its tenancy modes, not passthrough mode in
  particular.
- *Passthrough mode.* The same page's table row, line 26: `passthrough`,
  authentication "mTLS", authorization "None", use case "Delegate
  authentication/authorization to an external component that forwards the
  `X-Scope-OrgID` header". Its "## Passthrough Mode" section, line 137,
  lists among the mode's features, lines 145–147, "Delegates authentication
  and authorization to an external component", "mTLS-based client
  authentication" and "Tenant ID from `X-Scope-OrgID` header". Both aspects
  stand: the mode delegates authentication and authorization, and the
  gateway still authenticates clients by mTLS and identifies the tenant from
  that header. Line 20's general description is not read as a claim that
  passthrough mode performs authorization in process. The API type agrees,
  `operator/api/loki/v1/lokistack_types.go`, line 253, "Passthrough mode
  uses a gateway that validates clients using mTLS and passes through the
  X-Scope-OrgID tenancy header." Whether the external component lies inside
  or outside this repository is not established here and is not inferred.
- *The executable that documentation describes.* In passthrough mode the
  operator builds a different Deployment for the gateway,
  `operator/internal/manifests/gateway.go`, lines 44–45,
  `if opts.Stack.Tenants != nil && opts.Stack.Tenants.Mode == lokiv1.Passthrough {`
  and `dpl = NewPassthroughGatewayDeployment(opts)`; that function, line
  298, "creates a deployment object for the passthrough gateway"; its
  arguments point the gateway at the distributor and query frontend, lines
  306–307, with an optional default tenant, line 311; and its container
  runs this executable, line 325,
  `Command: []string{"/bin/passthrough-gateway"},`, with its default image
  at `operator/internal/manifests/var.go`, line 75,
  `DefaultPassthroughGatewayImage = "quay.io/openshift-logging/passthrough-gateway:latest"`.
  The manifest establishes which executable the operator deploys in
  passthrough mode. The program's own name supports the link,
  `operator/cmd/passthrough-gateway/main.go`, line 18,
  `logger := log.NewLogger("lokistack-gateway")`; its source routes
  requests to Loki's upstreams, `operator/internal/passthroughgateway/proxy.go`,
  line 21, "lokiRouter directs requests to the appropriate Loki upstream
  (distributor or query-frontend).", with `config.go`, lines 71–72, defining
  the write-path and read-path upstream flags.
- *Build and publication.* `CHANGELOG.md`, line 61, "**operator:** Add
  passthrough-gateway component"; `operator/Makefile`, lines 320–327,
  `##@ Passthrough Gateway` and its image build and push targets;
  `.github/workflows/operator-images.yaml`, lines 63–72, the job
  `publish-openshift-passthrough-gateway`.

L3 settles this directory's qualification only; its place in the universe,
and its omission by the selection rule, stay part of the proposals above.

**The other ten `package main` directories, *Proposed* except L2.**

- *Excluded at step 1, on positive evidence of role:* `cmd/chunks-inspect`,
  internal tooling — its README, line 3, "Useful for Loki developers.";
  `tools/doc-generator`, internal tooling, a generator — its README, line 3,
  "The doc-generator tool is used to automatically generate the
  configuration flags documentation"; `tools/stream-generator`, a test and
  benchmark helper — its README, line 3, "This tool is useful for testing
  and benchmarking Loki's Kafka-based ingestion path."; and
  `pkg/logql/internal/logqlbench/report`, benchmark tooling — `report.go`,
  line 1, "Command report turns `go test -bench BenchmarkLogQLMetricQueries`
  output into the markdown".
- *Outside the universe at step 2, no category established:*
  - `tools/tsdb/index-analyzer` — **Ruled by the owner (L2): does not
    qualify.** Its only presentation is the comment above `func main()`,
    `main.go`, line 16,
    `// go build ./tools/tsdb/index-analyzer && BUCKET=19453 DIR=/tmp/loki-index-analysis ./index-analyzer --config.file=/tmp/loki-config.yaml`,
    whose hardcoded bucket number and `/tmp` paths the owner reads as a
    developer reminder, not the repository presenting a target in its own
    right.
  - `cmd/logql-analyzer` — *Proposed*: does not qualify. Its image is
    published by `.github/workflows/images.yml` ("Publish images", on push to
    `main` and branches matching `k[0-9]+*`, lines 710–715; the image at
    lines 10 and 63), which is not
    the release. The repository presents it only as the backend of the
    documentation's analyser page: `cmd/logql-analyzer/docker-compose.yaml`
    pairs a `backend` service running `/usr/bin/logql-analyzer` with a
    `docs` service, and the page's script calls the hosted service,
    `docs/sources/query/analyzer/script.js`, line 94,
    `const baseAnalyzerHost = "https://logql-analyzer.grafana.net";`. On
    that evidence it is not presented as an application, tool or component
    in its own right; flagged for the owner.
  - `tools/bloom/filter-test` and `tools/bloom/inspector` — *Proposed*: do
    not qualify. Their only presentation is the usage line each prints on
    bad input, `main.go`, line 31, `Usage: go run main.go -query '<logql>'
    -refs <file> [-v] BLOCK_DIRECTORY`, and line 14, `Usage: go run main.go
    BLOCK_DIRECTORY`, which this draft reads as developer instructions in the
    manner of L2 rather than as a documented command in the manner of L1's
    package comment. A close call, flagged for the owner.
  - `tools/dataobj-sort` and `operator/cmd/loki-broker` — *Proposed*: do
    not qualify; neither source describes the command, and nothing else in
    the tree presents them beyond, for `loki-broker`, the `operator/Makefile`
    build target `cli`, line 139, `## Build loki-broker CLI binary`.

17 + 4 + 6 = 27, all accounted for: seventeen in the universe, four excluded
at step 1 and six outside the universe at step 2.

### Module inventory — *Proposed*

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/grafana/loki/v3` | in scope | owns the four selected targets |
| `pkg/push/go.mod` | `github.com/grafana/loki/pkg/push` | omitted | holds no `package main`, so owns no target; a library the root requires and replaces in-repo |
| `operator/go.mod` | `github.com/grafana/loki/operator` | omitted | owns no selected target. It holds four `package main` directories: three universe members, `loki-operator`, `size-calculator` and `passthrough-gateway` (L3), each omitted by the selection rule; and `loki-broker`, proposed not to qualify at step 2 |
| `operator/api/loki/go.mod` | `github.com/grafana/loki/operator/api/loki` | omitted | holds no `package main`; the operator's API types |
| `operator/.bingo/go.mod` | `_` | omitted | a placeholder for tool pinning, by its own line 1, holding no Go package |

Five modules; no groups.

### Targets — *Proposed*

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `loki` | repository root | `./cmd/loki` | `github.com/grafana/loki/v3` |
| `logcli` | repository root | `./cmd/logcli` | `github.com/grafana/loki/v3` |
| `loki-canary` | repository root | `./cmd/loki-canary` | `github.com/grafana/loki/v3` |
| `lokitool` | repository root | `./cmd/lokitool` | `github.com/grafana/loki/v3` |

### Effective context — values PENDING

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: `vendor/modules.txt` is present; no `go.work` in the
repository. Vendoring is a shape fact, not a module-mode value. The omitted
`operator` module's `toolchain go1.27.2` line owns no target here. Values:
**pending the owner's measurement on the collection host.** That the
expected sets above do not depend on those values is an inference, **not
measured**.

### Ownership configuration — ANTICIPATED, not established

*Proposed:* the root requires `github.com/grafana/loki/pkg/push` (line 114)
and replaces it in-repo (line 426), so if a target reaches it, it would be
`local` by §4.3's `replace` row; this draft anticipates a `first-party`
assertion for it. **The need is not established**: reach is decided by the
package graph at collection. Under R4 it would not change any target's
expected module set.

## hashicorp/nomad

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `hashicorp/nomad` | owner's |
| SHA | `802823357fbaeb12d80d5407bcc04a914bdaa0fb` (provisional) | observed locally |
| §14.3 class | B — multiple binaries | **Ruled by the owner** (N1) |
| Targets | a provisional class-B candidate inventory of five root-module `package main` directories, listed below | provisional (N3); patterns, expected sets and the final buildable set *Proposed*, pending preflight |
| Composition row | cloud / infrastructure agents; alternative CLI tools | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | four: the root, `api`, `jobspec2` and `tools` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** nomad at 80282335, `README.md`, line 12:
"Nomad is a simple and flexible workload orchestrator to deploy and manage
containers ([docker](https://developer.hashicorp.com/nomad/docs/deploy/task-driver/docker), …)
… across on-prem and clouds at scale." On the agent the row names, the
repository's own words are in its command help:
`command/agent/command.go`, line 1460, `return "Runs a Nomad agent"`, and
lines 1467–1468: "Starts the Nomad agent and runs until an interrupt is
received. The agent may be a client and/or server." These words support the
owner's row.

**Why it and not another, *Proposed*.** Nomad runs as an agent on every
node of a cluster from the same binary that serves as its CLI, and
documents a launcher for plugin developers beside it, built from the
launcher's own README rather than by the release, so it gives the
infrastructure-agent row a class-B case whose primary binary also fits its
recorded CLI alternative. *The reading is the author's, recorded for the
owner to confirm or refuse.* It replaces the A-based sentence drafted
with batch 4.

### Shape facts (observed)

- **`go.mod` files: four.**
  - `go.mod`: module `github.com/hashicorp/nomad` (line 1), `go 1.26.7`
    (line 3), no `toolchain` line. Lines 13–14 replace
    `github.com/hashicorp/nomad/api => ./api` and
    `github.com/hashicorp/nomad/jobspec2 => ./jobspec2`; lines 88–89 require
    both. Lines 7–8 replace two external modules with other external
    versions.
  - `api/go.mod`: module `github.com/hashicorp/nomad/api` (line 1),
    `go 1.26` (line 3).
  - `jobspec2/go.mod`: module `github.com/hashicorp/nomad/jobspec2`
    (line 1), `go 1.26.5` (line 3); line 6,
    `replace github.com/hashicorp/nomad/api => ../api`.
  - `tools/go.mod`: module `github.com/hashicorp/nomad/tools` (line 1),
    `go 1.23` (line 3).
- **`go.work`:** absent.
- **Vendoring:** none.
- **Directories declaring `package main`: seven.** In the root module:
  `.` (`main.go`), `demo/digitalocean/app`, `drivers/docker/cmd`,
  `plugins/device/cmd/example/cmd`, `plugins/shared/cmd/launcher`; in the
  `tools` module: `tools/cl-entry`, `tools/missing`.
- **Symbolic links:** none.
- **Build tags in the repository's own builds:** `GNUmakefile`, lines
  29–31, adds `codegen_generated` when `CI` is `true`, and lines 33–36 add
  `ui` unless `NOMAD_NO_UI` is set; the release build at line 100 passes
  `-tags "$(GO_TAGS)"`.

### Module inventory

| `go.mod` location | Module path | Status | Reason |
|---|---|---|---|
| `go.mod` | `github.com/hashicorp/nomad` | in scope — *Proposed* | holds the five candidate `main` directories below |
| `api/go.mod` | `github.com/hashicorp/nomad/api` | omitted — *Proposed* | holds no `package main`, so owns no target; the API client library the root requires and replaces in-repo |
| `jobspec2/go.mod` | `github.com/hashicorp/nomad/jobspec2` | omitted — *Proposed* | holds no `package main`; a library the root requires and replaces in-repo |
| `tools/go.mod` | `github.com/hashicorp/nomad/tools` | omitted — **Ruled by the owner** (N2) | the roles its two `main` packages play, below |

Four modules; no groups.

**Ruled by the owner (N2): the `tools` module is omitted from scope.** The
reason is the pinned tree's positive evidence of the roles its two
commands play, observed and verified at 80282335 in `GNUmakefile`:
`tools/missing` checks test-package coverage — the target `missing`, line
514, `missing: ## Check for packages not being tested`, runs
`@go run -modfile tools/go.mod tools/missing/main.go ci/test-core.json` at
line 516 — and `tools/cl-entry` creates changelog entries — the target
`cl`, line 519, `cl: ## Create a new Changelog entry`, runs
`@go run -modfile tools/go.mod tools/cl-entry/main.go` at line 520. The
omission is the owner's scope judgement on those roles, not a consequence
of the module's name.

### Class: B

**Ruled by the owner (N1): class B.** Two root-module commands are
documented runnable commands:

- `nomad`, the root package: the agent and CLI described above, built for
  release by `GNUmakefile`, line 90,
  `## Build Nomad for GOOS_GOARCH, e.g. pkg/linux_amd64/nomad`, at line
  100, and installed by `Dockerfile`, line 40,
  `COPY dist/$TARGETOS/$TARGETARCH/nomad /bin/`.
- The plugin launcher, `plugins/shared/cmd/launcher`. Its README presents it
  to plugin developers — line 1, "This command allows plugin developers to
  interact with a plugin directly." — gives build instructions, lines
  16–17, `# Build the plugin launcher` and
  `$ go build github.com/hashicorp/nomad/plugins/shared/cmd/launcher/`, and
  run instructions, line 23, `$ ./launcher device ./fs-device`. It uses the
  example device plugin, built at line 20, to show how to run the launcher;
  the example demonstrates the launcher and does not make the launcher an
  example. Its path establishes no step-1 category.

**Plausible classes, *Proposed*:** A and B, with B ruled; D only weakly, on
the shape of four modules. The batch 4 draft proposed that D was not
plausible; on reflection, four modules give D some footing on shape, so
this draft now reads it as weakly plausible, and the reason over D, below,
stays *Proposed*. C
is not plausible, *Proposed*: the product is a binary, not a library for
import.

**B over A — Ruled by the owner (N1).** With the launcher a documented
runnable command beside `nomad`, there is not one clear primary
executable.

**Struck by the owner (N1):** the batch 4 draft proposed class A over B,
reading the launcher as internal tooling on its README's line 1. That
comparison is withdrawn.

**B over D, *Proposed*, not ruled.** On nomad's own evidence, its two
documented commands are both in the root module. The release ships only
`nomad`: the release build, `GNUmakefile`, lines 90 and 100, builds the root
package, and nothing in the `GNUmakefile`, the `Dockerfile` or `.release/`
builds the launcher, which only its README's own `go build`, line 17, builds.
The other modules are the API client and job-specification libraries the root
requires and replaces in-repo, and the tooling module above. There is no
`go.work`. That reads as one product with a documented developer command
beside it, rather than separately documented components. *The reading is the
author's, recorded for the owner to confirm or refuse.* *Flagged for owner
review under the ruling of 2026-10-11 on the precedence among plausible
classes:* this section reads D as weakly plausible on the shape of four
modules, and its reason is a better-fit argument that cannot override §14.3's
preference for a plausible D, so whether D is plausible is not established;
N1's ruled class B is not reopened here, and this proposed reason stays open.

**Other `main` readings, *Proposed*,** not part of the owner's class ruling:
`plugins/device/cmd/example/cmd` is an example — `main.go`, line 18, "factory
returns a new instance of our example device plugin"; `drivers/docker/cmd`,
whose only description is a source comment, `main.go`, lines 4–8, "This package
provides a mechanism to build the Docker driver plugin as an external binary.
The binary has two entry points; the docker driver and the docker plugin's
logging child binary.", with a `go build -o` instruction. Re-grounded
2026-10-10, *Proposed*: it serves two plugins, the docker task driver
(`plugins.ServeCtx(factory)`, line 49, with `docker.NewDockerDriver`) and the
docker logging child (`plugin.Serve`, line 35), and the repository presents it
only as an alternative, external packaging of a driver the agent already builds
in — `helper/pluginutils/catalog/register.go`, line 22,
`RegisterDeferredConfig(docker.PluginID, docker.PluginConfig, docker.PluginLoader)`,
and the same at `register_cgo.go`, line 24, for builds with cgo. On that
documented role, not on the agent's use of it, it does not count separately.
`demo/digitalocean/app`, `bench.go`, is not presented by anything in the tree,
*Proposed*. The readings of `drivers/docker/cmd` and `demo/digitalocean/app`
are judgements on thin documentation, flagged for the owner. These readings do
not affect the target inventory, which class B enumerates regardless.

### Targets — a provisional class-B candidate inventory (N3)

N3 is the owner's direction, in the Nomad correction pass, that these five
directories be recorded as a provisional class-B candidate inventory. It
fixes their standing as provisional and approves none of them as targets.

**This target set follows class B's enumeration of every buildable `main`
package in the in-scope modules, examples and undocumented commands
included; it is not the documented-main evidence that decided the
class.** The five directories below are the root module's `package main`
directories, each checked against the pinned tree at 80282335: each holds a
non-test file declaring `package main`, none of those files carries a
`//go:build` line, and the nearest enclosing `go.mod` of each is the
root's. They are a **provisional** candidate inventory. Registration runs
no Go command; buildability is decided at collection by `go list`. The
final buildable target set, the patterns, the expected
`first_party_modules` sets and the in-scope status of the root remain
*Proposed* and pending preflight; N3 approves none of them.

| Directory | File declaring `package main` | Pattern, *Proposed* | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `.` — **primary**, *Proposed* | `main.go` | `.` | `github.com/hashicorp/nomad` |
| `demo/digitalocean/app` | `bench.go` | `./demo/digitalocean/app` | `github.com/hashicorp/nomad` |
| `drivers/docker/cmd` | `main.go` | `./drivers/docker/cmd` | `github.com/hashicorp/nomad` |
| `plugins/device/cmd/example/cmd` | `main.go` | `./plugins/device/cmd/example/cmd` | `github.com/hashicorp/nomad` |
| `plugins/shared/cmd/launcher` | `main.go` | `./plugins/shared/cmd/launcher` | `github.com/hashicorp/nomad` |

Every pattern is given from the repository root, as the working directory.
**Primary designation, *Proposed*:** B designates a primary "only where
documentation does". The evidence is indirect: the agent command help
quoted above is in package `agent`, `command/agent/command.go`, compiled
into the binary built from the root package; the release builds only that
package as `nomad` (`GNUmakefile`, line 90), and the README describes Nomad
without naming any other command; this draft reads that as designating
`.`, on documentation that does not name the root package as primary in
so many words.
*The reading is the author's, recorded for the owner to confirm or
refuse.*

### Effective context — values PENDING

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: no `vendor/modules.txt`; no `go.work` in the repository; the
repository's own builds set `ui`, and in CI `codegen_generated`, where the
ruled policy sets no tags. Values: **pending the owner's measurement on the
collection host.** That the expected sets above do not depend on those
values is an inference, **not measured**; what the tags change in the
reached packages is not predicted here.

### Ownership configuration — ANTICIPATED, not established

*Proposed:* the root replaces `github.com/hashicorp/nomad/api` and
`github.com/hashicorp/nomad/jobspec2` in-repo (lines 13–14), so either,
if reached, would be `local` by §4.3's `replace` row; this draft
anticipates `first-party` assertions for both. **The need is not
established.** Under R4 neither would change any target's expected module
set.

## cert-manager/cert-manager

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `cert-manager/cert-manager` | owner's |
| SHA | `14cdf1b0a89afc5501b132e9265a90564fef91ee` (provisional) | observed locally |
| §14.3 class | D — monorepo / workspace | *Proposed* |
| Targets | `.` from each of `cmd/controller`, `cmd/webhook` and `cmd/cainjector` | *Proposed*; re-derived 2026-10-10 from five to three |
| Composition row | controller / operator | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | eight; root `go.mod` at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** cert-manager at 14cdf1b0, `README.md`, line
24: "cert-manager adds certificates and certificate issuers as resource
types in Kubernetes clusters, and simplifies the process of obtaining,
renewing and using those certificates." The controller command's own
description, `cmd/controller/app/start.go`, lines 76–80: "cert-manager is a
Kubernetes addon to automate the management and issuance of TLS
certificates from various issuing sources. It will ensure certificates are
valid and up to date periodically, and attempt to renew certificates at an
appropriate time before expiry." These words support the owner's row: a
Kubernetes controller acting on its own resource types.

**Why it and not another, *Proposed*.** cert-manager ships three
Kubernetes components in their own right, and two binaries this draft does
not count,
each built from its own module and shipped as its own container, so it
gives the controller row a case whose components are separate build
units. *The reading is the author's, recorded for the
owner to confirm or refuse.*

### Shape facts (observed)

- **`go.mod` files: eight**, each with `go 1.27.0` at line 3 and no
  `toolchain` line:
  - `go.mod`: `github.com/cert-manager/cert-manager`, no `=>` line;
  - five under `cmd/`, one per binary:
    `github.com/cert-manager/cert-manager/acmesolver-binary`,
    `…/cainjector-binary`, `…/controller-binary`,
    `…/startupapicheck-binary` and `…/webhook-binary`; each has, at line 9,
    `replace github.com/cert-manager/cert-manager => ../../`, and requires
    the root, for example `cmd/controller/go.mod`, line 12,
    `github.com/cert-manager/cert-manager v0.0.0-00010101000000-000000000000`;
  - `test/e2e/go.mod`: `github.com/cert-manager/cert-manager/e2e-tests`,
    line 9 replacing the root;
  - `test/integration/go.mod`:
    `github.com/cert-manager/cert-manager/integration-tests`, lines 9 and 11
    replacing the root and `cmd/webhook`.
- **`go.work`:** absent.
- **Vendoring:** none.
- **Directories declaring `package main`: eleven.** One in each of the five
  component modules — `cmd/acmesolver`, `cmd/cainjector`, `cmd/controller`,
  `cmd/startupapicheck`, `cmd/webhook` — five in the root module,
  `hack/extractcrd`, `hack/prune-junit-xml`,
  `internal/generated/openapi/cmd/models-schema`,
  `make/config/samplewebhook/sample` and
  `third_party/forked/acme/internal/acmeprobe`, and one in the `test/e2e`
  module, `test/e2e/bin/cloudflare-clean`.
- **Symbolic links:** none.

### Class: D, and why not A or B — *Proposed*

*Proposed: class D.* B and D are plausible; A is not, with three components
documented and shipped in their own right.

**The evidence, observed.**

- Five binaries are built, each from its own module directory:
  `make/00_mod.mk`, line 62,
  `build_names := controller acmesolver webhook cainjector startupapicheck`,
  and lines 64–68 map each to its directory, from
  `go_controller_mod_dir := ./cmd/controller` to
  `go_startupapicheck_mod_dir := ./cmd/startupapicheck`; `make/server.mk`,
  line 25, builds the controller with `cd cmd/controller && … main.go`.
- Each ships as its own container: `make/containers.mk`, line 19,
  `BINS = controller acmesolver cainjector webhook startupapicheck`.
- Each has its own section of the chart's documentation,
  `deploy/charts/cert-manager/README.template.md`: "### Controller" (line
  231), "### Webhook" (line 1025), "### CA Injector" (line 1564), "### ACME
  Solver" (line 1965) and "### Startup API Check" (line 2021).
- Three present themselves as components in their own right: the
  controller, quoted under the stated purpose; the CA injector,
  `cmd/cainjector/app/cainjector.go`, lines 72–73, "cert-manager CA injector
  is a Kubernetes addon to automate the injection of CA data into webhooks
  and APIServices from cert-manager certificates."; and the webhook,
  `cmd/webhook/app/webhook.go`, lines 85–86, "The webhook component provides
  API validation, mutation and conversion functionality for cert-manager."
- The ACME solver, **Ruled by the owner, 2026-10-11: does not qualify.**
  The contrary evidence first: the chart gives it a section of its own,
  "### ACME Solver" (`deploy/charts/cert-manager/README.template.md`, line
  1965). It does not qualify because that section documents the solver
  pods' image and runtime settings rather than a component to run — its
  entries begin at line 1967 with `acmesolver.image.registry` — and because
  the challenge flow creates the pod: `pkg/issuer/acme/http/pod.go`, line 75,
  `func (s *Solver) ensurePod(ctx context.Context, ch *cmacme.Challenge) error`,
  which at line 78 is "checking for existing HTTP01 solver pods". Its own
  documented work is that one step, as quoted next, with the controller
  configured with the image it runs, `acme-http01-solver-image`, "The docker
  image to use to solve ACME HTTP01 challenges."
  (`cmd/controller/app/options/options.go`, lines 106–108). It is not ruled
  on being started by another process, which §14.3 excludes as a test
  either way: "Invocation by another process, alone, does not establish a
  subordinate role" (`spec/depmag_spec.md:2988–2989`). What distinguishes it
  from containerd's shim is that the shim's documented responsibilities and
  policy are its own, while `acmesolver`'s are a step the controller
  performs by creating a pod. The draft's evidence of 2026-10-10 follows.
  `cmd/acmesolver/main.go`, lines 28–30:
  "acmesolver solves ACME http-01 challenges. This is intended to run as a
  pod in the target kubernetes cluster in order to solve challenges for
  cert-manager."; its command, `cmd/acmesolver/app/app.go`, line 38,
  `Short: "HTTP server used to solve ACME challenges.",`. The chart gives it
  a separate section, "### ACME Solver" (line 1965). Its entries configure
  the solver pods' image, at lines 1967, 1976, 1984, 1992, 1996 and 2000,
  for example `#### **acmesolver.image.name**`, and their runtime class,
  line 2007, `#### **acmesolver.runtimeClassName**`, described at line 2013
  as "A Kubernetes Runtime Class to apply to ACME HTTP01 solver pods"; the
  controller is given that
  image by the flag `acme-http01-solver-image`,
  `cmd/controller/app/options/options.go`, line 106, set by the chart at
  `deploy/charts/cert-manager/templates/deployment.yaml`, line 117.
- The startup check. Its own description, `cmd/startupapicheck/main.go`,
  line 45, `Short: "Check that cert-manager started successfully",`, and
  the chart README, line 2024, "This startupapicheck is a Helm post-install
  hook that waits for the webhook endpoints to become available."

**D over B, *Proposed*.** B is plausible: there are several binaries. D is
proposed on cert-manager's own evidence: the repository builds, packages
and documents its components separately — separate build directories,
separate containers and separate chart sections — around a shared library
module that each requires and replaces in-repo. Analysing the documented
components under a selection rule fits that structure better than
enumerating every buildable `main` package of the in-scope modules, which
would bring in the solver and the startup check, and, with the root and
`test/e2e` modules in scope, their six tool and test directories. That each
component is its own module informs the judgement but does not decide it,
and no other repository's reasons are applied as a test.

**C is not plausible:** the product is the components.

*The reading is the author's, recorded for the owner to confirm or refuse.*

### Class D: documented application-target universe, subset and rule — *Proposed*

**Sources read.** `make/00_mod.mk` (lines 62–68); `make/server.mk` (lines 16
and 25); `make/containers.mk` (line 19); `make/manifests.mk`;
`make/test.mk`; `make/e2e-setup.mk`; `hack/k8s-codegen.sh`; `README.md`;
`deploy/charts/cert-manager/README.template.md` and
`templates/deployment.yaml`; `cmd/controller/app/options/options.go`; each
command's source comments and command descriptions.

**Re-derived 2026-10-10 under the clarified step 2.** The batch 4 draft
counted all five binaries. This draft no longer counts the ACME solver or
the startup check, on their documented roles, not on another process
starting them:

- the solver's documented role is to answer ACME http-01 challenges "in
  order to solve challenges for cert-manager" — a step in issuing the
  certificates the controller manages, documented by nothing beyond that
  purpose; its chart section configures how its pods run, their image and
  runtime class, and states no role of its own.
  That it is a separate HTTP server with its own image is evidence weighed,
  not decisive. This reading is now **Ruled by the owner, 2026-10-11**, on
  the ground recorded above;
- the startup check's documented role is to check that cert-manager
  started: it waits for the webhook endpoints. That role is a check on
  other targets' readiness, not a component of its own. Its documentation
  also calls it a Helm post-install hook, which describes when it runs,
  not its role; the reading does not rest on that.

So the universe, rule, scope and targets below are re-derived from five to
three. The solver's reading is ruled, above; the startup check's stays
*Proposed* and flagged for the owner.

**Universe, *Proposed*: three documented application targets** —
`controller`, `webhook` and `cainjector`, each presented as a component in
its own right, above, none in a step-1 category.

**Selection rule, *Proposed*:** the universe members the release ships as
containers, `make/containers.mk`, line 19. It selects all three and omits no
member of the universe. *The reading is the author's, recorded for the
owner to confirm or refuse.*

**The other eight `package main` directories, *Proposed* except
`cmd/acmesolver`'s ruled reading,** outside the
universe at step 1 on positive evidence of role, or at step 2:

- *Not presented in their own right, step 2:* `cmd/acmesolver`, **Ruled
  by the owner, 2026-10-11**, and `cmd/startupapicheck`, *Proposed*, as
  above. Both still ship as containers; shipping
  is evidence of the role, not a test of it.
- *Internal tooling:* `hack/extractcrd`, run by `make/manifests.mk`, line
  145, `$(GO) run hack/extractcrd/main.go $< > $@`; `hack/prune-junit-xml`,
  run by `make/test.mk`, line 53, and described at `prunexml.go`, line 22,
  "This tool prevents the junit xml files from becoming too big."; and
  `internal/generated/openapi/cmd/models-schema`, named in the code
  generation script `hack/k8s-codegen.sh`, line 157.
- *Example:* `make/config/samplewebhook/sample`, built as a local
  end-to-end image by `make/e2e-setup.mk`, lines 471–473.
- *Test helper:* `third_party/forked/acme/internal/acmeprobe`, re-assessed
  on positive role evidence, not its forked origin or `internal` path.
  `prober.go`, lines 5–7: "The acmeprober program runs against an actual
  ACME CA implementation. It spins up an HTTP server to fulfill
  authorization challenges or execute a DNS script to provision a response
  to dns-01 challenge."; its usage comment, lines 12–19, runs it with
  `go run prober.go` against the Let's Encrypt staging directory, and lines
  21–22 describe that run as "the test". A probe of an ACME CA for testing,
  *Proposed* as a test helper.
- *Outside at step 2, no category established:*
  `test/e2e/bin/cloudflare-clean`, which nothing in the tree references and
  no documentation presents.

3 + 8 = 11, all accounted for.

### Module inventory — *Proposed*

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `cmd/controller/go.mod` | `github.com/cert-manager/cert-manager/controller-binary` | in scope | owns a selected target |
| `cmd/webhook/go.mod` | `github.com/cert-manager/cert-manager/webhook-binary` | in scope | owns a selected target |
| `cmd/cainjector/go.mod` | `github.com/cert-manager/cert-manager/cainjector-binary` | in scope | owns a selected target |
| `cmd/acmesolver/go.mod` | `github.com/cert-manager/cert-manager/acmesolver-binary` | omitted | owns no selected target: its one `main` does not qualify at step 2 |
| `cmd/startupapicheck/go.mod` | `github.com/cert-manager/cert-manager/startupapicheck-binary` | omitted | owns no selected target: its one `main` does not qualify at step 2 |
| `go.mod` | `github.com/cert-manager/cert-manager` | omitted | owns no selected target; the shared library each component requires and replaces in-repo; its five `main` directories are outside the universe |
| `test/e2e/go.mod` | `github.com/cert-manager/cert-manager/e2e-tests` | omitted | end-to-end test module; its one `main` directory, `test/e2e/bin/cloudflare-clean`, is outside the universe |
| `test/integration/go.mod` | `github.com/cert-manager/cert-manager/integration-tests` | omitted | integration test module |

Eight modules, listed one by one: 3 in scope, 5 omitted.

### Targets — *Proposed*

There is no `go.work`, and each component is its own module nested under the
root, so a pattern given from the repository root would name a directory
in another module. Each target is therefore `.` run from its module's
directory, as the repository's own build does (`make/server.mk`, line 25).
That pattern behaviour is an inference about the Go command's module rule,
**not measured**. The three `target` strings would all read `.`; the
working directory distinguishes them, and that recording choice is flagged
for the owner.

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), *Proposed* |
|---|---|---|---|
| `controller` | `cmd/controller` | `.` | `github.com/cert-manager/cert-manager/controller-binary` |
| `webhook` | `cmd/webhook` | `.` | `github.com/cert-manager/cert-manager/webhook-binary` |
| `cainjector` | `cmd/cainjector` | `.` | `github.com/cert-manager/cert-manager/cainjector-binary` |

### Effective context — values PENDING

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: no `vendor/modules.txt`; no `go.work` in the repository.
Values: **pending the owner's measurement on the collection host.**

### Ownership configuration — ANTICIPATED, not established

*Proposed:* each component module replaces the root,
`github.com/cert-manager/cert-manager`, with `../../` (line 9 of each), so
the root module, if reached, would be `local` by §4.3's `replace` row. This
draft anticipates a `first-party` assertion for it, for each target. **The
need is not established.** Under R4 it would not change any target's
expected module set: the root owns no matched package of any target.

## jaegertracing/jaeger

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `jaegertracing/jaeger` | owner's |
| SHA | `200047e6ccc68535b283714237f5621df67b9b97` (provisional) | observed locally |
| §14.3 class | B — multiple binaries | *Proposed* |
| Targets | a provisional inventory of ten `package main` directories of the root module, listed below; primary `./cmd/jaeger` | *Proposed* |
| Composition row | observability | owner's |
| Origin pool | landscape; appears in both pools, landscape is the owner's choice | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | three; root `go.mod` at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | *Proposed* |

**Stated purpose, observed.** jaeger at 200047e6, `README.md`, line 17:
"# Jaeger - a Distributed Tracing System"; line 26: "# Run Jaeger
all-in-one (includes UI, collector, query, and in-memory storage)". These
words support the owner's observability row.

**Why it and not another, *Proposed*.** Jaeger is a tracing system whose
one module builds its main binary beside a remote-storage server and a set
of Elasticsearch maintenance tools shipped in their own archive, so it
gives the observability row a class-B case. *The reading is the author's,
recorded for the owner to confirm or refuse.*

### Shape facts (observed)

- **`go.mod` files: three**, each with `go 1.27.0` at line 3, no
  `toolchain` line and no `=>` line:
  - `go.mod`: `github.com/jaegertracing/jaeger`;
  - `internal/tools/go.mod`: `github.com/jaegertracing/jaeger/internal/tools`;
    its `tools.go` carries `//go:build tools` at line 4;
  - `monitoring/jaeger-mixin/generate/go.mod`:
    `github.com/jaegertracing/jaeger/monitoring/jaeger-mixin/generate`.
- **`go.work`:** absent.
- **Vendoring:** none.
- **In-repo `replace`:** none.
- **Directories declaring `package main`: eleven**, none of whose
  non-test files carries a `//go:build` line. Ten in the root module:
  `cmd/anonymizer`, `cmd/es-index-cleaner`, `cmd/es-rollover`,
  `cmd/esmapping-generator`, `cmd/jaeger`,
  `cmd/jaeger/internal/integration/jaeger-e2e`, `cmd/remote-storage`,
  `cmd/tracegen`, `examples/hotrod` and
  `internal/storage/v1/cassandra/savetracetest`; and
  `monitoring/jaeger-mixin/generate`, in its own module.
- **Symbolic links:** one, a top-level `CLAUDE.md` → `AGENTS.md`.

### Module inventory — *Proposed*

| `go.mod` location | Module path | Status, *Proposed* | Reason |
|---|---|---|---|
| `go.mod` | `github.com/jaegertracing/jaeger` | in scope | holds the ten root-module `main` directories |
| `internal/tools/go.mod` | `github.com/jaegertracing/jaeger/internal/tools` | omitted | holds no `package main`; a tool-dependency module, `//go:build tools` |
| `monitoring/jaeger-mixin/generate/go.mod` | `github.com/jaegertracing/jaeger/monitoring/jaeger-mixin/generate` | omitted | a dashboard generator, run by `Makefile`, lines 180 and 283, `cd ./monitoring/jaeger-mixin/generate && go run .` |

Three modules; no groups.

### Class: B, and why not A or D — *Proposed*

*Proposed: class B.* A and B are plausible; D is weakly plausible on the
three modules.

**Documented commands outside step 1's categories.**

- `cmd/jaeger`: `CONTRIBUTING.md`, line 101, "jaeger/ - The main Jaeger
  binary (v2) that combines collector, query, and ingester"; its README,
  line 3, "Jaeger V2 based on OpenTelemetry collector."; packed in the
  release archive, `scripts/build/package-deploy.sh`, line 45.
- `cmd/remote-storage`: its README, line 3, "The `jaeger-remote-storage`
  binary allows sharing single-node storage implementations like memory or
  Badger over gRPC."
- `cmd/es-index-cleaner`, `cmd/es-rollover`, `cmd/esmapping-generator`:
  packed in the release's separate tools archive,
  `scripts/build/package-deploy.sh`, lines 57–59, and listed in
  `CONTRIBUTING.md`, lines 104–106, as utilities to "purge old indices from
  Elasticsearch", "manage Elastic Search indices" and "generate
  Elasticsearch mapping"; `es-index-cleaner`'s README, line 3, opens "It is
  common to only keep observability data for a limited time."
- `cmd/anonymizer`: `main.go`, line 30,
  `Short: "Jaeger anonymizer hashes fields of a trace for easy sharing",`,
  and `CONTRIBUTING.md`, line 102; built into an image by
  `scripts/makefiles/Docker.mk`, target `docker-images-anonymizer`, line 59.

**Excluded at step 1, on positive evidence of role, re-assessed
2026-10-10:** `cmd/tracegen`, a benchmark tool — its README, line 3, "a
utility that can generate a steady flow of simple traces useful for
performance tuning"; it also ships, line 6, "The binary is available from
the Releases page, as well as a Docker image", which step 1's category
overrides, *Proposed*; `examples/hotrod`, an
example — its README, line 3, "This is a demo application"; the release
archive packs it as `example-hotrod` (`package-deploy.sh`, line 46);
`cmd/jaeger/internal/integration/jaeger-e2e`, a test helper, built by
`scripts/makefiles/IntegrationTests.mk`, line 40; and
`internal/storage/v1/cassandra/savetracetest`, a test helper, *Proposed* —
its body writes one span to Cassandra and reads the trace back,
`main.go`, line 61, `spanStore.WriteSpan(span)`, and line 66,
`spanReader.GetTrace(ctx, span.TraceID)`, logging each step; line 26 notes
"this is going morph into a load testing framework for cassandra". These
readings do not affect the class-B inventory, which enumerates both.

**B over A, *Proposed*.** Several commands are documented and shipped, so
there is not one clear primary executable.

**B over D, *Proposed*.** On Jaeger's own evidence, every documented command
is built from one module and shipped in one release line, which runs two
scripts: `.github/workflows/ci-release.yml` runs
`scripts/build/package-deploy.sh` at line 107, packing `jaeger`,
`example-hotrod` and the three Elasticsearch tools into archives, and
`scripts/build/build-upload-docker-images.sh` at line 151, which builds the
images, `remote-storage` and `anonymizer` among them (lines 91 and 100); those
two ship only as images. The two other modules are a tool-dependency module
and a dashboard generator, not components. There is no `go.work`. The
repository reads as a multi-binary product. No other repository's reasons are
applied as a test. *Flagged for owner review under the ruling of 2026-10-11 on
the precedence among plausible classes:* this section reads D as weakly
plausible on the three modules while its reason calls the two other modules a
tool-dependency module and a dashboard generator, not components, so whether D
is plausible is not established, and a better-fit reason cannot override
§14.3's preference for a plausible D.

**C is not plausible:** the product is the binaries.

*The reading is the author's, recorded for the owner to confirm or refuse.*

### Targets — a provisional inventory, *Proposed*

**This target set follows class B's enumeration of every buildable `main`
package in the in-scope modules; it is not the documented-main evidence
that decided the class.** §14.3 B analyses all buildable `main` packages of
the in-scope module. The ten directories below are a **provisional
inventory of `package main` directories, not a count of buildable
targets**; buildability is established by the collection context and the
`go list` preflight. Every pattern is given from the repository root, and
every expected module set is `github.com/jaegertracing/jaeger`,
*Proposed*.

| Target | Pattern |
|---|---|
| `jaeger` — **primary**, *Proposed* | `./cmd/jaeger` |
| `remote-storage` | `./cmd/remote-storage` |
| `es-index-cleaner` | `./cmd/es-index-cleaner` |
| `es-rollover` | `./cmd/es-rollover` |
| `esmapping-generator` | `./cmd/esmapping-generator` |
| `anonymizer` | `./cmd/anonymizer` |
| `tracegen` | `./cmd/tracegen` |
| `hotrod` | `./examples/hotrod` |
| `jaeger-e2e` | `./cmd/jaeger/internal/integration/jaeger-e2e` |
| `savetracetest` | `./internal/storage/v1/cassandra/savetracetest` |

**Primary designation, *Proposed*.** `CONTRIBUTING.md`, line 101, calls
`cmd/jaeger` "The main Jaeger binary", and the README's quick start runs
it, line 26; this draft reads that as designating `./cmd/jaeger`. *The
reading is the author's, recorded for the owner to confirm or refuse.*

### Effective context — values PENDING

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: no `vendor/modules.txt`; no `go.work` in the repository.
Values: **pending the owner's measurement on the collection host.**

### Ownership configuration — ANTICIPATED

*Proposed:* none anticipated: no workspace, no in-repo `replace`, and the
root requires neither omitted module. Not established either way before
collection.

## Proposals awaiting the owner

Every item below is this draft's, not the owner's. Items the owner has
approved or held are in the [approval ledger](#approval-ledger) and are not
repeated here.

**Batches 1 and 2, not expressly ruled:**

1. etcd: the comparison of D over A, and of D over B, recorded in its class
   section. The owner approved class D on R2's reasoning; these
   comparisons were not separately ruled.
2. The comparative reasons recorded for testify (C over B), containerd (B
   over A and over D) and caddy (A over C). restic's A over B is ruled.
3. The expected module set (`first_party_modules`) of every target in
   batches 1 and 2.
4. The module statuses of fzf, restic, viper and testify, including the
   omission of viper's `remote` and testify's `_codegen`; and containerd's
   root module being in scope.
5. containerd's class-B target set: the fifteen directories are a
   provisional inventory, resolved through the context measurement and the
   preflight.

**Batch 3, unruled except gitea's class and comparison, settled by the
ruling on the three class A comparisons:**

6. argo-cd: class D over A and over B; the universe of two, the selection
   rule and the omission of the GitOps Agent by name; the reading that its
   eleven component commands are one target; the module statuses; target
   `./cmd`; expected set `github.com/argoproj/argo-cd/v3`; the anticipated
   `first-party` assertion for `gitops-engine`.
7. gitea: root in scope; target `.`; expected set `gitea.dev`. Its class
   A and A over B are ruled.
8. helm: class A; root in scope and the test-fixture module omitted; target
   `./cmd/helm`; expected set `helm.sh/helm/v4`.
9. gatekeeper: class B over A and over D; the provisional six-target
   inventory; primary `.`; expected set
   `github.com/open-policy-agent/gatekeeper/v3`.
10. external-secrets: class B over A and over D; the module inventory in six
    groups; the provisional two-target inventory; primary `.`; expected set
    `github.com/external-secrets/external-secrets`; the anticipated
    `first-party` assertions for reached in-repo modules.
11. The five batch 3 sentences on why each repository and not another for
    its row.
12. The anticipation of no ownership assertion for gitea, helm and
    gatekeeper.
13. Batch 3's step-1 category readings: argo-cd's nine excluded directories,
    gitea's three, helm's one and gatekeeper's four; external-secrets' reading
    of `esoctl` as outside step 1's categories; and gatekeeper's root module
    being in scope.

**Batch 4, unruled except the nomad matters N1 and N2 settle, loki's L1,
L2 and L3 readings, rook's class and comparisons, and cert-manager's
`acmesolver` reading:**

14. rook: root in scope, `pkg/apis` omitted; target `./cmd/rook`; expected
    set `github.com/rook/rook`; the anticipated `first-party` assertion for
    `pkg/apis`. Its class A, A over B and A over D are ruled.
15. loki: class D over A and over B; the universe of seventeen, including
    the proposed `querytee`, `dataobj-inspect` and `querycomparator`
    readings, with `logline-util` (L1) and `passthrough-gateway` (L3) as
    ruled members; the selection rule (the release archive's four) and the
    thirteen omitted by name; the readings of the other ten `main`
    directories, except L2's. Also the module statuses; the four targets;
    expected set `github.com/grafana/loki/v3`; the anticipated
    `first-party` assertion for `pkg/push`.
16. nomad, beyond what N1 and N2 settle: B over D; the root's in-scope
    status and the omission of `api` and `jobspec2`; the readings of its
    other `main` directories; the final buildable target set from the
    provisional five (N3), their patterns and primary `.`; expected set
    `github.com/hashicorp/nomad`; the anticipated assertions for `api` and
    `jobspec2`; and the replacement "why it and not another" sentence.
17. cert-manager: class D over B; the universe of three, re-derived from
    five, and the selection rule selecting all three; the step-2 reading
    of `startupapicheck` as not presented in its own right, `acmesolver`'s
    being ruled; the readings of the other six `main` directories, including
    `acmeprobe`; the module statuses; the three targets, each `.` from its
    module directory; their expected sets; the anticipated assertion for
    the root module.
18. jaeger: class B over A and over D; the module statuses; the readings of
    its `main` directories; the provisional ten-target inventory; primary
    `./cmd/jaeger`; expected set `github.com/jaegertracing/jaeger`.
19. The batch 4 sentences on why each repository and not another for its
    row, for rook, loki, cert-manager and jaeger; nomad's is under item 16.

**From the re-check under the clarified step 2, 2026-10-10, unruled except
item 20:**

20. containerd: the shim, `containerd-stress` and `ctr` are ruled by the
    owner, 2026-10-11 — the shim and `ctr` qualify at step 2, and
    `containerd-stress` is excluded at step 1; nothing of this item remains
    a proposal.
21. nomad: `drivers/docker/cmd` not counting, as an alternative packaging
    of a built-in driver.
22. loki: `querytee` qualifying on its source-defined role, changelog,
    `Makefile` build, Dockerfile and image-publication evidence, with no
    documentation page or README presenting it;
    `dataobj-inspect` and `querycomparator` qualifying on their source
    descriptions; `logql-analyzer` not qualifying;
    the two bloom tools, `dataobj-sort` and `loki-broker` not qualifying.
23. jaeger: `tracegen` as a benchmark and `savetracetest` as a test helper.
24. argo-cd: the GitOps Agent still qualifying under the clarified step 2.

cert-manager's re-check readings of `startupapicheck` and `acmeprobe` are
under item 17; its `acmesolver` reading is ruled.

## Open for the owner, not proposals

- **Four sections flagged under the precedence ruling of 2026-10-11.**
  containerd, nomad, jaeger and external-secrets each keep a less-preferred
  class while a more-preferred one stands as plausible, or argue that the
  recorded class fits better without resolving that plausibility. Each
  section carries its own flag, stating what it says today and what is
  unestablished; this entry does not restate them. A flag reopens no
  decision: containerd's class B is approved, nomad's class B is ruled under
  N1, and external-secrets' class is pending. The flags of restic, gitea and
  rook are resolved by the owner's ruling on the three class A comparisons.
- **flannel: whether B is plausible.** Its section now records a proposed B
  comparison — the two shipped binaries and two `package main` directories
  against the README's and the manifests' presentation of one agent with a
  setup step. Whether B remains plausible on that record is open, and if it
  does, §14.3 prefers B over A. The approved class A is unchanged, and the
  comparison is this draft's proposal, not a reading the owner has given.
- **containerd's B-over-A comparison.** The readings it rests on are now
  ruled — `ctr` and the shim qualify, `containerd-stress` is excluded at
  step 1 — so the recorded exposure that `containerd` might be the only
  qualifying one of its four shipped commands is resolved. The comparison
  itself stays a proposal, and containerd's precedence flag, on its B-over-D
  comparison, is unchanged: qualification "does not by itself decide the class"
  (`spec/depmag_spec.md:2992–2993`), and class B's rule registers "every
  buildable `main` package over the in-scope modules whether or not it
  qualified" (`:2994–2995`). The approved class B is not re-derived or
  narrowed here.
- **The remote-HEAD comparison** for all twenty pins, before the
  registration commit; see
  [The pins, and their standing](#the-pins-and-their-standing).
- **The effective-context values** for every drafted target, under R3's
  policy, measured on the collection host. etcd's held patterns depend on
  the workspace value, and containerd's provisional inventory on the `GOOS`
  value. gitea's image build and external-secrets' release build both use
  build tags the ruled policy does not set. gitea's `toolchain go1.27.2`
  line is not an admission failure (C1); whether to move the CI entry and
  corpus pin to go1.27.2 is a separate owner decision, not made.
- **How §14.4's sample clause is satisfied.** Open, with no formula
  proposed; see [§14.4's sample clause — open](#144s-sample-clause--open).
- **A possible mismatch in the approved context-independence wording,
  reported (C5).** The approvals for caddy, goreleaser, nats-server and
  flannel give each pattern as context-independent "because the repository
  carries no `go.work` and the pattern names a package in the single module
  that owns it". The workspace setting is still pending, and a `go.work`
  outside the repository, for example one named by `GOWORK`, could be in
  effect; the absence of a `go.work` in the repository does not by itself
  settle resolution under that setting. That is the caveat fzf's section
  keeps. Whether the approved wording is meant to hold unconditionally is
  the owner's; it is reported here, not smoothed over, and the approvals
  are recorded as given.
- **Build tags and toolchain lines the policy does not set.** nomad's own
  builds set `ui`, and in CI `codegen_generated`; loki's omitted `operator`
  module names `toolchain go1.27.2`, which by the same mechanism as C1
  causes no switch under `GOTOOLCHAIN=local`; that observation is this
  draft's, not a ruling for loki.
- **caddy's and goreleaser's release builds.** The registered targets are
  in-tree packages. caddy's release builds a copied `main.go` in a separate
  module against a tagged Caddy; goreleaser's sets `gomod.proxy`, which by
  the tool's documentation, not verified here, builds from the module proxy
  at the tag.
