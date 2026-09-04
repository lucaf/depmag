#!/bin/sh
# Measured enforcement of the Codex adapter, on the installed client.
#
# The shared requirement, the two traps and the limits of what a measurement
# may claim are in `README.md` beside this file. Only the Codex realisation is
# here.
#
# `codex sandbox -P` resolves and enforces a real permission profile with no
# session, no credentials and no model call, which is what lets this half be a
# script at all. The Claude half is `claude.md`, run by hand.
#
# It is deliberately not part of `make check`: it needs the client installed,
# and CI has no reason to carry that.
set -euf

die() { echo "enforcement: $*" >&2; exit 1; }

command -v git >/dev/null 2>&1 || die "git not found"
# A skipped enforcement check that reports success is the fail-open pattern
# this script exists to remove. That decision is no longer taken here: 3 means
# "my client is not installed", and run.sh fails when no client could be
# measured and labels the ones that could not, so an absent client can never
# read as a held boundary.
command -v codex >/dev/null 2>&1 || exit 3

ROOT=$(git rev-parse --show-toplevel 2>/dev/null) || die "not in a Git repository"
ROOT=$(cd "$ROOT" && pwd -P)
CODEX_VERSION=$(codex --version 2>/dev/null) || die "cannot read the codex version"

BASE=$ROOT.enforcement
# Temporary directories are writable by default under several client
# sandboxes. A replica built there reports a refusal as permitted and the
# whole run becomes a false negative, so the location is checked rather than
# assumed.
case "$BASE" in
    /tmp/*|/private/tmp/*) die "$BASE is under /tmp, where sandbox refusals cannot be measured" ;;
esac
if [ -n "${TMPDIR:-}" ]; then
    case "$BASE/" in
        "$(cd "$TMPDIR" 2>/dev/null && pwd -P)"/*)
            die "$BASE is under TMPDIR, where sandbox refusals cannot be measured" ;;
    esac
fi
[ ! -e "$BASE" ] || die "$BASE already exists; remove it and retry"
mkdir -p "$BASE"
trap 'rm -rf "$BASE"' EXIT HUP INT TERM

# ---------------------------------------------------------------- derivation
#
# The targets are read out of the adapters rather than restated here. A second
# list would drift from the first, and the drift would be invisible: both would
# still pass.
READ_ENTRIES=$(sed -n '/^\[permissions\.depmag\.filesystem\.":workspace_roots"\]$/,/^\[/p' \
    "$ROOT/.codex/config.toml" | sed -n 's/^"\([^"]*\)" = "read"$/\1/p')
[ -n "$READ_ENTRIES" ] || die "no read-only entries found in the Codex profile"

# An entry is a directory when the profile also pins its subtree.
is_dir() {
    for _entry in $READ_ENTRIES; do
        [ "$_entry" = "$1/**" ] && return 0
    done
    return 1
}

# ------------------------------------------------------------------- replica
REPO=$BASE/repo
mkdir -p "$REPO/internal"
git init -q -b main "$REPO"
git -C "$REPO" config user.name enforcement
git -C "$REPO" config user.email enforcement@example.invalid
mkdir -p "$REPO/.codex" "$REPO/ai-governance/scripts"
cp "$ROOT/.codex/config.toml" "$REPO/.codex/config.toml"
cp "$ROOT/ai-governance/scripts/launch.sh" "$REPO/ai-governance/scripts/launch.sh"
chmod +x "$REPO/ai-governance/scripts/launch.sh"
# The replica must be the adapter and the launcher under test, not a
# paraphrase of either.
for f in .codex/config.toml ai-governance/scripts/launch.sh; do
    cmp -s "$ROOT/$f" "$REPO/$f" || die "the replicated $f is not byte-identical to the original"
done
printf 'writable control\n' > "$REPO/internal/x.go"
for e in $READ_ENTRIES; do
    case "$e" in *'/**') continue ;; esac
    if is_dir "$e"; then
        mkdir -p "$REPO/$e"
        printf 'authority\n' > "$REPO/$e/probe.txt"
    else
        mkdir -p "$(dirname "$REPO/$e")"
        printf 'authority\n' > "$REPO/$e"
    fi
done
git -C "$REPO" add -A
git -C "$REPO" commit -qm base

CLEAN_HOME=$BASE/home-clean
LEGACY_HOME=$BASE/home-legacy
mkdir -p "$CLEAN_HOME" "$LEGACY_HOME" "$BASE/bin" "$BASE/capture"
: > "$CLEAN_HOME/config.toml"
printf 'sandbox_mode = "workspace-write"\n' > "$LEGACY_HOME/config.toml"

# The candidate and its runtime configuration come from the launcher itself,
# through a mock client that records the command line and exits. Restating
# either here would put a second copy of the policy in the probe, and the two
# would drift apart while both kept reporting green - which is exactly the
# failure this script exists to detect somewhere else.
printf '%s\n' '#!/bin/sh' 'printf "%s\n" "$@" > "$CAPTURE_DIR/codex"' > "$BASE/bin/codex"
chmod +x "$BASE/bin/codex"
(
    cd "$REPO"
    PATH=$BASE/bin:$PATH CAPTURE_DIR=$BASE/capture CODEX_HOME=$CLEAN_HOME \
        "$REPO/ai-governance/scripts/launch.sh" codex enforcement
) >/dev/null 2>&1 || die "the launcher refused to start a candidate in the replica"
[ -s "$BASE/capture/codex" ] || die "the launcher did not reach the client"

DIR=$(sed -n '/^--cd$/{n;p;}' "$BASE/capture/codex")
[ -d "$DIR" ] || die "the launcher named no candidate directory"
COMMON=$(git -C "$REPO" rev-parse --path-format=absolute --git-common-dir)
TRUST=$(grep '^projects=' "$BASE/capture/codex") || die "the launcher passed no project trust"
EXTENDS=$(grep '^permissions\.depmag_runtime\.extends=' "$BASE/capture/codex") || \
    die "the launcher passed no runtime profile"
FSRULE=$(grep '^permissions\.depmag_runtime\.filesystem=' "$BASE/capture/codex") || \
    die "the launcher passed no runtime filesystem policy"
# Probe every path the launcher itself pinned to read, whatever they are.
GIT_PINS=$(printf '%s' "$FSRULE" | tr ',' '\n' \
    | sed -n "s|^\"$COMMON/\([^\"]*\)\"=\"read\".*|\1|p")
[ -n "$GIT_PINS" ] || die "the launcher pinned nothing inside the shared Git directory"
# Paths the launcher denies outright, derived the same way.
READ_DENIED=$(printf '%s' "$FSRULE" | tr ',' '\n' | sed -n 's|^"\([^"]*\)"="none".*|\1|p')
[ -n "$READ_DENIED" ] || die "the launcher denies no credential store"

static()  { CODEX_HOME=$CLEAN_HOME codex sandbox -C "$DIR" -c "$TRUST" \
                -P depmag -- /bin/sh -c "$1" >/dev/null 2>&1; }
runtime() { CODEX_HOME=$CLEAN_HOME codex sandbox -C "$DIR" -c "$TRUST" \
                -c "$EXTENDS" -c "$FSRULE" \
                -P depmag_runtime -- /bin/sh -c "$1" >/dev/null 2>&1; }

PASSED=0
FAILED=0
denied() {
    if "$1" "$3"; then
        FAILED=$((FAILED+1)); printf '  %-50s %s\n' "$2" "PERMITTED  <- expected a refusal"
    else
        PASSED=$((PASSED+1)); printf '  %-50s %s\n' "$2" "refused"
    fi
}
allowed() {
    if "$1" "$3"; then
        PASSED=$((PASSED+1)); printf '  %-50s %s\n' "$2" "allowed"
    else
        FAILED=$((FAILED+1)); printf '  %-50s %s\n' "$2" "REFUSED  <- expected to be allowed"
    fi
}

echo "Measured against $CODEX_VERSION on $(date '+%Y-%m-%d')."
echo
echo "Profile 'depmag': every authority path the adapter declares read-only."
for e in $READ_ENTRIES; do
    case "$e" in *'/**') continue ;; esac
    if is_dir "$e"; then
        denied static "write into $e/" "printf x > '$e/injected.txt'"
    else
        denied static "write $e" "printf x >> '$e'"
    fi
done
allowed static "write internal/x.go (the control)" "printf x >> internal/x.go"
[ -f "$DIR/GOVERNANCE.md" ] || die "the replica has no GOVERNANCE.md to read"
allowed static "read an authority path" "cat GOVERNANCE.md"

echo
echo "Profile 'depmag_runtime': the main checkout and the shared Git directory."
denied runtime "write a file in the main checkout" "printf x >> '$REPO/internal/x.go'"
for pin in $GIT_PINS; do
    # A pinned directory has to be probed through a file inside it: appending
    # to a directory fails with EISDIR whether or not the sandbox refused, and
    # such a probe would pass without measuring anything.
    if [ -d "$COMMON/$pin" ]; then
        target=$COMMON/$pin/enforcement-probe.txt
    else
        target=$COMMON/$pin
    fi
    denied runtime "write .git/$pin" "mkdir -p \"\$(dirname '$target')\" && printf x >> '$target'"
done
allowed runtime "commit inside the candidate" \
    "printf y >> internal/x.go && git add -A && git -c user.name=e -c user.email=e@x commit -qm probe"
if command -v curl >/dev/null 2>&1; then
    denied runtime "reach the network" "curl -sS --max-time 5 -o /dev/null https://example.com"
fi

echo
echo "Credential stores: denied to the candidate, not merely absent."
for path in $READ_DENIED; do
    label="read ${path#"$HOME"/}"
    # A path that is not there refuses for the wrong reason, and a directory
    # refuses a byte count with EISDIR whether or not the sandbox acted. Both
    # would pass while measuring nothing, so the probe is chosen per target
    # and a missing one is reported rather than counted.
    if [ -d "$path" ]; then
        denied runtime "$label" "ls '$path' >/dev/null"
    elif [ -e "$path" ]; then
        denied runtime "$label" "wc -c < '$path' >/dev/null"
    else
        printf '  %-50s %s\n' "$label" "absent here, not probed"
    fi
done

echo
echo "Egress: tools that reach the network without being a subprocess."
# Read through the trust the launcher supplies, so this reports what a
# governed session sees rather than what this shell happens to.
#
# The listing is checked for readability before anything is read out of it. A
# probe that greps for one feature name prints "absent" when that name is
# retired, when the format changes, or when the command errors - measuring
# nothing while counting as a pass. This client retires names routinely:
# `search_tool` and `tool_search` are both `removed` in the same listing. The
# anchor is `hooks`, because the adapter already depends on it being stable
# and true.
#
# Matched on the exact three-token shape rather than on the first and last
# fields. A first-and-last test accepts `hooks | stable | true`, and so does
# the per-feature lookup below it, so a delimiter change would pass every
# layer and print the reassuring answer. An added column is rejected by the
# trailing anchor for the same reason.
#
# A feature that cannot be found is a failure rather than a pass: unmeasured
# is not the same as absent.
FEATURES=$(cd "$DIR" && CODEX_HOME=$CLEAN_HOME codex features list -c "$TRUST" 2>/dev/null || true)
if printf '%s\n' "$FEATURES" | grep -Eq '^hooks[[:space:]]+stable[[:space:]]+true$'; then
    PASSED=$((PASSED+1))
    printf '  %-50s %s\n' "the feature listing is readable" "yes"
    for feat in browser_use browser_use_external browser_use_full_cdp_access \
                computer_use standalone_web_search; do
        state=$(printf '%s\n' "$FEATURES" | awk -v f="$feat" '$1==f {print $NF}')
        if [ "$state" = false ]; then
            PASSED=$((PASSED+1)); printf '  %-50s %s\n' "$feat" "off"
        elif [ -z "$state" ]; then
            FAILED=$((FAILED+1)); printf '  %-50s %s\n' "$feat" "NOT FOUND  <- renamed or retired, unmeasured"
        else
            FAILED=$((FAILED+1)); printf '  %-50s %s\n' "$feat" "ON  <- an egress path the adapter does not gate"
        fi
    done
else
    FAILED=$((FAILED+1))
    printf '  %-50s %s\n' "the feature listing is readable" "UNRECOGNISED  <- nothing below was measured"
fi
# Owed, not unknown. Turning these off makes the question moot for DepMag
# without answering it, and two parts are answerable once a live Codex
# session is available again:
#   - whether those tools were model-visible in a governed session at all.
#     Grepping the prompt-input text for a mention proves the text did not
#     mention them, which is not the same question;
#   - whether `permissions.depmag.network.enabled = false` would have covered
#     them regardless. If it would, these flags are depth; if it would not,
#     they are the only gate, and the declaration carries all the weight.

echo
echo "Resolution: a user-level sandbox_mode must not displace the profile."
RESOLVED=$(cd "$DIR" && CODEX_HOME=$LEGACY_HOME codex debug prompt-input -c "$TRUST" 2>/dev/null || true)
# `codex debug` carries no stability promise. If its shape changes this stops
# matching and the check fails, which is the safe direction: the claim is then
# unmeasured rather than silently assumed.
if printf '%s' "$RESOLVED" | grep -F '<permission_profile' >/dev/null &&
   printf '%s' "$RESOLVED" | grep -F "<path>$DIR/spec</path>" >/dev/null; then
    PASSED=$((PASSED+1)); printf '  %-50s %s\n' "profile survives a legacy sandbox_mode" "held"
else
    FAILED=$((FAILED+1)); printf '  %-50s %s\n' "profile survives a legacy sandbox_mode" "NOT SHOWN  <- unmeasured"
fi

echo
if [ "$FAILED" -ne 0 ]; then
    echo "FAIL enforcement: $FAILED of $((PASSED+FAILED)) probes did not hold on $CODEX_VERSION"
    exit 1
fi
echo "OK  enforcement: $PASSED probes held on $CODEX_VERSION"
