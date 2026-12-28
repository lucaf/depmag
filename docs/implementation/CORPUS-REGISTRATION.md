# Corpus pre-registration (§14.3, §14.4) — twenty repositories

**This record has left active work.** Its existing citations are read at
`cb7d4ca9b63eecfcd250a5a71e95da65748d02cc`, tagged `archive/records-cb7d4ca`;
one that names another commit is read at that commit. None is checked or
rebased after that tag.

**Status: REGISTERED by the owner, 2026-10-13.** This document fixes the
twenty repositories, pinned revisions, classes, module scopes, target
universes and selection rules, target patterns, expected module sets, and
effective contexts before corpus analysis. No corpus observation existed
when this document was registered. Collection requires recorded cache
priming, the §14.4 preflight and any recorded pre-measurement amendments,
per-target ownership checks, and the sample clause's method, fixed before
any corpus result is seen and, where it bears on admission, before
admission begins. *Wording amended after registration, 2026-10-14:* this
sentence read "resolution of the sample clause before results are
reported", which contradicted the stricter timing of the open note under
[§14.4's sample clause — resolved](#144s-sample-clause--resolved); the owner chose
the strict form, relayed in the brief of 2026-10-14. Four wording
amendments made after registration are marked where they stand, each with
its trigger; none changes a registered pin, class, scope, target, expected
set or effective-context value. Two pointers added after registration, to a
proposal for the sample clause, are marked the same way.

This document is carried by one candidate registration commit against
`main`, its drafting history squashed into it. The one-commit rule attaches
to "the twenty and their evidence, which do not exist yet and are the
owner's to produce" (`docs/decisions/PENDING-DECISIONS.md:#`): the
registration is committed once, as a single commit the owner accepts.

No analysis has been run. Nothing in this file was produced by running
`depmag`, `go list` or `go build` against any corpus repository, and no Go
command was run against the read-only clones, following the pilot's
practice: "Nothing in this file was produced by running"
(`docs/implementation/PILOT-REGISTRATION.md:#`) those commands against
its repositories. Under §14.4, "The registration itself runs no Go command"
(`spec/depmag_spec.md:3645`); the effective-context values this file
records were measured by the owner with `go env` in separate clean scratch
checkouts at the twenty pins, as recorded under Effective context, and no
target resolution or corpus analysis has run. Buildability and pattern
resolution are collection-time checks under §14.4 and are not pre-empted
here.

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
  All of these reached this document relayed, in the session briefs for batches
  1, 2, 3 and 4, for the Nomad correction pass, for the step-2
  clarification, for the following correction cycle, which relayed the
  general negative added to step 2, for the cycle that relayed the
  owner's ruling L3 of 2026-10-11, for the briefs of 2026-10-11 that
  relayed the rulings on the precedence among plausible classes, on the
  three class A comparisons, and on containerd's three re-check readings
  and cert-manager's `acmesolver`, for the briefs of 2026-10-12 that
  relayed the rulings fixing the twenty pins, resolving the four precedence
  flags, and settling etcd, testify, caddy and flannel, and for the briefs
  of 2026-10-13 that relayed the rulings on argo-cd; on helm, gatekeeper,
  cert-manager and loki; on the re-check readings of items 21 to 24 and
  cert-manager's two readings; on the fifteen module scopes; on the six
  class-D universes and selection rules; on containerd's B over A, nomad's
  primary and the target registrations; on four readings and the expected
  module sets; on external-secrets' ownership; the approval of the eleven
  "why it and not another" sentences; and the brief that relayed the
  owner's collection-context measurement and the discharge of R6, and the
  brief that directed the repair of D dismissals resting on module or
  workspace shape; they are not read from a committed record of the owner's
  own words.
- **Observed.** Facts read from the owner's clone of each repository at its
  pinned commit, reported as read: the `go.mod` files and where they sit,
  module paths, `go` and `toolchain` directives, `go.work` and its `use`
  list, `vendor/modules.txt`, in-repo `replace` directives, the directories
  declaring `package main`, and the repository's own words.
- **Proposed.** The draft's readings, offered for the owner to approve or
  refuse: the §14.3 class and the comparative reason for it, the targets,
  each module's in-scope or omitted status, each target's working
  directory, pattern and expected module set, and the sentence on why this
  repository and not another for its row. Selection is the owner's under
  ruling 4, which records per repository "one sentence on why it and not
  another for that row" (`docs/decisions/PENDING-DECISIONS.md:#`). Each
  proposal was labelled *Proposed*, always in italics, and carried the form
  the owner's brief asked for, which this project's records have used once
  before, for a reading the owner then refused: the reading is the author's,
  "recorded for the owner to confirm or refuse"
  (`docs/implementation/MATRIX-READINGS.md:#`). By registration every
  proposal is ruled, approved, struck or superseded, with two matters left
  to collection: the anticipated ownership assertions of items 6, 9, 12,
  14, 15, 16, 17 and 18, which collection's per-target ownership checks
  establish and whose paragraphs keep the label, and containerd's and
  nomad's final buildable target sets, which the §14.4 preflight
  establishes. Beside the proposals stand the draft's assessments of class
  plausibility that the owner did not rule — in fzf, restic, viper,
  testify, caddy, goreleaser, nats-server, gitea, helm and cert-manager,
  each labelled the draft's in its section — which the owner's direction
  of 2026-10-13 keeps as assessments on recorded product evidence, not
  proposals, with no ruling sought; they decide no class, every class
  being approved or ruled. Elsewhere the label survives only in history.

A proposal stays a proposal until the owner rules on it expressly. Approval
of a class does not approve a target pattern, a module status or an
expected module set; each carries its own label. Where the owner has ruled,
the ruling replaces the proposal's label and the section says so.

The stated purpose is quoted, never paraphrased in its place: "the quote is
the repository's own, never the deriver's judgement unquoted"
(`docs/decisions/PENDING-DECISIONS.md:#`). Where the draft
characterised a repository beyond its quoted words, that characterisation
was marked as a proposal and is now ruled or approved.

### Conventions

**Citations into this repository.** A backticked path with a line number, or
`path:#` for a record, names a file in **this** repository, and the citation
check under `make check` resolves it against this repository: "A citation is
a backticked `path:N`, `path:N–M`, or a bare `:N` continuing whichever file
citation precedes it" (`internal/docs/citations_test.go:61–62` at `30a9d2d`).
That form is therefore reserved for files in this repository. *Wording
amended after registration, 2026-10-14:* the citation above is pinned to
the registration commit, `30a9d2d`, so that it states the convention as it
stood when this file was registered. Unpinned, it named whatever those two
lines of the test file hold at the tip, and an edit there unrelated to this
file would have failed this file's citation check. A backticked path to a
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
package qualifies in two steps" (`spec/depmag_spec.md:3486`). Where this
file's sections say a `main` counts, or does not count separately, they
mean that it qualifies, or does not, under this test.

1. Step 1 excludes a `main` where "the repository's own evidence
   establishes" it as one of §14.3's four categories
   (`spec/depmag_spec.md:3487`), and that evidence "must speak to the
   package's role" (`:3488–3489`). As this file applies it, a repository
   script that verifies or generates, named as such, speaks to an
   internal-tooling role, and a README calling something the project's
   benchmarking tool speaks to a benchmark role.
2. **Ruled by the owner, 2026-10-10.** Step 2 is §14.3's text from "Second,
   where no such category is established" (`spec/depmag_spec.md:3490`) to
   "The registration records both the evidence and the judgement"
   (`:3497`), including the general negative, "Invocation by another
   process, alone, does not establish a subordinate role" (`:3495–3496`).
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
(`spec/depmag_spec.md:3499–3500`); "Each class's own rule fixes those"
(`:3500`), B's being "every buildable `main` package over the in-scope
modules whether or not it qualified" (`:3501–3502`), and D's "the documented
application targets per component, which may be a subset under a recorded
selection rule" (`:3503–3504`). "Class D is assigned by owner judgement on
recorded evidence" (`:3506`).

**The precedence among plausible classes — Ruled by the owner,
2026-10-11.** §14.3's "Among plausible classes, prefer D, then B, then A"
(`spec/depmag_spec.md:3481`) applies as written: an argument that another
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
(`spec/depmag_spec.md:3507–3508`), and the ruling does not rest on D's
target being the same as A's: target identity decides no class. Each
section states the ruled conclusion and its ground. The ruling settles no
module scope, target pattern, expected module set or "why it and not
another" sentence in the three sections, testify's proposed C-over-B
comparison, or the four remaining precedence flags; the comparison and the
flags were since ruled, 2026-10-12. It reached this file relayed in a
session brief.

**containerd's three re-check readings and cert-manager's `acmesolver` —
Ruled by the owner, 2026-10-11.** containerd's `ctr` qualifies at step 2,
`containerd-stress` is excluded at step 1, and the shim qualifies at step 2;
cert-manager's `acmesolver` does not qualify. Neither the shim nor
`acmesolver` is ruled on being started by another process: "Invocation by
another process, alone, does not establish a subordinate role"
(`spec/depmag_spec.md:3495–3496`). What distinguishes them is that the
shim's documented responsibilities and policy are its own, while
`acmesolver`'s are a step the controller performs by creating a pod. Each
ground, with the contrary evidence, is recorded where the reading is. The
ruling resolves the exposure that `containerd` might be the only qualifying
one of its four shipped commands; it does not approve containerd's proposed
B-over-A comparison, since qualification "does not by itself decide the
class" (`:3499–3500`). It settles nothing else: not containerd's B-over-D
comparison, its class-B target set or its root module's scope, nor
cert-manager's `startupapicheck` and `acmeprobe` readings, its class or the
rest of its proposals. It reached this file relayed in a session brief.

**The four precedence flags — Ruled by the owner, 2026-10-12.** For containerd,
D is not plausible on the full recorded evidence. The shim has its own
documented responsibilities and the API module has its own release tags;
weighed against that, the repository presents one product's command set, built
and packed through one release, while the API module supplies definitions and
no command. Invocation, module count and target identity are not tests for D.
The approved class B and the approved omission of the API module stand, and B
over D is ruled; B over A, the root module's scope and the final class-B
targets remained open at that ruling, the first two since ruled and the fifteen
spellings since adopted, 2026-10-13. For nomad, D is not plausible. N1's
launcher remains a documented runnable command, and the four-module shape is
evidence; the repository presents the launcher as a plugin-developer command
beside Nomad, `api` and `jobspec2` supply libraries, and N2 omits `tools`.
Neither the launcher's absence from the release nor module count decides D.
N1's class B and B over A stand, and B over D is ruled; the other scope and
target proposals remained open at that ruling, the scopes, the `.` primary and
the static inventory since ruled, 2026-10-13. For jaeger, D is plausible:
`CONTRIBUTING.md`, line 107, calls `remote-storage` a component, its README
documents an API, configuration and an admin endpoint, and it has its own
image; the combined main binary, the utility labels, one module and one release
line were weighed against that evidence. Under §14.3's preference, class D is
ruled over B and A. For external-secrets, D is plausible: its documentation
names the core controller, certcontroller and webhook as components, the chart
deploys them separately, and `esoctl` has its own release workflow; the shared
Go binary and image, the companion command, and the library and tool roles of
the other modules were weighed against that evidence, and a shared Go target
does not decide class. Under §14.3's preference, class D is ruled over B and A.
Neither D ruling approves a module scope, universe, selection rule, target,
expected module set or ownership assertion. Each section records the ruling
where its comparison sits. The rulings reached this file relayed in a session
brief.

**etcd, testify, caddy and flannel — Ruled by the owner, 2026-10-12.** For
etcd, the recorded comparisons of D over A and D over B are ruled: the image's
default command does not decide the class, since the release archive and the
image each carry three binaries and the other two have READMEs presenting them
as tools to run; B and D would register the same three targets, and identical
target patterns decide no class; D is chosen on the recorded component
structure, each binary its own module in the fourteen-module workspace,
documented separately, reaching sibling modules through in-repo `replace`
directives. The approved class D, universe and selection rule are unchanged,
and R2's struck second reason stays struck. For testify, B is not plausible on
the full record: its two `package main` directories are documented internal
tools, neither qualifying under step 1, and class C's condition is satisfied
across the pinned repository, "Class C applies only where no `main` package in
the pinned repository qualifies" (`spec/depmag_spec.md:3481–3482`). C wins no
preference over B: C is conditional, while the stated preference orders D, B
and A. The approved class C and `./...` target stand. For caddy, C is
unavailable: the `cmd/caddy` `main` qualifies, its README documenting building
it and discussing running the resulting binary, so C's no-qualifying-`main`
condition fails; the old "C is plausible" reading is superseded and the
A-over-C comparison closed as unnecessary, with the platform and plugin
evidence kept as context. The approved class A and target stand. For flannel, B
is plausible and, under §14.3's preference, flannel is class B: the image
builds `flanneld` and `install-conf` and copies both into the product image,
the shipped manifest runs `/opt/bin/install-conf` from the `install-cni` init
container, and the README's "single binary agent" describes the agent without
denying the second product binary, which the README acknowledges. The
installer's subordinate setup role is evidence for A and does not decide the
class. The class A decision and its A-specific selection rationale are
superseded, kept as historical; the one-module scope, the `.` target pattern
and the step-2 reading that `install-conf` does not qualify remain approved.
Under B both buildable mains from the repository root are targets, `.` and
`./cmd/install_conf`, the second identified by this ruling with its expected
module set then proposed, since approved 2026-10-13; `flanneld` is primary. B
registers every buildable `main` in scope whether or not it qualified
(`spec/depmag_spec.md:3499–3502`). The rulings reached this file relayed in a
session brief.

**argo-cd — Ruled by the owner, 2026-10-13.** D is plausible for argo-cd, so
§14.3 prefers it and the class is D: Argo CD describes itself as having a
component-based architecture and documents the API server, repository server
and application controller separately, and these components run through one
`package main`, `./cmd`. The `main` dispatches eleven command names; the ruling
does not assert that all eleven are separately documented components. The
shared-package reading is consistent with the owner's direction of 2026-10-12
for external-secrets, but that repository's reasons are not applied as a test
for argo-cd's class. The in-tree gitops-engine library is supporting evidence,
not decisive: its README says other projects can use it, it has its own
`Makefile` and a documented agent, and the release workflow tags the module for
downstream resolution from Argo CD's own release ref, which establishes neither
independent versioning nor a separate release of the agent binary; the agent
image recipe references a `Dockerfile` absent from `gitops-engine/` at the
fixed pin. D over A and D over B are ruled on that corrected record, the
section's counterevidence kept: A and D would select the same `./cmd` target,
the release ships one binary, and separate deployments or modules do not decide
the class, modules being neither necessary nor sufficient for D. The flag on
counting separately documented components that share `./cmd` once is resolved
under the direction of 2026-10-12; that resolution does not rule on the GitOps
Agent, whose step-2 qualification (proposals item 24) then remained open. The
universe count, selection rule, module statuses, target, expected module set
and "why it and not another" sentence remained proposals at that ruling; all
are since ruled or, for the expected set and the sentence, approved,
2026-10-13. The ruling reached this file relayed in a session brief.

**helm, gatekeeper, cert-manager and loki — Ruled by the owner, 2026-10-13.**
With these, all twenty repositories have a ruled or approved class. For helm,
class A, and B is not plausible: the only other `package main` is a test
fixture in its own module, built by a test, neither a product binary nor used
by the product; the `Makefile` and `.goreleaser.yaml` identify and build
`./cmd/helm`. For gatekeeper, class D: D is plausible on Gatekeeper's own
evidence and preferred under §14.3 — its README calls them Gatekeeper
components, the chart has separate audit and controller-manager Deployments
using the same image with different operations, and the audit Deployment is
independently switchable; the counterevidence is recorded, that Gatekeeper is
also presented as one product with a companion CLI, in one module without a
workspace. External-secrets is a consistency check, not a test that decides
Gatekeeper's class. The proposed class B, its comparisons, its six-directory
inventory and its primary designation are historical; its B-over-A claim that
there was "not one clear primary executable" was overstated, since B can
designate a documented primary. The four step-1 readings keep their standing
and, under D, inform universe membership. For cert-manager, class D: D is
plausible on the separately built, packaged and documented controller, webhook
and CA injector, and is preferred over B; the five container binaries are not
all components; the `acmesolver` ruling stands and the `startupapicheck` and
`acmeprobe` readings remained pending at that ruling, distinct from it, since
ruled the same day. For loki, class D: D is plausible on the repository's
documented components — the Loki service and tools, an operator on its own
release line, and plugins delivered into other programs; the release archive's
four commands are evidence for a multi-binary presentation, but their number
alone does not establish that A lacks a clear primary; A and B may remain
plausible, and §14.3's preference selects D over them, ruling D over A and D
over B on that basis. These rulings settle classes, not their unruled
registration fields: existing approved or ruled scopes and targets remain in
force, and other scopes, targets, expected sets, universes, selection rules and
readings keep their labels. The rulings reached this file relayed in a session
brief.

**The re-check readings of items 21–24 and cert-manager's `startupapicheck`
and `acmeprobe` — Ruled by the owner, 2026-10-13.** For nomad,
`drivers/docker/cmd` qualifies at step 2: its `main.go`, lines 4–8,
presents a buildable external Docker-driver plugin binary with two entry
points, the driver and its logging child, and gives a build command; the
counterevidence stands recorded, that Nomad also registers the driver
built in, `helper/pluginutils/catalog/register.go`, line 22, and
`register_cgo.go`, line 24. Agent invocation alone decides nothing:
"Invocation by another process, alone, does not establish a subordinate
role" (`spec/depmag_spec.md:3495–3496`). The judgement rests on the
external binary's documented responsibilities; it is consistent with the
shim ruling of 2026-10-11 without applying that ruling as a test.
`demo/digitalocean/app` is untouched, and nomad's class-B candidate
inventory is unchanged, since class B enumerates buildable mains
regardless of qualification. For loki, the eight readings are ruled as
proposed: `querytee`, `dataobj-inspect` and `querycomparator` qualify at
step 2; `logql-analyzer`, `tools/bloom/filter-test`,
`tools/bloom/inspector`, `tools/dataobj-sort` and `operator/cmd/loki-broker`
do not; the contrary evidence recorded for each stands, including the
`operator/Makefile`'s "CLI binary" wording for `loki-broker`; L1, L2 and L3
are unchanged. For jaeger, `tracegen` is excluded at step 1 as a benchmark
tool and `savetracetest` at step 1 as a test helper, as proposed. For
argo-cd, the GitOps Agent qualifies at step 2, with no step-1 category
established: its README presents its CLI and tells readers how to install
it, `gitops-engine/agent/README.md`, lines 3 and 20; the adverse facts
stand — its image recipe refers to a `Dockerfile` absent from
`gitops-engine/`, its installation commands refer to manifests outside this
tree, and Argo CD's release builds no agent — weighed without erasing the
README's presentation; the release-based selection rule, since ruled, omits
the agent by name and still selects `./cmd`. For cert-manager,
`startupapicheck` does not qualify at step 2: its documented job is to
check cert-manager readiness and wait for webhook endpoints as a Helm
post-install hook, `cmd/startupapicheck/main.go`, line 45, and the chart
README, line 2024, subordinate to the installed components; `acmeprobe` is
excluded at step 1 as a test helper, since `prober.go`, lines 5–7, says it
runs against an ACME CA and its usage comment runs it from source against
the Let's Encrypt staging directory, calling that run a test at lines
21–22; it does not implement the CA. None of these rulings depends on the
effective-context measurement. For loki, jaeger and argo-cd the ruled
readings settle universe membership while each universe as a whole, its
selection rule and its targets stayed proposals at that ruling, the rules
choosing the same targets, all since ruled later the same day;
cert-manager's two exclusions left its then-proposed three-member
universe and selected targets as drafted, since ruled. Step-1 exclusions
are outside a
universe, not members omitted by a selection rule. The rulings reached this
file relayed in a session brief.

**Fifteen module scopes and their reasons — Ruled by the owner,
2026-10-13.** The module statuses recorded in fifteen sections are ruled as
recorded. Batch 1: fzf's and restic's sole modules in scope; viper's root in
scope and designated, `remote` omitted; testify's root in scope and
designated, `_codegen` omitted. Batch 2: containerd's root in scope, its
approved `api` omission unchanged. Batch 3: argo-cd's root in scope,
`gitops-engine` and `hack/get-previous-release` omitted; gitea's sole module
in scope; helm's root in scope and its test-fixture module omitted;
gatekeeper's sole root module in scope; external-secrets' root in scope and
its other sixty-four modules omitted under the six recorded, checkable
groups. Batch 4: rook's root in scope and `pkg/apis` omitted; loki's root in
scope and its other four modules omitted; nomad's root in scope, `api` and
`jobspec2` omitted, with `tools` already ruled omitted under N2;
cert-manager's controller, webhook and cainjector modules in scope and its
other five modules omitted; jaeger's root in scope and its other two modules
omitted. The scope reasons are repaired where they depended on a target
selected later: §14.3 "fixes each as in scope or omitted before any target
is selected" (`spec/depmag_spec.md:3523–3524`), and "An omission carries a
reason drawn from the repository" (`:3524`); the ruling of 2026-10-09
explains why, since otherwise "a module can leave scope by nobody looking
at it" (`docs/decisions/PENDING-DECISIONS.md:#`). Each repaired row states
the module's independent role, release boundary or protocol rule from the
section's recorded evidence; a true statement about which selected target a
module owns may remain, identified as a consequence. No module that holds a
universe member is omitted for having "no documented application target":
etcd's root is omitted on the release boundary `etcd_build` defines and its
recorded BOM-support role, with its approved scope and statuses preserved;
argo-cd's `gitops-engine` on its role as a reusable library tagged for
downstream consumers from Argo CD's release ref, whose qualifying Agent
stays a universe member Argo CD's release does not build; loki's `operator`
on its separate release line relative to the Loki release archive analysed
here. This pass changes no target, universe, selection rule or expected
module set; cert-manager's omitted root and its proposed first-party
ownership assertion concern different decisions, neither changed. The
rulings reached this file relayed in a session brief.

**The six documented application-target universes and their selection
rules — Ruled by the owner, 2026-10-13.** Ruled together; each ruling
covers the universe's recorded membership, the readings that place
programs inside or outside it, and the selection rule. argo-cd: a universe
of two, `argocd` at `cmd` and the GitOps Agent at `gitops-engine/agent`,
with nine directories outside it at step 1 on recorded role evidence,
2 + 9 = 11; the rule is the repository's own release configuration —
`.goreleaser.yaml` declaring the single build `main: ./cmd`, and the image
running `make argocd-all`, whose recipe builds `./cmd` — selecting `./cmd`
and omitting the Agent by name because the release builds no agent.
external-secrets: a universe of two, the root package under which the
documentation's three components are recorded and which they share, and
`./cmd/esoctl`; no other `package main` exists, so nothing sits outside
it; both members selected; the alternative rule following the ESO release
line alone is rejected rather than left open. gatekeeper: a universe of
two, the manager at `.` and `gator` at `./cmd/gator`, with the `helmify`
generator and the three example programs outside it at step 1, 2 + 4 = 6;
both members selected. loki: a universe of seventeen, `logline-util` under
L1 and `passthrough-gateway` under L3 included, with ten directories
outside it, four at step 1 and six at step 2 — `index-analyzer` under L2
and the five readings ruled 2026-10-13 — 17 + 10 = 27; the rule is the
repository's own, the commands the release archive packages, the
`Makefile`'s `dist` target with the release workflow running
`make dist packages`, selecting four and omitting thirteen by name.
cert-manager: a universe of three, re-derived from five when `acmesolver`
and `startupapicheck` were ruled not to qualify, with eight directories
outside it, `acmeprobe` among them at step 1, 3 + 8 = 11; all three
selected. jaeger: a universe of six, with five directories outside it —
`tracegen` and `savetracetest` at step 1, `hotrod`, the integration helper,
and the dashboard generator in an omitted module — 6 + 5 = 11; the rule is
the line `CONTRIBUTING.md` draws between "The main Jaeger binary",
"Component" and its "Utility to …" entries, selecting `./cmd/jaeger` and
`./cmd/remote-storage` and omitting the four utilities; the section's
statement that `tracegen` is outside the universe on its documented
benchmark role, not on carrying the same label, stands as part of the
ruling. The subset rules for argo-cd, loki and jaeger use recorded
repository distinctions and account for their omitted members;
external-secrets, gatekeeper and cert-manager select their entire
universes. None claims a representative subset or uses an outcome-based
tie-break. For these six sections the target patterns, working
directories, primaries and expected module sets retain their labels;
measuring the effective context does not itself finalize an expected set,
which freezes when the corpus-wide preflight closes. The ruling reached
this file relayed in a session brief.

**containerd's B over A, nomad's primary, and the pending target
registrations — Ruled by the owner, 2026-10-13.** containerd: B over A is
ruled. The old "no one clear primary" reason is kept in place, struck,
because it conflicts with the approved `./cmd/containerd` primary. A is
plausible on that documented primary; B is also plausible on the
repository's multiple documented commands, `containerd`, `ctr` and the shim
among them; and §14.3 prefers B: "Among plausible classes, prefer D, then
B, then A" (`spec/depmag_spec.md:3481`). The approved class B, primary and
`api` omission stand. `containerd-stress` remains excluded at step 1, which
does not remove a buildable `main` from B's enumeration; buildability of
the provisional inventory awaits the preflight. nomad: `.` is ruled
primary, on indirect but sufficient evidence — `README.md`, line 27,
presents Nomad as running "as a single binary", and `GNUmakefile`, line
90, builds the root package as `nomad` — with the documented plugin
launcher remaining another command. N1's class B and B-over-A conclusion
stand, its "no one clear primary executable" reason preserved and struck;
the comparison is restated: A is plausible on the documented Nomad binary,
B is plausible with the documented launcher beside it, and §14.3 prefers
B. This rules the primary only, not nomad's final buildable target set.
Class D target registrations: the recorded patterns and working directories
are ruled — argo-cd `./cmd`; external-secrets `.` and `./cmd/esoctl`;
gatekeeper `.` and `./cmd/gator`; loki `./cmd/loki`, `./cmd/logcli`,
`./cmd/loki-canary` and `./cmd/lokitool`; jaeger `./cmd/jaeger` and
`./cmd/remote-storage`, all from their repository roots; and for
cert-manager three separate `.` patterns, run respectively from
`cmd/controller`, `cmd/webhook` and `cmd/cainjector`. No historical class-B
primary designation transfers to class D. cert-manager's patterns share a
target string but have different registered expected `first_party_modules`
sets; a result's identity also includes "`effective_context`,
`matched_packages`" and "the configuration's `digest`"
(`spec/depmag_spec.md:2517–2518`), so the repeated string requires no new
identity rule, and pattern resolution and the actual matched sets remain
subject to the preflight. Class A target registrations: helm `./cmd/helm`,
rook `./cmd/rook` and gitea `.`, each from the repository root, are ruled;
fzf, restic, goreleaser, caddy and nats-server keep their approved
patterns untouched, and etcd's three patterns remain held under R6. Class B
inventories: containerd's fifteen and nomad's five directories are ruled as
the recorded static `package main` inventories only, their provisional
target-pattern and final-buildability standings preserved; the effective
context and §14.4's preflight determine which are buildable, and five
containerd directories have single-OS constraints. Not ruled: any expected
module set, which keeps its label until the corpus-wide preflight closes.
The rulings reached this file relayed in a session brief.

**Four readings and the expected module sets — Ruled by the owner,
2026-10-13.** nomad: `demo/digitalocean/app` is excluded at step 1 as a
benchmark, on positive role evidence in its `bench.go` — line 59 prints
"benchmarking %d allocations", line 77 reports "time to first running", and
line 96 names the embedded job `bench` — the draft's earlier "not presented by
anything in the tree" ground preserved and struck, and its thin-documentation
flag resolved; `plugins/device/cmd/example/cmd` is excluded at step 1 as an
example, on its `main.go`, line 18, description of "our example device plugin".
Class B still enumerates both directories if buildable, regardless of
qualification, and neither reading changes nomad's target inventory. gitea: the
three step-1 readings are ruled on their recorded roles, with precise grounds —
the five top-level Go files in `build/` each carry `//go:build ignore` and are
generators, which says nothing about files under `build/openapi3gen`, so the
reading and the over-wide sentence in the ruled class-A rationale are narrowed,
that ruling preserved; `modules/charset/generate` generates the file whose
header names that generator; in `tools/`, the `Makefile` runs `lint-go-all.go`
and the coverage merger, and `tests/sqlite.ini.tmpl` runs the test helper as a
render command, not all three run by scripts. helm: the `extismv1-test` `main`
is excluded at step 1 as a test helper in a fixture module, which
`internal/plugin/runtime_extismv1_test.go`, line 68, builds. Expected module
sets: the owner approved on 2026-10-13 the exact `first_party_modules`
values attached to the forty-nine drafted target entries, reproduced in this
registration, as expectations for the preflight. Each listed set has one
module. etcd's three entries expect,
respectively, `go.etcd.io/etcd/server/v3`, `go.etcd.io/etcd/etcdctl/v3` and
`go.etcd.io/etcd/etcdutl/v3`; cert-manager's three `.` entries expect their
respective `controller-binary`, `webhook-binary` and `cainjector-binary`
modules; in each other repository every drafted target expects that section's
recorded in-scope owning module — the membership was verified entry by entry
while recording this ruling, not by count alone. Approval of an expected set
does not approve a proposed or held target pattern, establish buildability, or
establish that a pattern resolves: etcd's R6 hold remains, and containerd's and
nomad's class-B target patterns and final buildable sets remain provisional.
§14.4 tests registered patterns under the measured effective context, permits
recorded pre-measurement amendments, and freezes expected sets when the
corpus-wide preflight closes; a newly discovered class-B target needs its own
recorded expected set. The rulings reached this file relayed in a session
brief.

**external-secrets' ownership — Ruled by the owner, 2026-10-13.** The
owner judges the sixty-one modules in the recorded `apis`, `runtime`,
provider and generator groups to be External Secrets Operator code, on
`docs/contributing/release.md`, lines 7–15 — "External Secrets Operator
uses a multi-module structure with the following modules:", the list of
`/apis`, `/runtime`, `/providers/v1/*`, `/generators/v1/*` and `/`, and
"**All modules share the same version tag.**" — and on the fixed module
inventory. When collection shows one of them reached, it is classified
`first-party` through an explicit, recorded assertion; this includes a
provider reached despite the current build-tag expectation. A matching path
prefix is not a corpus-wide ownership rule, and the decision does not
extend to `e2e` or `hack/`. It decides authorship, not reach: the package
graph and any ownerless paths remain to be measured per target. The
assertions actually applied, their configuration bytes and their digest are
recorded at collection, and configured results stay identifiable as such.
The draft's statement that the need for configuration is not yet
established is preserved, and the approved expected module sets do not
change. Other repositories' anticipated assertions, etcd's included, stay
open on their own evidence. The ruling reached this file relayed in a
session brief.

**The eleven "why it and not another" sentences — Approved by the owner,
2026-10-13.** Ruling 4 requires a specific, auditable reason for choosing
a repository for its row, not a feature unique to that repository; a reason
may share a feature with another repository if it explains what this
repository was chosen to contribute and rests on its recorded evidence. The
owner records that interpretation in the approval ledger; no spec or
decision-register edit follows. Approved as drafted: argo-cd, gitea,
external-secrets, rook, loki, jaeger, nomad and flannel. Approved with the
owner's replacement wording: helm, gatekeeper and cert-manager, each
recorded in its section with the draft's wording kept as superseded.
Approval does not claim the owner originally drafted the wording.
Historical sentences keep their status. The approval reached this file
relayed in a session brief.

**Class C wording, swept 2026-10-13.** "Class C applies only where no
`main` package in the pinned repository qualifies"
(`spec/depmag_spec.md:3481–3482`), so C is unavailable wherever an
established qualifying `main` makes that condition fail. Every section
whose class is A, B or D now names a qualifying `main` in its C statement,
and the author's-reading closers those statements carried are removed,
since the statements follow from ruled or approved facts; they are
consequence statements, not rulings, and no unrelated proposed reading is
promoted. testify's condition check, where no `main` qualifies, and
viper's, where no `main` exists, stand as approved; caddy's ruled "C is
unavailable" stands; historical and struck text keeps its status.

**D dismissals resting on module or workspace shape, repaired 2026-10-13.**
"Class D is assigned by owner judgement on recorded evidence, not by a
mechanical property" (`spec/depmag_spec.md:3506–3507`), and gatekeeper's
ruled class D has one module, so a module count or the absence of `go.work`
cannot by itself dismiss D. All twenty sections were searched. Direct
mechanical inferences in fzf, restic, viper and caddy, and bare "D has no
components" statements in testify, goreleaser, nats-server, gitea and helm,
are replaced by assessments on each section's recorded product evidence,
labelled the draft's where unruled; where the repaired reason sat in an
approved class paragraph, the section says the approval is unchanged.
Rook's ruled D judgement, which weighs the API module's documented role,
and every ruling that mentions module shape as evidence without making it
the test, stand. No class decision is new.

**The collection context and the initial pattern expectations — Ruled by the
owner, 2026-10-13.** The owner measured the effective context in a Colima
container running the official `golang:1.27.1-bookworm` image at a recorded
digest, `linux/amd64`, `--network none`, `GOTOOLCHAIN=local`, and ran `go env
GOWORK` in separate clean scratch checkouts at the twenty registered SHAs,
never in the read-only clones; the values and their status — measured, derived
from the toolchain's module-mode rule over the recorded vendor facts, or policy
— are recorded under [Effective
context](#effective-context--policy-and-measured-values) and in every section.
On that measurement R6 is discharged, etcd's three root-relative patterns
becoming initial registration expectations, and containerd's fifteen and
nomad's five root-relative spellings are adopted as initial pattern
expectations; none of these establishes that a pattern resolves or a `main`
builds, which remain the collection-time preflight's. The rulings reached this
file relayed in a session brief.

**Maintenance note, 2026-10-10 — completed owner-side, 2026-10-11.** §14.3
now states all three. The precedence ordering is "Among plausible classes,
prefer D, then B, then A" (`spec/depmag_spec.md:3481`), with class C
reserved for where "no `main` package in the pinned repository qualifies"
(`:3482`). The two-step test is written as "A `main` package qualifies in
two steps" (`:3486`), carrying the general negative, "Invocation by another
process, alone, does not establish a subordinate role" (`:3495–3496`). And
the limit on what qualification decides is "Qualification informs
classification; it does not by itself decide the class, and it does not
select targets" (`:3499–3500`). The decision register records it under "the
second step of the documented-`main` test is clarified"
(`docs/decisions/PENDING-DECISIONS.md:#`). The citations this file makes
into §14.3 and §14.4 were rebased in that change.

**Re-check under the clarified step 2, 2026-10-10.** Every recorded
`package main` in all twenty sections was re-read against its pinned tree,
each clone first confirmed at its recorded pin. Each section that changed
records the new evidence and judgement. In summary:

| Repository | Outcome |
|---|---|
| etcd | unchanged; the eleven approved category readings rest on positive role evidence and the six universe members are tools or components in their own right; D over A and D over B ruled by the owner, 2026-10-12 |
| fzf, restic, viper, goreleaser, nats-server, rook, gitea | unchanged |
| helm | unchanged by the re-check; class A ruled by the owner, 2026-10-13, B not plausible |
| gatekeeper | unchanged by the re-check; class D ruled by the owner, 2026-10-13, superseding the proposed class B; the four step-1 readings keep their standing |
| testify | unchanged by the re-check; B ruled not plausible by the owner, 2026-10-12, class C's condition satisfied |
| caddy | unchanged by the re-check; C ruled unavailable by the owner, 2026-10-12 |
| external-secrets | unchanged by the re-check; class D ruled by the owner over B and A, 2026-10-12 |
| containerd | the shim, re-grounded on its documented responsibilities, qualifies at step 2 by the owner's later ruling, 2026-10-11; `containerd-stress`, a test helper, is excluded at step 1 by the same ruling; `ctr` qualifies at step 2 by the same ruling; class, primary and provisional inventory unchanged |
| flannel | the approved ground re-expressed at step 2; class A then unchanged; class B ruled by the owner, 2026-10-12, the step-2 reading preserved |
| argo-cd | unchanged; the re-check is recorded in the section; class D ruled by the owner over A and B, 2026-10-13; the GitOps Agent qualifies at step 2 by the owner's ruling of 2026-10-13 |
| nomad | the reading of `drivers/docker/cmd` re-grounded on its documented role, then proposed as an alternative packaging of a driver the agent builds in; ruled by the owner, 2026-10-13, to qualify at step 2 on the external binary's documented responsibilities, the proposal superseded; class B and the provisional inventory unchanged; B over D ruled by the owner, 2026-10-12 |
| loki | L1 and L2 recorded; `querytee`, `dataobj-inspect` and `querycomparator` proposed to qualify, ruled so by the owner, 2026-10-13, with the five proposed non-qualifying readings ruled as proposed; `passthrough-gateway` qualifies by the owner's later ruling L3, 2026-10-11; proposed universe seventeen; selection rule, scope and targets unchanged; class D ruled by the owner over A and B, 2026-10-13 |
| cert-manager | `acmesolver` does not qualify by the owner's later ruling, 2026-10-11, and `startupapicheck` does not qualify by the owner's ruling of 2026-10-13, each re-grounded on its documented role rather than on being started by another process; `acmeprobe` excluded at step 1 as a test helper by the same ruling; universe, selection, scope and targets re-derived from five to three; class D ruled by the owner over B, 2026-10-13 |
| jaeger | `tracegen` and `savetracetest` step-1 evidence re-assessed, and both exclusions ruled by the owner as proposed, 2026-10-13; class D ruled by the owner over B and A, 2026-10-12, and the class-B inventory kept as historical |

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

| # | Repository | Composition row (owner's) | Alternative row (owner's) | Origin pool (owner's) | Pinned SHA (fixed for this registration) | Vendors at the pin; cache priming | Section |
|---|---|---|---|---|---|---|---|
| 1 | `caddyserver/caddy` | services / APIs | — | landscape; appears in both, landscape is the owner's choice | `d588d5c8f0a48a44851a218bbfc3d6edc0e4be17` | does not vendor at the pin (its release creates a vendor tree at build time, not in the tree); no priming recorded for this registration, pending collection | [drafted, batch 2](#caddyservercaddy) |
| 2 | `etcd-io/etcd` | services / APIs | — | landscape; appears in both, landscape is the owner's choice | `f061acd0902d489041448cdd19d71a345d27b9f5` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 1](#etcd-ioetcd) |
| 3 | `go-gitea/gitea` | services / APIs | — | awesome-go (only pool) | `251e697b0a0f02118b9f167fa41095a626050786` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 3](#go-giteagitea) |
| 4 | `nats-io/nats-server` | services / APIs | — | landscape; appears in both, landscape is the owner's choice | `64dda80fdd87b41b2afcdc5faf5d846db6c189b0` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 2](#nats-ionats-server) |
| 5 | `junegunn/fzf` | CLI tools | — | awesome-go (only pool) | `33a3456921a17c53f42f8610783b6d379d652d3e` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 1](#junegunnfzf) |
| 6 | `restic/restic` | CLI tools | — | awesome-go (only pool) | `5127c4abf921857fde4ae51f566c86028c8c2911` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 1](#resticrestic) |
| 7 | `goreleaser/goreleaser` | CLI tools | — | awesome-go (only pool) | `ccaac66e8d36f5ce989ea129314af17bc26e650e` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 2](#goreleasergoreleaser) |
| 8 | `helm/helm` | CLI tools | — | landscape (only pool) | `dc56a44fee5ac036807348bc48653bc93d714953` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 3](#helmhelm) |
| 9 | `cert-manager/cert-manager` | controller / operator | — | landscape (only pool) | `14cdf1b0a89afc5501b132e9265a90564fef91ee` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 4](#cert-managercert-manager) |
| 10 | `open-policy-agent/gatekeeper` | controller / operator | — | landscape (only pool) | `1c9f9b6ed1b3d1bc6a9b22a044f520cc43c8f454` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 3](#open-policy-agentgatekeeper) |
| 11 | `external-secrets/external-secrets` | controller / operator | — | landscape (only pool) | `088f9e5ff057d35bd9f68779893b691abb948b33` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 3](#external-secretsexternal-secrets) |
| 12 | `rook/rook` | controller / operator | cloud / infrastructure agents | landscape (only pool) | `b50d3d86efa83e7d2ddecac3c2b400fa1f11aa58` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 4](#rookrook) |
| 13 | `jaegertracing/jaeger` | observability | — | landscape; appears in both, landscape is the owner's choice | `200047e6ccc68535b283714237f5621df67b9b97` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 4](#jaegertracingjaeger) |
| 14 | `grafana/loki` | observability | multi-binary or monorepo | landscape (only pool) | `7be2bb61a18df309321d351305e4b3066f0a3445` | vendors: `vendor/modules.txt` present; priming not applicable | [drafted, batch 4](#grafanaloki) |
| 15 | `hashicorp/nomad` | cloud / infrastructure agents | CLI tools | landscape (only pool) | `802823357fbaeb12d80d5407bcc04a914bdaa0fb` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 4](#hashicorpnomad) |
| 16 | `flannel-io/flannel` | cloud / infrastructure agents | — | landscape; appears in both, landscape is the owner's choice | `0f70536f15f281279dab39fb9d575c646c7eea34` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 2](#flannel-ioflannel) |
| 17 | `spf13/viper` | libraries | — | awesome-go (only pool) | `528f7416c4b56a4948673984b190bf8713f0c3c4` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 1](#spf13viper) |
| 18 | `stretchr/testify` | libraries | — | awesome-go (only pool) | `87a7b9d57689f6579db2da795ab8deeab29cb724` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 1](#stretchrtestify) |
| 19 | `containerd/containerd` | multi-binary or monorepo | — | landscape (only pool) | `3ea5bdbfbd9f25dd1720dd28552510c50bc85ca9` | vendors: `vendor/modules.txt` present; priming not applicable | [drafted, batch 2](#containerdcontainerd) |
| 20 | `argoproj/argo-cd` | multi-binary or monorepo | — | landscape (only pool) | `7f7a9dcf24b467f184e6194649977913028c6528` | does not vendor; no priming recorded for this registration, pending collection | [drafted, batch 3](#argoprojargo-cd) |

All twenty sections are registered. Each owner label in them says what the
owner approved or ruled; the anticipated ownership assertions keep the
*Proposed* label until collection, the draft's plausibility assessments are
labelled the draft's, and what the draft offered otherwise stands in the
record as history.

**The priming column.** The decision register requires, "per repository,
does it vendor, and if not, when was the cache primed"
(`docs/decisions/PENDING-DECISIONS.md:#`). The column takes each
repository's vendor status from its own recorded shape facts: two of the
twenty, containerd and loki, carry `vendor/modules.txt` at the pin, so
priming is not applicable to them; the other eighteen do not vendor at the
pin, caddy included, whose release creates a vendor tree at build time that
is not in the pinned tree. For each nonvendoring repository the entry reads
that no priming is recorded for this registration and is pending
collection: this registration records no priming event, and the entry does
not assert that any machine's module cache is empty. The column is separate
from the effective context, whose measured values are recorded in every
section.
Nothing was primed and no Go or `depmag` command was run against the
clones.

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

**Every SHA in the summary is fixed for this registration — Ruled by the
owner, 2026-10-12.** The twenty revisions are fixed at the full SHAs
recorded in this draft, and upstream movement does not require repinning.
This supersedes the earlier formulation, that the registered revision is
"the default branch's HEAD at registration, recorded as a full SHA"
(`docs/decisions/PENDING-DECISIONS.md:#`), which the register keeps on
record beside the ruling as what was ruled before it. The confirmatory
study needs a predeclared, reproducible snapshot rather than the newest
code: the repositories were drawn from a fixed external pool, and their
SHAs are recorded before any confirmatory measurement, which is what makes
the selection auditable. Following a moving HEAD would add repeated
re-reading and review without improving that test, and would risk the
evidence changing during registration itself. No comparison with a remote
default-branch HEAD is a step before the registration commit: none was made
by this draft, and none is required. The entry that listed that comparison
under [Open for the owner](#open-for-the-owner-not-proposals) is closed.

Reported triage, not an independently verified measurement: of the twenty
remotes compared on 2026-10-12, ten differed from the SHAs recorded here.
The consequence is stated rather than hidden. The dataset's claims describe
these exact commits, not current upstream code, so a later reader comparing
a section against today's upstream may find differences, which is expected.
§14.4 is unaffected: it requires resolution "at that target's pinned
revision" (`spec/depmag_spec.md:3623–3624`), which a fixed revision
satisfies. The ruling reached this file relayed in a session brief.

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
proposals. The batch 3 and 4 proposals were approved or ruled through the
entries of 2026-10-12 and 2026-10-13 below, except the anticipated
ownership assertions listed under "Not expressly ruled at registration".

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
- caddy, goreleaser and nats-server: class A; flannel: class A, including
  the recorded distinction between `flanneld` and the deployment helper
  `install-conf` — the class A decision since superseded by the owner's
  ruling of 2026-10-12, class B, below, which preserves the distinction as
  the approved step-2 reading;
- the target patterns and module scopes of caddy (`./cmd/caddy`), goreleaser
  (`.`), nats-server (`.`) and flannel (`.`), each, in the owner's words,
  context-independent because the repository carries no `go.work` and the
  pattern names a package in the single module that owns it; flannel's
  second pattern, `./cmd/install_conf`, is ruled 2026-10-12, below;
- no ownership assertion anticipated for batch 2. containerd's versioned,
  vendored `api` module is left unasserted. That choice does not by itself
  establish admission or comparability; those are checked at collection.

**Ruled by the owner, in the Nomad correction pass:**

- **N1.** nomad's plugin launcher, `plugins/shared/cmd/launcher`, is a
  documented runnable command; nomad is class B; and B over A, on that
  evidence. The draft's A-over-B comparison is withdrawn.
- **N2.** nomad's `tools` module is omitted from scope, on the roles its
  `GNUmakefile` gives `tools/missing` and `tools/cl-entry`.
- **N3.** nomad's five root-module `package main` directories are recorded
  as a provisional class-B candidate inventory; N3 fixes their standing as
  provisional and approves none of them as targets. The five are since
  ruled a static `package main` inventory, 2026-10-13, their patterns and
  final buildability still provisional.

**Ruled by the owner, 2026-10-10:**

- step 2 of the documented-main test, clarified; see
  [Conventions](#conventions). Its two illustrations, `etcdctl` counting
  and flannel's `install-conf` not counting, are approved readings; the
  ruling approves no other repository's reading. flannel's approved class A
  was re-expressed on that ground, with the class then unchanged; class B
  is ruled 2026-10-12, below, the reading preserved;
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
  [Conventions](#conventions). restic's approved target and sentence were
  unaffected. Not settled at that ruling, and since ruled or approved on
  2026-10-13: gitea's and rook's module scopes, target patterns, expected
  module sets and "why it and not another" sentences, and restic's module
  scope and expected module set. Also not settled then: testify's
  C-over-B comparison, since ruled
  2026-10-12 below; and the flags of containerd, nomad, jaeger and
  external-secrets, since resolved by the rulings of 2026-10-12 below.
- containerd's three re-check readings and cert-manager's `acmesolver`:
  `ctr` qualifies at step 2, `containerd-stress` is excluded at step 1, the
  shim qualifies at step 2, and `acmesolver` does not qualify. Each ground
  is recorded where the reading is. See [Conventions](#conventions). It
  does not approve containerd's B-over-A comparison, and containerd's
  precedence flag, on its B-over-D comparison, stood at that ruling, since
  resolved 2026-10-12; it settles none of
  containerd's B-over-D comparison, class-B
  target set or root-module scope, nor cert-manager's `startupapicheck` and
  `acmeprobe` readings, its class or the rest of its item.

**Ruled by the owner, 2026-10-12:**

- the twenty pins: each revision is fixed for this registration at the full
  SHA recorded in its section, and upstream movement does not require
  repinning. This supersedes the default-branch-HEAD formulation and closes
  the remote-HEAD comparison; see
  [The pins, and their standing](#the-pins-and-their-standing). It approves
  no proposal and fixes no effective-context value;
- containerd: D is not plausible on the full recorded evidence, and B over D
  is ruled. The approved class B and the approved omission of the API module
  stand; B over A, the root module's scope and the final class-B targets
  remained proposals at that ruling; the root's scope and B over A are since
  ruled and the fifteen spellings since adopted as initial expectations,
  2026-10-13, and the final buildable set awaits the preflight. The
  precedence flag is resolved;
- nomad: D is not plausible, and B over D is ruled. N1's class B and B over
  A stand; the other scope and target proposals remained at that ruling,
  the scopes, the `.` primary and the static inventory since ruled,
  2026-10-13. The precedence flag is resolved;
- jaeger: D is plausible, on `remote-storage`'s documented component status,
  and class D is ruled over B and A. The ruling approves no module scope,
  universe, selection rule, target, expected module set or ownership
  assertion; the section's class-B inventory and primary designation are
  kept as historical proposals, no longer operative. The precedence flag is
  resolved;
- external-secrets: D is plausible, on its three documented components and
  `esoctl`'s own release workflow, and class D is ruled over B and A. The
  ruling approves no module scope, universe, selection rule, target,
  expected module set or ownership assertion; the section's two-target
  class-B inventory and B-over-A comparison are kept as historical
  proposals, no longer operative. The precedence flag is resolved.
  See [Conventions](#conventions) for all four;
- etcd: the recorded comparisons of D over A and of D over B are ruled. Over
  A, the image's default command does not decide the class; over B, both
  classes would register the same three targets, and identical target
  patterns decide no class. D is chosen on the recorded component
  structure. The approved class D, universe and selection rule are
  unchanged; R2's struck second reason stays struck;
- testify: B is not plausible on the full record — its two `package main`
  directories are documented internal tools, neither qualifying under
  step 1 — and class C's condition is satisfied across the pinned
  repository. C is conditional, not preferred over B. The approved class C
  and `./...` target stand;
- caddy: C is unavailable, because the `cmd/caddy` `main` qualifies. The
  old "C is plausible" reading is superseded and the A-over-C comparison is
  closed as unnecessary; the platform and plugin evidence is kept as
  context. The approved class A and target stand;
- flannel: B is plausible and, under §14.3's preference, flannel is class B.
  The class A decision and its A-specific selection rationale are
  superseded and kept as historical. Preserved: the approved one-module
  scope, the approved `.` target pattern and the approved step-2 reading
  that `install-conf` does not qualify. Under B the targets are both
  buildable mains from the repository root, `.` and `./cmd/install_conf`;
  the ruling identifies the second pattern, and its expected module set,
  then proposed, is since approved, 2026-10-13. `flanneld` is primary. The
  approved "why it and not another" sentence is kept as historical where it
  calls flannel an A case, and a replacement, then proposed, is since
  approved, 2026-10-13. The composition rows are unchanged. The
  open question whether B is plausible is closed.
  See [Conventions](#conventions) for these four.

**Ruled by the owner, 2026-10-13:**

- argo-cd: D is plausible, so §14.3 prefers it and the class is D; D over A and
  D over B are ruled on a record corrected as to the gitops-engine tag, which
  the release workflow derives from Argo CD's own release ref and which
  establishes neither independent versioning nor a separate release of the
  agent binary. The in-tree library is supporting evidence, not decisive. The
  section's counterevidence is kept. The flag on counting separately documented
  components that share `./cmd` once is resolved under the direction of
  2026-10-12; the ruling does not rule on the GitOps Agent, whose step-2
  qualification remained open as proposals item 24. The universe count,
  selection rule, module statuses, target, expected module set and "why it and
  not another" sentence remained proposals at that ruling; all are since ruled
  or, for the expected set and the sentence, approved, 2026-10-13. See
  [Conventions](#conventions);
- helm: class A, and B is not plausible. The only other `package main` is a
  test fixture in its own module, built by a test; it is neither a product
  binary nor used by the product. The `Makefile` and `.goreleaser.yaml`
  identify and build `./cmd/helm`. The corpus-wide C wording was left for the
  deferred cleanup, done 2026-10-13;
- gatekeeper: class D, plausible on Gatekeeper's own evidence and preferred
  under §14.3 — the README's "Gatekeeper components", the chart's separate
  audit and controller-manager Deployments using one image with different
  operations, the audit Deployment independently switchable — with the
  counterevidence recorded: one product with a companion CLI, in one module
  without a workspace. External-secrets is a consistency check, not a deciding
  test. The proposed class B, its comparisons, six-directory inventory and
  primary designation are historical, no longer operative; its B-over-A claim
  of no clear primary was overstated. The four step-1 readings keep their
  standing. The class-D registration — scope, universe, selection rule,
  targets, ownership configuration — was then this draft's proposal, its
  scope, universe, selection rule and targets since ruled, 2026-10-13;
- cert-manager: class D, plausible on the separately built, packaged and
  documented controller, webhook and CA injector, and preferred over B. Not all
  five container binaries are components. The `acmesolver` ruling stands; the
  `startupapicheck` and `acmeprobe` readings remained pending at that ruling,
  distinct from it, since ruled the same day;
- loki: class D, plausible on the documented components — the Loki service and
  tools, the operator on its own release line, and plugins delivered into other
  programs. The release archive's four commands do not by their number
  establish that A lacks a clear primary; A and B may remain plausible, and
  §14.3's preference selects D. D over A and D over B are ruled on that basis.
  These four rulings settle classes, not their unruled registration fields. See
  [Conventions](#conventions);
- the re-check readings of items 21–24 and cert-manager's `startupapicheck` and
  `acmeprobe`: nomad's `drivers/docker/cmd` qualifies at step 2, on the
  external binary's documented responsibilities, with the built-in registration
  recorded as counterevidence; `demo/digitalocean/app` is untouched and the
  class-B candidate inventory unchanged. loki's eight readings are ruled as
  proposed — `querytee`, `dataobj-inspect` and `querycomparator` qualify,
  `logql-analyzer`, the two bloom tools, `dataobj-sort` and `loki-broker` do
  not — with L1, L2 and L3 unchanged. jaeger's `tracegen` and `savetracetest`
  are excluded at step 1 as proposed. argo-cd's GitOps Agent qualifies at step
  2, no step-1 category established, the adverse facts retained. cert-manager's
  `startupapicheck` does not qualify at step 2, and `acmeprobe` is excluded at
  step 1 as a test helper. The rulings settle those readings only: every
  universe, selection rule, module scope, target and expected set keeps its
  label, and none depends on the effective-context measurement. See
  [Conventions](#conventions);
- fifteen module scopes: the module statuses recorded in the sections of fzf,
  restic, viper, testify, containerd, argo-cd, gitea, helm, gatekeeper,
  external-secrets, rook, loki, nomad, cert-manager and jaeger are ruled as
  recorded, viper's and testify's designations included; etcd's, caddy's,
  goreleaser's, nats-server's and flannel's scopes were already approved, and
  containerd's `api` and nomad's `tools` omissions already ruled. Scope reasons
  that had rested on a later-selected target are restated on each module's
  recorded role, release boundary or protocol rule. No target, universe,
  selection rule or expected module set changes. See
  [Conventions](#conventions);
- the six documented application-target universes and their selection rules,
  for argo-cd (two members, nine outside, the release-configuration rule
  selecting `./cmd`), external-secrets (two members, none outside, both
  selected, the release-line alternative rejected), gatekeeper (two members,
  four outside, both selected), loki (seventeen members, ten outside, the
  release-archive rule selecting four), cert-manager (three members, eight
  outside, all selected) and jaeger (six members, five outside, the
  `CONTRIBUTING.md` rule selecting two). Each ruling covers the universe's
  recorded membership, the readings placing programs inside and outside it, and
  the selection rule. Target patterns, working directories, primaries and
  expected module sets keep their labels; expected sets freeze when the
  corpus-wide preflight closes. See [Conventions](#conventions);
- containerd's B over A: ruled, its old "no one clear primary" reason struck as
  conflicting with the approved `./cmd/containerd` primary; A plausible on that
  primary, B plausible on the multiple documented commands, §14.3 preferring B.
  The approved class B, primary and `api` omission stand;
- nomad's primary: `.` is primary, on `README.md`, line 27, and `GNUmakefile`,
  line 90; N1's class B and B over A stand, its "no one clear primary
  executable" reason struck and the comparison restated. The final buildable
  target set is not ruled;
- the pending target registrations: the patterns and working directories of
  argo-cd, external-secrets, gatekeeper, loki, cert-manager (three separate `.`
  patterns from the three component directories) and jaeger, and of helm, rook
  and gitea, as recorded in each section; containerd's fifteen and nomad's five
  directories as static `package main` inventories only, buildability awaiting
  the preflight. No historical class-B primary transfers to class D. No
  expected module set is ruled by that ruling. See [Conventions](#conventions);
- four readings: nomad's `demo/digitalocean/app` excluded at step 1 as a
  benchmark, its earlier ground struck, and `plugins/device/cmd/example/cmd`
  excluded at step 1 as an example, neither changing nomad's target inventory;
  gitea's three step-1 readings ruled on narrowed grounds, the class-A
  rationale's `build/` sentence narrowed with the ruling preserved; helm's
  `extismv1-test` `main` excluded at step 1 as a test helper in a fixture
  module;
- the expected module sets: the exact `first_party_modules` values of the
  forty-nine drafted target entries, reproduced in this registration, are
  approved as expectations for the preflight, each a single module —
  etcd's three per
  binary module, cert-manager's three per component module, every other target
  its section's in-scope owning module. The approval approves no proposed or
  held pattern and establishes neither buildability nor resolution; etcd's R6
  hold and containerd's and nomad's provisional standings remain; expected sets
  freeze when the corpus-wide preflight closes, and a newly discovered class-B
  target needs its own recorded set. See [Conventions](#conventions);
- external-secrets' ownership: the sixty-one modules of the `apis`, `runtime`,
  provider and generator groups are External Secrets Operator code; one shown
  reached at collection is classified `first-party` by an explicit, recorded
  assertion, a provider reached despite the build-tag expectation included. No
  path-prefix rule corpus-wide; nothing extends to `e2e` or `hack/`. Authorship
  is decided, not reach; the need for configuration is not established before
  measurement; the approved expected sets do not change; the assertions
  applied, their bytes and digest are recorded at collection. Other
  repositories' anticipated assertions, etcd's included, remain open on their
  own evidence. See [Conventions](#conventions);
- the collection context, measured 2026-10-13 in a Colima container running
  `golang:1.27.1-bookworm` at a recorded digest, `linux/amd64`, no network,
  `GOTOOLCHAIN=local`: `GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`,
  `GOVERSION=go1.27.1`, `GOFLAGS=""`, no `GOWORK`, `-modfile` or `-overlay`
  inherited; `go env GOWORK` in clean scratch checkouts at the twenty pins
  finds the root `go.work` active for etcd and rook and none for the other
  eighteen; module mode `vendor` for containerd and loki and `readonly` for the
  rest follows from the toolchain's rule and the recorded vendor facts; build
  tags none, `tests=exclude` and the go1.27.1 pin are policy. See [Effective
  context](#effective-context--policy-and-measured-values);
- R6 discharged: etcd's root `go.work` is in effect, and the three
  root-relative patterns are adopted as initial registration expectations;
  resolution remains for the preflight;
- containerd's fifteen and nomad's five root-relative spellings are adopted as
  initial pattern expectations, fixing spellings and not the final buildable
  sets; under `GOOS=linux` four of containerd's single-OS directories are
  eligible under that constraint and the Windows-only one is not, all fifteen
  retained.

**Approved by the owner, 2026-10-13 — the eleven "why it and not another"
sentences of batches 2 to 4.** The owner's interpretation of ruling 4,
recorded here: it requires a specific, auditable reason for choosing a
repository for its row, not a feature unique to that repository; a reason
may share a feature with another repository if it explains what this
repository was chosen to contribute and rests on its recorded evidence. No
spec or decision-register edit follows. Approved as drafted: argo-cd,
gitea, external-secrets, rook, loki, jaeger, nomad and flannel's
replacement. Approved with the owner's replacement wording: helm,
gatekeeper's replacement and cert-manager. Approval does not claim the
owner drafted the wording; historical sentences keep their status.

L1, L2 and L3 settle those three readings only, and the ruling of
2026-10-13 settles loki's other eight. loki's universe as a whole, its
selection rule, its module scope and its four target patterns are since
ruled, 2026-10-13, and its class is ruled D; its expected module sets and
"why this repository" sentence are approved, 2026-10-13.

**Held by the owner:** nothing now. etcd's target patterns were held under
R6 until its effective-context values were measured; the hold is discharged
2026-10-13, below.

**Not expressly ruled at registration — what collection establishes, and
the draft's assessments:**

- no comparison: every comparison recorded for the batch 1 and 2 classes
  is ruled, above — restic's A over B, containerd's B over D and B over A,
  etcd's D over A and D over B, testify's B not plausible and caddy's C
  unavailable — and every expected module set is approved, 2026-10-13, as
  an expectation for the preflight;
- containerd's final buildable target set: the fifteen listed directories
  are ruled a static `package main` inventory and their spellings adopted as
  initial expectations, 2026-10-13; which are buildable the preflight
  decides;
- nomad's final buildable target set, which the preflight decides; its
  five spellings are adopted as initial expectations, 2026-10-13;
- the anticipated ownership assertions of batches 3 and 4 other than
  external-secrets', whose sixty-one modules are ruled 2026-10-13: argo-cd's
  for `gitops-engine`, rook's for `pkg/apis`, loki's for `pkg/push`,
  nomad's for `api` and `jobspec2`, cert-manager's for its root, and the
  anticipation of no assertion for gitea, helm, gatekeeper and jaeger;
  collection's per-target ownership checks establish them;
- the draft's assessments of class plausibility in fzf, restic, viper,
  testify, caddy, goreleaser, nats-server, gitea, helm and cert-manager,
  kept as the draft's assessments on recorded product evidence under the
  owner's direction of 2026-10-13, not as proposals.

Everything else in batches 3 and 4 is ruled or approved, as the entries
above and each section record: every class and comparison, every module
status, the six class-D universes and selection rules, every target pattern
and working directory, every expected module set and every "why it and not
another" sentence. gatekeeper's class-B inventory and primary designation
are historical, no longer operative.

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
- **R3.** The effective context is recorded as pending, not as values; the
  values are since measured, 2026-10-13, and recorded under
  [Effective context](#effective-context--policy-and-measured-values).
- **R4.** The clarifying sentence on expected module sets and assertions;
  see
  [Expected module sets and assertions](#expected-module-sets-and-assertions).
- **R5.** Fix the second review's three non-blocking points: label as not
  measured the claim that no expected set for fzf, restic, viper or testify
  depends on the effective context; rewrap the over-long lines; and date the
  D21 sentence citing "the owner's brief".
- **R6.** etcd's target patterns are held, not approved, until R3's values
  are measured. Discharged 2026-10-13 on the measurement, below.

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
  module. The class is since ruled D, 2026-10-13.
- **C4.** external-secrets' forty-two tag-constrained items are
  registration files, not modules or a measured surface.
- **C5.** fzf's outside-workspace caveat is kept and clarified; the
  context-independence approvals for caddy, goreleaser, nats-server and
  flannel are repository-specific. A possible mismatch in their approved
  wording is reported under
  [Open for the owner](#open-for-the-owner-not-proposals).
- **C6.** Presentation repairs.

### §14.4's sample clause — resolved

**At registration:** the owner approved the wording of the open question,
relayed with the Nomad correction pass. **Resolved with ADR-0005 and the
corresponding updates to §§11 and 14.2–14.6:** the repository is the
sampling unit for prevalence and continuation claims. The detailed method
is normative in the specification and the Accepted ADR. The following
paragraph preserves the question and constraints as they stood at
registration time.

**Question as recorded: how §14.4's sample clause is satisfied.** §14.4 requires that
"Corpus statistics must prevent one monorepo from dominating the sample"
(`spec/depmag_spec.md:3604`). The mechanism is not chosen, and it is not
necessarily a weighting formula. §14.2's rates are a separate matter and
already specified: the pooled rate, the individual ratios, and the median,
whose resistance to "one large repository dominating"
(`spec/depmag_spec.md:3440`) answers §14.2's own rate-skew concern rather
than §14.4's sample concern, which the owner's fourth rulings distinguish.
Narrower points also open: a repository whose admitted targets have no
roots has no §14.2 ratio; that the per-repository sums run over admitted
targets follows from admission being per target but is not stated; and
§14.5's repository-aggregate package surface (`spec/depmag_spec.md:3659`)
has no specified combination method for a multi-target repository.
Provisional target counts are neither quotas nor weights. The method for
each is fixed before any result is seen, and where §14.4's answer bears on
admission it is fixed before admission begins.

*Post-registration disposition:* the owner accepted
`docs/decisions/ADR-0005-corpus-sample-unit.md` with the corresponding
normative update to `spec/depmag_spec.md`. O11 and O12 in
`docs/decisions/PENDING-DECISIONS.md` record the resolved aggregate and
comparison decisions; D17 was then an implementation dependency for etcd.
Its `surface` half was repaired later, at `0d7d724`.

## What each section records

Ruling 4's nine items, as it states them: the name; the full 40-character
SHA; the §14.3 class A–D; the target under that class's rule; the
composition row; the repository's own stated purpose quoted verbatim; where
its `go.mod` sits; whether it vendors; and one sentence on why it and not
another for that row. Then what the rulings of 2026-10-09 add: the reason
for the class over each other plausible class, where there is
more than one; the module inventory; per target the pattern, its working
directory and its expected module set; class C's designated module; class
D's documented target universe, subset and selection rule; the shape facts;
and anticipated ownership configuration. Then, by R3, the effective-context
policy, with the values the owner measured on 2026-10-13.

Two rules of §14.3 bear on every section. "Class D is assigned by owner
judgement on recorded evidence" (`spec/depmag_spec.md:3506`), and where more
than one class is plausible the registration records "the reason for
choosing it over each other plausible class"
(`spec/depmag_spec.md:3510–3511`).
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
authoritative" (`spec/depmag_spec.md:479`). Each section therefore records
the assertions this draft anticipates with the static evidence that suggests
them, and states that the need is not established. No configuration file is
written and no digest is recorded: a digest is recorded when bytes exist,
and under the third rulings "a configuration may be written after
measurement reveals the need" (`docs/decisions/PENDING-DECISIONS.md:#`).
One authorship question is decided ahead of measurement: external-secrets'
sixty-one `apis`, `runtime`, provider and generator modules, by the owner's
decision of 2026-10-13 under [Conventions](#conventions), each to be
asserted `first-party` if and when collection shows it reached; the
decision settles who wrote the code, not what the graph reaches.
The class defaults the anticipations rest on are §4.3's: a module that is
another workspace member is `local` by default, "workspace membership ≠
ownership" (`spec/depmag_spec.md:765`), and so is a `replace` to a
"directory inside the analysis root" (`spec/depmag_spec.md:766`).

### Expected module sets and assertions

**Approved by the owner (R4).** The expected module set recorded for a
target is its `first_party_modules`, "§4.3.1's set, the modules owning a
matched package" (`spec/depmag_spec.md:2497–2498`). An assertion for a
sibling module owning no matched package of that target can change that
module's classification but cannot change the target's
`first_party_modules` set. A `first-party` assertion for a module owning
matched target packages changes nothing; an `external` assertion for it is
invalid, the transition table giving "exit 2" (`spec/depmag_spec.md:816`),
because "the module owns packages this target matched, and no assertion
makes that untrue" (`spec/depmag_spec.md:818–819`). Neither changes which
modules own the matched packages. In every section, the expected set and any
anticipated assertions are therefore recorded separately.

**Approved by the owner, 2026-10-13, as expectations for the preflight:** the
exact `first_party_modules` value of each of the forty-nine drafted target
entries, reproduced in this registration — the values the owner approved on
2026-10-13 and the values the target tables below record are the same — each a
single module. The approval approves no proposed or held pattern and
establishes neither buildability nor resolution; expected sets freeze when the
corpus-wide preflight closes, and a newly discovered class-B target needs its
own recorded expected set. See [Conventions](#conventions).

### Effective context — policy and measured values

**Ruled by the owner (R3).** §2.2 defines a result by its target and "the
context after merging command-line flags with the inherited environment,
not the flags alone" (`spec/depmag_spec.md:150–151`), and lists workspace
mode as "go.work in effect" (`:163`), not as a `go.work` being present. So
neither vendoring nor the presence of a `go.work` fixes a value, and this
file reads no value itself: the values below were measured by the owner
with `go env` in separate clean scratch checkouts, as recorded next.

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

**The measured values — the owner's collection-host measurement,
2026-10-13.** The host is a container: Colima running the official
`golang:1.27.1-bookworm` image at digest
`sha256:8d48e12ec56735e9358640898b9d9b9fcca110612ed8a5567438c0a1baa24e66`, with
`--platform linux/amd64`, `--network none` and `GOTOOLCHAIN=local`. Measured
there, and shared across the corpus because one container measured them
once for every repository: `GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`,
`GOVERSION=go1.27.1`, `GOFLAGS=""`. The container inherited no `GOWORK`,
`-modfile` or `-overlay`, so the modfile and overlay identities are a
verified absence, and with `GOFLAGS` empty there are no inherited
graph-affecting flags for §2.2.1's merge to resolve: the effective context
is the ruled policy over these host defaults. Measured per repository, in
separate clean scratch checkouts at the twenty registered SHAs and never in
the read-only clones: `go env GOWORK` reports the root `go.work` active for
etcd and rook, whose members are the modules their recorded `use` lists
name — etcd's fourteen in its module inventory, rook's two —
and no workspace active for the other eighteen; cert-manager's three target
directories also report no active workspace. Not measured but following
from the pinned toolchain's default module-mode rule and the recorded
vendor facts: module mode `vendor` for containerd and loki, whose pinned
trees carry `vendor/modules.txt`, and `readonly` for the other eighteen.
*Wording amended after registration, 2026-10-14:* for containerd and loki
the value is no longer derivation alone. At the target preflight, relayed
from the collection record, "Containerd and loki packages resolved from
their root `vendor/` directories"
(`docs/implementation/CORPUS-COLLECTION.md:#`). The other eighteen's
`readonly` remains derived, as that record also says. No value changed.
Policy, not measurement: build tags none, `tests=exclude`, and the toolchain
pinned at go1.27.1, with which the measured `GOVERSION` agrees. Together
these fill every field of "Graph-affecting inputs, all of which belong to
the result identity" (`spec/depmag_spec.md:153`): `GOOS`, `GOARCH`,
`CGO_ENABLED`, effective tags, module mode, modfile and overlay identity,
workspace mode and members, test policy, and toolchain version. No gap
remains for any target.

| Repository | Workspace mode, measured | Module mode, derived (containerd and loki: confirmed at the preflight, amended 2026-10-14) |
|---|---|---|
| etcd | root `go.work` in effect; members the fourteen modules of its inventory, one per `use` entry | `readonly` |
| rook | root `go.work` in effect; members `github.com/rook/rook` and `github.com/rook/rook/pkg/apis`, its two `use` entries | `readonly` |
| containerd | none | `vendor`; packages resolved from the root `vendor/` at the preflight |
| loki | none | `vendor`; packages resolved from the root `vendor/` at the preflight |
| cert-manager | none, measured in each of `cmd/controller`, `cmd/webhook` and `cmd/cainjector` | `readonly` |
| the other fifteen | none | `readonly` |

What the measurement does not establish: that any pattern resolves, that
any `main` is buildable, or what any target's graph contains. Those are
§14.4's collection-time checks, and no `go list`, target resolution or
corpus analysis has run. Each section records beside the policy, as
observed, the shape facts bearing on it, and where a repository's own build
uses build tags or a toolchain line that differs from the policy, the
section records that too. Where a section says what an expected set or a
target list would be under a value, that is an inference about the Go
command's rules, not a measurement.

## etcd-io/etcd

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `etcd-io/etcd` | owner's |
| SHA | `f061acd0902d489041448cdd19d71a345d27b9f5` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | D — monorepo / workspace | **Approved by the owner** |
| Targets | `./server`, `./etcdctl`, `./etcdutl`, each from the repository root | patterns adopted as initial expectations, **Ruled by the owner** (2026-10-13), discharging R6; expected sets **Approved by the owner** (2026-10-13) |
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
  symbolic link" (`spec/depmag_spec.md:3515–3516`) included. This was read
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
and reason: **Approved by the owner** (etcd's module scope); the approved
statuses are unchanged by the owner's direction of 2026-10-13, under which
the reasons below are restated on the recorded release boundary and module
roles rather than on the targets selected later. Each group is
defined by a path rule or an explicit list checkable from the pinned tree,
and the groups reconcile to fourteen.

| Group | Rule defining it | Count | `go.mod` location → module path | Status | Reason |
|---|---|---|---|---|---|
| Release binaries | the three modules whose directory is a `cd` target of `etcd_build` in `scripts/build_lib.sh` | 3 | `server/go.mod` → `go.etcd.io/etcd/server/v3`; `etcdctl/go.mod` → `go.etcd.io/etcd/etcdctl/v3`; `etcdutl/go.mod` → `go.etcd.io/etcd/etcdutl/v3` | in scope | the modules etcd's release builds: `etcd_build` enters each directory and builds `.` there, and `scripts/build-binary.sh`, line 55, ships the three resulting binaries, as recorded below. That each owns one of the three selected targets is a consequence |
| Libraries | explicit list; each holds no directory declaring `package main` | 5 | `api/go.mod` → `go.etcd.io/etcd/api/v3`; `cache/go.mod` → `go.etcd.io/etcd/cache/v3`; `client/pkg/go.mod` → `go.etcd.io/etcd/client/pkg/v3`; `client/v3/go.mod` → `go.etcd.io/etcd/client/v3`; `pkg/go.mod` → `go.etcd.io/etcd/pkg/v3` | omitted | no application target: no `package main` directory. Four of the five are listed in the README's API documentation list, at lines 49, 50, 51 and 53; `cache` is not listed there |
| Root | the root `go.mod` | 1 | `go.mod` → `go.etcd.io/etcd/v3` | omitted | outside the release boundary `etcd_build` defines: the release builds no package of this module, and its own Go file, `dummy.go`, states the module exists to keep dependencies for "'bom' generation". It holds nine `package main` directories: three are the dump commands, members of the documented universe; the other six are benchmark, verification and test tools and an executable example, outside the universe below. That the approved selection rule omits the dump commands, so none is a target, is a consequence recorded with the rule, not the ground for this omission |
| Tests | `go.mod` files under `tests/` | 2 | `tests/go.mod` → `go.etcd.io/etcd/tests/v3`; `tests/antithesis/pkg/go.mod` → `go.etcd.io/etcd/tests/v3/pkg` | omitted | test modules; the three `main` directories under `tests/antithesis/test-template` are test harness entry points, which the third rulings exclude as test helpers. `tests/antithesis/README.md`, line 3: "This document describes the etcd test integration with [Antithesis]." |
| Tools | `go.mod` files under `tools/` | 3 | `tools/mod/go.mod` → `go.etcd.io/etcd/tools/v3`; `tools/rw-heatmaps/go.mod` → `go.etcd.io/etcd/tools/rw-heatmaps/v3`; `tools/testgrid-analysis/go.mod` → `go.etcd.io/etcd/tools/testgrid-analysis/v3` | omitted | tooling modules outside the release boundary `etcd_build` defines, each on its recorded role: `tools/mod` holds no `package main`; `tools/rw-heatmaps` is a benchmark, its README at line 3 calling it "the mixed read/write performance evaluation tool for etcd clusters"; `tools/testgrid-analysis` is CI measurement tooling, run by `scripts/measure-testgrid-flakiness.sh`, line 26: `pushd ./tools/testgrid-analysis` |

3 + 5 + 1 + 2 + 3 = 14, the full inventory. No exceptions.

Scope is fixed before targets are selected, under the 2026-10-09 ruling;
the ground here is the release boundary `etcd_build` defines together with
each module's recorded role, and under R1 widening the universe does not
widen this scope. Two observations about the later selection are accurate
and are consequences, not the scope rule: each selected target's expected
owning module is in scope, and the omitted root's three universe members
are not targets under the approved selection rule. Omission from scope is a
statement about where targets are drawn from, not an ownership
classification. Four of the omitted libraries are the modules the
anticipated configuration below would assert first-party.

### Class: D, and why not A or B — **Ruled by the owner**

**Approved by the owner (R2): class D**, as the owner's judgement on the
recorded evidence that the release components are separate modules. The
comparisons with A and B are ruled, 2026-10-12, below.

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

**D over A and D over B — Ruled by the owner, 2026-10-12.** The owner approved
D on R2's reasoning; the two comparisons, offered with the draft and until then
*Proposed*, are ruled as recorded here. *Over A, ruled:* the `Dockerfile`'s
default command, line 17, `CMD ["/usr/local/bin/etcd"]`, makes `etcd` the
image's default command, but that fact does not decide the class: the release
archive and the image each carry three binaries (`scripts/build-binary.sh`,
line 55; `Dockerfile`, lines 7–9), and the other two have READMEs presenting
them as tools to run (`etcdctl/README.md`, line 6; `etcdutl/README.md`, line 3,
quoted above). *Over B, ruled:* both classes would register the same three
targets, since each in-scope module holds exactly one `package main` directory,
and identical target patterns decide no class. D is chosen on the recorded
component structure: each binary has its own module in the fourteen-module
workspace, is documented separately, and reaches sibling modules through
in-repo `replace` directives. A root `go.work` is evidence for D and never
decides it. The approved class D, universe and selection rule are unchanged. C
is unavailable: qualifying `main` packages exist — the six universe members,
approved under R1, `etcd` at `server` among them — and "Class C applies only
where no `main` package in the pinned repository qualifies"
(`spec/depmag_spec.md:3481–3482`).

**Struck by the owner (R2):** the draft gave a second reason for D over B,
that D "is the class whose rule carries ownership configuration". It is not
a distinguishing reason: configuration is permitted wherever §14.4 permits
it, not only in class D, since the owner's reversal of 2026-09-25. The
ruling of 2026-10-12 leaves it struck.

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

### Targets — patterns adopted as initial expectations, **Ruled by the owner** (2026-10-13), discharging R6; expected sets **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `etcd` | repository root | `./server` | `go.etcd.io/etcd/server/v3` |
| `etcdctl` | repository root | `./etcdctl` | `go.etcd.io/etcd/etcdctl/v3` |
| `etcdutl` | repository root | `./etcdutl` | `go.etcd.io/etcd/etcdutl/v3` |

**R6 discharged — Ruled by the owner, 2026-10-13.** R6 held these
patterns until the effective-context values were measured. The owner's
measurement finds the root `go.work` in effect for etcd, and the owner
adopts the three root-relative patterns as the registration's initial
expectations; measurement alone does not establish that they resolve, and
resolution remains for the collection-time preflight. Each pattern names
one directory, which is the root package of the module in the last column,
so each target is expected to match packages of that one module only.

*The draft's workspace inference, retained as an inference.* These expectations
depend on the workspace setting, now measured as the root `go.work` in effect.
They assume a workspace in effect with the root `go.work` as its file, found
from the repository root. If no workspace were in effect, the root module would
be the only main module and the three directories would belong to other
modules, so the patterns would not resolve from the root as registered. That is
an inference about the Go command's module rule, not a measurement. The
repository's own build runs `go build .` from inside each module directory
instead (`scripts/build_lib.sh`, lines 43, 57, 69). The root-relative
spelling, adopted 2026-10-13, follows the pilot and gives three distinct
`target` strings, where the build script's spelling would record `.` three
times. Resolution against these expectations is §14.4's collection-time
preflight.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy, for each of the three targets. Shape facts
bearing on it, observed: no `vendor/modules.txt`; a `go.work` at the repository
root with the fourteen-entry `use` list above. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: the root `go.work` in effect, measured, the fourteen modules of the
inventory above its members; module mode `readonly`, derived. The patterns
above, held under R6 until this measurement, are adopted as initial
expectations now that the workspace is measured in effect; resolution remains
for the preflight.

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
| SHA | `33a3456921a17c53f42f8610783b6d379d652d3e` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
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

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/junegunn/fzf` | in scope | the repository's only module; that it owns the target is a consequence |

One module; no groups.

### Class: A

**Approved by the owner: class A; its stated reason repaired 2026-10-13,
the approval unchanged.** The record shows one product `package main`, the
root, and no second product binary — `README.md`, line 40, "Distributed as
a single binary", and the one GoReleaser build below — so B has no second
product binary to register. *The draft's assessment of D, not ruled:* the
repository presents one program and documents no component beside it, so D
is not plausible on that product evidence; the module count and the absence
of a workspace are not the ground. The repository's product is an
executable, not a library for import.

C is unavailable: the root `main`, the approved target `.`, qualifies, so
§14.3's condition for C fails.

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

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `fzf` | repository root | `.` | `github.com/junegunn/fzf` |

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived. That the
expected set above does not depend on those values is an inference from the
shape facts, **not measured**. The caveat, kept: whether the pattern resolves
as registered depends on the effective workspace setting. A `go.work` outside
the repository in effect, for example one named by `GOWORK`, would change which
modules are main modules, and the pattern might then not resolve as registered;
the measurement finds no workspace in effect, so that condition does not arise
under this context. The caveat is about resolution under that setting; it is
not evidence that a matched root package would belong to a different module.
The owner's context-independence approvals for caddy, goreleaser, nats-server
and flannel are repository-specific and are not extended to fzf.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated. There is one module, no
workspace and no in-repo `replace`, so no static evidence suggests a `local`
module. Not established either way before collection.

## restic/restic

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `restic/restic` | owner's |
| SHA | `5127c4abf921857fde4ae51f566c86028c8c2911` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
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

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/restic/restic` | in scope | the repository's only module; that it owns the target is a consequence |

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

*The draft's assessment of D, not ruled:* the repository presents one
program, the `restic` binary its build produces and its image copies, and
documents no component beside it, so D is not plausible on that product
evidence; the module count and the absence of a workspace are not the
ground. C is unavailable: the `cmd/restic` `main`, the approved target,
qualifies, so §14.3's condition for C fails.

The precedence flag of 2026-10-11 on this comparison is resolved by the
owner's ruling on the three class A comparisons; see
[Conventions](#conventions).

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `restic` | repository root | `./cmd/restic` | `github.com/restic/restic` |

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived. That the
expected set above does not depend on those values is an inference from the
shape facts, **not measured**.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: one module, no workspace, no
in-repo `replace`. Not established either way before collection.

## spf13/viper

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `spf13/viper` | owner's |
| SHA | `528f7416c4b56a4948673984b190bf8713f0c3c4` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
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

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/spf13/viper` | in scope — **designated**, **Ruled by the owner** (2026-10-13) | the module the README installs |
| `remote/go.mod` | `github.com/spf13/viper/remote` | omitted, **Ruled by the owner** (2026-10-13) | §14.3 C registers "one designated in-scope module per repository" (`spec/depmag_spec.md:3532`); the documentation presents this module as an optional add-on, not the library |

Two modules; no groups. The approved target, `./...` from the repository
root, is run from the root module's directory; the omission of `remote` and
the root's designation are ruled by the owner, 2026-10-13.

**Basis for the designation, observed; the reading Ruled by the owner,
2026-10-13.** The
documentation distinguishes the two, so §14.3 C's tie-break is not needed. The
install section gives the root: `README.md`, line 42,
`go get github.com/spf13/viper`. The remote module is presented as optional:
line 362, "To enable remote support in Viper, do a blank import of the
`viper/remote`", continuing at line 363 "package.", and `remote.go` in the
root, line 203, returns an error telling the user to "Enable the remote
features by doing a blank import of the viper/remote package".

### Class: C

**Approved by the owner: class C; its stated reason repaired 2026-10-13,
the approval unchanged.** C is the only class with a target to register:
no directory declares `package main`, so A and B have no executable, and
the library is what the repository presents. *The draft's assessment of
D, not ruled:* D has no documented application target to register, since
no `main` exists; the second module, `remote`, is the optional add-on the
README tells users to blank-import, above, not a component; the module
count and the absence of a workspace are not the ground. Class C
analyses "`./...`, labelled `library_aggregate`" (`spec/depmag_spec.md:3478`).

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `library_aggregate` | repository root, the designated module's directory | `./...` | `github.com/spf13/viper` |

The expected set excludes `github.com/spf13/viper/remote`: `remote/` holds
its own `go.mod`, and `./...` does not descend into a nested module. That is
the Go command's pattern rule, not measured here; the preflight checks it.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived. That the
expected set above does not depend on those values is an inference from the
shape facts, **not measured**.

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
| SHA | `87a7b9d57689f6579db2da795ab8deeab29cb724` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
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

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/stretchr/testify` | in scope — **designated**, **Ruled by the owner** (2026-10-13) | the module the README installs |
| `_codegen/go.mod` | `github.com/stretchr/testify/_codegen` | omitted, **Ruled by the owner** (2026-10-13) | §14.3 C registers "one designated in-scope module per repository" (`spec/depmag_spec.md:3532`); the repository uses this module as a code generator, not as a library |

Two modules; no groups. The approved target, `./...` from the repository
root, is run from the root module's directory; the omission of `_codegen`
and the root's designation are ruled by the owner, 2026-10-13.

**Basis for the designation, observed; the reading Ruled by the owner,
2026-10-13.** The
documentation distinguishes the two, so §14.3 C's tie-break is not needed.
`README.md`, line 308:
`go get github.com/stretchr/testify`. `_codegen` is invoked by
`go:generate` directives, for example `assert/assertions.go`, line 26:
`//go:generate sh -c "cd ../_codegen && go build && cd - && ../_codegen/_codegen -output-package=assert -template=assertion_format.go.tmpl"`.
`README.md`, line 357, says "Code generation is used."

### Class: C, and why not B — **Ruled by the owner**

**Approved by the owner: class C.** **B is not plausible on the full record
— Ruled by the owner, 2026-10-12.** The repository's two `package main`
directories are documented internal tools: `_codegen` is invoked by
`go:generate` directives, for example `assert/assertions.go`, line 26,
quoted above; `_readme-gofmt` formats the README's code, in its own words
at `_readme-gofmt/main.go`, line 27: "Command readme-gofmt applies
'gofmt -s' to all Go block in README.md.", and is run by the repository's
CI script, `.ci.gofmt.sh`, line 11: `go run ./_readme-gofmt/main.go`.
Neither qualifies under step 1. Class C's condition is satisfied across the
pinned repository: no `main` package qualifies. "Class C applies only where
no `main` package in the pinned repository qualifies"
(`spec/depmag_spec.md:3481–3482`), and the test runs "over the whole pinned
repository rather than over one module" (`:3483–3484`). C does not win a
preference over B: C is conditional, while the stated preference, "prefer
D, then B, then A" (`:3481`), orders D, B and A. The approved class C and
the `./...` target stand.

*Historical, no longer operative:* the draft had offered this comparison as
*Proposed*, reading B as plausible on the count of two `package main`
directories and C as not preferring it because step 1 excluded both. The
ruling supersedes that framing on both points: B is not plausible, and C is
not preferred over B but applies on its condition.

*The draft's readings of A and D, not ruled:* A has no documented
executable, and D has no documented application target to register, both
`package main` directories being ruled internal tools; the module count is
not the ground.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `library_aggregate` | repository root, the designated module's directory | `./...` | `github.com/stretchr/testify` |

The expected set excludes `_codegen`, which is a nested module, and the
`./...` pattern also skips directories whose names begin with `_`, so it is
expected to match no package of `_codegen` or `_readme-gofmt`. Both are the
Go command's pattern rules, not measured here; the preflight checks them.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived. That the
expected set above does not depend on those values is an inference from the
shape facts, **not measured**.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: no workspace, no in-repo
`replace`, and the designated module does not require `_codegen`. Not
established either way before collection.

## containerd/containerd

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `containerd/containerd` | owner's |
| SHA | `3ea5bdbfbd9f25dd1720dd28552510c50bc85ca9` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | B — multiple binaries | **Approved by the owner** |
| Targets | a provisional inventory of fifteen `package main` directories of the root module, listed below | the static `package main` inventory **Ruled by the owner** (2026-10-13); spellings adopted as initial expectations (2026-10-13); the final buildable set pending the preflight |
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
| `go.mod` | `github.com/containerd/containerd/v2` | in scope — **Ruled by the owner** (2026-10-13) | the product's module: the repository presents one product's command set, built and packed through one release, as the ruling of 2026-10-12 records below, and this module holds every `package main` directory. That it owns every target is a consequence |
| `api/go.mod` | `github.com/containerd/containerd/api` | omitted — **Approved by the owner** | holds no `package main`; it is the API definitions module, released on its own `api/v*` tags and consumed by the root at `v1.12.0` through the vendor tree |

Two modules; no groups.

### Class: B

**Approved by the owner: class B.** The comparison with A below was offered
with the proposal and is **Ruled by the owner, 2026-10-13**, with its
original reason struck; the comparison with D is **Ruled by the owner,
2026-10-12**.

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
  does not establish a subordinate role" (`spec/depmag_spec.md:3495–3496`).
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

**B over A — Ruled by the owner, 2026-10-13.** A is plausible on the
documented primary, `./cmd/containerd`, approved above: line 11 of the
README presents containerd as "available as a daemon". B is also plausible
on the repository's multiple documented commands — `containerd`, `ctr` and
the shim, each presented as a tool or component in its own right — and
§14.3 prefers B: "Among plausible classes, prefer D, then B, then A"
(`spec/depmag_spec.md:3481`). The approved class B, primary and `api`
omission stand. `containerd-stress` remains excluded at step 1, which does
not remove a buildable `main` from B's enumeration; buildability of the
provisional inventory awaits the preflight.

**Struck by the owner (2026-10-13)** — the draft's original reason, kept in
place: that because `containerd`, `ctr` and the shim are each presented as
a tool or component in its own right, "there is not one clear primary
executable". It conflicts with the approved `./cmd/containerd` primary and
is withdrawn; the ruling above replaces it.

*The record before the ruling.* `containerd-stress` was no longer counted
in the reason. The owner's ruling of 2026-10-11 settled the three readings
the reason rested on — `ctr` and the shim qualify, `containerd-stress` is
excluded at step 1 — which resolved the recorded exposure that `containerd`
might be the only qualifying one of the four shipped commands, without
approving the comparison: "Qualification informs classification; it does
not by itself decide the class" (`spec/depmag_spec.md:3499–3500`). This
comparison does not assess containerd's other `package main` directories.
On Windows,
`Makefile.windows`, lines 25–26, also appends
`bin/containerd-shim-runhcs-v1.exe` to `BINARIES`; this tree holds no
`package main` for it, and it affects no target.

**B over D — Ruled by the owner, 2026-10-12: D is not plausible.** The evidence
recorded with the proposal, which the ruling weighed: the release archive is
one set of commands built from one module by one `Makefile` (`COMMANDS` and
`BINARIES`, above), packed by one `release` target; the documentation presents
the daemon and its client as one product's commands (`BUILDING.md`, line 26),
and its stress-testing tool under "## Additional tools" (line 295). The only
other module holds no command; it is the API definitions module, released on
its own `api/v*` tags and consumed by the root at `v1.12.0` through the vendor
tree, not a component built beside the commands. There is no `go.work`. On that
evidence the repository reads as a multi-binary product, which is B's wording,
rather than a monorepo of separately documented components. Separate modules
would neither require nor exclude D, and another repository's reasons are not
applied here as a test. That D would register a subset of the documented
commands with a selection rule, where B registers every buildable `main`
package of the in-scope module, is a consequence of the class, not a reason for
it. *Flag of 2026-10-11, resolved 2026-10-12.* The owner rules that D is not
plausible on the full recorded evidence. The shim has its own documented
responsibilities and the API module has its own release tags; weighed against
that, the repository presents one product's command set, built and packed
through one release, while the API module supplies definitions and no command.
Invocation, module count and target identity are not tests for D. The approved
class B and the approved omission of the API module stand; B over A, the root
module's scope and the final class-B targets remained open at that ruling.
The root's scope and B over A are since ruled, 2026-10-13; the final class-B
targets await the preflight.

**C is unavailable:** `containerd`, `ctr` and the shim qualify at step 2,
`ctr` and the shim by the ruling of 2026-10-11, so §14.3's condition for C
fails; C's single `library_aggregate` target would not analyse them.

### Targets — the static `package main` inventory **Ruled by the owner** (2026-10-13); spellings adopted as initial expectations (2026-10-13); buildability pending the preflight

**This target set follows class B's enumeration of every buildable `main`
package in the in-scope modules; it is not the documented-main evidence that
decided the class.** §14.3 B analyses all buildable `main` packages of the
in-scope set. The fifteen directories below are a **provisional inventory of
`package main` directories, not an approved count of buildable targets**:
the owner's ruling of 2026-10-13 rules them as the recorded static
`package main` inventory only, preserving their provisional target-pattern
and final-buildability standings; the final buildable target set awaits
the `go list` preflight under the measured context, five directories
carrying single-OS constraints. The
inventory is the fifteen `package main` directories of the root module that
a `./...` scan from the root is expected to reach; the sixteenth, under
`testdata`, is expected not to be reached, because the Go command's wildcard
skips `testdata` directories. That is an inference about the Go command's
pattern rule, not measured.

Every pattern is given from the repository root, and every expected module
set is `github.com/containerd/containerd/v2`, **Approved by the owner**
(2026-10-13) as an expectation for preflight for each of the fifteen
entries; the approval establishes neither buildability nor resolution.

**Initial pattern expectations — Ruled by the owner, 2026-10-13.** The
fifteen root-relative spellings in the table are the registration's initial
pattern expectations; this fixes their spellings, not the final buildable
set. Under the measured `GOOS=linux`, four single-OS directories are
expected eligible under that constraint — `./cmd/containerd-shim-runc-v2`,
`./integration/failpoint/cmd/cni-bridge-fp`,
`./integration/failpoint/cmd/containerd-shim-runc-fp-v1` and
`./integration/failpoint/cmd/runc-fp` — and the Windows-only
`./integration/images/volume-ownership/tools` is not; a matching `GOOS`
does not establish buildability under all constraints, and all fifteen stay
in the inventory. The preflight does not rely on these spellings to find
mains: "every in-scope module is scanned with `go list` under the
registered effective context for buildable `main` packages"
(`spec/depmag_spec.md:3635–3637`), so an omitted main is discovered by
that scan, not by resolving the registered patterns.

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
the `GOOS` value, measured `linux`: the four Linux-only directories are
eligible under that constraint and the Windows-only one is not, while
buildability under all constraints is the preflight's. The registered set is
resolved, where
necessary, through a recorded pre-measurement amendment: under §14.4, "A
correction made then is a recorded pre-measurement amendment"
(`spec/depmag_spec.md:3627`). A registered target left unbuildable follows
§14.4's failure mechanics: "A registered target that is not buildable is a
failing target, dropped, with its repository replaced only where it contributes
no admissible target" (`spec/depmag_spec.md:3639–3641`). Neither outcome is
assumed here for any directory; which applies is decided by the preflight
under the measured context.

**Primary designation — Approved by the owner.** B designates a primary
"only where documentation does" (`spec/depmag_spec.md:3477`). The basis
recorded with the proposal,
observed: the README's line 11 presents containerd as "available as a
daemon", and `BUILDING.md`, line 26, names "the `containerd` daemon, and the
`ctr` simple test client"; line 250 calls `ctr` "the simple test client we
just built". The owner approved `./cmd/containerd` as primary on that
reading.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy, for each target. Shape facts bearing on it,
observed: `vendor/modules.txt` is present; no `go.work` in the repository.
Values, from the owner's measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `vendor`, derived from
`vendor/modules.txt`. Vendoring is a shape fact, not a module-mode value: the
module mode follows from the toolchain's rule over that fact. Under the
measured `GOOS=linux`, the four Linux-only directories above are eligible under
that constraint and the Windows-only one is not; buildability under all
constraints is the preflight's.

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
| SHA | `d588d5c8f0a48a44851a218bbfc3d6edc0e4be17` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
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
| `go.mod` | `github.com/caddyserver/caddy/v2` | in scope — **Approved by the owner** | the repository's only module; that it owns the target is a consequence; the approved status is unchanged |

One module; no groups.

### Class: A, and why not C — **Ruled by the owner**

**Approved by the owner: class A.** **C is unavailable — Ruled by the owner,
2026-10-12.** The `cmd/caddy` `main` qualifies: `README.md`, lines 116–117,
document building it, `$ cd caddy/cmd/caddy/` then `$ go build`, and line
120 discusses running the resulting binary, "When you run Caddy, it may try
to bind to low ports unless otherwise specified in your config." C's
condition, that no `main` package qualifies — "Class C applies only where
no `main` package in the pinned repository qualifies"
(`spec/depmag_spec.md:3481–3482`) — therefore fails, and the A-over-C
comparison is closed as unnecessary. The approved class A and target stand.
The draft's readings of the other classes, not ruled: B has no second
product binary to register, the record showing one product `package main`,
`cmd/caddy`; and D is not plausible on the product evidence, the repository
presenting one server binary, built and run as above, and documenting no
component beside it — the module count and the absence of a workspace are
not the ground.

**Superseded — the draft's "C is plausible" reading, historical and no
longer operative.** The draft had read C as plausible because the README
presents Caddy as a platform others build on, and had preferred A because
the repository's own build and release produce one executable from
`cmd/caddy`, adding that C's `library_aggregate` would measure the
platform's packages, not the server the row is for. The ruling supersedes
that reading: C was never available, so no preference between A and C
arises. The platform and plugin evidence is preserved as context: line 177,
"First and foremost, it is a platform to run Go applications.", and the
custom-build instructions at line 155 tell the user to "Copy [Caddy's
main.go](https://github.com/caddyserver/caddy/blob/master/cmd/caddy/main.go)
into the empty folder. Add imports for any custom plugins you want to add."
The build evidence stands as observed:

- `README.md`, lines 116–117, the development build:
  `$ cd caddy/cmd/caddy/` then `$ go build`;
- `.goreleaser.yml`, lines 37–38, builds `binary: caddy`, from a directory
  prepared at lines 13–14 by `cp cmd/caddy/main.go caddy-build/main.go` and
  `go mod init caddy`.

**A difference between the release build and the registered target, observed.**
The release does not build `cmd/caddy` in place. It copies `main.go` into a new
module named `caddy` (lines 13–14) and requires
`github.com/caddyserver/caddy/v2` at the release tag (`.goreleaser.yml`, line
20,
`go mod edit -require=github.com/caddyserver/caddy/v2@{{.Env.TAG}} ./caddy-build/go.mod`).
The registered target is the in-tree package, which the README's development
build builds; its module graph is not the release build's.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `caddy` | repository root | `./cmd/caddy` | `github.com/caddyserver/caddy/v2` |

The owner approved the pattern as context-independent, because the
repository carries no `go.work` and the pattern names a package in the
single module that owns it.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: one module, no workspace, no
in-repo `replace`. Not established either way before collection.

## goreleaser/goreleaser

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `goreleaser/goreleaser` | owner's |
| SHA | `ccaac66e8d36f5ce989ea129314af17bc26e650e` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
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
| Root | the root `go.mod` | 1 | `go.mod` → `github.com/goreleaser/goreleaser/v2` | in scope | the product's module, the other three being the documentation site and test fixtures below. That it owns the target is a consequence; the approved status is unchanged |
| Documentation site | `www/go.mod` | 1 | `www/go.mod` → `github.com/goreleaser/goreleaser/hugo-docs` | omitted | the Hugo documentation site's module: no `package main`, and its only requirement is a Hugo theme |
| Test fixtures | `go.mod` files under a `testdata` directory | 2 | `internal/pipe/ko/testdata/app/go.mod` → `testapp`; `internal/pipe/universalbinary/testdata/fake/go.mod` → `fake` | omitted | test fixtures of the pipes that build them; the third rulings exclude test helpers |

1 + 1 + 2 = 4, the full inventory. No exceptions.

### Class: A

**Approved by the owner: class A; its stated D reason repaired 2026-10-13,
the approval unchanged.** B is not plausible: the only `package main`
outside `testdata` and test files is the root. *The draft's assessment of
D, not ruled:* the repository presents one command, the single build of
`.goreleaser.yaml` below, and documents no component beside it, so D is not
plausible on that product evidence. C is unavailable: the root `main`, the
approved target, qualifies, so §14.3's condition for C fails. **Evidence,
observed:** `.goreleaser.yaml`, line 30,
opens a single `builds` entry with no `main` field; `cmd/root.go`, lines
100–101, as quoted above. That the `builds` entry, having no `main` field,
builds the root package is an inference from GoReleaser's documentation, not
read from this repository.

**The release build's module source — an inference from tool
documentation, not an observed fact of the pinned tree.** What the tree
shows is the setting at lines 17–18, quoted above. Read with GoReleaser's
documentation, which this draft did not verify, `gomod.proxy` builds the
release from the module proxy at the release tag rather than from the
working tree. The registered target is the in-tree root package.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `goreleaser` | repository root | `.` | `github.com/goreleaser/goreleaser/v2` |

The owner approved the pattern as context-independent, because the
repository carries no `go.work` and the pattern names a package in the
single module that owns it.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: no workspace, no in-repo
`replace`, and the root requires none of the three omitted modules. Not
established either way before collection.

## nats-io/nats-server

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `nats-io/nats-server` | owner's |
| SHA | `64dda80fdd87b41b2afcdc5faf5d846db6c189b0` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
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
system for digital systems, services and devices." The same line resumes,
after a sentence placing NATS in the Cloud Native Computing Foundation:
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
| `go.mod` | `github.com/nats-io/nats-server/v2` | in scope — **Approved by the owner** | the repository's only module; that it owns the target is a consequence; the approved status is unchanged |

One module; no groups.

### Class: A

**Approved by the owner: class A; its stated D reason repaired 2026-10-13,
the approval unchanged.** B is not plausible: the second match is a
generator file excluded from every build by `//go:build ignore`. *The
draft's assessment of D, not ruled:* the repository presents one server
binary, `nats-server`, the single build below, and documents no component
beside it — the nightly image's `nats` and `nsc` come from trees outside
this repository — so D is not plausible on that product evidence.
**Evidence, observed:** `.goreleaser.yml`, lines 14–16,
`builds:`, `- main: .`, `binary: nats-server`; `docker/Dockerfile.nightly`,
line 24, `RUN cd /src/nats-server && go build -trimpath \`. That nightly
image also builds `nats` and `nsc` (lines 28 and 32) from directories copied
in at lines 21–22, `./nsc/` and `./natscli/`, which are not in this tree.

C is unavailable: the root `main`, the approved target `.`, qualifies, so
§14.3's condition for C fails.

### Target — **Approved by the owner**

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `nats-server` | repository root | `.` | `github.com/nats-io/nats-server/v2` |

The owner approved the pattern as context-independent, because the
repository carries no `go.work` and the pattern names a package in the
single module that owns it.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. The `go.mod`'s `toolchain
go1.26.9` line is below the ruled pin of go1.27.1. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: one module, no workspace, no
in-repo `replace`. Not established either way before collection.

## flannel-io/flannel

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `flannel-io/flannel` | owner's |
| SHA | `0f70536f15f281279dab39fb9d575c646c7eea34` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | B — multiple binaries | **Ruled by the owner** (2026-10-12), superseding the approved class A |
| Targets | `.` and `./cmd/install_conf`, each from the repository root | `.` **Approved by the owner**; `./cmd/install_conf` **Ruled by the owner** (2026-10-12); expected sets **Approved by the owner** (2026-10-13) |
| Primary | `.`, `flanneld` | **Ruled by the owner** (2026-10-12) |
| Composition row | cloud / infrastructure agents | owner's |
| Origin pool | landscape; appears in both pools, landscape is the owner's choice | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | approved sentence historical; replacement **Approved by the owner** (2026-10-13) |

**Stated purpose, observed.** flannel at 0f70536f, `README.md`, line 8:
"Flannel is a simple and easy way to configure a layer 3 network fabric
designed for Kubernetes." Line 12: "Flannel runs a small, single binary agent
called `flanneld` on each host, and is responsible for allocating a subnet
lease to each host out of a larger, preconfigured address space."

**Why it and not another — Approved by the owner; historical where it calls
flannel an A case, no longer operative since the ruling of 2026-10-12.**
flannel describes itself as an agent running on each host, which is the
row's defining property in its own words, and ships it from one module
beside a small installation helper, so it gives the infrastructure-agent
row an A case.

**Replacement — Approved by the owner (2026-10-13).** flannel describes
itself as an agent running on each host, which is the row's defining
property in its own words, and builds and ships two binaries from one
module, the agent and its installer, so it gives the infrastructure-agent
row a small class-B case whose second target does not qualify.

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
| `go.mod` | `github.com/flannel-io/flannel` | in scope — **Approved by the owner** | the repository's only module; that it owns both targets is a consequence; the approved status is unchanged |

One module; no groups. The one-module scope is preserved by the ruling of
2026-10-12.

### Class: B, and why not A — **Ruled by the owner**

**Ruled by the owner, 2026-10-12: B is plausible and, under §14.3's
preference, flannel is class B.** "Among plausible classes, prefer D, then
B, then A" (`spec/depmag_spec.md:3481`). The evidence the ruling names,
observed: `images/Dockerfile`, lines 26–29, build `flanneld`, the stage
ending `make dist/flanneld` at line 29; line 32 builds `install-conf`,
`CGO_ENABLED=0 go build -o dist/install-conf ./cmd/install_conf/`; and lines
45–46 copy both into the product image, `/opt/bin/flanneld` and
`/opt/bin/install-conf`; lines 47–48 also copy `dist/mk-docker-opts.sh`, a
script, and the `iptables-wrapper` built at lines 36–39 from a clone of
`kubernetes-sigs/iptables-wrappers`, neither a `main` of this repository.
The shipped `Documentation/kube-flannel.yml`,
lines 146–149, names the `install-cni` init container, `- name:
install-cni` at line 146, and runs `/opt/bin/install-conf`, line 149.
`README.md`, line 12, calls `flanneld` a "single binary agent"; that
describes the agent and does not deny the second product binary, which the
README acknowledges at line 55, "in the image (for example
`install-conf`)". The installer's subordinate setup role is evidence for A
and does not decide the class. The question left open on 2026-10-11,
whether B is plausible, is closed by this ruling.

C is unavailable: `flanneld`, the root `main` and the approved `.` target,
qualifies, so §14.3's condition for C fails.

**What the ruling preserves.** The approved one-module scope; the approved
`.` target pattern; and the approved step-2 reading that `install-conf`
does not qualify, which is one of the two illustrations the owner's ruling
of 2026-10-10 names. Under B that reading selects nothing: "Qualification
informs classification; it does not by itself decide the class, and it does
not select targets" (`spec/depmag_spec.md:3499–3500`), and B registers
"every buildable `main` package over the in-scope modules whether or not it
qualified" (`:3501–3502`).

**The step-2 reading, approved and preserved.** "Deployment helper" is not
one of step 1's four categories, and the approved distinction does not rest
on one. It is a step-2 reading: `install-conf`'s only documented role is
subordinate to `flanneld`'s operation — the shipped manifests run it as an
init container to copy configuration before `flanneld` starts — so it does
not qualify. It was re-expressed on that ground on 2026-10-10, with the
class then unchanged; the ruling of 2026-10-12 changes the class and keeps
the reading.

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

**Superseded — the class A decision and its A-specific selection
rationale, historical and no longer operative.** **Approved by the owner,
with batch 2** — class A, including the recorded distinction between
`flanneld` and the deployment helper `install-conf`. The rationale read
the container image, which ships both binaries, with its single entrypoint,
`images/Dockerfile`, line 55, `ENTRYPOINT ["/opt/bin/flanneld"]`, and the
documentation designating one agent and presenting `install-conf` only as a
step the deployment runs, as selecting one primary executable. The evidence
it rested on stands as observed: the recorded distinction's evidence above,
and `Makefile`, lines 63–64,
`dist/flanneld: $(shell find . -type f  -name '*.go')` and
`CGO_ENABLED=$(CGO_ENABLED) go build -o dist/flanneld \`, building the root
package. The ruling of 2026-10-12 supersedes the class A decision and the
selection rationale built on it; the distinction itself survives as the
step-2 reading above, and the entrypoint now supports the primary
designation below.

**B comparison, as proposed before the ruling — historical.** The draft
recorded, as *Proposed*, that the two Go binaries this repository builds
and ships and its two `package main` directories were evidence for B, and
that the README's "single binary agent", the image's single entrypoint and
the manifests' use of `install-conf` as an init container's command were
evidence for A, leaving to the owner whether B remained plausible on the
full record, and noting that if it did §14.3 would prefer B over A. The
owner's ruling of 2026-10-12 answers it: B is plausible, and flannel is
class B. *Open entry of 2026-10-11, resolved 2026-10-12.*

### Targets — `.` **Approved by the owner**; `./cmd/install_conf` **Ruled by the owner** (2026-10-12); expected sets **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `flanneld` — primary, **Ruled by the owner** | repository root | `.` | `github.com/flannel-io/flannel` |
| `install-conf` | repository root | `./cmd/install_conf` | `github.com/flannel-io/flannel` |

**B registers every buildable `main` in scope whether or not it qualified:**
"Each class's own rule fixes those: A the documented primary binary, B every
buildable `main` package over the in-scope modules whether or not it
qualified" (`spec/depmag_spec.md:3500–3502`). The two buildable mains
enumerated from the repository root are the repository's two `package main`
directories, `.` and `./cmd/install_conf` (shape facts above); `install-conf`
is a target although, by the approved step-2 reading, it does not qualify.
The ruling of 2026-10-12 identifies `./cmd/install_conf` as the second
target pattern; its expected module set is approved, 2026-10-13, as an
expectation for the preflight. Buildability is established at collection
under §14.4, not here.

**Primary — Ruled by the owner, 2026-10-12: `flanneld`**, because the
README identifies it as the agent, line 12, and the image makes it the
entrypoint, `images/Dockerfile`, line 55.

**Expected sets — Approved by the owner (2026-10-13), as expectations for
the preflight.** Each pattern names one package of the only
module, so each target is expected to match packages of that module only;
that is an inference about the Go command's rules, **not measured**. The
owner approved the `.` pattern as context-independent, because the
repository carries no `go.work` and the pattern names a package in the
single module that owns it; no such approval is recorded for
`./cmd/install_conf`, to which the same shape facts apply, and the caveat
reported under C5 applies to both.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived.

### Ownership configuration — ANTICIPATED

**Approved by the owner:** none anticipated: one module, no workspace, no
in-repo `replace`. Not established either way before collection. The
second target changes nothing here: it is a package of the same module.

## argoproj/argo-cd

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `argoproj/argo-cd` | owner's |
| SHA | `7f7a9dcf24b467f184e6194649977913028c6528` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | D — monorepo / workspace | **Ruled by the owner** (2026-10-13) |
| Target | `./cmd` from the repository root | pattern **Ruled by the owner** (2026-10-13); expected set **Approved by the owner** (2026-10-13) |
| Composition row | multi-binary or monorepo | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | three: the root, `gitops-engine/go.mod`, `hack/get-previous-release/go.mod` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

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

**Why it and not another — Approved by the owner (2026-10-13).**
argo-cd ships its
documented components as one multi-call `main` package, beside an in-tree
library module, tagged at Argo CD's own release for downstream resolution,
that carries a documented agent, so it brings to the
multi-binary-or-monorepo row a case where components, packages and modules
do not line up one to one.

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
- **The gitops-engine module is tagged at Argo CD's release, from Argo
  CD's release ref.** `.github/workflows/release.yaml`, line 344, is the
  step `- name: Tag gitops-engine submodule`, whose comment at lines
  347–348 reads "Create a path-prefixed tag for gitops-engine" and "so
  downstream consumers can resolve
  github.com/argoproj/argo-cd/gitops-engine/v3"; line 350 derives the tag,
  `GE_TAG="gitops-engine/${GITHUB_REF_NAME}"`, from the release's own ref.
  The tag establishes neither independent versioning of the module nor a
  release of the agent binary.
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

### Class: D, and why not A or B — **Ruled by the owner**

**Ruled by the owner, 2026-10-13: class D.** D is plausible, so §14.3
prefers it, "Among plausible classes, prefer D, then B, then A"
(`spec/depmag_spec.md:3481`), and the class is D. The ground, observed:
Argo CD describes itself as having a component-based architecture,
`docs/developer-guide/architecture/components.md`, lines 3–4, "Argo CD is
designed with a component based architecture. The goal is to separate the
responsibility in different deployable units in order …", and documents the
API server, repository server and application controller separately,
`docs/operator-manual/architecture.md`, "### API Server" (line 8), "###
Repository Server" (line 19) and "### Application Controller" (line 29).
These components run through one `package main`, `./cmd`. Separately,
`cmd/main.go`, lines 46–71, dispatches eleven command names; the ruling
does not assert that all eleven are separately documented components. The
shared-package reading is consistent with the owner's direction of
2026-10-12 for external-secrets, but that repository's reasons are not
applied as a test for argo-cd's class. The comparisons D over A and D over
B are ruled below on the corrected record; the draft's text before the
ruling had offered class D as *Proposed* with three classes plausible.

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

Re-checked under the clarified step 2 (2026-10-10): both still qualify;
`./cmd`'s reading is ruled with the universe, and the agent's is **Ruled by
the owner, 2026-10-13**. The agent is presented as a tool in its own right,
with its own CLI and installation; `./cmd` is the product itself. The eleven
command names `./cmd` dispatches are one package, so how each would read on its
own changes no target, and this draft records no reading for them; the class
ruling of 2026-10-13 does not assert that all eleven are separately documented
components.

**The GitOps Agent: qualifies at step 2, Ruled by the owner, 2026-10-13.**
No step-1 category is established. Its README presents its CLI and tells
readers how to install it, `gitops-engine/agent/README.md`, lines 3 and 20,
quoted above. The adverse facts stand recorded: its image recipe refers to
a `Dockerfile` absent from `gitops-engine/`, its installation commands refer
to manifests outside this tree, and Argo CD's release builds no agent; the
owner weighs them without treating them as erasing the README's
presentation. The ruling closes proposals item 24. The release-based
selection rule, ruled the same day, omits the agent by name and still
selects `./cmd`.

The other nine are excluded at step 1, on positive evidence of role —
readings **Ruled by the owner** (2026-10-13) as placing them outside the
universe:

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

**D over A — Ruled by the owner, 2026-10-13.** argo-cd's own
documentation organises the repository as components, not as one program:
`components.md`, lines 3–4, "Argo CD is designed with a component based
architecture", and the operator manual documents the API server, the
repository server and the application controller separately. The in-tree
`gitops-engine` library is supporting evidence, not decisive: its README
describes a library that "is mainly designed to be used by the Argo CD
project" but "can also be used by other projects" (lines 15–17); it has its
own `Makefile` and a documented agent; and the release workflow tags the
module for downstream resolution, `.github/workflows/release.yaml`, line
344, the step `Tag gitops-engine submodule`, lines 347–348 explaining the
path prefix, and line 350 deriving `GE_TAG="gitops-engine/${GITHUB_REF_NAME}"`
from Argo CD's release ref. That tag establishes neither independent
versioning nor a separate release of the agent binary, and the agent image
recipe references a `Dockerfile` absent from `gitops-engine/` at the fixed
pin (`gitops-engine/Makefile`, line 22). *Corrected with the ruling:* the
draft had written "its own path-prefixed release tag", which could be read
as independent versioning; it is Argo CD's release tagging the module.
The counterevidence, kept: "One clear primary executable" describes what
the release ships, one binary, and A and D would select the same `./cmd`
target; neither decides the class. This reason does not turn on the agent
alone: the documented components stand without it.

**D over B — Ruled by the owner, 2026-10-13.** B reads the repository as a
set of binaries. Its documentation instead presents components of one
product, all of which run from one package, beside an in-tree library
module. D's universe and stated selection rule record that structure,
including why the library's documented agent is omitted, where B would
register every buildable `main` package, most of them the generators and
development tools excluded at step 1. The counterevidence, kept: the target
D registers, `./cmd`, is the same one A would, and the classes differ in
what the registration records, not in that target; the release ships one
binary; and separate deployments or modules do not decide the class — the
deployable units of `components.md`, line 4, are one package. That the
components and the library sit in separate modules informs this judgement;
it is neither necessary nor sufficient for D, and no other repository's
reasons are applied here as a test. *Historical:* the draft had recorded
this proposal as weaker than one resting on separately released components
and left the class to the owner's judgement; the owner ruled it on
2026-10-13.

**C is unavailable:** `./cmd`, the `argocd` executable, qualifies at step
2, as does the GitOps Agent, ruled 2026-10-13, so §14.3's condition for C
fails; `gitops-engine` is a library module, but it is not the repository's
product.

### Class D: documented application-target universe, subset and rule — **Ruled by the owner** (2026-10-13)

**Sources read.** `cmd/main.go`; `Dockerfile` (lines 149, 156, 159–167);
`.goreleaser.yaml` (lines 10–13 and 47); `Makefile` (lines 339–340,
`argocd-all`); `gitops-engine/agent/manifests/install.yaml` and
`install-namespaced.yaml`;
`docs/operator-manual/architecture.md`;
`docs/developer-guide/architecture/components.md`;
`gitops-engine/README.md`; `gitops-engine/agent/README.md`;
`gitops-engine/Makefile`; `.github/workflows/release.yaml`.

**Universe — Ruled by the owner, 2026-10-13: two documented application
targets.** The agent's membership turned on item 24, resolved 2026-10-13:
the agent qualifies, so it is a member the selection rule omits by name;
the universe is the two members below, and the nine step-1 exclusions sit
outside it, 2 + 9 = 11, all accounted for. The ruling settles the readings
that place programs inside and outside this universe, and the selection
rule.

| Universe member | `package main` directory | Owning module | Selected |
|---|---|---|---|
| `argocd` — one package, whose `main` dispatches eleven command names; the separately documented components among them are the API server, the repository server and the application controller | `cmd` | `github.com/argoproj/argo-cd/v3` | yes |
| GitOps Agent — its qualification **Ruled by the owner** (2026-10-13) | `gitops-engine/agent` | `github.com/argoproj/argo-cd/gitops-engine/v3` | no — omitted by name |

The components are documented separately but are one `package main`. A
target is a pattern naming packages, so every component resolves to the
same pattern, `./cmd`, and to the same matched packages; the universe counts
that package once. Registering the components as separate targets would
register one package eleven times. **That reading was flagged for the owner
with batch 3; resolved 2026-10-13** under the owner's direction of
2026-10-12, given for external-secrets, that separately documented
components sharing one `package main` count once. The resolution does not
rule on the GitOps Agent.

**Selection rule — Ruled by the owner, 2026-10-13:** the targets are the
`main` packages argo-cd's own release builds — the repository's own release
configuration. `.goreleaser.yaml`, lines 10–12, declares the single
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
*The reading was the author's; the owner rules it, 2026-10-13.*

### Module inventory — **Ruled by the owner** (2026-10-13)

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/argoproj/argo-cd/v3` | in scope | the product's module: Argo CD's release builds `./cmd` from it, by `.goreleaser.yaml`, lines 10–12, and `make argocd-all`, recorded above. That it owns the selected target is a consequence |
| `gitops-engine/go.mod` | `github.com/argoproj/argo-cd/gitops-engine/v3` | omitted | a reusable library module — its README, line 5, calls it a library, quoted above — tagged for downstream consumers from Argo CD's own release ref, `.github/workflows/release.yaml`, lines 344–350, recorded above; it is the library the target consumes through the in-repo `replace`. Its one `package main`, the GitOps Agent, is a universe member, ruled to qualify 2026-10-13, which Argo CD's release does not build. That the ruled selection rule omits the agent by name is a consequence recorded with the rule, not the ground for this omission |
| `hack/get-previous-release/go.mod` | `github.com/argoproj/argo-cd/get-previous-release` | omitted | release tooling, run by the release workflow at line 158 |

Three modules; no groups. The statuses, the universe, the selection rule
and the target pattern are ruled, and the expected set approved as an
expectation for the preflight, 2026-10-13.

### Target — pattern and working directory **Ruled by the owner** (2026-10-13); expected set **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `argocd` | repository root | `./cmd` | `github.com/argoproj/argo-cd/v3` |

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived. That the
expected set above does not depend on those values is an inference from the
shape facts, **not measured**.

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
| SHA | `251e697b0a0f02118b9f167fa41095a626050786` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | A — one clear primary executable | **Ruled by the owner** (2026-10-11) |
| Target | `.` from the repository root | pattern **Ruled by the owner** (2026-10-13); expected set **Approved by the owner** (2026-10-13) |
| Composition row | services / APIs | owner's |
| Origin pool | awesome-go (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

**Stated purpose, observed.** gitea at 251e697b, `README.md`, lines 16–19:
"The goal of Gitea is to make the easiest, fastest, and most painless way of
setting up a self-hosted all-in-one software development service, including
Git hosting, code management, code review, issue tracking, project kanban,
wiki, team collaboration, package registry and CI/CD which can reuse GitHub
Actions." Line 47: "After building, you can run `./gitea web` to start the
server, or `./gitea help` to see all available commands."

**Why it and not another — Approved by the owner (2026-10-13).**
Gitea states itself a
self-hosted development service started as a server, built from one module
whose other `main` files are generators, a lint driver, a coverage merger
and a test helper, so it gives the services row an A case whose release
image builds with tags the ruled policy does not set.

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

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `gitea.dev` | in scope | the repository's only module; that it owns the target is a consequence |

One module; no groups.

### Class: A, and why not B — **Ruled by the owner**

**Ruled by the owner, 2026-10-11: class A, and B is not plausible.** The
section's count of four `package main` directories overstates what B would
register: the five top-level Go files in `build/` each carry
`//go:build ignore`, so that directory itself holds no buildable package
(narrowed 2026-10-13 from "every file in `build/`", which said nothing
about files under `build/openapi3gen`; the ruling is preserved). The two
remaining extra mains are the repository's own tools: the generated files
identify the charset generator, and the `Makefile` invokes the lint runner
with `go run`. What the repository presents is one server, built from the
root with no package argument and run as `./gitea web`. The evidence, as
recorded with the proposal, with its step-1 readings of the three
directories — **Ruled by the owner, 2026-10-13**, on these grounds:

- `build`: its five top-level Go files each carry `//go:build ignore` and
  are generators by their names, `generate-bindata.go` through
  `generate-openapi.go`; this says nothing about files under
  `build/openapi3gen`;
- `modules/charset/generate`: the generator of
  `modules/charset/ambiguous_gen.go`, whose line 1 names it, "This file is
  generated by modules/charset/generate/generate.go DO NOT EDIT", one of the
  files the `Makefile` lists at line 117 as `GENERATED_GO_DEST`;
- `tools`: the `Makefile` runs `lint-go-all.go`, its one unconstrained
  file, at the target `lint-go` (line 326, `## lint go files`), line 327,
  and the coverage merger, `tools/gocovmerge.go`, at line 406; the test
  configuration `tests/sqlite.ini.tmpl`, lines 94 and 102, runs the test
  helper, `tools/test-echo.go`, as a render command. Not all three are run
  by scripts.

**Evidence for A, observed.** `README.md`, line 47, quoted above;
`Makefile`, line 58, `EXECUTABLE ?= gitea`, built at line 509 by
`$(GO) build` with no package argument, from the repository root;
`Dockerfile`, line 77,
`COPY --from=build-env /go/src/gitea.dev/gitea /app/gitea/gitea`.
*The draft's assessment of D, not ruled:* Gitea presents one server,
built from the root and run as `./gitea web`, its other `main` directories
ruled tools, and documents no component beside it, so D is not plausible on
that product evidence. C is unavailable: the root `main`, the ruled
target `.`, qualifies, so §14.3's condition for C fails.

The precedence flag of 2026-10-11 on this comparison is resolved by the
owner's ruling on the three class A comparisons; see
[Conventions](#conventions).

### Target — pattern and working directory **Ruled by the owner** (2026-10-13); expected set **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `gitea` | repository root | `.` | `gitea.dev` |

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository; the `go.mod`'s
`toolchain go1.27.2` line, above the ruled pin of go1.27.1; and the
repository's image build sets the tags `bindata timetzdata`, where the ruled
policy sets none.

**Ruled by the owner (C1): gitea is not ruled out by its toolchain line.**
Under the registered `GOTOOLCHAIN=local` setting, `toolchain go1.27.2` does not
cause an automatic switch, and the `go 1.27` minimum is satisfied by the
go1.27.1 pin. This establishes no admission failure; the collection preflight
still determines whether the target resolves under its full effective context.
Moving the CI entry and the corpus pin to go1.27.2 is a separate owner
decision, not made, and not a condition on gitea; neither pin is changed here.
Values, from the owner's measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived. That the
expected set above does not depend on those values is an inference from the
shape facts, **not measured**. That the tags change which files the build
compiles is observed from the `bindata` and `!bindata` constraints in the tree;
what that changes in the reached packages is not measured.

### Ownership configuration — ANTICIPATED

*Proposed:* none anticipated: one module, no workspace, no in-repo
`replace`. Not established either way before collection.

## helm/helm

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `helm/helm` | owner's |
| SHA | `dc56a44fee5ac036807348bc48653bc93d714953` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | A — one clear primary executable | **Ruled by the owner** (2026-10-13) |
| Target | `./cmd/helm` from the repository root | pattern **Ruled by the owner** (2026-10-13); expected set **Approved by the owner** (2026-10-13) |
| Composition row | CLI tools | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | two: the root, and one under `testdata` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

**Stated purpose, observed.** helm at dc56a44f, `README.md`, line 10: "Helm
is a tool for managing Charts. Charts are packages of pre-configured
Kubernetes resources." Line 22: "Helm is a tool that streamlines installing
and managing Kubernetes applications."

**Why it and not another — Approved by the owner (2026-10-13).**
Helm is a Kubernetes
chart CLI built from `./cmd/helm` in its root module, while its only other
`package main` is a nested plugin fixture built by a test, so it gives the
CLI row a class-A case where a second module's `main` is excluded on
positive fixture evidence. *Superseded — the draft's wording, no longer
operative:* Helm is a command-line tool for managing Kubernetes charts,
built from one `package main` in its root module beside a test-fixture
module, so it gives the CLI row an A case for the Kubernetes ecosystem.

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

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `helm.sh/helm/v4` | in scope | the product's module: the `Makefile`, lines 5 and 70, and `.goreleaser.yaml`, line 57, identify and build `./cmd/helm` from it, recorded below. That it owns the target is a consequence |
| `internal/plugin/testdata/src/extismv1-test/go.mod` | `helm.sh/helm/v4/internal/plugin/src/extismv1-test` | omitted | a test fixture: `internal/plugin/runtime_extismv1_test.go`, line 68, builds it with `pr := buildLoadExtismPlugin(t, "testdata/src/extismv1-test")`, and its own `Makefile`, whose target `plugin.wasm` (lines 5–6) builds it at line 7 |

Two modules; no groups.

### Class: A, and why not B — **Ruled by the owner**

**Ruled by the owner, 2026-10-13: class A; B is not plausible.** The only
other `package main` is a test fixture in its own module,
`internal/plugin/testdata/src/extismv1-test`, built by
`internal/plugin/runtime_extismv1_test.go`, line 68,
`pr := buildLoadExtismPlugin(t, "testdata/src/extismv1-test")`; it is
neither a product binary nor used by the product. `Makefile`, line 5,
`BINNAME     ?= helm`, and line 70, which builds `./cmd/helm` into it, and
`.goreleaser.yaml`, line 57, `main: ./cmd/helm`, identify and build
`./cmd/helm`. The draft had proposed class A on the same evidence, reading
the fixture as excluded at step 1 as a test helper; that reading is **Ruled
by the owner, 2026-10-13**: the `extismv1-test` `main` is excluded at step 1
as a test helper in a fixture module, which the test at line 68 builds. *The
draft's assessment, not ruled:* D is not plausible on the product
evidence — Helm presents one CLI, `./cmd/helm`, built by the `Makefile` and
`.goreleaser.yaml`, and its only other `main` is the ruled test fixture.
C is unavailable: `./cmd/helm`, the ruled target, qualifies, so §14.3's
condition for C fails.

### Target — pattern and working directory **Ruled by the owner** (2026-10-13); expected set **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `helm` | repository root | `./cmd/helm` | `helm.sh/helm/v4` |

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; no `go.work` in the repository. Values, from the owner's
measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived. That the
expected set above does not depend on those values is an inference from the
shape facts, **not measured**.

### Ownership configuration — ANTICIPATED

*Proposed:* none anticipated: no workspace, no in-repo `replace`, and the
root does not require the fixture module. Not established either way before
collection.

## open-policy-agent/gatekeeper

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `open-policy-agent/gatekeeper` | owner's |
| SHA | `1c9f9b6ed1b3d1bc6a9b22a044f520cc43c8f454` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | D — monorepo / workspace | **Ruled by the owner** (2026-10-13), superseding the proposed class B |
| Targets | `.`, the manager, run by the chart as the audit and controller-manager components, and `./cmd/gator`, each from the repository root | patterns **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13) |
| Composition row | controller / operator | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | one, at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | superseded proposal historical; replacement **Approved by the owner** (2026-10-13) |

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

**Why it and not another — historical, no longer operative since the
ruling of 2026-10-13.** The draft's sentence under its proposed class B:
Gatekeeper is a Kubernetes admission controller shipped with a separately
documented companion CLI, and with sample images it publishes as examples,
all from the same module, so it gives the controller row a class-B case.

**Replacement — Approved by the owner (2026-10-13).** Gatekeeper is a
Kubernetes admission controller whose audit and controller-manager
Deployments run the same binary with different `--operation` flags,
alongside the separate `gator` CLI, so it gives the controller row a
one-module class-D case whose components are selected by runtime operations
rather than separate Go packages or subcommands. *Superseded — the draft's
replacement wording, no longer operative:* Gatekeeper is a Kubernetes
admission controller whose documented components, audit and the webhook
controller manager, run as separate Deployments from one image and one
`main` package, beside a separately documented companion CLI, so it gives
the controller row a class-D case whose components share a Go target.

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

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/open-policy-agent/gatekeeper/v3` | in scope | the repository's only module, holding every `package main` directory. That it owns both targets is a consequence |

One module; no groups. Under class D the scope is the first registration
field; it is ruled by the owner, 2026-10-13, the class ruling having left
it proposed.

### Class: D, and why not B or A — **Ruled by the owner**

**Ruled by the owner, 2026-10-13: class D.** D is plausible on Gatekeeper's
own evidence and is preferred under §14.3, "Among plausible classes, prefer
D, then B, then A" (`spec/depmag_spec.md:3481`). The evidence the ruling
names, observed: `README.md`, line 18, sends the reader to the installation
instructions "to deploy Gatekeeper components to your Kubernetes cluster."
The chart has separate audit and controller-manager Deployments:
`charts/gatekeeper/templates/gatekeeper-audit-deployment.yaml`, line 4,
`kind: Deployment`, named `gatekeeper-audit` at line 17, and
`charts/gatekeeper/templates/gatekeeper-controller-manager-deployment.yaml`,
line 3, `kind: Deployment`, named `gatekeeper-controller-manager` at line
16. Both use the same image, `{{ .Values.image.repository }}:{{
.Values.image.release }}` (audit, line 57; controller-manager, line 59),
with different operations: the audit Deployment passes
`--operation=generate`, `--operation=audit` and `--operation=status` (lines
78, 81 and 84) and `--operation=mutation-status` unless mutation is
disabled (line 96); the controller-manager Deployment passes
`--operation=webhook` and `--operation=generate` (lines 80 and 83) and
`--operation=mutation-webhook` unless mutation is disabled (line 121). The
audit Deployment is independently switchable: line 2,
`{{- if not .Values.disableAudit }}`. A second copy of the chart under
`manifest_staging/charts/gatekeeper/templates/` differs from the shipped
chart in a few flag lines; the shipped chart is the one cited.
**Counterevidence, recorded with the ruling:** Gatekeeper is also presented
as one product with a companion CLI — `website/docs/intro.md`, line 12,
above, and `gator` below — in one module without a workspace (shape
facts). External-secrets is a consistency check, not a test that decides
Gatekeeper's class.

**Superseded — the proposed class B, its B-over-A and B-over-D
comparisons, historical and no longer operative.** The draft had proposed
class B, reading A and B as plausible and D as not, because the
documentation presented one product, the admission webhook, with a
companion CLI and sample images, not separately documented components. Its
B over A said that two commands outside step 1's categories, the manager
and `gator`, were presented as tools or components in their own right, "so
there is not one clear primary executable". **That claim was overstated —
corrected with the ruling of 2026-10-13:** B can designate a documented
primary, and the draft itself designated the manager as primary, so two
qualifying commands did not show that A lacked a clear primary. Its B over
D said the documentation presented one product with a companion CLI, not
components for D's rule to select among, and that one module with no
workspace was consistent with that reading but did not decide it; the
ruling finds D plausible on the chart's separate Deployments and the
README's "Gatekeeper components", and prefers it. The six-directory B
inventory and the manager primary designation are kept under Targets as
historical.

**Two documented commands outside step 1's categories, by the
documented-main test — Ruled by the owner, 2026-10-13, as the readings
placing them in the universe.** Qualification
informs classification and, under D, universe membership; "it does not by
itself decide the class, and it does not select targets"
(`spec/depmag_spec.md:3499–3500`).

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

**The other four are excluded at step 1 on positive evidence of role —
Ruled by the owner, 2026-10-13, as the readings placing them outside the
universe.** They inform classification and, under D, universe membership:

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

C is unavailable: the manager at `.` and `gator` qualify at step 2, ruled
2026-10-13 with the universe, so §14.3's condition for C fails.

### Class D: documented application-target universe, subset and rule — **Ruled by the owner** (2026-10-13)

**Sources read.** `README.md` (line 18); `website/docs/intro.md` (lines 12
and 14); `website/docs/operations.md` (lines 6–14 and the operation
headings); `website/docs/audit.md` (line 6); `website/docs/install.md`
(lines 26 and 28); `website/docs/gator.md` (lines 8, 11, 21 and 31);
`website/docs/export.md` and `website/docs/externaldata.md` (the step-1
readings above); the chart's `gatekeeper-audit-deployment.yaml` and
`gatekeeper-controller-manager-deployment.yaml` under
`charts/gatekeeper/templates/`; `Dockerfile` (lines 22 and 29);
`gator.Dockerfile` (lines 21 and 26); `Makefile` (lines 295, 356, 374,
378–379, 407, 427 and 672–676); `pkg/operations/operations.go` (lines
18–24); `.github/workflows/release.yaml` (lines 1–5, 8–10, 62, 74, 101,
122 and 131) and `release-sample-images.yaml`.

**Universe — Ruled by the owner, 2026-10-13: two Go analysis targets** —
`.`, the manager, which the chart runs as two components, and `./cmd/gator`,
the companion CLI with its own image and release binaries — neither in a
step-1 category. The ruling settles the readings that place programs inside
and outside this universe, and the selection rule.

| Universe member | `package main` directory | Owning module | Documentation, observed | Selected |
|---|---|---|---|---|
| `.` — the manager, run as the components `gatekeeper-audit` and `gatekeeper-controller-manager` | `.` | root | *The one binary and its operations:* `website/docs/operations.md`, lines 6–7, "Gatekeeper is flexible in how it can be deployed. If desired, core pieces of functionality can be broken out to be run in different pods.", and lines 12–14, "Gatekeeper achieves this through the concept of `Operations`, which can be enabled via the `--operation` command line flag. To enable multiple operations this flag can be defined multiple times. If no `--operation` flag is provided, all functionality will be enabled by default."; the page documents the operations `webhook` (lines 20–22), `mutation-webhook` (53–55), `audit` (75–77), `status` (106–108), `mutation-status` (135–137) and `mutation-controller` (155–157); `pkg/operations/operations.go`, lines 18–24, declares those and `generate`. *Audit component:* the chart's `gatekeeper-audit-deployment.yaml`, `kind: Deployment` (line 4), `name: gatekeeper-audit` (line 17), label `gatekeeper.sh/operation: audit` (line 13), operations `generate`, `audit`, `status` and, unless disabled, `mutation-status` (lines 78, 81, 84, 96), switchable at line 2; `website/docs/audit.md`, line 6, "Audit performs periodic evaluations of existing resources against constraints, detecting pre-existing misconfigurations." *Controller-manager component:* `gatekeeper-controller-manager-deployment.yaml`, `kind: Deployment` (line 3), `name: gatekeeper-controller-manager` (line 16), label `gatekeeper.sh/operation: webhook` (line 12), operations `webhook`, `generate` and, unless disabled, `mutation-webhook` (lines 80, 83, 121); `website/docs/intro.md`, line 12, above. *Built and shipped:* `Dockerfile`, line 22, `go build -a -ldflags "${LDFLAGS}" -o manager`, and line 29, `ENTRYPOINT ["/manager"]`; released as `openpolicyagent/gatekeeper` (`.github/workflows/release.yaml`, line 8) by `make docker-buildx-release` (line 74) | yes |
| `gator` | `cmd/gator` | root | `website/docs/gator.md`, line 8, "The `gator` CLI is a tool for evaluating Gatekeeper ConstraintTemplates and", with installation at lines 21 and 31, quoted above; built by `Makefile`, lines 675–676, `go build … ./cmd/gator`; its own image, `gator.Dockerfile`, line 21, `go build -a -ldflags "${LDFLAGS}" -o /gator`, and line 26, `ENTRYPOINT ["/gator"]`, released as `openpolicyagent/gator` (`release.yaml`, line 10) by `make docker-buildx-gator-release` (line 101); its own release binaries, the step `Build gator-cli` (line 122) running `make bin/gator-${GOOS}-${GOARCH}` (line 131) | yes |

The two components are one `package main`, the root: the chart runs the
same image twice with different `--operation` flags, and the manager,
`main.go`, assigns its work by those flags. A target is a pattern naming
packages, so both components resolve to the same pattern, `.`, and the same
matched packages; the `.` row documents the components as the repository
documents them, and the universe counts the package once, as the owner's
direction of 2026-10-12 counts separately documented components sharing one
`package main`. The universe accounts for every `package main` directory:
two members here, and the four directories excluded at step 1 above,
`cmd/build/helmify`, `test/export/fake-reader`, `test/export/fake-subscriber`
and `test/externaldata/dummy-provider`, 2 + 4 = 6. The two sample images
ship as examples and are outside the universe on the step-1 readings.

**Selection rule — Ruled by the owner, 2026-10-13: every universe member is
selected.** No subset is drawn, so no rule distinguishes chosen from
omitted members, and nothing is omitted by name. For the record: the
release publishes both on
every `v*` tag (`.github/workflows/release.yaml`, lines 4–5), the manager
image at line 74 and `gator`'s image and binaries at lines 101 and 122–131,
so a release-based rule would select the same two. A rule following the
deployed product alone — the chart deploys the manager and not `gator` —
would select `.` and omit `gator`; it is not proposed, because D registers
documented application targets per component, and `gator` is one the
repository documents, images and releases in its own right. *The reading
was the author's; the owner rules it, 2026-10-13.*

### Targets — patterns and working directories **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| manager — the audit and controller-manager components | repository root | `.` | `github.com/open-policy-agent/gatekeeper/v3` |
| `gator` | repository root | `./cmd/gator` | `github.com/open-policy-agent/gatekeeper/v3` |

Each pattern names one package of the only module, so each target is
expected to match packages of that module only; that is an inference about
the Go command's rules, **not measured**. No file in either directory
carries a build constraint (shape facts). Class D designates no primary;
B's primary designation of `.` is no longer operative. Buildability and
pattern resolution are §14.4's collection-time checks.

**Historical, no longer operative — the class-B inventory and primary
designation drafted with batch 3.** Under its proposed class B, the draft
recorded a provisional inventory of the six `package main` directories,
each from the repository root with expected set
`github.com/open-policy-agent/gatekeeper/v3`: `.` (the manager, proposed as
primary), `./cmd/gator`, `./cmd/build/helmify`, `./test/export/fake-reader`,
`./test/export/fake-subscriber` and `./test/externaldata/dummy-provider`.
It followed B's enumeration of every buildable `main` package of the
in-scope module, shipped or not, with buildability to be established at
collection, and it designated the manager primary because the introduction
presents Gatekeeper itself as the webhook (`website/docs/intro.md`, line
12) and the CLI's page describes `gator` relative to it. The ruling of
2026-10-13 makes the inventory and the designation inoperative; they are
kept for the record and select nothing.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: no `vendor/modules.txt`; no `go.work` in the repository.
Values, from the owner's measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values):
`GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited
`GOFLAGS`, no `-modfile` or `-overlay`; build tags none and `tests=exclude` by
policy; workspace: none in effect, measured; module mode `readonly`, derived.

### Ownership configuration — active under class D; ANTICIPATED, not established

Class D analyses its targets "with ownership configuration active"
(`spec/depmag_spec.md:3479`). *Proposed:* the configuration is active and
no assertion is anticipated. The repository is one module with no
workspace and no in-repo `replace`, so no §4.3 default would make a sibling
module `local`, and the static evidence suggests no assertion; the active
configuration would be empty unless measurement reveals a need. **Not
established before collection:** which packages each target reaches, and
whether any module other than the root is reached at all, are decided by
the package graph at collection; the effective-context values are measured,
2026-10-13.
No configuration file is written and no digest is recorded.

## external-secrets/external-secrets

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `external-secrets/external-secrets` | owner's |
| SHA | `088f9e5ff057d35bd9f68779893b691abb948b33` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | D — monorepo / workspace | **Ruled by the owner** (2026-10-12) |
| Targets | `.` and `./cmd/esoctl`, each from the repository root; every member of the universe below is selected | patterns **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13) |
| Composition row | controller / operator | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | sixty-five; root `go.mod` at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

**Stated purpose, observed.** external-secrets at 088f9e5f, `README.md`,
line 15 opens: "**External Secrets Operator** is a Kubernetes operator that
integrates external"; lines 20–23 close the sentence that follows the list
of providers: "The operator reads information from external APIs and
automatically injects the values into a [Kubernetes
Secret](https://kubernetes.io/docs/concepts/configuration/secret/)." These
words support the owner's row directly.

**Why it and not another — Approved by the owner (2026-10-13).**
external-secrets
documents a Kubernetes operator as three components run from one binary,
beside a companion command with its own release, with its providers and
generators each their own module replaced in-repo into the root that owns
both, so it gives the controller row a class-D case whose components share
one Go target and whose module inventory is large and groupable. It
replaces the B-based sentence drafted with batch 4, which read the
repository as "a
class-B case with a large, groupable module inventory and a provider set
chosen by build tags"; that sentence is historical and no longer operative.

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

### Module inventory — **Ruled by the owner** (2026-10-13)

Status and reason: **Ruled by the owner** (2026-10-13), by group. Each group is
defined by a path rule or an explicit list checkable from the pinned tree,
and the groups reconcile to sixty-five.

| Group | Rule defining it | Count | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|---|
| Root | the root `go.mod`, `github.com/external-secrets/external-secrets` | 1 | in scope | the product's module: the ESO release builds its binary from it, `Makefile`, line 154, and `Dockerfile`, line 9, recorded below, and it holds both `package main` directories. That it owns every member of the universe below and both selected targets is a consequence |
| Core libraries | explicit list: `apis/go.mod`, `runtime/go.mod` | 2 | omitted | library modules: the CRD types and shared utilities the root and the other modules require; they hold no `package main` |
| Providers | every `go.mod` matching `providers/v1/*/go.mod` | 42 | omitted | library modules: each a provider library the root requires and replaces in-repo, selected into the binary by a build tag; they hold no `package main` |
| Generators | every `go.mod` matching `generators/v1/*/go.mod` | 17 | omitted | library modules: each a generator library the root requires and replaces in-repo; they hold no `package main` |
| End-to-end tests | `e2e/go.mod` | 1 | omitted | the end-to-end test module, which replaces the root and is not required by it; no `package main` |
| Hack tools | every `go.mod` under `hack/` | 2 | omitted | tool-dependency modules, which the root does not require; they hold no `package main` |

1 + 2 + 42 + 17 + 1 + 2 = 65, the full inventory. No exceptions. Each
status is ruled by the owner, 2026-10-13; the ruling of 2026-10-12 had
approved no module scope.

Omission from scope is not an ownership classification: the omitted
library modules are what the anticipated configuration below concerns.

### Class: D, and why not B or A — **Ruled by the owner**

**Ruled by the owner, 2026-10-12: class D, over B and A.** D is plausible.
The documentation names the core controller, certcontroller and webhook as
components, `docs/api/controller-options.md`, line 8, and
`docs/api/components.md`, line 10, quoted below; the chart deploys them
separately, as three Deployments, below; and `esoctl` has its own release
workflow, `.github/workflows/release_esoctl.yml`. The shared Go binary and
image, the companion command, and the library and tool roles of the other
modules were weighed against that evidence, and a shared Go target does not
decide class. Under §14.3's preference, "Among plausible classes, prefer D,
then B, then A" (`spec/depmag_spec.md:3481`), class D is ruled over B and
A. The ruling approves no module scope, universe, selection rule, target,
expected module set or ownership assertion. It reached this file relayed in
a session brief. The class-D universe, selection rule and targets followed
below as proposals and are since ruled, 2026-10-13; the ownership
authorship is ruled the same day and the need for configuration is left to
collection.

**Two documented commands, by the documented-main test.** These readings
inform the universe below; qualification "does not select targets"
(`spec/depmag_spec.md:3500`), and the universe and selection rule do.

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

C is unavailable: both `main` packages, the root and `cmd/esoctl`, qualify
at step 2, ruled 2026-10-13 with the universe, so §14.3's condition for C
fails.

**The comparisons recorded before the ruling — historical, no longer
operative.** The batch 4 draft proposed class B. Its B over A read two
documented commands as leaving no one clear primary executable. Its B over
D, kept next as recorded, read the repository as one documented product with
a companion command. Those were conditional proposals on the evidence then
recorded, not false claims; the ruling of 2026-10-12 weighed that evidence
against the three documented components and found D plausible. They decide
nothing.

**B over D, as proposed before the ruling — historical.** From
external-secrets' own evidence: its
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
*Flag of 2026-10-11, resolved 2026-10-12:* the section had read D as
plausible on its sixty-five modules while arguing that the repository
documents one product, a better-fit argument that cannot override §14.3's
preference, so D's plausibility was unestablished; the owner's ruling
establishes it, and class D is ruled.

**Evidence bearing on D, read 2026-10-11; the ruling of 2026-10-12 rests on
it.** external-secrets at 088f9e5f. The evidence is recorded on both sides,
as the draft recorded it before the ruling.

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
bounded by those sources and searches. The owner's ruling of 2026-10-12
found D plausible on this evidence.

### Class D: documented application-target universe, subset and rule — **Ruled by the owner** (2026-10-13)

**Sources read.** `README.md` (line 15); `docs/api/controller-options.md`
(lines 8, 10, 12, 55 and 72); `docs/api/components.md` (lines 10 and 22);
the chart's `deploy/charts/external-secrets/templates/deployment.yaml`,
`webhook-deployment.yaml` and `cert-controller-deployment.yaml`;
`cmd/controller/root.go`, `webhook.go` and `certcontroller.go`; `main.go`;
`cmd/esoctl/README.md`; `docs/guides/using-esoctl-tool.md`;
`.github/workflows/release_esoctl.yml`; `.github/workflows/release.yml`
(line 140); `Makefile` (lines 149 and 154); `Dockerfile` (lines 9 and 14);
`docs/contributing/release.md`; `deploy/charts/external-secrets/Chart.yaml`
and `values.yaml`; `docs/provider/bitwarden-secrets-manager.md` (line 14).

**Universe — Ruled by the owner, 2026-10-13: two Go analysis targets** —
`.`, carrying the three components the documentation names, and
`./cmd/esoctl`, the companion command with its own release — none in a
step-1 category. The ruling settles the readings that place programs inside
and outside this universe, and the selection rule. The count was
corrected from four to two at the owner's direction of 2026-10-12: a
universe member is a Go analysis target, and the three components share
one package and one pattern, so they are documented individually in the `.`
row and counted once.

| Universe member | `package main` directory | Owning module | Documentation, observed | Selected |
|---|---|---|---|---|
| `.` — the core controller, webhook and cert controller | `.` | root | *Core controller:* `docs/api/controller-options.md`, line 8, "The external-secrets binary includes three components: `core controller`, `certcontroller` and `webhook`.", and line 12, "The core controller is invoked without a subcommand and can be configured with the following flags:"; `docs/api/components.md`, line 10, "External Secrets comes with three components: `Core Controller`, `Webhook` and `Cert Controller`."; the chart's `deployment.yaml`, `kind: Deployment` (line 4), named by `external-secrets.fullname` (line 6), whose `args:` (line 72) pass flags and no subcommand; the root command, `cmd/controller/root.go`, line 133. *Webhook,* run as the subcommand `webhook`: `docs/api/controller-options.md`, line 72, "## Webhook Flags"; `docs/api/components.md`, line 10; the chart's `webhook-deployment.yaml`, `kind: Deployment` (line 3), named `-webhook` (line 5), `args:` at line 71 with `- webhook` at line 72; `cmd/controller/webhook.go`, line 60. *Cert controller,* run as the subcommand `certcontroller`: `docs/api/controller-options.md`, line 55, "## Cert Controller Flags"; `docs/api/components.md`, line 22, "Cert-controller is responsible for (1) generating TLS credentials which will be used by the webhook component and (2) injecting the certificate as `caBundle` into `Kind=CustomResourceDefinition` for conversion webhooks and `Kind=ValidatingWebhookConfiguration` for validating admission webhook."; the chart's `cert-controller-deployment.yaml`, `kind: Deployment` (line 3), named `-cert-controller` (line 5), `args:` at line 71 with `- certcontroller` at line 72; `cmd/controller/certcontroller.go`, line 47 | yes |
| `./cmd/esoctl` | `cmd/esoctl` | root | its README, line 9, quoted above; `docs/guides/using-esoctl-tool.md`, line 1, "# Using the esoctl tool", line 3, "The tool can be found under `cmd/esoctl`.", and line 10, quoted above; its own release, `.github/workflows/release_esoctl.yml`, line 1, `name: Create Release for esoctl`, running GoReleaser with `args: release --clean` (line 115) in `workdir: cmd/esoctl` (line 116) | yes |

The three components are one `package main`, the root: `main.go`, line 27,
runs `controller.Execute()`; the core controller is the root command, and
the webhook and cert controller are its subcommands, added at
`cmd/controller/webhook.go`, line 243, and
`cmd/controller/certcontroller.go`, line 202. A target is a pattern naming
packages, so all three resolve to the same pattern, `.`, and the same
matched packages; the `.` row documents the components as the repository
documents them, and the universe counts the package once. Both `package
main` directories of the repository are universe members, so no `main` is
outside the universe.
The separately built `bitwarden-sdk-server` the chart may deploy is outside
this repository, as recorded above, and holds no `package main` here.

**Selection rule — Ruled by the owner, 2026-10-13: every universe member is
selected.** No subset is drawn, so no rule distinguishes chosen from
omitted members. For the record: a rule following the ESO release line
alone — the image the release
promotes, `.github/workflows/release.yml`, line 140, `run: make
docker.promote`, built from the root by `Makefile`, line 154 — would select
`.`, the three components, and omit `./cmd/esoctl`, whose release is a
separate workflow. It was not proposed, and the ruling of 2026-10-13
rejects it rather than leaving it open: D registers documented application
targets per component, and `esoctl` is one the repository documents and
releases in its own right. *The reading was the author's; the owner rules
it, 2026-10-13.*

### Targets — patterns and working directories **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| operator — the core controller, webhook and cert controller | repository root | `.` | `github.com/external-secrets/external-secrets` |
| `esoctl` | repository root | `./cmd/esoctl` | `github.com/external-secrets/external-secrets` |

Each pattern names one package of the root module, and with no `go.work`
the module owning the matched package is the root; that is an inference
about the Go command's rules, **not measured**. The sixty-one in-repo
replacements do not enter either expected set: under R4 the set is the
modules owning a matched package, and a replaced library owns none. Class D
designates no primary; B's primary designation of `.` is no longer
operative, while the facts it rested on stand as recorded below.

**Historical, no longer operative — the class-B inventory and primary
designation drafted with batch 4.** Under class B, the draft recorded a
provisional inventory of the two root-module `package main` directories,
each from the repository root: `.`, the operator, proposed as primary, and
`./cmd/esoctl`, with every expected set
`github.com/external-secrets/external-secrets`. It followed B's enumeration
of every buildable `main` package, conditional on class B, with
buildability to be established at collection; its primary designation read
the README's line 15, "External Secrets Operator", and `esoctl`'s README,
line 3, "external-secrets-operator related activities and helpers", as
designating the operator. The ruling of 2026-10-12 makes both inoperative.
They are kept for the record and select nothing.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy, for each target. Shape facts bearing on it,
observed: no `vendor/modules.txt`; no `go.work` in the repository; and the
repository's release build sets `-tags all_providers`, where the ruled policy
sets no tags. What is observed is the forty-two provider **registration files**
in `pkg/register` whose build constraints exclude them when no tag is set. They
are files, not forty-two modules and not a measured amount of package surface;
this draft does not predict what their exclusion does to the measured graph.
The repository's own `Dockerfile.standalone` also builds without tags. Values,
from the owner's measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `readonly`, derived. The
expected sets above are not expected to depend on the tags, since both patterns
name root-module packages; that too is an inference, **not measured**.

### Ownership configuration — authorship **Ruled by the owner** (2026-10-13); need not established

Class D analyses "with ownership configuration active"
(`spec/depmag_spec.md:3479`). What would be active here rests on the static
evidence, and the need is not established before collection.

**Ruled by the owner, 2026-10-13.** The sixty-one modules in the recorded
`apis`, `runtime`, provider and generator groups are External Secrets
Operator code, on `docs/contributing/release.md`, lines 7–15, quoted above,
and the fixed module inventory. When collection shows one of them reached,
it is classified `first-party` through an explicit, recorded assertion;
this includes a provider reached despite the build-tag expectation below. A
matching path prefix is not used as a corpus-wide ownership rule, and the
decision does not extend to `e2e` or the two `hack/` modules. It decides
authorship, not reach: which modules each target reaches, and any
ownerless paths, remain to be measured per target. At collection, the
assertions actually applied, their configuration bytes and their digest are
recorded, and configured results stay identifiable as such. The approved
expected module sets do not change: under R4 no assertion alters them.

*The defaults, with no configuration.* The root is the target-owning module
of both targets, `first-party` by §4.3's first row
(`spec/depmag_spec.md:763`). The root `go.mod` replaces sixty-one modules
with directories inside the tree (lines 6–66), so any of them a target
reaches is `local` by default, the row for a `replace` to a directory inside
the analysis root, whose basis is "may be own code, may be a vendored fork"
(`spec/depmag_spec.md:766`). That default attaches to a reachable
dependency, not to every replaced module. Nothing is `local` by workspace
membership: there is no `go.work`.

*What the static evidence shows reached — not measured.* `main.go`, line 23,
imports `pkg/register` for its side effects. Of that package's forty-four
files, the two without a build constraint import `apis`
(`pkg/register/kubernetes.go`, line 21, and `generators.go`, line 20), the
`kubernetes` provider (`kubernetes.go`, line 22) and all seventeen generator
modules (`generators.go`, lines 21–37). `cmd/controller` imports `apis` and
`runtime` packages, and `cmd/esoctl` imports `apis` and `runtime/template`.
Under the ruled policy, build tags none, the forty-two tag-constrained
registration files are excluded, so the forty-one other providers are not
reached through `pkg/register`; whether any is reached by another path is
not read here. Under the repository's own `-tags all_providers`
(`Makefile`, line 154), all forty-two would be.

*Anticipated assertions, under the decision.* `first-party` for `apis` and
`runtime`, which both targets import, and for the `kubernetes` provider and
the seventeen generators, which `.` imports through the untagged
registration files — if measurement confirms them reached. The evidence the
decision rests on, that they are the project's own code and not a vendored
fork: `docs/contributing/release.md`, lines 9–13, lists `/apis`,
`/runtime`, `/providers/v1/*`, `/generators/v1/*` and `/` as the project's
modules, and line 15 says "**All modules share the same version tag.**";
and every module path is under the root's. The forty-one tag-constrained
providers are covered by the same decision: none is shown reached under the
ruled policy, and any the measured context reaches is asserted
`first-party` on the same ground. No assertion for `e2e` or the two
`hack/` modules, which the decision excludes: the root requires neither,
and nothing read reaches them. Under R4, no assertion changes either
target's expected module set.

*Unresolved before collection.* Which replaced modules each target reaches,
decided by the package graph at collection under the measured context, with
build tags none by policy.
The question §4.3 reserves to a person, "Everything else is `local` until a
human says otherwise." (`spec/depmag_spec.md:770–771`), is answered for
these sixty-one modules by the decision above. No configuration file is
written and no digest is recorded; the need is not established.

## rook/rook

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `rook/rook` | owner's |
| SHA | `b50d3d86efa83e7d2ddecac3c2b400fa1f11aa58` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | A — one clear primary executable | **Ruled by the owner** (2026-10-11) |
| Target | `./cmd/rook` from the repository root | pattern **Ruled by the owner** (2026-10-13); expected set **Approved by the owner** (2026-10-13) |
| Composition row | controller / operator; alternative cloud / infrastructure agents | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | two: the root, and `pkg/apis/go.mod` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

**Stated purpose, observed.** rook at b50d3d86, `README.md`, line 16: "Rook
is an open source **cloud-native storage orchestrator** for Kubernetes,
providing the platform, framework, and support for Ceph storage to natively
integrate with Kubernetes." Line 21: "The Rook operator does this by
building on Kubernetes resources to deploy, configure, provision, scale,
upgrade, and monitor Ceph." These words support the owner's row, a
Kubernetes operator.

**Why it and not another — Approved by the owner (2026-10-13).**
Rook is a Kubernetes
storage operator shipped as one binary from a two-member workspace whose
second member is its API types, so it gives the controller row an A case in
which a workspace is present but not a component structure.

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

### Module inventory — **Ruled by the owner** (2026-10-13)

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/rook/rook` | in scope | the product's module: the `Makefile`, line 92, builds `cmd/rook` from it and the image ships that one binary, recorded below. That it owns the target is a consequence |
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
(`spec/depmag_spec.md:3479`), and assigns the class by "owner judgement on
recorded evidence" (`:3506`); "a root `go.work` is evidence for D rather
than a decision" (`:3507–3508`), and that is how the workspace file is
weighed here. The ruling does not rest on D's target being the same as A's:
an A-or-D case with one shared target was then live for argo-cd, since
ruled D on 2026-10-13, and target identity decides no class.

**C is unavailable:** `cmd/rook`, the ruled target, qualifies, so §14.3's
condition for C fails; the product is the operator binary.

The precedence flag of 2026-10-11 on these comparisons is resolved by the
owner's ruling on the three class A comparisons; see
[Conventions](#conventions).

### Target — pattern and working directory **Ruled by the owner** (2026-10-13); expected set **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `rook` | repository root | `./cmd/rook` | `github.com/rook/rook` |

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy. Shape facts bearing on it, observed: no
`vendor/modules.txt`; a `go.work` at the repository root with the `use` list
`.` and `./pkg/apis`. Values, from the owner's measurement of 2026-10-13 under
[Effective context](#effective-context--policy-and-measured-values):
`GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited
`GOFLAGS`, no `-modfile` or `-overlay`; build tags none and `tests=exclude` by
policy; workspace: the root `go.work` in effect, measured, members
`github.com/rook/rook` and `github.com/rook/rook/pkg/apis`; module mode
`readonly`, derived. The root is a `use` member of
the in-repository `go.work`, so under that workspace or none the pattern is
expected to resolve to the root module; that is an inference about the Go
command's rules, **not measured**. The measurement finds the root `go.work` in
effect, not an outside one, so fzf's caveat about an outside `go.work` does not
arise here; whether the pattern resolves is the preflight's.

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
| SHA | `7be2bb61a18df309321d351305e4b3066f0a3445` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | D — monorepo / workspace | **Ruled by the owner** (2026-10-13) |
| Targets | `./cmd/loki`, `./cmd/logcli`, `./cmd/loki-canary`, `./cmd/lokitool`, each from the repository root | patterns **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13) |
| Composition row | observability; alternative multi-binary or monorepo | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | five, one of them a placeholder; root `go.mod` at the repository root | observed |
| Vendors | yes: `vendor/modules.txt` present | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

**Stated purpose, observed.** loki at 7be2bb61, `README.md`, line 10: "Loki
is a horizontally-scalable, highly-available, multi-tenant log aggregation
system inspired by [Prometheus](https://prometheus.io/)." Line 24: "-
[Loki](https://github.com/grafana/loki) is the main service, responsible for
storing logs and processing queries." These words support the owner's
observability row.

**Why it and not another — Approved by the owner (2026-10-13).**
Loki ships a
log-aggregation service with its command-line tools, and carries in the
same tree a separately versioned Kubernetes operator and log-shipping
plugins, so it gives the observability row a case with several documented
components and two release lines.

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
- **`go.work`:** absent at the repository root; five tracked below
  `vendor/`, which do not put the root in workspace mode. *Wording amended
  after registration, 2026-10-14, completing the first amendment:* this
  line read "absent", the same claim the effective-context section below
  corrected; trigger: the preflight's checkout scan, as recorded there.
- **Vendoring: yes.** `vendor/modules.txt` is present; line 954 reads
  `# github.com/grafana/loki/pkg/push v0.0.0-20250630054201-94c0ba7b0952 => ./pkg/push`.
- **Two release lines.** `.release-please-manifest.json`, line 3,
  `"operator": "0.12.0"`, versions the operator separately, and the
  operator has its own release workflows, among them
  `.github/workflows/operator-release-please.yml`.
- **Directories declaring `package main`: twenty-seven.** Twenty-three in
  the root module, four in `operator`; they are accounted for in the
  universe below.
- **Symbolic links:** seventeen. No `go.work` is in effect — none at the
  root, and the five below `vendor/` are not in effect — so §14.3's
  workspace-escape rule has no `use` list to apply to. *Wording amended
  after registration, 2026-10-14, completing the first amendment:* the
  premise read "There is no `go.work`"; trigger as above.

### Class: D, and why not A or B — **Ruled by the owner**

**Ruled by the owner, 2026-10-13: class D.** D is plausible on the
repository's documented components: the Loki service and tools, an operator
on its own release line, and plugins delivered into other programs. A and B
may remain plausible; §14.3's preference selects D over them, "Among
plausible classes, prefer D, then B, then A" (`spec/depmag_spec.md:3481`),
and the two comparisons below are ruled on that basis. The draft had
proposed class D with A, B and D plausible.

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

**D over A — Ruled by the owner, 2026-10-13.** The release archive's four
commands are evidence for a multi-binary presentation; their number alone
does not establish that A lacks a clear primary, so A may remain plausible,
and D is selected over it by §14.3's preference on the documented
components above. *Corrected with the ruling:* the draft had written that,
with seventeen `main` packages qualifying at step 2 on its proposed
readings and the rulings L1 and L3, and four in the release archive,
"either way there is not one clear primary executable"; that overstated
what the counts establish. The seventeen and the four stand as recorded
below.

**D over B — Ruled by the owner, 2026-10-13.** B is plausible: Loki is
multi-binary, and B's rule would enumerate every buildable `main` package of
the in-scope modules,
twenty-three in the root module alone. D is ruled over B on §14.3's
preference, A and B possibly remaining plausible. The evidence the ruling
weighed, as the draft recorded it: the repository documents and releases
distinct components — the Loki service and its tools, an operator on its
own release line, and plugins delivered into other programs — which the
draft had read as fitting analysis of documented targets per component,
under a stated selection rule, better than treatment as one set of
binaries; that better-fit reading was the draft's, and the ruling rests on
the preference. That the operator is a separate module informs this
judgement but does not decide it, and no other repository's reasons are
applied as a test. The owner's recorded alternative row for loki,
multi-binary or monorepo, is the owner's and is not used here as evidence.

**C is unavailable:** the seventeen universe members qualify at step 2,
`cmd/loki` among them, ruled 2026-10-13, so §14.3's condition for C fails;
the products are services and commands.

### Class D: documented application-target universe, subset and rule — **Ruled by the owner** (2026-10-13)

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

**Universe — Ruled by the owner, 2026-10-13: seventeen application
targets**, none in a step-1 category, each presented by the repository as
an application, a tool or a
component in its own right under the clarified step 2. Twelve are presented by
documentation pages or READMEs (`loki`, `logcli`, `loki-canary`, `lokitool`,
`migrate`, `migrate-versions`, `deprecated-config-checker`, `dataobj-locality`,
the Docker logging driver, the Fluent Bit plugin, `loki-operator` and
`size-calculator`); three, `logline-util`, `dataobj-inspect` and
`querycomparator`, by their own source's description of the command, the
latter two's qualification **Ruled by the owner, 2026-10-13**; one,
`querytee`, by its source-defined role, its changelog, its `Makefile` build,
its Dockerfile and its image-publication evidence, with no documentation page
or README presenting it, its qualification **Ruled by the owner,
2026-10-13**; and one, `passthrough-gateway`, by the operator's
documentation of the LokiStack Gateway's passthrough mode together with the
manifest that deploys this executable as that gateway, its qualification
**Ruled by the owner (L3)**: 12 + 3 + 1 + 1 = 17. L3 and the ruling of
2026-10-13 on the re-check readings settled those directories'
qualification; the ruling of 2026-10-13 on the universe settles the
universe as a whole, with the readings that place programs inside and
outside it, and the selection rule below. §14.3 D
speaks of "documented application targets" (`spec/depmag_spec.md:3479`),
and the third rulings' historical formulation counted a `main` "only if the
repository's own documentation presents it as something to run"
(`docs/decisions/PENDING-DECISIONS.md:#`).
Whether `querytee`'s evidence presents a documented application target under
class D was the owner's judgement; the flag is resolved by the ruling of
2026-10-13, which rules the reading as proposed.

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
| `querytee` — its qualification **Ruled by the owner** (2026-10-13) | `cmd/querytee` | root | no documentation page or README presents it; its role is defined in its source, step-2 judgements below. The `Makefile` names it an executable, line 276, `loki-querytee: cmd/querytee/querytee ## build loki-querytee executable`, built at line 279; `cmd/querytee/Dockerfile`, line 15, `ENTRYPOINT [ "/usr/bin/querytee" ]`; its `main.go` builds a query proxy, line 70, `querytee.NewProxy(…)`, with no package comment stating a role. The release-PR workflows build an image artifact from that Dockerfile, `.github/workflows/minor-release-pr.yml` and `.github/workflows/patch-release-pr.yml`, line 974 of each, `file: "release/cmd/querytee/Dockerfile"`, and their `create-release-pr` job (line 27) lists `"querytee"` among the jobs it needs, line 39. `.github/workflows/build-loki-binary.yml` is a pull-request compile test (line 3, `name: Test Build Loki Binaries`) | no — omitted by name |
| `dataobj-inspect` — its qualification **Ruled by the owner** (2026-10-13) | `cmd/dataobj-inspect` | root | its source describes the command: `main.go`, line 16, `app := kingpin.New("dataobj-inspect", "A command-line tool to inspect data objects.")` | no — omitted by name |
| `querycomparator` — its qualification **Ruled by the owner** (2026-10-13) | `tools/querycomparator` | root | its source describes the command: `main.go`, line 10, `app := kingpin.New("querycomparator", "A command-line tool to compare query results between two hosts.")` | no — omitted by name |
| `passthrough-gateway` — its qualification **Ruled by the owner (L3)** | `operator/cmd/passthrough-gateway` | `operator` | `operator/docs/user-guides/tenancy-modes.md`, line 20, the LokiStack Gateway; line 26, its passthrough row; lines 145–147, passthrough mode's features; deployed as that gateway by `operator/internal/manifests/gateway.go`, line 325, `Command: []string{"/bin/passthrough-gateway"},`; evidence below | no — omitted by name |

**Selection rule — Ruled by the owner, 2026-10-13:** the targets are the
commands the Loki release archive packages — the repository's own,
`Makefile`, `dist`, lines 347–350 — which selects `loki`,
`logcli`, `loki-canary` and `lokitool` and omits the other thirteen by name:
`migrate`, `migrate-versions`, `logline-util`, `querytee`, `dataobj-inspect`,
`querycomparator`, `deprecated-config-checker`, `dataobj-locality`, the Docker
logging driver, the Fluent Bit plugin, `loki-operator`, `size-calculator` and
`passthrough-gateway`. That `dist` is the release archive is the
repository's own: the release workflow runs it,
`.github/workflows/minor-release-pr.yml`, line 139,
`make dist packages`. The rule is the repository's own line between what the
release archive carries and what it does not; it does not follow the operator's
separate release line, which a different rule could. *The reading was the
author's; the owner rules it, 2026-10-13.* L1, L2 and L3 and the ruling of
2026-10-13 on the re-check readings settled eleven individual readings; the
universe as a whole and the selection rule are ruled, 2026-10-13; the class
and the module scope are ruled; the target patterns are ruled and the
expected sets approved, 2026-10-13.

**Step-2 judgements, re-checked 2026-10-10; Ruled by the owner, 2026-10-13,
as proposed.** `querytee` qualifies. What the pinned tree shows:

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
deployed in its own right at step 2. This draft proposed the second, since
nothing records its role as subordinate to another target, and flagged the
reading for the owner; the owner rules it as proposed, 2026-10-13, the
contrary evidence retained. `dataobj-inspect` and
`querycomparator` qualify on their source's own description
of each as "A command-line tool", with subcommands registered beneath it:
`cmd/dataobj-inspect/main.go`, lines 17–20, `addDumpCommand(app)` through
`addPrintStreamsCommand(app)`, and `tools/querycomparator/main.go`, lines
11–13, `addCompareCommand(app)` through `addExecuteCommand(app)`. That is
comparable to the in-source presentation of `logline-util`, which L1 ruled
qualifies, though neither carries an explicit `Usage:` line as `logline-util`'s
comment does; the flag is resolved by the ruling of 2026-10-13. The plugins,
the operator's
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

L3 settled this directory's qualification only; its place in the universe,
and its omission by the selection rule, are ruled with the universe and
the rule, 2026-10-13.

**The other ten `package main` directories.** The four step-1 exclusions
are ruled with the universe, 2026-10-13, as the readings placing them
outside it; the six step-2 readings are ruled, L2 on 2026-10-10 and the
other five on 2026-10-13, each as proposed, with the contrary evidence
recorded beside it retained.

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
  - `cmd/logql-analyzer` — **Ruled by the owner, 2026-10-13: does not
    qualify.** Its image is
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
    in its own right; the flag is resolved by the ruling.
  - `tools/bloom/filter-test` and `tools/bloom/inspector` — **Ruled by the
    owner, 2026-10-13: do not qualify.** Their only presentation is the
    usage line each prints on
    bad input, `main.go`, line 31, `Usage: go run main.go -query '<logql>'
    -refs <file> [-v] BLOCK_DIRECTORY`, and line 14, `Usage: go run main.go
    BLOCK_DIRECTORY`, which this draft reads as developer instructions in the
    manner of L2 rather than as a documented command in the manner of L1's
    package comment. A close call, ruled as proposed.
  - `tools/dataobj-sort` and `operator/cmd/loki-broker` — **Ruled by the
    owner, 2026-10-13: do not qualify.** Neither source describes the
    command, and nothing else in the tree presents them beyond, for
    `loki-broker`, the `operator/Makefile` build target `cli`, line 139,
    `## Build loki-broker CLI binary`, which the ruling retains as the
    contrary evidence.

17 + 4 + 6 = 27, all accounted for: seventeen in the universe, four excluded
at step 1 and six outside the universe at step 2 — the ten outside it, and
the seventeen in it, as the ruling of 2026-10-13 records.

### Module inventory — **Ruled by the owner** (2026-10-13)

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/grafana/loki/v3` | in scope | the module of the Loki release archive analysed here: `Makefile`, `dist`, lines 347–350, packages binaries built from it, recorded above. That it owns the four selected targets is a consequence |
| `pkg/push/go.mod` | `github.com/grafana/loki/pkg/push` | omitted | a library the root requires and replaces in-repo; it holds no `package main` |
| `operator/go.mod` | `github.com/grafana/loki/operator` | omitted | the operator's own release line, separate from the Loki release archive analysed here: `.release-please-manifest.json`, line 3, versions it separately, with its own release workflows and images, recorded above. It holds four `package main` directories: three universe members, `loki-operator`, `size-calculator` and `passthrough-gateway` (L3), and `loki-broker`, ruled not to qualify at step 2, 2026-10-13. That the ruled selection rule omits the three members by name is a consequence recorded with the rule, not the ground for this omission |
| `operator/api/loki/go.mod` | `github.com/grafana/loki/operator/api/loki` | omitted | holds no `package main`; the operator's API types |
| `operator/.bingo/go.mod` | `_` | omitted | a placeholder for tool pinning, by its own line 1, holding no Go package |

Five modules; no groups. The statuses, the universe, the selection rule
and the four target patterns are ruled, and the expected sets approved as
expectations for the preflight, 2026-10-13.

### Targets — patterns and working directories **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `loki` | repository root | `./cmd/loki` | `github.com/grafana/loki/v3` |
| `logcli` | repository root | `./cmd/logcli` | `github.com/grafana/loki/v3` |
| `loki-canary` | repository root | `./cmd/loki-canary` | `github.com/grafana/loki/v3` |
| `lokitool` | repository root | `./cmd/lokitool` | `github.com/grafana/loki/v3` |

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy, for each target. Shape facts bearing on it,
observed: `vendor/modules.txt` is present; no `go.work` at the repository
root, and five tracked below `vendor/`, which do not put the root in
workspace mode. *Wording amended after registration, 2026-10-14:* this
sentence read "no `go.work` in the repository", though the recorded
command behind it, `test -f go.work` under [Provenance of the observed
facts](#provenance-of-the-observed-facts), tests the root only; the preflight's
checkout scan, which lists tracked `go.work` files at any depth, found the
five below `vendor/`, relayed from the collection record: "they do not put
its root in workspace mode" (`docs/implementation/CORPUS-COLLECTION.md:#`).
Vendoring is a shape fact, not a module-mode value. The omitted `operator`
module's `toolchain go1.27.2` line owns no target here. Values, from the
owner's measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values): `GOOS=linux`,
`GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited `GOFLAGS`, no
`-modfile` or `-overlay`; build tags none and `tests=exclude` by policy;
workspace: none in effect, measured; module mode `vendor`, derived from
`vendor/modules.txt`. That the expected sets above do not depend on those
values is an inference, **not measured**.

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
| SHA | `802823357fbaeb12d80d5407bcc04a914bdaa0fb` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | B — multiple binaries | **Ruled by the owner** (N1) |
| Targets | a provisional class-B candidate inventory of five root-module `package main` directories, listed below | provisional (N3); the static inventory **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13); spellings adopted as initial expectations (2026-10-13); the final buildable set pending the preflight |
| Primary | `.` | **Ruled by the owner** (2026-10-13) |
| Composition row | cloud / infrastructure agents; alternative CLI tools | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | four: the root, `api`, `jobspec2` and `tools` | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

**Stated purpose, observed.** nomad at 80282335, `README.md`, line 12:
"Nomad is a simple and flexible workload orchestrator to deploy and manage
containers ([docker](https://developer.hashicorp.com/nomad/docs/deploy/task-driver/docker), …)
… across on-prem and clouds at scale." On the agent the row names, the
repository's own words are in its command help:
`command/agent/command.go`, line 1460, `return "Runs a Nomad agent"`, and
lines 1467–1468: "Starts the Nomad agent and runs until an interrupt is
received. The agent may be a client and/or server." These words support the
owner's row.

**Why it and not another — Approved by the owner (2026-10-13).**
Nomad runs as an agent
on every node of a cluster from the same binary that serves as its CLI, and
documents a launcher for plugin developers beside it, built from the
launcher's own README rather than by the release, so it gives the
infrastructure-agent row a class-B case whose primary binary also fits its
recorded CLI alternative. It replaces the A-based sentence drafted with
batch 4.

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
| `go.mod` | `github.com/hashicorp/nomad` | in scope — **Ruled by the owner** (2026-10-13) | the product's module: the release builds `nomad` from its root package, `GNUmakefile`, lines 90 and 100, recorded below; it holds the five candidate `main` directories below |
| `api/go.mod` | `github.com/hashicorp/nomad/api` | omitted — **Ruled by the owner** (2026-10-13) | the API client library the root requires and replaces in-repo; it holds no `package main` |
| `jobspec2/go.mod` | `github.com/hashicorp/nomad/jobspec2` | omitted — **Ruled by the owner** (2026-10-13) | a library the root requires and replaces in-repo; it holds no `package main` |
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

**Plausible classes:** A and B, with B ruled; D is not plausible, **Ruled by
the owner, 2026-10-12**, below. The batch 4 draft had proposed that D was
not plausible, then read it as weakly plausible on the shape of four
modules; the ruling settles the point. C is unavailable: the root `main`,
`nomad`, and the launcher qualify (N1), so §14.3's condition for C fails;
the product is a binary, not a library for import.

**B over A — Ruled by the owner (N1); restated by the owner, 2026-10-13.**
A is plausible on the documented Nomad binary; B is plausible with the
documented launcher beside it; and §14.3 prefers B: "Among plausible
classes, prefer D, then B, then A" (`spec/depmag_spec.md:3481`). N1's
class B and B-over-A conclusion stand.

**Struck by the owner (2026-10-13)** — N1's original reason, preserved in
place: with the launcher a documented runnable command beside `nomad`,
"there is not one clear primary executable". It conflicts with the `.`
primary ruled below and is withdrawn; the restatement above replaces it.

**Struck by the owner (N1):** the batch 4 draft proposed class A over B,
reading the launcher as internal tooling on its README's line 1. That
comparison is withdrawn.

**B over D — Ruled by the owner, 2026-10-12: D is not plausible.** The evidence
recorded with the proposal, which the ruling weighed: on nomad's own evidence,
its two documented commands are both in the root module. The release ships only
`nomad`: the release build, `GNUmakefile`, lines 90 and 100, builds the root
package, and nothing in the `GNUmakefile`, the `Dockerfile` or `.release/`
builds the launcher, which only its README's own `go build`, line 17, builds.
The other modules are the API client and job-specification libraries the root
requires and replaces in-repo, and the tooling module above. There is no
`go.work`. That reads as one product with a documented developer command beside
it, rather than separately documented components. *The reading was the
author's; the owner rules it, 2026-10-12.* *Flag of 2026-10-11, resolved
2026-10-12.* The owner rules that D is not plausible. N1's launcher remains a
documented runnable command, and the four-module shape is evidence; the
repository presents the launcher as a plugin-developer command beside Nomad,
`api` and `jobspec2` supply libraries, and N2 omits `tools`. Neither the
launcher's absence from the release nor module count decides D. N1's class B
and B over A stand; the other scope and target proposals remained open at
that ruling, the scopes, the `.` primary and the static inventory since
ruled, 2026-10-13.

**Other `main` readings,** not part of the owner's class ruling:
`plugins/device/cmd/example/cmd` is excluded at step 1 as an example,
**Ruled by the owner, 2026-10-13** — `main.go`, line 18, "factory returns a
new instance of our example device plugin".

**`drivers/docker/cmd`: qualifies at step 2, Ruled by the owner,
2026-10-13.** Its description is a source comment, `main.go`, lines 4–8,
"This package provides a mechanism to build the Docker driver plugin as an
external binary. The binary has two entry points; the docker driver and the
docker plugin's logging child binary.", with a `go build -o` instruction.
The owner reads that as presenting a buildable external Docker-driver
plugin binary with two entry points — the driver and its logging child —
and a build command. The counterevidence stands recorded: it serves two
plugins, the docker task driver (`plugins.ServeCtx(factory)`, line 49, with
`docker.NewDockerDriver`) and the docker logging child (`plugin.Serve`,
line 35), and Nomad also registers the driver built in —
`helper/pluginutils/catalog/register.go`, line 22,
`RegisterDeferredConfig(docker.PluginID, docker.PluginConfig, docker.PluginLoader)`,
and the same at `register_cgo.go`, line 24, for builds with cgo. Agent
invocation alone decides nothing: "Invocation by another process, alone,
does not establish a subordinate role" (`spec/depmag_spec.md:3495–3496`).
The judgement rests on the external binary's documented responsibilities;
it is consistent with the shim ruling of 2026-10-11 without applying that
ruling as a test. *Superseded — the re-grounded reading of 2026-10-10,
historical:* this draft had proposed that the repository presents the
directory only as an alternative, external packaging of a driver the agent
already builds in, and that on that documented role it does not count
separately; the ruling supersedes that reading, and the evidence it cited
is the counterevidence above.

**`demo/digitalocean/app`: excluded at step 1 as a benchmark, Ruled by the
owner, 2026-10-13.** Its `bench.go` supplies positive role evidence: line
59 prints `benchmarking %d allocations`, line 77 reports
`time to first running: %s`, and line 96 names the embedded job, `job
"bench" {`. **Struck by the owner (2026-10-13)** — the draft's earlier
ground, preserved in place: that the directory "is not presented by
anything in the tree", a judgement on thin documentation flagged for the
owner; the ruling resolves that flag on the positive evidence above. These
readings do not affect the target inventory, which class B enumerates
regardless of qualification, both directories included if buildable: "B
every buildable `main` package over the in-scope modules whether or not it
qualified" (`spec/depmag_spec.md:3501–3502`).

### Targets — a provisional class-B candidate inventory (N3); the static inventory **Ruled by the owner** (2026-10-13); spellings adopted as initial expectations (2026-10-13)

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
root's. They are a **provisional** candidate inventory, ruled by the owner
on 2026-10-13 as the recorded static `package main` inventory only.
Registration runs no Go command; buildability is decided at collection by
`go list`. **Initial pattern expectations — Ruled by the owner,
2026-10-13:** the five root-relative spellings below are the registration's
initial pattern expectations, their spellings fixed and their buildability
left to the preflight, which scans every in-scope module for buildable
mains independently of the registered patterns. The final buildable target
set remains pending that preflight; N3 approves none of the five as
targets. The expected `first_party_modules` sets are approved, 2026-10-13,
as expectations for the preflight, which establishes no buildability. The
root's in-scope status and the `.` primary are ruled, 2026-10-13.

| Directory | File declaring `package main` | Pattern, initial expectation (2026-10-13) | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `.` — **primary, Ruled by the owner** (2026-10-13) | `main.go` | `.` | `github.com/hashicorp/nomad` |
| `demo/digitalocean/app` | `bench.go` | `./demo/digitalocean/app` | `github.com/hashicorp/nomad` |
| `drivers/docker/cmd` | `main.go` | `./drivers/docker/cmd` | `github.com/hashicorp/nomad` |
| `plugins/device/cmd/example/cmd` | `main.go` | `./plugins/device/cmd/example/cmd` | `github.com/hashicorp/nomad` |
| `plugins/shared/cmd/launcher` | `main.go` | `./plugins/shared/cmd/launcher` | `github.com/hashicorp/nomad` |

Every pattern is given from the repository root, as the working directory.
**Primary designation — Ruled by the owner, 2026-10-13: `.` is primary.**
B designates a primary "only where documentation does"
(`spec/depmag_spec.md:3477`). The evidence is
indirect but sufficient: `README.md`, line 27, presents Nomad as running
"as a single binary and is entirely self contained"; the release builds the
root package as `nomad`, `GNUmakefile`, line 90,
`pkg/%/nomad: ## Build Nomad for GOOS_GOARCH, e.g. pkg/linux_amd64/nomad`;
the agent command help quoted above is in package `agent`,
`command/agent/command.go`, compiled into that binary; and the documented
plugin launcher remains another command. The ruling rules the primary only,
not nomad's final buildable target set. *The draft's reading before the
ruling* had designated `.` on the same build evidence and on the README
describing Nomad without naming any other command, on documentation that
does not name the root package as primary in so many words.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy, for each target. Shape facts bearing on it,
observed: no `vendor/modules.txt`; no `go.work` in the repository; the
repository's own builds set `ui`, and in CI `codegen_generated`, where the
ruled policy sets no tags. Values, from the owner's measurement of 2026-10-13
under [Effective context](#effective-context--policy-and-measured-values):
`GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited
`GOFLAGS`, no `-modfile` or `-overlay`; build tags none and `tests=exclude` by
policy; workspace: none in effect, measured; module mode `readonly`, derived.
That the expected sets above do not depend on those values is an inference,
**not measured**; what the tags change in the reached packages is not predicted
here.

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
| SHA | `14cdf1b0a89afc5501b132e9265a90564fef91ee` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | D — monorepo / workspace | **Ruled by the owner** (2026-10-13) |
| Targets | `.` from each of `cmd/controller`, `cmd/webhook` and `cmd/cainjector` | patterns **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13); re-derived 2026-10-10 from five to three |
| Composition row | controller / operator | owner's |
| Origin pool | landscape (only pool) | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | eight; root `go.mod` at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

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

**Why it and not another — Approved by the owner (2026-10-13).**
cert-manager ships
three Kubernetes components, each built from its own module and shipped in
its own container, beside `acmesolver` and `startupapicheck`, which were
ruled non-qualifying at step 2, so it gives the controller row a class-D
case whose selected components are separate build units. *Superseded — the
draft's wording, no longer operative:* cert-manager ships three Kubernetes
components in their own right, and two binaries this draft does not count,
each built from its own module and shipped as its own container, so it
gives the controller row a case whose components are separate build units.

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

### Class: D, and why not A or B — **Ruled by the owner**

**Ruled by the owner, 2026-10-13: class D.** D is plausible on the
separately built, packaged and documented controller, webhook and CA
injector, and is preferred over B: "Among plausible classes, prefer D, then
B, then A" (`spec/depmag_spec.md:3481`). `make/containers.mk`, line 19,
names five container binaries,
`BINS = controller acmesolver cainjector webhook startupapicheck`; the
ruling does not describe all five as components. The webhook calls itself a
component, `cmd/webhook/app/webhook.go`, lines 85–86, "The webhook component
provides API validation, mutation and conversion functionality for
cert-manager."; the CA injector calls itself an add-on,
`cmd/cainjector/app/cainjector.go`, lines 72–73, "cert-manager CA injector
is a Kubernetes addon to automate the injection of CA data into webhooks and
APIServices from cert-manager certificates." The `acmesolver` ruling of
2026-10-11 stands; the `startupapicheck` and `acmeprobe` readings, pending
at the class ruling and distinct from it, are since ruled, 2026-10-13,
below. The draft had proposed class D with B and D
plausible. *The draft's reading, not ruled:* A is not plausible, with three
components documented and shipped in their own right.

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
  subordinate role" (`spec/depmag_spec.md:3495–3496`). What distinguishes it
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

**D over B — Ruled by the owner, 2026-10-13.** B is plausible: there are
several binaries. D is preferred on cert-manager's own evidence: the
repository builds, packages and documents its components separately —
separate build directories, separate containers and separate chart sections
— around a shared library module that each requires and replaces in-repo.
Analysing the documented components under a selection rule fits that
structure better than enumerating every buildable `main` package of the
in-scope modules, which would bring in the solver and the startup check,
and, with the root and `test/e2e` modules in scope, their six tool and test
directories. That each component is its own module informs the judgement
but does not decide it, and no other repository's reasons are applied as a
test.

**C is unavailable:** the controller, webhook and CA injector `main`s
qualify at step 2, ruled 2026-10-13 with the universe, so §14.3's condition
for C fails; the product is the components.

### Class D: documented application-target universe, subset and rule — **Ruled by the owner** (2026-10-13)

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
  not its role; the reading does not rest on that. This reading is now
  **Ruled by the owner, 2026-10-13**: `startupapicheck` does not qualify
  at step 2; its documented job is to check cert-manager readiness and wait
  for webhook endpoints as a Helm post-install hook,
  `cmd/startupapicheck/main.go`, line 45, and the chart README, line 2024,
  both quoted above, subordinate to the installed components.

So the universe, rule, scope and targets below are re-derived from five to
three. The solver's reading is ruled, above, and the startup check's with
it. A contrary ruling that `startupapicheck` qualified could have added a
target, since the rule, since ruled, selects universe members shipped as
containers; the ruling left the then-proposed three-member universe and
selected targets as drafted, both since ruled.

**Universe — Ruled by the owner, 2026-10-13: three documented application
targets** — `controller`, `webhook` and `cainjector`, each presented as a
component in its own right, above, none in a step-1 category; re-derived
from five when `acmesolver` and `startupapicheck` were ruled not to
qualify. The ruling settles the readings that place programs inside and
outside this universe, and the selection rule.

**Selection rule — Ruled by the owner, 2026-10-13:** the universe members
the release ships as containers, `make/containers.mk`, line 19. It selects
all three and omits no member of the universe. *The reading was the
author's; the owner rules it, 2026-10-13.*

**The other eight `package main` directories — readings Ruled by the
owner, 2026-10-13, as placing them outside the universe, `cmd/acmesolver`'s
ruled 2026-10-11 and `cmd/startupapicheck`'s and `acmeprobe`'s with the
re-check readings of 2026-10-13 —** outside the universe at step 1 on
positive evidence of role, or at step 2:

- *Not presented in their own right, step 2:* `cmd/acmesolver`, **Ruled
  by the owner, 2026-10-11**, and `cmd/startupapicheck`, **Ruled by the
  owner, 2026-10-13**, as above. Both still ship as containers; shipping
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
  **Ruled by the owner, 2026-10-13**, excluded at step 1 as a test helper:
  it runs against an ACME CA and does not implement the CA. As a step-1
  exclusion it is outside the universe, not a member omitted by the
  selection rule.
- *Outside at step 2, no category established:*
  `test/e2e/bin/cloudflare-clean`, which nothing in the tree references and
  no documentation presents.

3 + 8 = 11, all accounted for.

### Module inventory — **Ruled by the owner** (2026-10-13)

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `cmd/controller/go.mod` | `github.com/cert-manager/cert-manager/controller-binary` | in scope | the controller component's own binary module, built and shipped as its own container by the release, `make/00_mod.mk`, lines 62–68, and `make/containers.mk`, line 19, recorded above. That it owns a selected target is a consequence |
| `cmd/webhook/go.mod` | `github.com/cert-manager/cert-manager/webhook-binary` | in scope | the webhook component's own binary module, built and shipped by the same recipes. That it owns a selected target is a consequence |
| `cmd/cainjector/go.mod` | `github.com/cert-manager/cert-manager/cainjector-binary` | in scope | the CA injector component's own binary module, built and shipped by the same recipes. That it owns a selected target is a consequence |
| `cmd/acmesolver/go.mod` | `github.com/cert-manager/cert-manager/acmesolver-binary` | omitted | the binary module of the ACME solver, whose documented role is a step the controller performs, not a component — its one `main` does not qualify at step 2, ruled 2026-10-11; it holds no universe member |
| `cmd/startupapicheck/go.mod` | `github.com/cert-manager/cert-manager/startupapicheck-binary` | omitted | the binary module of the startup check, whose documented role is a readiness check subordinate to the installed components — its one `main` does not qualify at step 2, ruled 2026-10-13; it holds no universe member |
| `go.mod` | `github.com/cert-manager/cert-manager` | omitted | the shared library module each component requires and replaces in-repo; its five `main` directories are internal tooling, an example and a test helper, outside the universe on the roles recorded above |
| `test/e2e/go.mod` | `github.com/cert-manager/cert-manager/e2e-tests` | omitted | end-to-end test module; its one `main` directory, `test/e2e/bin/cloudflare-clean`, is outside the universe |
| `test/integration/go.mod` | `github.com/cert-manager/cert-manager/integration-tests` | omitted | integration test module |

Eight modules, listed one by one: 3 in scope, 5 omitted; the statuses are
ruled, 2026-10-13. The omission of the root and the proposed `first-party`
assertion for it, below, concern different decisions.

### Targets — patterns and working directories **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13)

There is no `go.work`, and each component is its own module nested under the
root, so a pattern given from the repository root would name a directory
in another module. Each target is therefore `.` run from its module's
directory, as the repository's own build does (`make/server.mk`, line 25).
That pattern behaviour is an inference about the Go command's module rule,
**not measured**. The three `target` strings all read `.`; the working
directory distinguishes them. **Ruled by the owner, 2026-10-13:** three
separate `.` patterns, run respectively from `cmd/controller`,
`cmd/webhook` and `cmd/cainjector`. The patterns share a target string but
have different registered expected `first_party_modules` sets, and a
result's identity also includes "`effective_context`, `matched_packages`"
and "the configuration's `digest`" (`spec/depmag_spec.md:2517–2518`), so
the repeated string requires no new identity rule. Pattern resolution and
the actual matched sets remain subject to the preflight.

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `controller` | `cmd/controller` | `.` | `github.com/cert-manager/cert-manager/controller-binary` |
| `webhook` | `cmd/webhook` | `.` | `github.com/cert-manager/cert-manager/webhook-binary` |
| `cainjector` | `cmd/cainjector` | `.` | `github.com/cert-manager/cert-manager/cainjector-binary` |

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy, for each target. Shape facts bearing on
it, observed: no `vendor/modules.txt`; no `go.work` in the repository.
Values, from the owner's measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values):
`GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited
`GOFLAGS`, no `-modfile` or `-overlay`; build tags none and `tests=exclude` by
policy; workspace: none in effect, measured in each of the three target
directories; module mode `readonly`, derived.

### Ownership configuration — ANTICIPATED, not established

*Proposed:* each component module replaces the root,
`github.com/cert-manager/cert-manager`, with `../../` (line 9 of each), so
the root module, if reached, would be `local` by §4.3's `replace` row. With
no workspace in effect, measured, each target's analysis root is "the main
module's root" (`spec/depmag_spec.md:169–170`), its component directory,
so that `replace` points outside the analysis root — §4.3's row reading
"same, plus path-leakage risk" (`spec/depmag_spec.md:767`) — and the class
is `local` either way. A configuration written at the repository root
would lie outside that analysis root, so under §14.4 the observation is
"admitted only once those bytes are committed alongside the analysed
repository, or archived with the observation and verified against the
recorded digest" (`spec/depmag_spec.md:3599–3601`); that is a
collection-time consequence, anticipated here, not a decision. This draft
anticipates a `first-party` assertion for it, for each target. **The need
is not established.** Under R4 it would not change any target's expected
module set: the root owns no matched package of any target.

## jaegertracing/jaeger

### Ruling 4's items

| Item | Value | Kind |
|---|---|---|
| Name | `jaegertracing/jaeger` | owner's |
| SHA | `200047e6ccc68535b283714237f5621df67b9b97` (fixed for this registration) | observed locally; **Ruled by the owner** (2026-10-12) |
| §14.3 class | D — monorepo / workspace | **Ruled by the owner** (2026-10-12) |
| Targets | `./cmd/jaeger` and `./cmd/remote-storage`, each from the repository root, under the selection rule below | patterns **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13) |
| Composition row | observability | owner's |
| Origin pool | landscape; appears in both pools, landscape is the owner's choice | owner's |
| Stated purpose | quoted below | observed |
| `go.mod` | three; root `go.mod` at the repository root | observed |
| Vendors | no: no `vendor/modules.txt` | observed |
| Why it and not another | below | **Approved by the owner** (2026-10-13) |

**Stated purpose, observed.** jaeger at 200047e6, `README.md`, line 17:
"# Jaeger - a Distributed Tracing System"; line 26: "# Run Jaeger
all-in-one (includes UI, collector, query, and in-memory storage)". These
words support the owner's observability row.

**Why it and not another — Approved by the owner (2026-10-13).**
Jaeger documents its
tracing system as a main binary combining collector, query and ingester
beside a remote-storage component, with Elasticsearch and anonymising
utilities built from the same module and shipped through one release line,
so it gives the observability row a class-D case whose components share one
module. It replaces the B-based sentence drafted with batch 4, which read
the
repository as "a class-B case" of a main binary beside a remote-storage
server and Elasticsearch tools; that sentence is historical and no longer
operative.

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

### Module inventory — **Ruled by the owner** (2026-10-13)

| `go.mod` location | Module path | Status, **Ruled by the owner** (2026-10-13) | Reason |
|---|---|---|---|
| `go.mod` | `github.com/jaegertracing/jaeger` | in scope | the module from which the release builds every binary: `CONTRIBUTING.md`, line 100, "cmd/ - All binaries go here", and the release archive, `scripts/build/package-deploy.sh`, line 45, recorded below. That it owns both selected targets and every member of the universe below is a consequence |
| `internal/tools/go.mod` | `github.com/jaegertracing/jaeger/internal/tools` | omitted | owns no documented application target: it holds no `package main`, and its one Go file, `tools.go`, is a tool-dependency file constrained `//go:build tools` at line 4 |
| `monitoring/jaeger-mixin/generate/go.mod` | `github.com/jaegertracing/jaeger/monitoring/jaeger-mixin/generate` | omitted | owns no documented application target: its one `package main` is a dashboard generator, internal tooling at step 1 — its package comment, `main.go`, lines 4–5, "Package main generates monitoring/jaeger-mixin/dashboard-for-grafana.json using the grafana-foundation-sdk Go builder API", and the `Makefile` runs it at lines 180 and 283, `cd ./monitoring/jaeger-mixin/generate && go run .` |

Three modules; no groups. The root `go.mod` carries no `=>` line and
requires neither omitted module, so neither omission removes a module from
any target's graph. Each status is ruled by the owner, 2026-10-13; the
ruling of 2026-10-12 had approved no module scope.

### Class: D, and why not B or A — **Ruled by the owner**

**Ruled by the owner, 2026-10-12: class D, over B and A.** D is plausible.
`CONTRIBUTING.md`, line 107, calls `remote-storage` a component:
"remote-storage/         - Component to enable sharing single-node storage
implementations via Remote Storage API v2". Its README documents an API,
line 3, "It implements the Jaeger Remote Storage gRPC API, enabling Jaeger
components to use these storage backends remotely."; configuration, line 5,
"## Configuration", with the flag at line 9, "Configure remote-storage
using a YAML configuration file with the `--config-file` flag:"; and an
admin endpoint, lines 20–22, `# Admin server: health check on /, metrics,
/debug/pprof (default :17270)`, `admin:` and `endpoint: :17270`. It has its
own image, `scripts/build/build-upload-docker-images.sh`, line 91,
`build_image jaeger-remote-storage cmd/remote-storage true true`. The
combined main binary, the utility labels, one module and one release line
were weighed against that evidence. Under §14.3's preference, "Among
plausible classes, prefer D, then B, then A" (`spec/depmag_spec.md:3481`),
class D is ruled over B and A. The ruling approves no module scope,
universe, selection rule, target, expected module set or ownership
assertion; each of those followed below as a proposal, and all but the
ownership anticipation are since ruled or approved, 2026-10-13. It reached
this file relayed in a session brief.

**Documented commands outside step 1's categories.** These readings inform
the universe below; qualification "does not select targets"
(`spec/depmag_spec.md:3500`), and the selection rule does.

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
overrides, **Ruled by the owner, 2026-10-13**, as proposed;
`examples/hotrod`, an
example — its README, line 3, "This is a demo application"; the release
archive packs it as `example-hotrod` (`package-deploy.sh`, line 46);
`cmd/jaeger/internal/integration/jaeger-e2e`, a test helper, built by
`scripts/makefiles/IntegrationTests.mk`, line 40; and
`internal/storage/v1/cassandra/savetracetest`, a test helper, **Ruled by
the owner, 2026-10-13**, as proposed — its body writes one span to
Cassandra and reads the trace back,
`main.go`, line 61, `spanStore.WriteSpan(span)`, and line 66,
`spanReader.GetTrace(ctx, span.TraceID)`, logging each step; line 26 notes
"this is going morph into a load testing framework for cassandra". Under
class D these readings bear on the universe, not on target selection: a
`main` the repository's own evidence establishes as a benchmark, an example
or a test helper is not a documented application target, so the four stay
outside the universe below, and the selection rule is never applied to them.
`tracegen`'s and `savetracetest`'s readings were *Proposed* and are ruled
as proposed, 2026-10-13; neither directory joins the universe, and the
selection rule is not applied to them. `CONTRIBUTING.md`, line 103, also
lists `tracegen/` as a "Utility to generate a steady flow of simple
traces", the same label it gives the Elasticsearch tools, and its image is
built at `scripts/build/build-upload-docker-images.sh`, line 99; the
benchmark reading rests on the README's "useful for performance tuning",
and the label stands recorded beside it; that `tracegen` is outside the
universe on its documented benchmark role, and not on carrying the same
label, stands as part of the universe ruling of 2026-10-13.

**The comparisons recorded before the ruling — historical, no longer
operative.** The batch 4 draft proposed class B. Its B over A read several
documented and shipped commands as leaving no one clear primary executable.
Its B over D read every documented command as built from one module and
shipped in one release line, which runs two scripts:
`.github/workflows/ci-release.yml` runs `scripts/build/package-deploy.sh` at
line 107, packing `jaeger`, `example-hotrod` and the three Elasticsearch
tools into archives, and `scripts/build/build-upload-docker-images.sh` at
line 151, which builds the images, `remote-storage` and `anonymizer` among
them (lines 91 and 100), so those two ship only as images; it read the two
other modules as a tool-dependency module and a dashboard generator, not
components, with no `go.work`. Those were conditional proposals on the
evidence then recorded, not false claims: the ruling of 2026-10-12 weighed
that evidence against `remote-storage`'s documented component status and
found D plausible. They are kept for the record and decide nothing. *Flag of
2026-10-11, resolved 2026-10-12:* the section had read D as weakly plausible
while its reason called the other modules not components, leaving D's
plausibility unestablished; the owner's ruling establishes it, and class D is
ruled.

**C is unavailable:** `cmd/jaeger` and `cmd/remote-storage` qualify at step
2, ruled 2026-10-13 with the universe, so §14.3's condition for C fails; the
product is the binaries.

### Class D: documented application-target universe, subset and rule — **Ruled by the owner** (2026-10-13)

**Sources read.** `CONTRIBUTING.md` (lines 98–115, the repository layout);
`README.md` (lines 17 and 26); `cmd/jaeger/README.md`;
`cmd/remote-storage/README.md`; `cmd/es-index-cleaner/README.md`;
`cmd/tracegen/README.md`; `examples/hotrod/README.md`;
`cmd/anonymizer/main.go`; `scripts/build/package-deploy.sh` (lines 45–46
and 57–59); `scripts/build/build-upload-docker-images.sh` (lines 91–100);
`scripts/makefiles/Docker.mk` (lines 53–75);
`scripts/makefiles/IntegrationTests.mk` (line 40);
`.github/workflows/ci-release.yml` (lines 107 and 151);
`internal/storage/v1/cassandra/savetracetest/main.go`;
`monitoring/jaeger-mixin/generate/main.go`; `internal/tools/tools.go`.
`cmd/anonymizer`, `cmd/es-rollover` and `cmd/esmapping-generator` carry no
README.

**Universe — Ruled by the owner, 2026-10-13: six documented application
targets**, the `main` directories the repository presents as its binary, a
component or a utility to run, none in a step-1 category.
`CONTRIBUTING.md`, line 100, introduces them,
"cmd/                      - All binaries go here". The ruling settles the
readings that place programs inside and outside this universe, and the
selection rule.

| Universe member | `package main` directory | Owning module | Documentation, observed | Selected |
|---|---|---|---|---|
| `jaeger` | `cmd/jaeger` | root | `CONTRIBUTING.md`, line 101, "jaeger/                 - The main Jaeger binary (v2) that combines collector, query, and ingester"; its README, line 3, "Jaeger V2 based on OpenTelemetry collector."; the README's quick start, line 26; packed in the release archive, `scripts/build/package-deploy.sh`, line 45 | yes |
| `remote-storage` | `cmd/remote-storage` | root | `CONTRIBUTING.md`, line 107, "remote-storage/         - Component to enable sharing single-node storage implementations via Remote Storage API v2"; its README, lines 3, 5, 9 and 20–22, quoted above; its image, `scripts/build/build-upload-docker-images.sh`, line 91 | yes |
| `es-index-cleaner` | `cmd/es-index-cleaner` | root | `CONTRIBUTING.md`, line 104, "es-index-cleaner/       - Utility to purge old indices from Elasticsearch"; its README, line 3; the tools archive, `package-deploy.sh`, line 57; its image, `build-upload-docker-images.sh`, line 94 | no — omitted by the rule |
| `es-rollover` | `cmd/es-rollover` | root | `CONTRIBUTING.md`, line 105, "es-rollover/            - Utility to manage Elastic Search indices"; the tools archive, line 58; its image, line 95 | no — omitted by the rule |
| `esmapping-generator` | `cmd/esmapping-generator` | root | `CONTRIBUTING.md`, line 106, "esmapping-generator/    - Utility to generate Elasticsearch mapping"; the tools archive, line 59; built for the Elasticsearch tool images by `scripts/makefiles/Docker.mk`, line 70 | no — omitted by the rule |
| `anonymizer` | `cmd/anonymizer` | root | `CONTRIBUTING.md`, line 102, "anonymizer/             - Utility to anonymize traces from Jaeger query and save to file"; `main.go`, line 30, `Short: "Jaeger anonymizer hashes fields of a trace for easy sharing",`; its image, `build-upload-docker-images.sh`, line 100, and `Docker.mk`, line 59 | no — omitted by the rule |

Outside the universe, by the step-1 readings above: `cmd/tracegen`, a
benchmark tool, ruled with the re-check readings, 2026-10-13;
`examples/hotrod`, an example, which `CONTRIBUTING.md`, line 110, lists as
a "Demo application demonstrating tracing instrumentation";
`cmd/jaeger/internal/integration/jaeger-e2e`, a test helper; and
`internal/storage/v1/cassandra/savetracetest`, a test helper, ruled with
the re-check readings, 2026-10-13. The `hotrod` and `jaeger-e2e` readings
are ruled with the universe, 2026-10-13. Step-1 exclusions are outside the
universe, not members omitted by the selection rule. The eleventh
`package main`, `monitoring/jaeger-mixin/generate`, is the dashboard
generator of an omitted module, above. 6 + 4 + 1 = 11, all accounted for:
six in the universe and five outside it.

**Selection rule — Ruled by the owner, 2026-10-13:** the targets are the
universe members `CONTRIBUTING.md` presents as the main binary or a
component, not as a utility. Lines 101–107 draw that line in the
repository's own words:
`jaeger/` is "The main Jaeger binary", `remote-storage/` is a "Component",
and `anonymizer/`, `es-index-cleaner/`, `es-rollover/` and
`esmapping-generator/` are each a "Utility to …". The rule selects
`cmd/jaeger` and `cmd/remote-storage` and omits the four utilities by that
label; two selected and four omitted account for all six. The release's
packaging is consistent with the rule but is not its ground: `jaeger` goes
into the main archive (`package-deploy.sh`, line 45), the three
Elasticsearch utilities into a separate tools archive (lines 57–59), and
`anonymizer` only into an image (`build-upload-docker-images.sh`, line 100);
`remote-storage` also ships only as an image (line 91), so a rule following
the release archive would omit the very component the ruling rests on, and
is not proposed. *The reading was the author's; the owner rules it,
2026-10-13.*

### Targets — patterns and working directories **Ruled by the owner** (2026-10-13); expected sets **Approved by the owner** (2026-10-13)

| Target | Working directory | Pattern | Expected module set (`first_party_modules`), **Approved by the owner** (2026-10-13) as an expectation for preflight |
|---|---|---|---|
| `jaeger` | repository root | `./cmd/jaeger` | `github.com/jaegertracing/jaeger` |
| `remote-storage` | repository root | `./cmd/remote-storage` | `github.com/jaegertracing/jaeger` |

Each pattern names one package of the root module. With no `go.work` and no
in-repo `replace`, the only module owning either matched package is the
root; that is an inference about the Go command's rules, **not measured**.
Class D designates no primary: B's primary designation of `./cmd/jaeger` is
no longer operative, while the fact it rested on, that `CONTRIBUTING.md`,
line 101, calls `cmd/jaeger` "The main Jaeger binary", stands as recorded.

**Historical, no longer operative — the class-B inventory and primary
designation drafted with batch 4.** Under class B, the draft recorded a
provisional inventory of the ten root-module `package main` directories,
each from the repository root: `./cmd/jaeger`, proposed as primary;
`./cmd/remote-storage`; `./cmd/es-index-cleaner`; `./cmd/es-rollover`;
`./cmd/esmapping-generator`; `./cmd/anonymizer`; `./cmd/tracegen`;
`./examples/hotrod`; `./cmd/jaeger/internal/integration/jaeger-e2e`; and
`./internal/storage/v1/cassandra/savetracetest`, with every expected set
`github.com/jaegertracing/jaeger`. That inventory followed B's enumeration
of every buildable `main` package, conditional on class B; it was never a
count of buildable targets. The ruling of 2026-10-12 makes it inoperative.
It is kept for the record and selects nothing.

### Effective context — measured 2026-10-13

Policy: R3's ruled default policy, for each of the two targets. Shape facts
bearing on it, observed: no `vendor/modules.txt`; no `go.work` in the
repository. Values, from the owner's measurement of 2026-10-13 under [Effective
context](#effective-context--policy-and-measured-values):
`GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`, toolchain go1.27.1, no inherited
`GOFLAGS`, no `-modfile` or `-overlay`; build tags none and `tests=exclude` by
policy; workspace: none in effect, measured; module mode `readonly`, derived.

### Ownership configuration — ANTICIPATED, not established

*Proposed:* none anticipated, and the active configuration would be empty.
Class D analyses "with ownership configuration active"
(`spec/depmag_spec.md:3479`); here there is no `go.work`, no in-repo
`replace`, and the root `go.mod` requires neither omitted module, so no
module reached from either target would be `local` by §4.3's defaults, and
the one in-repo module reached, the root, is the target-owning module,
`first-party` by §4.3's first row (`spec/depmag_spec.md:763`). No assertion
is proposed. Unresolved before collection: nothing this document can
identify; the package graph at collection confirms that no reached module
falls under a `local` default. Not established either way before
collection.

## Proposals, as resolved at registration

Every item below was the draft's, not the owner's. At registration every
item is ruled, approved or superseded, except the anticipated ownership
assertions in items 6, 9, 12, 14, 15, 16, 17 and 18, which collection's
per-target ownership checks establish, and the final buildable target sets
in items 5 and 16, which the §14.4 preflight establishes. Items the owner
approved or held are in the [approval ledger](#approval-ledger) and are not
repeated here. Numbered entries keep their identities after a ruling, so
that earlier references to an item's number stay meaningful: a resolved
entry is marked as resolved where it stands. The approval ledger records
the rulings themselves.

**Batches 1 and 2**

1. etcd: the comparison of D over A, and of D over B, recorded in its class
   section — ruled by the owner, 2026-10-12. Nothing in this item remains
   proposed.
2. containerd's comparative reason B over A — ruled by the owner,
   2026-10-13, the old reason struck. restic's A over B, containerd's B
   over D, etcd's D over A and D over B, testify's B not plausible and
   caddy's C unavailable are ruled. Nothing in this item remains proposed.
3. The expected module set (`first_party_modules`) of every target in
   batches 1 and 2, flannel's `./cmd/install_conf` included — approved by
   the owner, 2026-10-13, as expectations for the preflight. Nothing in
   this item remains proposed.
4. The module statuses of fzf, restic, viper and testify, including the
   omission of viper's `remote` and testify's `_codegen`; and containerd's
   root module being in scope — ruled by the owner, 2026-10-13. Nothing in
   this item remains proposed.
5. containerd's class-B target set: the fifteen directories are ruled a
   static `package main` inventory and their spellings adopted as initial
   expectations, 2026-10-13; the final buildable set is resolved by the
   preflight under the measured context.

**Batch 3**

6. argo-cd, under class D, ruled 2026-10-13 with D over A and D over B:
   the anticipated `first-party` assertion for `gitops-engine`. Approved,
   2026-10-13, as an expectation for the preflight: the expected set
   `github.com/argoproj/argo-cd/v3`. Ruled, no
   longer proposed: the universe of two, the selection rule and the
   omission of the GitOps Agent by name, and the target `./cmd` from the
   repository root, 2026-10-13, the agent's membership
   under item 24. The reading
   that the separately documented components sharing `./cmd` count once is
   resolved under the owner's direction of 2026-10-12.
7. gitea: its class A and A over B are ruled; its root's scope, its target
   `.` from the repository root and its three step-1 readings are ruled,
   and its expected set `gitea.dev` approved as an expectation for the
   preflight, 2026-10-13. Nothing in this item remains proposed.
8. helm, under class A, ruled 2026-10-13 with B not plausible. Its root's
   scope, the test-fixture module's omission, its fixture `main` reading
   and its target `./cmd/helm` from the repository root are ruled, and its
   expected set `helm.sh/helm/v4` approved as an expectation for the
   preflight, 2026-10-13. Nothing in this item remains proposed.
9. gatekeeper, under class D, ruled 2026-10-13, its root's scope, its
   universe of two Go analysis targets — `.`, the manager run as the audit
   and controller-manager components, and `./cmd/gator` — its rule
   selecting every member and the two target patterns from the repository
   root ruled the same day, and the expected set
   `github.com/open-policy-agent/gatekeeper/v3` approved as an expectation
   for the preflight: the ownership
   configuration active with no assertion anticipated. Its B over A and B
   over D, its six-directory class-B inventory and its manager primary
   designation are historical, no longer operative.
10. external-secrets, under class D, ruled 2026-10-12, its module inventory
    in six groups, its universe of two Go analysis targets — `.`, carrying
    the core controller, webhook and cert controller, and `./cmd/esoctl` —
    its rule selecting every member and the two target patterns, `.` and
    `./cmd/esoctl` from the repository root, ruled 2026-10-13, and the
    expected set `github.com/external-secrets/external-secrets` approved as
    an expectation for the preflight. The anticipated `first-party`
    assertions for `apis`, `runtime`, the `kubernetes` provider and the
    seventeen generators are covered by the owner's ownership decision of
    2026-10-13, which settles authorship for all sixty-one modules of those
    groups, reach to be measured. Nothing in this item remains proposed. Its
    B over A and B over D and its two-target class-B inventory are
    historical, no longer operative.
11. The five batch 3 sentences on why each repository and not another for
    its row, gatekeeper's being the replacement drafted under class D, its
    earlier sentence historical — approved by the owner, 2026-10-13,
    argo-cd's, gitea's and external-secrets' as drafted and helm's and
    gatekeeper's with the owner's replacement wording. Nothing in this item
    remains proposed.
12. The anticipation of no ownership assertion for gitea and helm, and for
    gatekeeper under class D's active configuration.
13. Batch 3's step-1 category readings — every one ruled, nothing in this
    item remaining proposed. gitea's three and helm's one, 2026-10-13, on
    the grounds recorded in their sections; argo-cd's nine excluded
    directories,
    gatekeeper's four and external-secrets' reading of `esoctl` as outside
    step 1's categories, with the universe ruling of 2026-10-13;
    gatekeeper's root module being in scope, 2026-10-13; and argo-cd's
    GitOps Agent reading under item 24.

**Batch 4**

14. rook: the anticipated `first-party` assertion for `pkg/apis`. Its
    class A, A over B and A over D are ruled, and its module statuses and
    its target `./cmd/rook` from the repository root, 2026-10-13; its
    expected set `github.com/rook/rook` is approved as an expectation for
    the preflight, 2026-10-13.
15. loki, under class D, ruled 2026-10-13 with D over A and D over B: the
    anticipated `first-party` assertion for `pkg/push`. Approved,
    2026-10-13, as an expectation for the preflight: the expected set
    `github.com/grafana/loki/v3`. Ruled, no longer
    proposed, 2026-10-13: the four target patterns from the repository
    root; the universe of seventeen as a whole, with every
    reading placing a directory inside or outside it — `querytee`,
    `dataobj-inspect` and `querycomparator` qualifying, `logline-util` (L1)
    and `passthrough-gateway` (L3), the four step-1 exclusions and the six
    step-2 readings (L2 and the five of 2026-10-13); the selection rule (the
    release archive's four) and the thirteen omitted by name; and the module
    statuses.
16. nomad, beyond what N1, N2, the ruling of 2026-10-12 on B over D and
    the rulings of 2026-10-13 settle: the final buildable target set from
    the provisional five (N3), ruled a static inventory with its spellings
    adopted as initial expectations on 2026-10-13, which the preflight
    decides; and the anticipated assertions for `api` and `jobspec2`.
    Ruled or
    approved, no longer proposed, 2026-10-13: the replacement "why it and
    not another" sentence; the readings of
    `plugins/device/cmd/example/cmd` and `demo/digitalocean/app`, its
    `drivers/docker/cmd` reading under item 21, the primary `.`, and the
    expected set `github.com/hashicorp/nomad` of each entry, approved as an
    expectation for the preflight.
17. cert-manager, under class D, ruled 2026-10-13 with D over B: the
    anticipated assertion for the root module. Approved, 2026-10-13, as
    expectations for the preflight: the three targets' expected sets, the
    `controller-binary`, `webhook-binary` and `cainjector-binary` modules
    respectively. Ruled, no longer proposed: the three `.` patterns from
    `cmd/controller`, `cmd/webhook` and `cmd/cainjector`, 2026-10-13;
    the class; the `acmesolver` reading, 2026-10-11; the `startupapicheck`
    and `acmeprobe` readings, 2026-10-13; the module statuses, 2026-10-13;
    and, 2026-10-13, the universe of three re-derived from five, the
    selection rule selecting all three, and the readings of the other five
    `main` directories — `hack/extractcrd`, `hack/prune-junit-xml`,
    `internal/generated/openapi/cmd/models-schema`,
    `make/config/samplewebhook/sample` and `test/e2e/bin/cloudflare-clean` —
    as outside the universe.
18. jaeger, under class D, ruled 2026-10-12, its module statuses ruled
    2026-10-13: the anticipation of no ownership assertion. Approved,
    2026-10-13, as an expectation for the preflight: the two targets'
    expected set `github.com/jaegertracing/jaeger`. Ruled, no longer
    proposed,
    2026-10-13: the two target patterns from the repository root; the
    universe of six, the readings placing its `main`
    directories inside or outside it (`tracegen`'s and `savetracetest`'s
    under item 23), and the selection rule choosing `./cmd/jaeger` and
    `./cmd/remote-storage`. Its B over A and B over D,
    its ten-directory class-B inventory and its primary designation are
    historical, no longer operative.
19. The batch 4 sentences on why each repository and not another for its
    row, for rook, loki, cert-manager and jaeger; nomad's is under item 16
    — approved by the owner, 2026-10-13, rook's, loki's and jaeger's as
    drafted and cert-manager's with the owner's replacement wording.
    Nothing in this item remains proposed.

**Re-check under the clarified step 2, 2026-10-10**

20. containerd: the shim, `containerd-stress` and `ctr` are ruled by the
    owner, 2026-10-11 — the shim and `ctr` qualify at step 2, and
    `containerd-stress` is excluded at step 1; nothing of this item remains
    a proposal.
21. nomad: `drivers/docker/cmd` not counting, as an alternative packaging
    of a built-in driver — resolved against the proposal by the owner's
    ruling of 2026-10-13: it qualifies at step 2. Nothing in this item
    remains proposed.
22. loki: `querytee` qualifying on its source-defined role, changelog,
    `Makefile` build, Dockerfile and image-publication evidence, with no
    documentation page or README presenting it;
    `dataobj-inspect` and `querycomparator` qualifying on their source
    descriptions; `logql-analyzer` not qualifying;
    the two bloom tools, `dataobj-sort` and `loki-broker` not qualifying —
    all eight ruled as proposed by the owner, 2026-10-13. Nothing in this
    item remains proposed.
23. jaeger: `tracegen` as a benchmark and `savetracetest` as a test helper
    — ruled as proposed by the owner, 2026-10-13. Nothing in this item
    remains proposed.
24. argo-cd: the GitOps Agent still qualifying under the clarified step 2
    — ruled by the owner, 2026-10-13: it qualifies, and is a universe
    member the release-based selection rule, since ruled, omits by name,
    still selecting `./cmd`. Nothing in this item remains proposed.

cert-manager's re-check readings of `startupapicheck` and `acmeprobe` were
under item 17 and are ruled, 2026-10-13; its `acmesolver` reading is ruled,
2026-10-11.

**From the ruling of 2026-10-12 on flannel's class**

25. flannel, under class B, ruled 2026-10-12: the replacement "why it and
    not another" sentence — approved by the owner, 2026-10-13. The expected
    module set of its second target, `./cmd/install_conf`, which item 3
    also covered, is approved as an expectation for the preflight,
    2026-10-13. Nothing in this item remains proposed.

## Open for the owner, not proposals

- **containerd's B-over-A comparison — resolved 2026-10-13.** The readings
  it rested on were ruled on 2026-10-11 — `ctr` and the shim qualify,
  `containerd-stress` is excluded at step 1 — resolving the recorded
  exposure that `containerd` might be the only qualifying one of its four
  shipped commands; containerd's B over D was ruled on 2026-10-12. The
  comparison itself is ruled on 2026-10-13, its old reason struck:
  qualification "does not by itself decide the class"
  (`spec/depmag_spec.md:3499–3500`), and class B's rule registers "every
  buildable `main` package over the in-scope modules whether or not it
  qualified" (`:3501–3502`). The approved class B is not re-derived or
  narrowed. Kept here for the record.
- **The effective-context values — measured 2026-10-13, resolved.** The
  values are recorded under Effective context; etcd's patterns are adopted
  on the measured workspace, and containerd's inventory is read against
  the measured `GOOS`. Still noted: gitea's image build and
  external-secrets' release build both use build tags the ruled policy
  does not set; gitea's `toolchain go1.27.2` line is not an admission
  failure (C1), and whether to move the CI entry and corpus pin to
  go1.27.2 is a separate owner decision, not made.
- **How §14.4's sample clause is satisfied.** Resolved by the owner in
  Accepted ADR-0005 and §§14.2–14.6; see
  [§14.4's sample clause — resolved](#144s-sample-clause--resolved).
  Nothing in this registration note admits a corpus observation.
- **A possible mismatch in the approved context-independence wording,
  reported (C5).** The approvals for caddy, goreleaser, nats-server and
  flannel give each pattern as context-independent "because the repository
  carries no `go.work` and the pattern names a package in the single module
  that owns it". A `go.work` outside the repository, for example one named
  by `GOWORK`, could in principle be in effect, and the absence of a
  `go.work` in the repository does not by itself settle resolution under
  that setting; that is the caveat fzf's section keeps. The measurement of
  2026-10-13 finds no workspace in effect for any of the four, so the
  wording holds under this context. Whether it is meant to hold
  unconditionally is the owner's; it is reported here, not smoothed over,
  and the approvals are recorded as given.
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
