# Corpus collection provenance (§14.4)

**Status: collection setup in progress, 2026-10-14. The target preflight has
not started.** This file records how the twenty registered repositories are
prepared for collection: the checkouts, the module-cache priming, the
execution context, and, when they run, the §14.4 target preflight and the
independent class-B scan. It does not amend
`docs/implementation/CORPUS-REGISTRATION.md`, and it does not rewrite that
registration's priming column, which records what was true at registration.

Pattern resolution is a preflight check, not corpus measurement. Nothing in
this file is a corpus observation, and nothing recorded here admits one.

## Collection checkouts — done, 2026-10-14

One checkout per repository, separate from the owner's registration clones
(`CORPUS` below) and outside them, under a directory (`CHECKOUTS`) in this
candidate's temporary tree below the user's home directory. That location is
chosen so that Colima's default home mount exposes it to the collection
container; that the container sees it is expected, not yet checked. These
checkouts are temporary and are not the ones the preflight uses: the
owner-run collection recreates the twenty, or verifies existing ones, in an
owner-controlled location with the same commands, and records the result
again. Each was made from its registration clone with Git alone; no Go
command ran in `CORPUS`, and nothing was fetched over the network. Per
repository, with the SHA from the registration's summary table:

```sh
git clone --no-local --no-checkout CORPUS/<name> CHECKOUTS/<name>
git -C CHECKOUTS/<name> checkout --detach <SHA>
```

and verified with:

```sh
git -C CHECKOUTS/<name> rev-parse HEAD
git -C CHECKOUTS/<name> rev-parse --verify --quiet '<SHA>^{commit}'
git -C CHECKOUTS/<name> status --porcelain --ignored
git -C CHECKOUTS/<name> fsck --no-dangling --no-progress
git -C CHECKOUTS/<name> ls-files |
    awk -F/ '{p=""; for (i=1;i<=NF;i++) {p=(i==1?$i:p"/"$i); print p}}' |
    sort -u | sort -f | uniq -di
git -C CHECKOUTS/<name> ls-files | grep -E '(^|/)(vendor/modules\.txt|go\.work)$'
```

with Git 2.50.1 on macOS 26.5. The checkouts are shallow, as their sources
are. Their identity does not rest on the source clones: the commit SHA names
the commit and its tree, and `git fsck` exited 0 in every checkout, verifying
the stored objects against their hashes. `status --porcelain --ignored`
printed nothing, so no file in a checkout is untracked or ignored. The
case-folding check covers every tracked path and every directory prefix of
one; it matters because the checkouts sit on a case-insensitive file system
that the container reads through the mount, where two paths differing only in
case would leave one of them wrong on disk. The last command lists the
tracked `vendor/modules.txt` and `go.work` files at any depth; the table
gives those at the repository root.

| Repository | `HEAD` equals the registered SHA | `status --porcelain --ignored` | `fsck` | Case-folded duplicates | Root `vendor/modules.txt` | Root `go.work` |
|---|---|---|---|---|---|---|
| caddy | `d588d5c8f0a48a44851a218bbfc3d6edc0e4be17`, yes | empty | 0 | 0 | absent | absent |
| etcd | `f061acd0902d489041448cdd19d71a345d27b9f5`, yes | empty | 0 | 0 | absent | present |
| gitea | `251e697b0a0f02118b9f167fa41095a626050786`, yes | empty | 0 | 0 | absent | absent |
| nats-server | `64dda80fdd87b41b2afcdc5faf5d846db6c189b0`, yes | empty | 0 | 0 | absent | absent |
| fzf | `33a3456921a17c53f42f8610783b6d379d652d3e`, yes | empty | 0 | 0 | absent | absent |
| restic | `5127c4abf921857fde4ae51f566c86028c8c2911`, yes | empty | 0 | 0 | absent | absent |
| goreleaser | `ccaac66e8d36f5ce989ea129314af17bc26e650e`, yes | empty | 0 | 0 | absent | absent |
| helm | `dc56a44fee5ac036807348bc48653bc93d714953`, yes | empty | 0 | 0 | absent | absent |
| cert-manager | `14cdf1b0a89afc5501b132e9265a90564fef91ee`, yes | empty | 0 | 0 | absent | absent |
| gatekeeper | `1c9f9b6ed1b3d1bc6a9b22a044f520cc43c8f454`, yes | empty | 0 | 0 | absent | absent |
| external-secrets | `088f9e5ff057d35bd9f68779893b691abb948b33`, yes | empty | 0 | 0 | absent | absent |
| rook | `b50d3d86efa83e7d2ddecac3c2b400fa1f11aa58`, yes | empty | 0 | 0 | absent | present |
| jaeger | `200047e6ccc68535b283714237f5621df67b9b97`, yes | empty | 0 | 0 | absent | absent |
| loki | `7be2bb61a18df309321d351305e4b3066f0a3445`, yes | empty | 0 | 0 | present | absent |
| nomad | `802823357fbaeb12d80d5407bcc04a914bdaa0fb`, yes | empty | 0 | 0 | absent | absent |
| flannel | `0f70536f15f281279dab39fb9d575c646c7eea34`, yes | empty | 0 | 0 | absent | absent |
| viper | `528f7416c4b56a4948673984b190bf8713f0c3c4`, yes | empty | 0 | 0 | absent | absent |
| testify | `87a7b9d57689f6579db2da795ab8deeab29cb724`, yes | empty | 0 | 0 | absent | absent |
| containerd | `3ea5bdbfbd9f25dd1720dd28552510c50bc85ca9`, yes | empty | 0 | 0 | present | absent |
| argo-cd | `7f7a9dcf24b467f184e6194649977913028c6528`, yes | empty | 0 | 0 | absent | absent |

The vendor and `go.work` columns agree with the registration's shape facts:
containerd and loki carry `vendor/modules.txt`, and etcd and rook carry a root
`go.work`. No other `vendor/modules.txt` is tracked. Below the root, loki
tracks five `go.work` files, all inside `vendor/`: under
`vendor/github.com/go-openapi/` in `analysis`, `strfmt` and `swag`, and at
`vendor/github.com/knadh/koanf/v2` and `vendor/zombiezen.com/go/sqlite`. The
registration's loki section says "no `go.work` in the repository". By the
owner's direction of 2026-10-14, relayed, that wording needs a separately
triggered post-registration correction, outside this collection, and it does
not change the measured root workspace value. A file's presence is not a
mode: inside the container, before any target is resolved, each registered
working directory's workspace mode is measured again. Module mode, which the
registration derived rather than measured, is observed for containerd and
loki, where a vendored package resolving from `vendor/` shows vendor mode;
for the other eighteen, `readonly` stays derived from the toolchain's rule,
with `GOFLAGS` empty and no `vendor/modules.txt`.

## Execution context — image not yet verified

Every corpus preflight Go command runs in a Colima-backed container from the
official `golang:1.27.1-bookworm` image at digest
`sha256:8d48e12ec56735e9358640898b9d9b9fcca110612ed8a5567438c0a1baa24e66`,
with `--platform linux/amd64`, `--network none` and `GOTOOLCHAIN=local`, the
context the registration records under its effective-context section. Before
any target is resolved, the container's `go env` values are checked against
the registered `GOOS=linux`, `GOARCH=amd64`, `CGO_ENABLED=1`,
`GOVERSION=go1.27.1` and empty `GOFLAGS`, with no `GOWORK`, `-modfile` or
`-overlay` inherited; each registered working directory's workspace mode, and
etcd's and rook's workspace members, against the registered values; and
containerd's and loki's module mode as described above.

**Not done, 2026-10-14.** Whether the image is present locally at that digest
has not been checked. From the governed session, connecting to the Colima
Docker socket at `~/.colima/default/docker.sock` failed with `permission
denied while trying to connect to the docker API`. The socket is owned by
the session's user with mode `srw-------` (`stat -f '%Su %Sp'`, beside
`id -un`), so its file permissions do not explain the refusal; that the
command sandbox refused it is the probable cause, inferred, not
distinguished by the message. `colima list` run in the same sandbox reported
the default profile as `Broken`; whether that reflects the virtual machine or
only the sandbox was not established, and Colima's actual status is unknown
until the owner checks it. No image was pulled and none substituted.

**The container steps are the owner's to run**, by the owner's direction of
2026-10-14, relayed: the governed session does not retry the socket, change
policy, or route container commands through another tool. The owner runs one
script, in three separate invocations — setup, priming, preflight — and each
run directory it returns carries a copy of the script and its SHA-256. The
results entered here name that digest.

## Module-cache priming

Priming is a network step before the measured runs and outside them. The
eighteen repositories that do not vendor are primed into one module cache,
which the offline preflight container then mounts, read-only, as its
`GOMODCACHE`. The
owner's ruling asks, per repository, "does it vendor, and if not, when was
the cache primed" (`docs/decisions/PENDING-DECISIONS.md:#`). This record also
gives what was run and against which `GOPROXY`, the pilot's fuller form; it
does not decide whether the registration's column should carry that, which
the register leaves to the owner. An entry stays pending until its event is
recorded, and the preflight does not start while any required entry is
pending; a dependency that cannot be primed is raised to the owner. The two
vendoring repositories need no priming. Free space is measured before and
during each event; no claim is made here that it suffices.

| Repository | Vendors at the pin | Priming |
|---|---|---|
| caddy | no | pending |
| etcd | no | pending |
| gitea | no | pending |
| nats-server | no | pending |
| fzf | no | pending |
| restic | no | pending |
| goreleaser | no | pending |
| helm | no | pending |
| cert-manager | no | pending |
| gatekeeper | no | pending |
| external-secrets | no | pending |
| rook | no | pending |
| jaeger | no | pending |
| loki | yes | not applicable |
| nomad | no | pending |
| flannel | no | pending |
| viper | no | pending |
| testify | no | pending |
| containerd | yes | not applicable |
| argo-cd | no | pending |

## Target preflight — not started

The forty-nine registered patterns have not been resolved. When they are,
each runs from its registered working directory under its registered context,
and this section records per target the command, the matched package import
paths, their modules and `go.mod` locations, and the comparison with the
registered expected set and module inventory. A mismatch halts analysis of
that target and is reported here without changing the registration.
Relayed from the brief for this pass: a missing dependency in the cache is a
setup failure, recorded under priming, not a failing target. So that such a
miss is reported as a missing module rather than as a network error, the
preflight container is planned to set the rest of §9.2's offline contract,
`GOPROXY=off`, `GONOPROXY=none` and `GOSUMDB=off`, beside the registered
`GOTOOLCHAIN=local`; none of the three is among §2.2's graph-affecting
inputs.

## Class B, confirmed independently — not started

For containerd, nomad and flannel, every in-scope module is to be scanned for
buildable `main` packages without reference to the registered list, and the
import paths compared with the resolved registrations. containerd's complete
static inventory of fifteen directories is kept in that comparison. Relayed
from the brief for this pass, not this file's reading: an OS constraint may
make a directory ineligible, while the optional `shim_tracing` tag alone does
not make its package unbuildable. It is not measured here; it reads Go's
build-constraint rule over the registration's record of
`./cmd/containerd-shim-runc-v2`, `main.go` under `//go:build linux` and
`main_tracing.go` under `//go:build shim_tracing`, and the scan checks it.

## Possible pre-measurement amendments

None identified: no target has been resolved. The registration's static
reading expects containerd's Windows-only
`./integration/images/volume-ownership/tools` to be ineligible under
`GOOS=linux`, and assumes neither outcome for it: a recorded
pre-measurement amendment, or a failing target under §14.4. The preflight
decides which applies. Any amendment found is listed here for the owner to
decide; none is made by collection.

## What follows the preflight

"The expected sets freeze when the corpus-wide preflight closes, after any
amendments and whether or not any were needed" (`spec/depmag_spec.md:3108–3109`).
The method by which §14.4's sample clause is satisfied is open in the
registration, where "The method for each is fixed before any result is seen,
and where §14.4's answer bears on admission it is fixed before admission
begins" (`docs/implementation/CORPUS-REGISTRATION.md:#`). Graph reach and
per-target ownership checks follow the target preflight.
