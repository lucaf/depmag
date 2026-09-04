#!/bin/sh
# Human-side, vendor-neutral fast-forward acceptance gate.
set -eu

die() { echo "accept: $*" >&2; exit 1; }

# This gate runs as the owner, outside any sandbox, against a tree the
# candidate wrote. Repository hooks live in the shared Git directory and would
# run on checkout and on merge, so every Git command here disables them.
#
# `make check` still executes candidate-authored code by design: verifying a
# change means running its tests. Keeping the Makefile and the rest of the
# check infrastructure in AUTHORITY_PATHS below is what bounds that, and the
# gate remains a correctness check, not a containment boundary.
git() { command git -c core.hooksPath=/dev/null "$@"; }
[ $# -eq 2 ] || die "usage: $0 candidate/<name> <40-hex-tip>"

BRANCH=$1
TIP=$2
case "$BRANCH" in candidate/*) ;; *) die "branch must start with candidate/" ;; esac
[ "${#TIP}" -eq 40 ] || die "tip must be a full lowercase 40-hex commit"
case "$TIP" in
    *[!0-9a-f]*) die "tip must be a full lowercase 40-hex commit" ;;
esac

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || die "not in a Git repository"
GIT_DIR=$(git -C "$ROOT" rev-parse --absolute-git-dir)
COMMON_DIR=$(git -C "$ROOT" rev-parse --path-format=absolute --git-common-dir)
[ "$GIT_DIR" = "$COMMON_DIR" ] || die "run this from the main checkout"
[ "$(git -C "$ROOT" symbolic-ref --quiet --short HEAD)" = main ] || die "main checkout is not on main"
[ -z "$(git -C "$ROOT" status --porcelain)" ] || die "main checkout is not clean"
MAIN_SHA=$(git -C "$ROOT" rev-parse refs/heads/main)

REF=refs/heads/$BRANCH
git -C "$ROOT" show-ref --verify --quiet "$REF" || die "unknown candidate branch: $BRANCH"
[ "$(git -C "$ROOT" rev-parse "$REF")" = "$TIP" ] || die "candidate tip does not match approved SHA"
git -C "$ROOT" merge-base --is-ancestor refs/heads/main "$TIP" || die "candidate is not a fast-forward of main"

# Governance authority does not enter main through this gate. It is changed
# by the owner directly, outside governed candidate work.
AUTHORITY_PATHS="GOVERNANCE.md AGENTS.md CLAUDE.md .gitignore .mcp.json ai-governance .claude .codex Makefile .github spec go.mod go.sum go.work go.work.sum vendor"
git -C "$ROOT" diff --quiet refs/heads/main "$TIP" -- $AUTHORITY_PATHS || \
    die "candidate changes governance authority; apply governance changes directly as the owner"

# An accepted decision does not change through this gate. `docs/decisions/` is
# rank two in the authority order, above fixtures, tests and code, and until
# now nothing enforced it - the only thing between a candidate and the ledger
# was an instruction, which this contract says is never sufficient.
#
# It is deliberately not in AUTHORITY_PATHS above. That refusal would block
# adding a Proposed ADR, which is what the implementer role is told to do. It
# is also deliberately not in the launcher: the launcher refuses a candidate
# carrying modified governance because such a candidate runs under a policy
# that no longer matches main, and an ADR edit changes a record rather than
# the running policy. So this belongs at the gate and only at the gate.
#
# Scoped by content and listed recursively. Filename scoping was tried first
# and is bypassable four ways, all measured: a lowercase name, a
# subdirectory - a non-recursive listing shows the directory, whose name never
# matches - a `.markdown` extension, and a different prefix. Each introduced a
# record already marked Accepted and the gate took it.
#
# A file is a decision record if it carries a `**Status:**` line OR its name
# looks like an ADR in any case and any extension. Either alone leaves a hole:
# content alone lets a new `ADR-0005.md` whose header is malformed pass as
# not-a-record, and name alone is the four bypasses above. The union closes
# both, and the ledger's README is caught by neither, which is correct - it
# has no status line and is not named like a record.
#
# The template and the pending register do carry a status line. Neither parses
# as Accepted, so both stay editable and neither may be flipped to Accepted.
is_record() { # tree-ish, path
    [ "$(status_lines "$1" "$2")" != 0 ] && return 0
    case "${2##*/}" in [Aa][Dd][Rr]-[0-9]*) return 0 ;; esac
    return 1
}
LEDGER=docs/decisions
# Anchored on the ledger being readable rather than on a count: the set
# legitimately starts empty and grows, so a minimum would be wrong, but a
# listing that silently yields nothing would leave every decision unprotected.
#
# Absent is not the same as unreadable, and only the second is a refusal. A
# repository with no ledger yet has no accepted decision to protect - but it
# can still be handed one already marked accepted, so the second pass below
# runs either way.
LEDGER_ON_MAIN=$(git -C "$ROOT" cat-file -t "refs/heads/main:$LEDGER" 2>/dev/null || true)
case "$LEDGER_ON_MAIN" in
    tree) ;;
    "")   LEDGER_ON_MAIN=absent ;;
    *)    die "$LEDGER is a $LEDGER_ON_MAIN on main, not a directory; refusing rather than guessing" ;;
esac

# Empty when the status is absent or ambiguous, which is a refusal rather than
# a default: unmeasured is not the same as Proposed.
status_lines() {
    git -C "$ROOT" show "$1:$2" 2>/dev/null | grep -c '^\*\*Status:\*\*' || true
}

adr_status() {
    _found=$(git -C "$ROOT" show "$1:$2" 2>/dev/null \
        | sed -n 's/^\*\*Status:\*\*[[:space:]]*\([A-Za-z][A-Za-z]*\).*/\1/p')
    [ "$(printf '%s' "$_found" | grep -c .)" = 1 ] || return 1
    printf '%s' "$_found"
}

# Enumerated from main, not from the tip. A deleted Accepted ADR drops out of
# a tip-side listing and would pass in silence; driving from main makes
# deletion a refusal. A rename then falls out as two rules - the delete side
# trips the freeze, the add side trips "not born Accepted" - which together
# stop a rename laundering an accepted decision into a new filename.
#
# Walking the convenient tree instead of the authoritative one produced a
# wrong answer three times in this revision, so the choice is written down
# rather than remembered.
[ "$LEDGER_ON_MAIN" = absent ] || for adr in $(git -C "$ROOT" ls-tree -r --name-only refs/heads/main -- "$LEDGER/"); do
    # No status line at all is not a decision record; the ledger's own README
    # is the case. Two lines is a record whose status cannot be told apart,
    # which is a refusal - adr_status returns non-zero for both, so they are
    # separated here rather than conflated.
    is_record refs/heads/main "$adr" || continue
    main_status=$(adr_status refs/heads/main "$adr") || \
        die "cannot read the status of $adr on main; refusing rather than guessing"
    if [ "$main_status" = Accepted ]; then
        git -C "$ROOT" diff --quiet refs/heads/main "$TIP" -- "$adr" || \
            die "candidate changes $adr, which is Accepted on main. An accepted decision is changed by the owner directly, outside this gate."
        continue
    fi
    # Proposed and still present: the body may change, the status may not
    # become Accepted. Withdrawing a draft is left to the candidate.
    if git -C "$ROOT" cat-file -e "$TIP:$adr" 2>/dev/null; then
        # It was a record on main, so it must still read as one. Otherwise a
        # reformatted header would turn a tracked decision into something the
        # scan no longer recognises.
        tip_status=$(adr_status "$TIP" "$adr") || \
            die "$adr is a decision record on main and its status cannot be read at the candidate tip; refusing rather than guessing"
        [ "$tip_status" != Accepted ] || \
            die "candidate marks $adr Accepted. Only the owner accepts a decision, directly and outside this gate."
    fi
done

# A decision cannot be born accepted either.
for adr in $(git -C "$ROOT" ls-tree -r --name-only "$TIP" -- "$LEDGER/"); do
    if git -C "$ROOT" cat-file -e "refs/heads/main:$adr" 2>/dev/null; then continue; fi
    is_record "$TIP" "$adr" || continue
    new_status=$(adr_status "$TIP" "$adr") || \
        die "cannot read the status of the new $adr; refusing rather than guessing"
    [ "$new_status" != Accepted ] || \
        die "candidate adds $adr already marked Accepted. Only the owner accepts a decision, directly and outside this gate."
done

# A credential does not enter main through this gate either. Same shape of
# refusal as the one above, in the same place: this tip must not contain X.
#
# Only added lines are read, so removing a secret is not mistaken for
# introducing one, and commit messages are read too because a token pasted
# into one is as durable as a token in a file.
#
# The consequence of reading the diff is that a file Git treats as binary is
# invisible here: the diff says only that the files differ, so a credential
# inside one passes. Measured, with a plain-text control that is refused. This
# is a floor over text, not a guarantee over the tip.
#
# The match is never printed. Echoing a leaked credential into a terminal and
# a shell history repeats the mistake it just caught, and the location is
# enough to act on. For the same reason the pattern is matched against the
# text of a line only, never against the path in front of it.
#
# Every pattern is passed with `-e`. One of these begins with a dash, and
# without `-e` grep parses it as options: it then reports nothing and exits as
# though the input were clean. Measured while writing this, which is why the
# suite asserts each pattern still fires.
SECRET_PATTERNS='(^|[^A-Za-z0-9])sk-[A-Za-z0-9_-]{20,}
(^|[^A-Za-z0-9])eyJ[A-Za-z0-9_-]{20,}\.[A-Za-z0-9_-]{20,}
(^|[^A-Za-z0-9])gh[pousr]_[A-Za-z0-9]{30,}
(^|[^A-Za-z0-9])github_pat_[A-Za-z0-9_]{30,}
(^|[^A-Za-z0-9])AKIA[0-9A-Z]{16}([^0-9A-Z]|$)
(^|[^A-Za-z0-9])AIza[A-Za-z0-9_-]{30,}
(^|[^A-Za-z0-9])xox[baprs]-[A-Za-z0-9-]{10,}
-----BEGIN [A-Z ]*PRIVATE KEY-----'

TAB=$(printf '\t')
# `location<TAB>text`, one record per added line and per commit-message line.
# With -U0 there is no context, so the new-file line number advances only on
# an added line.
SCAN_RECORDS=$(
    git -C "$ROOT" diff -U0 refs/heads/main "$TIP" | awk -v OFS="$TAB" '
        /^\+\+\+ / { f = substr($0, 7); next }
        /^@@/ { match($0, /\+[0-9]+/); ln = substr($0, RSTART + 1, RLENGTH - 1) + 0; next }
        /^\+/ { print f ":" ln, substr($0, 2); ln++ }
    '
    git -C "$ROOT" log --format="%H%n%B" refs/heads/main.."$TIP" | awk -v OFS="$TAB" '
        /^[0-9a-f]{40}$/ { sha = $0; next }
        { print "commit message " substr(sha, 1, 12), $0 }
    '
) || die "cannot read the candidate for scanning"

printf '%s\n' "$SECRET_PATTERNS" | while IFS= read -r pattern; do
    [ -n "$pattern" ] || continue
    n=$(printf '%s\n' "$SCAN_RECORDS" | cut -f2- | grep -n -m1 -E -e "$pattern" | cut -d: -f1) || true
    [ -n "$n" ] || continue
    where=$(printf '%s\n' "$SCAN_RECORDS" | sed -n "${n}p" | cut -f1)
    echo "accept: candidate introduces a credential-shaped string at $where" >&2
    echo "  The match is not printed. Remove it and re-commit; a token-shaped" >&2
    echo "  string is not accepted into main." >&2
    exit 1
done || exit 1

# Acceptance depends on the branch and its commits, not on a worktree
# surviving. But uncommitted work in any worktree of this repository may be
# what the human believes they are accepting, and the approved tip does not
# contain it. Checking every worktree rather than the one whose branch matches
# also covers a detached candidate, which reports no branch at all.
#
# The listing is materialised first: as the last stage of a pipeline its
# failure would be invisible, and an empty listing reads as "everything is
# clean". The loop is fed by redirection so it runs in this shell and can
# refuse. Only worktrees that are this candidate are judged — by branch, and
# by HEAD so a detached one is still seen — so an unrelated stale worktree
# cannot block acceptance.
WORKTREES=$(git -C "$ROOT" worktree list --porcelain) || die "cannot list worktrees"
while IFS= read -r line; do
    case "$line" in
        "worktree "*) wt=${line#worktree } ;;
        *) continue ;;
    esac
    [ -d "$wt" ] || continue
    wt_head=$(git -C "$wt" rev-parse HEAD 2>/dev/null) || die "cannot inspect worktree $wt"
    wt_branch=$(git -C "$wt" symbolic-ref --quiet HEAD 2>/dev/null || true)
    if [ "$wt_branch" = "$REF" ] || [ "$wt_head" = "$TIP" ]; then
        wt_status=$(git -C "$wt" status --porcelain) || die "cannot inspect worktree $wt"
        [ -z "$wt_status" ] || \
            die "candidate worktree $wt has uncommitted changes not contained in the approved tip"
    fi
done <<GIT_WORKTREES
$WORKTREES
GIT_WORKTREES

# Verify a pristine checkout of the exact commit that will enter main, so
# ignored or stale artifacts in the candidate worktree cannot influence the
# verdict.
VERIFY_BASE=$(mktemp -d "${TMPDIR:-/tmp}/depmag-accept.XXXXXX") || die "cannot create verification directory"
VERIFY_WT=$VERIFY_BASE/wt
cleanup() {
    git -C "$ROOT" worktree remove --force "$VERIFY_WT" >/dev/null 2>&1 || true
    rm -rf "$VERIFY_BASE"
}
# A handler that only returns lets execution resume at the next statement, so
# a signal during verification would fall through to the commit point.
trap cleanup EXIT
trap 'cleanup; exit 130' HUP INT TERM
git -C "$ROOT" worktree add --detach "$VERIFY_WT" "$TIP" >&2
make -C "$VERIFY_WT" check || die "make check failed at approved tip"

# `make check` takes as long as the project's tests take, and `merge --ff-only`
# acts on whatever the main checkout holds at that moment. Re-establish every
# precondition immediately before the commit point, including the candidate
# binding: nothing above this line is still known to be true.
[ "$(git -C "$ROOT" symbolic-ref --quiet --short HEAD)" = main ] || die "main checkout left main during verification"
[ "$(git -C "$ROOT" rev-parse refs/heads/main)" = "$MAIN_SHA" ] || die "main moved during verification"
[ -z "$(git -C "$ROOT" status --porcelain)" ] || die "main checkout became dirty during verification"
[ "$(git -C "$ROOT" rev-parse "$REF")" = "$TIP" ] || die "candidate moved during verification"

git -C "$ROOT" merge --ff-only "$TIP"

# Past this point main has already moved, so a failure is reported as such
# rather than as a refusal.
[ "$(git -C "$ROOT" rev-parse HEAD)" = "$TIP" ] || die "main did not reach approved tip"
if [ -n "$(git -C "$ROOT" status --porcelain)" ]; then
    echo "accept: ACCEPTED $BRANCH at $TIP, but the main checkout is dirty" >&2
    exit 1
fi

echo "accepted $BRANCH at $TIP"
