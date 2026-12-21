# Corpus collection provenance (§14.4)

**Status: target preflight closed by the owner, 2026-10-14.** The owner
approved Rook's supplemental resolution and dropping containerd's
Windows-only directory as an unbuildable failing target. Forty-eight
target patterns passed preflight; the registered expected module sets
are frozen.
No registered value has changed; the registration's post-registration
wording amendments are marked and recorded there. This is post-registration
collection provenance, not a corpus observation. No corpus observation
has been admitted.

`CORPUS` denotes the evidence-only registration clones. No Go command ran
there. `COLLECT_ROOT` denotes the owner-controlled collection directory
holding `checkouts/`, `gomodcache/` and `runs/`. The registration's
priming column records the state at registration and is not overwritten.

## Session checkouts (temporary) — done, 2026-10-14

One temporary checkout per repository was made in the candidate's scratch
tree using Git alone. The owner-run setup later made separate checkouts
under `COLLECT_ROOT/checkouts` at the same registered pins. The table below
records the scratch check; the owner-run setup and preflight each verified
their own twenty checkouts at the registered SHAs with clean worktrees.
These checkouts are distinct from `CORPUS`.
Each was made from its registration clone with Git alone; no Go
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
git -C CHECKOUTS/<name> rev-parse --is-shallow-repository
git -C CHECKOUTS/<name> status --porcelain --ignored
git -C CHECKOUTS/<name> fsck --no-dangling --no-progress
git -C CHECKOUTS/<name> ls-files |
    awk -F/ '{p=""; for (i=1;i<=NF;i++) {p=(i==1?$i:p"/"$i); print p}}' |
    sort -u | sort -f | uniq -di
git -C CHECKOUTS/<name> ls-files | grep -E '(^|/)(vendor/modules\.txt|go\.work)$'
```

with Git 2.50.1 on macOS 26.5. `--is-shallow-repository` printed `true` in
every checkout. Their identity does not rest on the source clones: the commit
SHA names the commit and its tree, and `git fsck` exited 0 in every checkout,
verifying the stored objects against their hashes. `status --porcelain
--ignored` printed nothing, so no file in a checkout is untracked or ignored;
the owner-run setup and preflight ran it as `git --no-optional-locks`, so that
it cannot refresh a checkout's index. The case-folding pipeline compares
every tracked path and every directory prefix of one as `git ls-files`
prints them, which C-quotes a non-ASCII path, so it covers ASCII names only.
A second check covers the rest: the program below, run with Python 3.14.5 as
`python3 -I casefold.py CHECKOUTS <name>...`, compared the same paths and
prefixes, read with `git ls-files -z`, after NFD normalization and
`str.casefold`, and found no collision in any of the twenty, including
caddy's one and gitea's seven non-ASCII paths.

```python
import sys, subprocess, unicodedata
root = sys.argv[1]
for name in sys.argv[2:]:
    out = subprocess.run(["git", "-C", f"{root}/{name}", "ls-files", "-z"], capture_output=True, check=True).stdout
    paths = [p.decode("utf-8", "surrogateescape") for p in out.split(b"\0") if p]
    prefixes = set()
    for p in paths:
        parts = p.split("/")
        for i in range(1, len(parts) + 1):
            prefixes.add("/".join(parts[:i]))
    seen, dups = {}, []
    for p in sorted(prefixes):
        k = unicodedata.normalize("NFD", p).casefold()
        if k in seen and seen[k] != p:
            dups.append((seen[k], p))
        seen.setdefault(k, p)
    nonascii = sum(1 for p in paths if not p.isascii())
    print(f"{name} nonascii_paths={nonascii} nfd_casefold_collisions={len(dups)}")
```

Case matters because the checkouts sit on a case-insensitive file system that
the container reads through the mount, where two paths differing only in case
would leave one of them wrong on disk.
The last command lists the tracked `vendor/modules.txt` and `go.work` files
at any depth; the table gives those at the repository root.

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

The vendor and `go.work` columns agree with the registration's shape
facts: containerd and loki carry root `vendor/modules.txt`, and etcd and
rook carry a root `go.work`. The owner-run setup confirmed these facts.
The preflight's `checkouts-after.tsv` has twenty `OK` rows, each at its
registered SHA with empty `status --porcelain --ignored`. Rook's
supplemental diagnostic separately verified its checkout clean before
and after. Loki also tracks five `go.work` files below `vendor/`; they
do not put its root in workspace mode. The owner-run setup's per-repository
`git ls-files` output, `cmd/<NNN>-setup-lsfiles-<name>.out` in
`setup-20261014T124603Z-45572` (below), lists the tracked `go.work` files at
any depth for all twenty: one at the root in etcd and in rook, five below
`vendor/` in loki and none in the other seventeen, so loki alone has nested
tracked `go.work` files. The registration's broader
wording "no `go.work` in the repository" has since been corrected there,
by the post-registration wording amendment of commit 7523a98, completed in
loki's shape facts by commit c2dcf1b. The effective
workspace value was confirmed as none.

## Owner-run artifacts and effective context

Each run packed an archive under `COLLECT_ROOT/runs/`. The archives are
owner-controlled evidence, not committed files. The setup, two priming
and preflight runs have `index.tsv` with exact commands, exit status and
UTC times; their `cmd/` directories hold raw output. The Rook
diagnostic instead has `container.out`, `container.err`, before/after
checkout identity and status files, `image-inspect.json`, `SUMMARY.txt`
and `script.sha256`; it has no `index.tsv` or `cmd/` directory. Its
exact script bytes are preserved below. The archive hashes identify
the evidence used here.

| Run directory (and .tar.gz archive) | Archive SHA-256 | Script SHA-256 | Purpose |
|---|---|---|---|
| `setup-20261014T124603Z-45572` | `e838a9b04619789cca155c79a89068d13777a8600ca8bf459c794d1a278c9c08` | `11f9c411a3077fcee1addb8040141604b8ae6f3b8832e41e9e8a9343981ec54d` | Checkouts, image, mounts |
| `prime-20261014T124649Z-48675` | `96fa7e705d298b05944488543ac544fa95f2d7cb4554d9cf7c14d5bb23b8ac64` | `11f9c411a3077fcee1addb8040141604b8ae6f3b8832e41e9e8a9343981ec54d` | Initial priming |
| `prime-20261014T140622Z-59222` | `5c09d22b9467526e41f9c0ded893ef3bebb29abd9b8e99da63429fb8da50492b` | `d27b4734439ef9be61c8f5f7287cbe70f271fd21e5c4b0c608c3b2224f55f7e5` | Flannel retry |
| `preflight-20261014T141244Z-64110` | `3adcbf18375b47c0d0f489227c5ca2180a3de65d35abd9c5c4463415ccb550f6` | `11f9c411a3077fcee1addb8040141604b8ae6f3b8832e41e9e8a9343981ec54d` | Context, patterns, class B |
| `rook-diagnostic-20261014T145538Z-73034` | `bdcbd53e7e320ac33212c65d5eddad058af400d73f57acde4e481013d9965f36` | `38311de990fdf727c0a8a99e7b682f10cc7873d9b9ff540df071faf644dbd126` | Offline Rook supplement |

Setup exited 0: twenty clean pinned checkouts, the registered
`golang:1.27.1-bookworm` image present at digest
`sha256:8d48e12ec56735e9358640898b9d9b9fcca110612ed8a5567438c0a1baa24e66`,
read-only checkout mounts and a writable cache mount. Preflight used
that image with `--platform linux/amd64`, `--network none`,
`GOTOOLCHAIN=local`, `GOPROXY=off`, `GONOPROXY=none` and `GOSUMDB=off`.
The writable cache allowed Go locks or metadata to be written after
priming; its bytes were not assumed immutable. No download was possible
in the offline container. Source checkouts stayed read-only and clean.

The preflight's `context.tsv` has 112 rows: 107 `OK`, five
`RECORDED` observations and no mismatch. The five rows without an
expected-value comparison are:

| `RECORDED` row | Observed value |
|---|---|
| `go version` | `go version go1.27.1 linux/amd64` |
| `go env -changed` | `GONOPROXY='none' GOPROXY='off' GOSUMDB='off' GOTOOLCHAIN='local'` |
| `uname -m` | `x86_64` |
| `GOMOD in etcd/. (workspace mode)` | `/src/etcd/go.mod` |
| `GOMOD in rook/. (workspace mode)` | `/src/rook/go.mod` |

The compared rows checked `GOOS=linux`, `GOARCH=amd64`,
`CGO_ENABLED=1`, `GOVERSION=go1.27.1`, empty `GOFLAGS`, the
effective workspaces in etcd and rook, other working directories
without a workspace, and the workspace member paths and directories.
The two workspace `GOMOD` values are recorded observations, not
workspace identities: the active `GOWORK` and member sets were
compared separately. Containerd and loki packages resolved from
their root `vendor/` directories. Readonly module mode for the other
eighteen remains derived from the toolchain rule, their vendor facts
and empty `GOFLAGS`; `go env` has no module-mode field.

## Module-cache priming — complete, 2026-10-14

Priming was a network step before the offline preflight, against
`GOPROXY=https://proxy.golang.org,direct` in the pinned Go container.
Containerd and loki vendor at the root and needed no priming. In seventeen
other non-vendoring repositories, `go mod download -json all` succeeded
in disposable checkout copies. Cert-manager needed three working-directory
events, so eighteen non-vendoring repositories account for twenty events.

The initial flannel event ended at `2026-10-14T13:00:04Z` with exit 1.
Its JSON output reported `go.etcd.io/etcd/cache/v3@v3.7.2` as an unknown
revision through a test-only dependency. The flannel-only retry loaded
production packages with `go list -e -deps -buildvcs=false ./...` in
the network-enabled priming container, rejecting any package or
dependency error. It ended with exit 0, 775 `OK` package rows and no
error row. This method follows the non-test import closure used by
the registered `tests=exclude` policy, with no build tags; both
flannel targets then loaded in the offline preflight. The retry
therefore primed the registered graph, rather than the test-only
dependency that made `go mod download all` fail. The failed revision
is a fact about the pinned tree under the original priming command,
not proof that every possible tests-included run would fail. A
tests-included policy would require a new priming and preflight
decision for flannel. Its script changed only the flannel priming
method. The failed event remains in the event log beside its success.

Latest required event per working directory, with UTC completion time:

| Repository | Working directory | Success | Method | Exit |
|---|---|---|---|---|
| argo-cd | `.` | `2026-10-14T12:50:49Z` | module download | 0 |
| caddy | `.` | `2026-10-14T12:52:56Z` | module download | 0 |
| cert-manager | `cmd/cainjector` | `2026-10-14T12:53:40Z` | module download | 0 |
| cert-manager | `cmd/controller` | `2026-10-14T12:54:13Z` | module download | 0 |
| cert-manager | `cmd/webhook` | `2026-10-14T12:54:22Z` | module download | 0 |
| etcd | `.` | `2026-10-14T12:56:17Z` | module download | 0 |
| external-secrets | `.` | `2026-10-14T12:59:08Z` | module download | 0 |
| flannel | `.` | `2026-10-14T14:06:54Z` | production graph load | 0 |
| fzf | `.` | `2026-10-14T13:00:22Z` | module download | 0 |
| gatekeeper | `.` | `2026-10-14T13:01:30Z` | module download | 0 |
| gitea | `.` | `2026-10-14T13:03:23Z` | module download | 0 |
| goreleaser | `.` | `2026-10-14T13:06:38Z` | module download | 0 |
| helm | `.` | `2026-10-14T13:07:19Z` | module download | 0 |
| jaeger | `.` | `2026-10-14T13:09:51Z` | module download | 0 |
| nats-server | `.` | `2026-10-14T13:10:13Z` | module download | 0 |
| nomad | `.` | `2026-10-14T13:12:52Z` | module download | 0 |
| restic | `.` | `2026-10-14T13:14:12Z` | module download | 0 |
| rook | `.` | `2026-10-14T13:16:38Z` | module download | 0 |
| testify | `.` | `2026-10-14T13:16:59Z` | module download | 0 |
| viper | `.` | `2026-10-14T13:17:20Z` | module download | 0 |

All twenty latest required events exited 0 before preflight. The run's
`priming-at-preflight.tsv` preserves the state the gate read, including
the failed flannel event and its retry. The cache was shared and
cumulative. The registration's "not yet primed" column still describes
registration time.

## Target preflight — closed by the owner, 2026-10-14

All 49 registered patterns were attempted offline in their registered
working directories and effective contexts with
`go list -e -buildvcs=false`. The command supplied neither `-test`
nor `-tags`, implementing the registered `tests=exclude` and
build-tags-none policy; the context check found empty `GOFLAGS`, so
no inherited flag supplied either option. The last column names
the preflight archive's command ID: exact argv in `cmd/<id>.cmd`, output in
`cmd/<id>.out` and errors in `cmd/<id>.err`. The Rook supplement is
in its separate diagnostic archive. Every observed module and
repository-relative `go.mod` below matches the registered expected
module set and inventory location, including the incomplete
containerd row. The comma-separated import-path field reproduces
`targets.tsv`. A `MATCH` has no package or dependency load error.

| No. | Repository | Workdir / pattern | Matched package import path(s) | Module | `go.mod` | Disposition | Command |
|---:|---|---|---|---|---|---|---|
| 1 | etcd | `.` / `./server` | `go.etcd.io/etcd/server/v3` | `go.etcd.io/etcd/server/v3` | `server/go.mod` | MATCH | `164-target-1-etcd` |
| 2 | etcd | `.` / `./etcdctl` | `go.etcd.io/etcd/etcdctl/v3` | `go.etcd.io/etcd/etcdctl/v3` | `etcdctl/go.mod` | MATCH | `165-target-2-etcd` |
| 3 | etcd | `.` / `./etcdutl` | `go.etcd.io/etcd/etcdutl/v3` | `go.etcd.io/etcd/etcdutl/v3` | `etcdutl/go.mod` | MATCH | `166-target-3-etcd` |
| 4 | fzf | `.` / `.` | `github.com/junegunn/fzf` | `github.com/junegunn/fzf` | `go.mod` | MATCH | `167-target-4-fzf` |
| 5 | restic | `.` / `./cmd/restic` | `github.com/restic/restic/cmd/restic` | `github.com/restic/restic` | `go.mod` | MATCH | `168-target-5-restic` |
| 6 | viper | `.` / `./...` | `github.com/spf13/viper,github.com/spf13/viper/internal/encoding/dotenv,github.com/spf13/viper/internal/encoding/json,github.com/spf13/viper/internal/encoding/toml,github.com/spf13/viper/internal/encoding/yaml,github.com/spf13/viper/internal/features,github.com/spf13/viper/internal/testutil` | `github.com/spf13/viper` | `go.mod` | MATCH | `169-target-6-viper` |
| 7 | testify | `.` / `./...` | `github.com/stretchr/testify,github.com/stretchr/testify/assert,github.com/stretchr/testify/assert/internal/unsafetests,github.com/stretchr/testify/assert/yaml,github.com/stretchr/testify/http,github.com/stretchr/testify/internal/difflib,github.com/stretchr/testify/internal/spew,github.com/stretchr/testify/mock,github.com/stretchr/testify/require,github.com/stretchr/testify/suite` | `github.com/stretchr/testify` | `go.mod` | MATCH | `170-target-7-testify` |
| 8 | containerd | `.` / `./cmd/containerd` | `github.com/containerd/containerd/v2/cmd/containerd` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `171-target-8-containerd` |
| 9 | containerd | `.` / `./cmd/ctr` | `github.com/containerd/containerd/v2/cmd/ctr` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `172-target-9-containerd` |
| 10 | containerd | `.` / `./cmd/containerd-stress` | `github.com/containerd/containerd/v2/cmd/containerd-stress` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `173-target-10-containerd` |
| 11 | containerd | `.` / `./cmd/containerd-shim-runc-v2` | `github.com/containerd/containerd/v2/cmd/containerd-shim-runc-v2` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `174-target-11-containerd` |
| 12 | containerd | `.` / `./cmd/gen-manpages` | `github.com/containerd/containerd/v2/cmd/gen-manpages` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `175-target-12-containerd` |
| 13 | containerd | `.` / `./cmd/go-buildtag` | `github.com/containerd/containerd/v2/cmd/go-buildtag` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `176-target-13-containerd` |
| 14 | containerd | `.` / `./cmd/protoc-gen-go-fieldpath` | `github.com/containerd/containerd/v2/cmd/protoc-gen-go-fieldpath` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `177-target-14-containerd` |
| 15 | containerd | `.` / `./contrib/checkpoint` | `github.com/containerd/containerd/v2/contrib/checkpoint` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `178-target-15-containerd` |
| 16 | containerd | `.` / `./core/runtime/v2/example/cmd` | `github.com/containerd/containerd/v2/core/runtime/v2/example/cmd` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `179-target-16-containerd` |
| 17 | containerd | `.` / `./core/runtime/v2/example/sandbox/cmd` | `github.com/containerd/containerd/v2/core/runtime/v2/example/sandbox/cmd` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `180-target-17-containerd` |
| 18 | containerd | `.` / `./integration/failpoint/cmd/cni-bridge-fp` | `github.com/containerd/containerd/v2/integration/failpoint/cmd/cni-bridge-fp` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `181-target-18-containerd` |
| 19 | containerd | `.` / `./integration/failpoint/cmd/containerd-shim-runc-fp-v1` | `github.com/containerd/containerd/v2/integration/failpoint/cmd/containerd-shim-runc-fp-v1` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `182-target-19-containerd` |
| 20 | containerd | `.` / `./integration/failpoint/cmd/loopback-v2` | `github.com/containerd/containerd/v2/integration/failpoint/cmd/loopback-v2` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `183-target-20-containerd` |
| 21 | containerd | `.` / `./integration/failpoint/cmd/runc-fp` | `github.com/containerd/containerd/v2/integration/failpoint/cmd/runc-fp` | `github.com/containerd/containerd/v2` | `go.mod` | MATCH | `184-target-21-containerd` |
| 22 | containerd | `.` / `./integration/images/volume-ownership/tools` | `github.com/containerd/containerd/v2/integration/images/volume-ownership/tools` | `github.com/containerd/containerd/v2` | `go.mod` | DROPPED (unbuildable) | `185-target-22-containerd` |
| 23 | caddy | `.` / `./cmd/caddy` | `github.com/caddyserver/caddy/v2/cmd/caddy` | `github.com/caddyserver/caddy/v2` | `go.mod` | MATCH | `187-target-23-caddy` |
| 24 | goreleaser | `.` / `.` | `github.com/goreleaser/goreleaser/v2` | `github.com/goreleaser/goreleaser/v2` | `go.mod` | MATCH | `188-target-24-goreleaser` |
| 25 | nats-server | `.` / `.` | `github.com/nats-io/nats-server/v2` | `github.com/nats-io/nats-server/v2` | `go.mod` | MATCH | `189-target-25-nats-server` |
| 26 | flannel | `.` / `.` | `github.com/flannel-io/flannel` | `github.com/flannel-io/flannel` | `go.mod` | MATCH | `190-target-26-flannel` |
| 27 | flannel | `.` / `./cmd/install_conf` | `github.com/flannel-io/flannel/cmd/install_conf` | `github.com/flannel-io/flannel` | `go.mod` | MATCH | `191-target-27-flannel` |
| 28 | argo-cd | `.` / `./cmd` | `github.com/argoproj/argo-cd/v3/cmd` | `github.com/argoproj/argo-cd/v3` | `go.mod` | MATCH | `192-target-28-argo-cd` |
| 29 | gitea | `.` / `.` | `gitea.dev` | `gitea.dev` | `go.mod` | MATCH | `193-target-29-gitea` |
| 30 | helm | `.` / `./cmd/helm` | `helm.sh/helm/v4/cmd/helm` | `helm.sh/helm/v4` | `go.mod` | MATCH | `194-target-30-helm` |
| 31 | gatekeeper | `.` / `.` | `github.com/open-policy-agent/gatekeeper/v3` | `github.com/open-policy-agent/gatekeeper/v3` | `go.mod` | MATCH | `195-target-31-gatekeeper` |
| 32 | gatekeeper | `.` / `./cmd/gator` | `github.com/open-policy-agent/gatekeeper/v3/cmd/gator` | `github.com/open-policy-agent/gatekeeper/v3` | `go.mod` | MATCH | `196-target-32-gatekeeper` |
| 33 | external-secrets | `.` / `.` | `github.com/external-secrets/external-secrets` | `github.com/external-secrets/external-secrets` | `go.mod` | MATCH | `197-target-33-external-secrets` |
| 34 | external-secrets | `.` / `./cmd/esoctl` | `github.com/external-secrets/external-secrets/cmd/esoctl` | `github.com/external-secrets/external-secrets` | `go.mod` | MATCH | `198-target-34-external-secrets` |
| 35 | rook | `.` / `./cmd/rook` | `github.com/rook/rook/cmd/rook` | `github.com/rook/rook` | `go.mod` | MATCH (supplement) | `rook diagnostic` |
| 36 | loki | `.` / `./cmd/loki` | `github.com/grafana/loki/v3/cmd/loki` | `github.com/grafana/loki/v3` | `go.mod` | MATCH | `201-target-36-loki` |
| 37 | loki | `.` / `./cmd/logcli` | `github.com/grafana/loki/v3/cmd/logcli` | `github.com/grafana/loki/v3` | `go.mod` | MATCH | `202-target-37-loki` |
| 38 | loki | `.` / `./cmd/loki-canary` | `github.com/grafana/loki/v3/cmd/loki-canary` | `github.com/grafana/loki/v3` | `go.mod` | MATCH | `203-target-38-loki` |
| 39 | loki | `.` / `./cmd/lokitool` | `github.com/grafana/loki/v3/cmd/lokitool` | `github.com/grafana/loki/v3` | `go.mod` | MATCH | `204-target-39-loki` |
| 40 | nomad | `.` / `.` | `github.com/hashicorp/nomad` | `github.com/hashicorp/nomad` | `go.mod` | MATCH | `205-target-40-nomad` |
| 41 | nomad | `.` / `./demo/digitalocean/app` | `github.com/hashicorp/nomad/demo/digitalocean/app` | `github.com/hashicorp/nomad` | `go.mod` | MATCH | `206-target-41-nomad` |
| 42 | nomad | `.` / `./drivers/docker/cmd` | `github.com/hashicorp/nomad/drivers/docker/cmd` | `github.com/hashicorp/nomad` | `go.mod` | MATCH | `207-target-42-nomad` |
| 43 | nomad | `.` / `./plugins/device/cmd/example/cmd` | `github.com/hashicorp/nomad/plugins/device/cmd/example/cmd` | `github.com/hashicorp/nomad` | `go.mod` | MATCH | `208-target-43-nomad` |
| 44 | nomad | `.` / `./plugins/shared/cmd/launcher` | `github.com/hashicorp/nomad/plugins/shared/cmd/launcher` | `github.com/hashicorp/nomad` | `go.mod` | MATCH | `209-target-44-nomad` |
| 45 | cert-manager | `cmd/controller` / `.` | `github.com/cert-manager/cert-manager/controller-binary` | `github.com/cert-manager/cert-manager/controller-binary` | `cmd/controller/go.mod` | MATCH | `210-target-45-cert-manager` |
| 46 | cert-manager | `cmd/webhook` / `.` | `github.com/cert-manager/cert-manager/webhook-binary` | `github.com/cert-manager/cert-manager/webhook-binary` | `cmd/webhook/go.mod` | MATCH | `211-target-46-cert-manager` |
| 47 | cert-manager | `cmd/cainjector` / `.` | `github.com/cert-manager/cert-manager/cainjector-binary` | `github.com/cert-manager/cert-manager/cainjector-binary` | `cmd/cainjector/go.mod` | MATCH | `212-target-47-cert-manager` |
| 48 | jaeger | `.` / `./cmd/jaeger` | `github.com/jaegertracing/jaeger/cmd/jaeger` | `github.com/jaegertracing/jaeger` | `go.mod` | MATCH | `213-target-48-jaeger` |
| 49 | jaeger | `.` / `./cmd/remote-storage` | `github.com/jaegertracing/jaeger/cmd/remote-storage` | `github.com/jaegertracing/jaeger` | `go.mod` | MATCH | `214-target-49-jaeger` |

The original `targets.tsv` has 47 `MATCH`, one `LOAD-ERROR` and one
`SETUP-SUSPECT`. Script exit 0 meant the checks completed, not that
all targets passed. The two exceptional rows were disposed as follows.

**Containerd target 22: failing target dropped.** It matched its
registered import path and module, but `Incomplete=true` and its
package error says "build constraints exclude all Go files in
/src/containerd/integration/images/volume-ownership/tools". Its sole
`main` file is `integration/images/volume-ownership/tools/get_owner_windows.go`
in containerd at `3ea5bdbf`; it declares `package main` at line 17,
and its `_windows.go` suffix restricts it to Windows under registered
`GOOS=linux`. The owner chose on 2026-10-14 to leave the
registration unchanged and drop the unbuildable target under §14.4
(`spec/depmag_spec.md:3312–3314`).
Containerd retains fourteen buildable targets and remains in corpus.

**Rook target 35: original setup failure resolved.** The original
command exited 1 with "go: updating go.sum: open
/src/rook/go.work.sum: read-only file system", returning no package row.
The checkout has no tracked `go.work.sum`. The offline diagnostic
verified its checkout at registered SHA
`b50d3d86efa83e7d2ddecac3c2b400fa1f11aa58`, clean before and
after, and copied its files into a disposable writable directory
inside the same pinned image. Under `--network none`, effective root
workspace, Linux/amd64, cgo enabled, Go 1.27.1 and empty `GOFLAGS`,
`go list -e -buildvcs=false -f <fields> ./cmd/rook` exited 0.
It returned `github.com/rook/rook/cmd/rook`, `Name=main`, module
`github.com/rook/rook`, root `go.mod`, `Incomplete=false`, and no
package or dependency errors. `go.work`, root `go.mod` and
`pkg/apis/go.mod` hashes were identical before and after in the
disposable copy. A separate read-only host check on 2026-10-14
used `git --no-optional-locks` to read the HEAD and
`status --porcelain --ignored` of
`COLLECT_ROOT/checkouts/rook`, then ran
`shasum -a 256` on those three checkout files. The checkout was
still clean at the registered SHA, and each host hash equaled the
corresponding hash in the diagnostic archive's `container.out`:

| File | Checkout and archived copy SHA-256 |
|---|---|
| `go.work` | `c7e6ec3786452e20e16831f83c3b0a60daf7be572ee5a32e5d26d199edd8dafd` |
| `go.mod` | `b91facf5e56876b459c3edb12027b30895d670508ed79d7aef394834412b131e` |
| `pkg/apis/go.mod` | `a4dced7da97d0a53ff80a15fd6e0f38de9c10660c665b17e8c6106a7c835e9db` |

Go generated a six-line `go.work.sum` only in that disposable copy.
The source-module and workspace files used by the successful load
therefore matched the pinned checkout, and the original error was
caused by the read-only checkout mount. The
registered pattern and expected module and `go.mod` location resolved
under the registered graph-affecting context. The owner approved this
supplemental result on 2026-10-14. No registered value changed.

## Class B — independent enumeration complete

For each in-scope root module of containerd, nomad and flannel, the
offline preflight independently ran `go list -e -buildvcs=false ./...`
and compared the buildable `main` package import paths with registered
patterns resolved to their own import paths. "Buildable" means loaded
without package or dependency error, not compiled. All six Go list
commands exited 0. Static tracked-file discovery was an audit of
wildcard skips and did not add targets.

| Repository | Buildable `main` paths from `./...` | Registered and buildable | Unregistered buildable | Registered and unbuildable | Wildcard-skip audit |
|---|---:|---:|---:|---:|---|
| containerd | 14 | 14 | 0 | 1, dropped above | `integration/images/volume-ownership/tools`; `pkg/imageverifier/bindir/testdata/verifiers` |
| nomad | 5 | 5 | 0 | 0 | none |
| flannel | 2 | 2 | 0 | 0 | none |

The Windows-only containerd directory is in the registration's static
inventory but not buildable on Linux. The `testdata` directory is
outside the registered `./...` inventory: the Go wildcard reported
no import path for it, and §14.4 makes the comparison on the package
import paths `go list` reports (`spec/depmag_spec.md:3310–3312`).
No unregistered buildable `main` package was found. The individual
import paths are in the target table above. This satisfies §14.4's
independent enumeration (`spec/depmag_spec.md:3306–3314` at `e025f2f`).

## Rook diagnostic script — exact bytes

The following script is copied byte-for-byte from the diagnostic
invoked by the owner on 2026-10-14. Its SHA-256 is
`38311de990fdf727c0a8a99e7b682f10cc7873d9b9ff540df071faf644dbd126`,
matching the diagnostic archive's `script.sha256`. The archived
output, checkout checks and image inspection are the evidence of
what actually ran; this block makes the command reproducible after
the temporary source path disappears. It is not executed by this
documentation candidate.

```bash
#!/bin/bash
# Offline diagnostic for the rook target after the registered preflight could
# not write go.work.sum on its read-only checkout. This does not admit a result.
set -euo pipefail

COLLECT_ROOT=${COLLECT_ROOT:-$HOME/depmag-collection}
CHECKOUT=$COLLECT_ROOT/checkouts/rook
CACHE=$COLLECT_ROOT/gomodcache
PIN=b50d3d86efa83e7d2ddecac3c2b400fa1f11aa58
IMAGE=golang@sha256:8d48e12ec56735e9358640898b9d9b9fcca110612ed8a5567438c0a1baa24e66
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
RUN=$COLLECT_ROOT/runs/rook-diagnostic-$STAMP-$$

mkdir -p "$RUN"
shasum -a 256 "$0" > "$RUN/script.sha256"
printf '%s\n' "$IMAGE" > "$RUN/image.txt"
git -C "$CHECKOUT" rev-parse HEAD > "$RUN/head-before.txt"
git --no-optional-locks -C "$CHECKOUT" status --porcelain --ignored > "$RUN/status-before.txt"
if [ "$(cat "$RUN/head-before.txt")" != "$PIN" ] || [ -s "$RUN/status-before.txt" ]; then
    echo 'rook checkout is not clean at the registered SHA' >&2
    exit 1
fi
docker --context colima image inspect "$IMAGE" > "$RUN/image-inspect.json"

# The copied source is writable only inside this disposable container. The
# checkout remains read-only; the cache is writable for Go locks and metadata.
FORMAT='{{if or .Incomplete .Error .DepsErrors}}ERROR{{else}}OK{{end}}{{"\t"}}{{.ImportPath}}{{"\t"}}{{.Name}}{{"\t"}}{{with .Module}}{{.Path}}{{"\t"}}{{.GoMod}}{{else}}-{{"\t"}}-{{end}}{{"\t"}}{{.Incomplete}}{{"\t"}}{{with .Error}}{{printf "%q" .Err}}{{end}}{{"\t"}}{{range .DepsErrors}}{{printf "%q" .Err}};{{end}}'
if docker --context colima run --rm --pull=never --platform linux/amd64 \
    --network none \
    -e GOTOOLCHAIN=local -e GOPROXY=off -e GONOPROXY=none -e GOSUMDB=off \
    -e "FORMAT=$FORMAT" \
    -v "$CHECKOUT:/src/rook:ro" -v "$CACHE:/go/pkg/mod" \
    -w / "$IMAGE" bash -c '
        set -euo pipefail
        mkdir -p /work/rook
        tar -C /src/rook --exclude=.git -cf - . | tar -C /work/rook -xf -
        cd /work/rook
        echo "CONTEXT"
        go env GOOS GOARCH CGO_ENABLED GOVERSION GOWORK GOMOD GOFLAGS
        echo "SOURCE HASHES BEFORE"
        sha256sum go.work go.mod pkg/apis/go.mod > /tmp/rook-source-before.sha256
        cat /tmp/rook-source-before.sha256
        if [ -e go.work.sum ]; then echo "go.work.sum already present"; else echo "go.work.sum absent"; fi
        if go list -e -buildvcs=false -f "$FORMAT" ./cmd/rook > /tmp/rook-target.tsv; then
            list_rc=0
        else
            list_rc=$?
        fi
        echo "TARGET RESULT (go list exit $list_rc)"
        cat /tmp/rook-target.tsv
        echo "SOURCE HASHES AFTER"
        sha256sum go.work go.mod pkg/apis/go.mod > /tmp/rook-source-after.sha256
        cat /tmp/rook-source-after.sha256
        if ! cmp -s /tmp/rook-source-before.sha256 /tmp/rook-source-after.sha256; then
            echo "source module or workspace file changed" >&2
            exit 1
        fi
        if [ -e go.work.sum ]; then
            echo "GENERATED go.work.sum"
            sha256sum go.work.sum
            cat go.work.sum
        else
            echo "go.work.sum still absent"
        fi
        [ "$list_rc" -eq 0 ] && [ -s /tmp/rook-target.tsv ] &&
            ! grep -q "^ERROR" /tmp/rook-target.tsv
    ' > "$RUN/container.out" 2> "$RUN/container.err"; then
    RC=0
else
    RC=$?
fi

git -C "$CHECKOUT" rev-parse HEAD > "$RUN/head-after.txt"
git --no-optional-locks -C "$CHECKOUT" status --porcelain --ignored > "$RUN/status-after.txt"
if [ "$(cat "$RUN/head-after.txt")" != "$PIN" ] || [ -s "$RUN/status-after.txt" ]; then
    echo 'rook checkout changed during diagnostic' >&2
    RC=1
fi
printf 'diagnostic exit=%s\nrun=%s\n' "$RC" "$RUN" > "$RUN/SUMMARY.txt"
tar -C "$COLLECT_ROOT/runs" -czf "$RUN.tar.gz" "$(basename "$RUN")"
cat "$RUN/SUMMARY.txt"
exit "$RC"
```

## Preflight disposition and what follows

The owner closed the corpus-wide target preflight on 2026-10-14 after
the Rook supplement and containerd failing-target disposition. No
expected-module or `go.mod` mismatch needs amendment. The 49
registered expected sets freeze as §14.4 requires
(`spec/depmag_spec.md:3294–3304` at `e025f2f`). The Windows-only target stays in
the historical registration but contributes no admissible target.
Forty-eight target patterns across twenty repositories passed
target preflight and proceed to later checks. This is an eligibility
count, not a count of admitted observations or measured results.

At preflight close the §14.4 sample-clause method still had to be fixed
before any corpus result was seen. The owner subsequently accepted
ADR-0005 with the corresponding specification update. Graph reach, the
eight groups of anticipated ownership assertions and per-target ownership
completeness remain for collection. The separate C5 wording question and post-registration
wording corrections do not change a preflight value. Nothing here
admits an observation or reports a corpus analysis result.


## Aggregate package coverage check — owner run, 2026-10-15

This was an offline `go list` package-inventory check, not a DepMag graph
analysis or an admitted corpus observation. The owner ran the script whose
SHA-256 is
`08e708f497d3f2935c12151eff3f336c5a74781300f0b3990cf91279c4c45258`.
The archived run is `coverage-20261015T135711Z-24218.tar.gz`, SHA-256
`2b54732d341ec4d7259c55bcfdb3f26a58fe674ba3d74b3b7a0386e4a0e14b83`.
Its `SUMMARY.txt` reports:

| Repository | Verdict | Aggregate packages | Resolved target packages / patterns |
|---|---|---:|---:|
| containerd | PASS | 279 | 14 / 14 |
| nomad | PASS | 255 | 5 / 5 |
| flannel | PASS | 28 | 2 / 2 |
| loki | PASS | 377 | 4 / 4 |
| gatekeeper | PASS | 121 | 2 / 2 |
| external-secrets | PASS | 25 | 2 / 2 |
| jaeger | PASS | 246 | 2 / 2 |

For each row, PASS means the checkout was clean at its registered pin; the
offline `./...` aggregate loaded with no error row; every listed package
belonged to the in-scope root module and its root `go.mod`; the registered
target patterns each resolved one package without an error row; and every
target package appeared in the aggregate. The archive holds per-repository
raw output and the script hash. These package counts are not external
surface counts or §14.5 ratios. This check establishes no coverage for
etcd, cert-manager, or the single-target application repositories.

### Coverage script — exact bytes

The following script is copied byte-for-byte from the coverage check
invoked by the owner on 2026-10-15. Its SHA-256 is
`08e708f497d3f2935c12151eff3f336c5a74781300f0b3990cf91279c4c45258`,
matching the archive's `script.sha256`. The archived output is the evidence
of what actually ran; this block makes the command reproducible after the
temporary source path disappears. It is not executed by this documentation
candidate.

```sh
#!/bin/sh
# Aggregate coverage check, owner-run. Reads only; admits no observation.
set -eu

COLLECT_ROOT=${COLLECT_ROOT:-$HOME/depmag-collection}
CHECKOUTS=$COLLECT_ROOT/checkouts
CACHE=$COLLECT_ROOT/gomodcache
IMAGE=golang@sha256:8d48e12ec56735e9358640898b9d9b9fcca110612ed8a5567438c0a1baa24e66
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
RUN=$COLLECT_ROOT/runs/coverage-$STAMP-$$
mkdir -p "$RUN/cmd" "$RUN/patterns"
shasum -a 256 "$0" > "$RUN/script.sha256"
cat "$RUN/script.sha256"

P=$RUN/patterns
for x in ./cmd/containerd ./cmd/ctr ./cmd/containerd-stress; do echo "$x" >> "$P/containerd"; done
for x in ./cmd/containerd-shim-runc-v2 ./cmd/gen-manpages; do echo "$x" >> "$P/containerd"; done
for x in ./cmd/go-buildtag ./cmd/protoc-gen-go-fieldpath; do echo "$x" >> "$P/containerd"; done
for x in ./contrib/checkpoint ./core/runtime/v2/example/cmd; do echo "$x" >> "$P/containerd"; done
for x in ./core/runtime/v2/example/sandbox/cmd; do echo "$x" >> "$P/containerd"; done
for x in ./integration/failpoint/cmd/cni-bridge-fp; do echo "$x" >> "$P/containerd"; done
for x in ./integration/failpoint/cmd/containerd-shim-runc-fp-v1; do echo "$x" >> "$P/containerd"; done
for x in ./integration/failpoint/cmd/loopback-v2; do echo "$x" >> "$P/containerd"; done
for x in ./integration/failpoint/cmd/runc-fp; do echo "$x" >> "$P/containerd"; done
for x in . ./demo/digitalocean/app ./drivers/docker/cmd; do echo "$x" >> "$P/nomad"; done
for x in ./plugins/device/cmd/example/cmd; do echo "$x" >> "$P/nomad"; done
for x in ./plugins/shared/cmd/launcher; do echo "$x" >> "$P/nomad"; done
for x in . ./cmd/install_conf; do echo "$x" >> "$P/flannel"; done
for x in ./cmd/loki ./cmd/logcli ./cmd/loki-canary ./cmd/lokitool; do echo "$x" >> "$P/loki"; done
for x in . ./cmd/gator; do echo "$x" >> "$P/gatekeeper"; done
for x in . ./cmd/esoctl; do echo "$x" >> "$P/external-secrets"; done
for x in ./cmd/jaeger ./cmd/remote-storage; do echo "$x" >> "$P/jaeger"; done

ROWS=$RUN/rows.txt
: > "$ROWS"
echo 'containerd|github.com/containerd/containerd/v2|3ea5bdbfbd9f25dd1720dd28552510c50bc85ca9' >> "$ROWS"
echo 'nomad|github.com/hashicorp/nomad|802823357fbaeb12d80d5407bcc04a914bdaa0fb' >> "$ROWS"
echo 'flannel|github.com/flannel-io/flannel|0f70536f15f281279dab39fb9d575c646c7eea34' >> "$ROWS"
echo 'loki|github.com/grafana/loki/v3|7be2bb61a18df309321d351305e4b3066f0a3445' >> "$ROWS"
echo 'gatekeeper|github.com/open-policy-agent/gatekeeper/v3|1c9f9b6ed1b3d1bc6a9b22a044f520cc43c8f454' >> "$ROWS"
echo 'external-secrets|github.com/external-secrets/external-secrets|088f9e5ff057d35bd9f68779893b691abb948b33' >> "$ROWS"
echo 'jaeger|github.com/jaegertracing/jaeger|200047e6ccc68535b283714237f5621df67b9b97' >> "$ROWS"

FMT='{{if or .Incomplete .Error .DepsErrors}}ERROR{{else}}OK{{end}} {{.ImportPath}} {{with .Module}}{{.Path}} {{.GoMod}}{{else}}- -{{end}}'
SUMMARY=$RUN/SUMMARY.txt
: > "$SUMMARY"

while read -r line; do
  repo=$(echo "$line" | cut -d'|' -f1)
  module=$(echo "$line" | cut -d'|' -f2)
  sha=$(echo "$line" | cut -d'|' -f3)
  echo "== $repo"
  fails=""

  head=$(git --no-optional-locks -C "$CHECKOUTS/$repo" rev-parse HEAD)
  [ "$head" = "$sha" ] || fails="$fails pin"
  dirty=$(git --no-optional-locks -C "$CHECKOUTS/$repo" status --porcelain --ignored | wc -l | tr -d ' ')
  [ "$dirty" -eq 0 ] || fails="$fails dirty"

  pats=$(tr '\n' ' ' < "$P/$repo")
  npats=$(wc -l < "$P/$repo" | tr -d ' ')

  agg=$RUN/cmd/$repo-aggregate.tsv
  if docker --context colima run --rm --pull=never --platform linux/amd64 \
	  --network none -e GOTOOLCHAIN=local -e GOPROXY=off -e GONOPROXY=none \
	  -e GOSUMDB=off -e "FMT=$FMT" \
	  -v "$CHECKOUTS:/src:ro" -v "$CACHE:/go/pkg/mod" \
	  -w "/src/$repo" "$IMAGE" \
	  sh -c 'go list -e -buildvcs=false -f "$FMT" ./...' \
	  > "$agg" 2> "$RUN/cmd/$repo-aggregate.err"; then arc=0; else arc=$?; fi
  [ "$arc" -eq 0 ] || fails="$fails aggregate_rc=$arc"

  tgt=$RUN/cmd/$repo-targets.tsv
  if docker --context colima run --rm --pull=never --platform linux/amd64 \
	  --network none -e GOTOOLCHAIN=local -e GOPROXY=off -e GONOPROXY=none \
	  -e GOSUMDB=off -e "FMT=$FMT" -e "PATS=$pats" \
	  -v "$CHECKOUTS:/src:ro" -v "$CACHE:/go/pkg/mod" \
	  -w "/src/$repo" "$IMAGE" \
	  sh -c 'go list -e -buildvcs=false -f "$FMT" $PATS' \
	  > "$tgt" 2> "$RUN/cmd/$repo-targets.err"; then trc=0; else trc=$?; fi
  [ "$trc" -eq 0 ] || fails="$fails targets_rc=$trc"

  apkgs=$(grep -c . "$agg" || true)
  tpkgs=$(grep -c . "$tgt" || true)
  [ "$apkgs" -gt 0 ] || fails="$fails aggregate_empty"
  [ "$tpkgs" -gt 0 ] || fails="$fails targets_empty"
  [ "$tpkgs" -eq "$npats" ] || fails="$fails target_count=$tpkgs/$npats"

  aerr=$(awk '$1 == "ERROR"' "$agg" | grep -c . || true)
  terr=$(awk '$1 == "ERROR"' "$tgt" | grep -c . || true)
  [ "$aerr" -eq 0 ] || fails="$fails aggregate_errors=$aerr"
  [ "$terr" -eq 0 ] || fails="$fails target_errors=$terr"

  want=/src/$repo/go.mod
  oos=$(awk -v m="$module" -v g="$want" '$3 != m || $4 != g' "$agg" | grep -c . || true)
  [ "$oos" -eq 0 ] || fails="$fails out_of_scope=$oos"
  awk -v m="$module" -v g="$want" '$3 != m || $4 != g {print}' "$agg" \
	  > "$RUN/cmd/$repo-out-of-scope.txt" || true

  awk '{print $2}' "$agg" | sort -u > "$RUN/cmd/$repo-agg.paths"
  awk '{print $2}' "$tgt" | sort -u > "$RUN/cmd/$repo-tgt.paths"
  comm -23 "$RUN/cmd/$repo-tgt.paths" "$RUN/cmd/$repo-agg.paths" \
	  > "$RUN/cmd/$repo-missing.txt"
  missing=$(grep -c . "$RUN/cmd/$repo-missing.txt" || true)
  [ "$missing" -eq 0 ] || fails="$fails missing_targets=$missing"

  if [ -z "$fails" ]; then verdict=PASS; else verdict="FAIL:$fails"; fi
  printf '%s\t%s\tagg_pkgs=%s\ttgt_pkgs=%s/%s\n' \
	  "$repo" "$verdict" "$apkgs" "$tpkgs" "$npats" >> "$SUMMARY"
done < "$ROWS"

echo
cat "$SUMMARY"
tar -C "$COLLECT_ROOT/runs" -czf "$RUN.tar.gz" "$(basename "$RUN")"
shasum -a 256 "$RUN.tar.gz"
echo "run=$RUN"
```

## Aggregate package coverage, round 2 — owner run, 2026-10-16

The owner ran an offline `go list` package-inventory check for etcd and the
nine single-target application repositories. The archived run is
`coverage2-20261016T083219Z-88653.tar.gz`, SHA-256
`e705fa1f6db3a5c2cba5af9a1a97149f372b225213fbb823b40d38c0e6ea26dd`.
It contains the exact executed bytes in `script.sh`, SHA-256
`5bc147ee2f4bd47ab6e69c375fdf64c6dd3fb24e155c4e911ac5aa0d504bd3e4`,
together with `script.sha256`, the patterns and expected module/`go.mod`
pairs, per-command output, exit statuses and recorded contexts. The
archived `exit-status.txt` is 0. The script is preserved in the archive,
so reproduction does not depend on its former `/tmp` path.

Its `SUMMARY.txt` reports:

| Repository | Verdict | Aggregate packages | Resolved target packages / patterns |
|---|---|---:|---:|
| etcd | PASS | 62 | 3 / 3 |
| caddy | PASS | 49 | 1 / 1 |
| fzf | PASS | 6 | 1 / 1 |
| restic | PASS | 62 | 1 / 1 |
| goreleaser | PASS | 130 | 1 / 1 |
| nats-server | PASS | 21 | 1 / 1 |
| argo-cd | PASS | 248 | 1 / 1 |
| gitea | PASS | 390 | 1 / 1 |
| helm | PASS | 72 | 1 / 1 |
| rook | PASS | 110 | 1 / 1 |

Etcd's aggregate patterns were `./server/... ./etcdctl/... ./etcdutl/...`,
in one `go list` invocation from its workspace root. Its listed packages
belonged to exactly the registered server, etcdctl and etcdutl module and
`go.mod` pairs; no omitted module appeared. Each of the other nine
aggregates used `./...` from the root and listed packages only in its
registered in-scope root module, with its root `go.mod`.

For every repository, PASS required its source checkout to be clean at
the registered pin before and after the commands; the aggregate to be
non-empty, to load without an error or malformed row, and to cover exactly
the expected set of module/`go.mod` pairs; and each registered target,
resolved separately, to return its one preflight import path in the
expected module and appear in the aggregate's package list.

Commands used the registered pinned image and explicitly set `GOOS=linux`,
`GOARCH=amd64` and `CGO_ENABLED=1`, with `GOENV=off`, empty `GOFLAGS` and
empty `GOWORK` (automatic workspace discovery). They then checked the
reported platform, cgo setting, Go 1.27.1, flags, workspace and root
`go.mod` against expected context values. They ran with no network and
`GOTOOLCHAIN=local`. The root workspace remained active for etcd and rook;
none was active for the other eight.
The commands explicitly passed `-mod=readonly`. This enforces the
registered module mode; it does not independently measure the toolchain's
default-mode derivation. The archive retains each command's expected and
observed context.

Rook used the accepted diagnostic's disposable-copy approach because its
load needs a writable `go.work.sum`. Its checkout stayed read-only;
each command ran on a fresh copy at `/work/rook` inside its disposable
container. The expected `go.mod` location was correspondingly
`/work/rook/go.mod`. Its existing workspace was used, not a synthetic
one. Hashes of `go.work`, the two `go.mod` files and the present
`go.sum` files matched before and after each command. Go generated
`go.work.sum` only in the copies; those generated files and the source
hashes are archived. Host checkout pin and cleanliness checks passed
before and after as well.

All seventeen application repositories with conforming aggregates have
passed package coverage: the seven from 2026-10-15 and the ten above.
Cert-manager retains its explicit §14.5 exception. These package counts
are not external surface counts or §14.5 ratios. Neither run computed a
DepMag graph, established ownership completeness or admitted an
observation. Per-target ownership checks and DepMag target and aggregate
analysis remain.

## Ownership collection — owner run, 2026-10-16

This section is appended after the run and records its provenance only.
The statements above describe the collection as it stood when each was
written and remain as written: the status line's "No corpus observation
has been admitted" and the coverage section's "Per-target ownership checks
and DepMag target and aggregate analysis remain" were true then, and the
run below is what followed them. Every calculated result of the run — its
counts of sessions, attempts, admissions, aggregates and checker runs, and
every figure derived from them — lives in the generated blocks of
`CORPUS-RESULTS.md` and in `docs/implementation/corpus-data/`, produced by
`internal/corpusreport` from the archive named here; none is repeated in
this section by hand.

### Archive and tools

The owner ran the accepted runner, `internal/corpusownership`, built from
the tools commit `09bfd0ffa32431d9c381cb6374277794c3d75a56`, against the
checkouts under `COLLECT_ROOT/checkouts` at the registered pins, with the
`depmag` of that commit built for `linux/amd64` inside the registered
image and the `scopecheck` of that commit on the host. The runner packed
its evidence store into `COLLECT_ROOT/runs/ownership-20261016T164700Z.tar.gz`,
one top-level directory `ownership/` holding `sessions/`, `attempts/`,
`aggregates/`, `configs/` and `comparisons/`, with a sidecar `.sha256`
stating its digest. The archive name, its expected SHA-256
`0b871d19e044d3a9da2ee907d34c2e1865f23f9237498c128e48214d512ce5b4`, the
tools commit and the admission and comparison session names were relayed by
the owner's brief of 2026-10-16; each was then verified against the
archive's bytes by the command, which computes every tool digest from the
archived executables (`CORPUS-RESULTS.md`, *Evidence*; `tools.tsv`). The
archive and the evidence store were read only; nothing in them was
changed, and the archive was never extracted.

### Stages

The run proceeded through the runner's stages in UTC order: a collect
session over every manifest target without configuration and an aggregate
session over every registered aggregate command without configuration; a
review session that drafted external-secrets' configuration within the
registration's ruling of 2026-10-13; configure sessions, each archiving one
configuration under the SHA-256 of its bytes with its evidence file; for
each configured repository, a collect session rerunning its targets under
its configuration and, where the repository has a registered aggregate
command, an aggregate session rerunning its aggregate under the same
configuration, each naming the same `-reason` (cert-manager, under §14.5's
exception, has no aggregate); a further review session; the admit session;
and the compare session. Every session's manifest is the embedded manifest
of the tools commit, which is the committed
`internal/corpusownership/manifest.json`. How many sessions of each stage
there are, with their names, is in the *Evidence* section of
`CORPUS-RESULTS.md`; `sessions.tsv` lists each with its flags and result.
The order above is the order of the sessions' recorded start times
(`sessions.tsv`, `started_utc`, read from each session's `session.json`):
every configure session started before the first configured collect
session. A session's name carries its start only to the second, so the
names alone do not give that order: two configure sessions and the first
configured collect session started within one second, and by name the
collect session sorts before them.

### Configurations and their approval

Each configuration is archived as the member
`ownership/configs/<digest>/config.json` of the archive, with its evidence
file `ownership/configs/<digest>/evidence.json` beside it, whose
`authority` field states what the configuration rests on. The authority
behind them is not of one kind. External-secrets' evidence file cites the
owner's ruling of 2026-10-13 under the registration's external-secrets
section, "Ownership configuration —
authorship **Ruled by the owner** (2026-10-13); need not established"
(`docs/implementation/CORPUS-REGISTRATION.md:#`); its bytes are the draft
the first review session wrote within that ruling's scope. The other
configurations rest on an approval the owner gave in the session
conversation of 2026-10-16, after reviewing a decisions file outside the
repository; their evidence files record that approval and say of it that
it "is not a citation to a committed owner brief". No committed
owner-authored approval exists for them. This entry is a dated relay citing
its archived evidence, the convention the registration follows for rulings
that reached it through session briefs; it records the relay and is not
itself the approval. Which repositories, under which digests, with which
declared rules, is in the *Configuration* section of `CORPUS-RESULTS.md`
and in `configs.tsv`; the scope of each configuration is what its archived
bytes declare, read from those bytes.

### Dispositions

The admit session read each target's latest attempt and listed the earlier
ones; the compare session ran the checker on every admitted application
target with an available aggregate and recorded a disposition for every
admitted target. The earlier attempts remain in the store and are listed,
with their purposes, in `attempts.tsv`. What the archive's dispositions
are, how each was authenticated, and what they report is in
`CORPUS-RESULTS.md`, which reconciles them with the target table above and
with the committed manifest.

## Correction, 2026-12-21: two citations into §14.4

Two citations above were read at `e025f2f`, the last commit to change this
file, and are now pinned there: the independent enumeration
(`spec/depmag_spec.md:3306–3314` at `e025f2f`) and the frozen expected sets
(`spec/depmag_spec.md:3294–3304` at `e025f2f`). At later commits the
specification grew above §14, and at `dfd94df` those line numbers fall in
§14.3. The text they cite is in §14.4 there: the independent enumeration at
lines 3452–3460, and the expected sets freezing at lines 3440–3450. The
claims they support are unchanged.
