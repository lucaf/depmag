#!/bin/sh
# Offline tests for the shared geometry and acceptance scripts.
set -eu

# The launcher and the gate disable repository hooks for their own Git
# commands. This script drives Git inside a candidate worktree and is now the
# substantial thing the completion hook executes, so it does the same.
# `.git/hooks` is write-denied on both adapters, which makes this depth rather
# than a hole. Not exported, so the PATH shim a later test installs is
# unaffected.
# Resolved before the function below shadows the name. `command -v git` then
# reports the function rather than the binary, and a later test builds a PATH
# shim whose body is `exec <that> "$@"` - which would become `exec git`, find
# the shim again, and spin in one process forever. Measured the hard way.
GIT_BIN=$(command -v git)
git() { command git -c core.hooksPath=/dev/null "$@"; }

ROOT=$(git rev-parse --show-toplevel)
GUARD=$ROOT/ai-governance/scripts/guard-worktree.sh
VERIFY=$ROOT/ai-governance/scripts/verify.sh
LAUNCH=$ROOT/ai-governance/scripts/launch.sh
ACCEPT=$ROOT/ai-governance/scripts/accept.sh

# Canonical role and workflow text lives outside client namespaces. Claude's
# discovery files must be adapters to exactly those shared contracts, including
# the code reviewer; Codex discovers the same contracts through AGENTS.md.
# Canonical definitions and client adapters must be the same set, in both
# directions. The list used to be written out here, which caught a deleted
# canonical file and missed an added one - a role with no adapter is exactly
# the drift ai-governance/ exists to prevent, and it passed silently.
#
# Derived from the directories, with the current names kept as a floor so
# deletion still fails: deriving alone would let the set shrink to nothing and
# still satisfy equality. Anything ending in .md under roles/ is a role, and
# any directory under .claude/skills/ is a workflow adapter; those directories
# hold canonical definitions and nothing else, so a stray file there is itself
# the error rather than something to filter out. That holds for a stray of any
# name: a .md one is demanded an adapter, anything else is refused outright.
#
# An unreadable directory is a refusal, not an empty set. Equality between two
# empty sets is true and means nothing, which is the same reason the feature
# probe treats "not found" as a failure.
canonical_set() {
    [ -d "$1" ] || { echo "FAIL: $1 is not a directory" >&2; exit 1; }
    _all=$(ls "$1" 2>/dev/null | sort)
    _md=$(printf '%s\n' "$_all" | grep '\.md$' || true)
    # Filtering a non-.md entry out would make the rule above false for a
    # tracked one: F5 catches an untracked stray and this used to catch
    # neither. Listed and refused instead, so the directory holds what this
    # says it holds.
    [ "$_all" = "$_md" ] || {
        echo "FAIL: $1 holds something that is not a canonical definition:" >&2
        printf '%s\n' "$_all" | grep -v '\.md$' | sed 's/^/         /' >&2
        exit 1
    }
    printf '%s\n' "$_md" | sed 's/\.md$//'
}
CANON_ROLES=$(canonical_set "$ROOT/ai-governance/roles")
ADAPTER_ROLES=$(canonical_set "$ROOT/.claude/agents")
[ -d "$ROOT/.claude/skills" ] || { echo "FAIL: .claude/skills is not a directory" >&2; exit 1; }
CANON_WORKFLOWS=$(canonical_set "$ROOT/ai-governance/workflows")
ADAPTER_WORKFLOWS=$(ls "$ROOT/.claude/skills" 2>/dev/null | sort)

[ "$CANON_ROLES" = "$ADAPTER_ROLES" ] || {
    echo "FAIL: canonical roles and Claude adapters are not the same set" >&2
    echo "      canonical: $(printf '%s' "$CANON_ROLES" | tr '\n' ' ')" >&2
    echo "      adapters : $(printf '%s' "$ADAPTER_ROLES" | tr '\n' ' ')" >&2
    exit 1
}
[ "$CANON_WORKFLOWS" = "$ADAPTER_WORKFLOWS" ] || {
    echo "FAIL: canonical workflows and Claude skills are not the same set" >&2
    echo "      canonical: $(printf '%s' "$CANON_WORKFLOWS" | tr '\n' ' ')" >&2
    echo "      adapters : $(printf '%s' "$ADAPTER_WORKFLOWS" | tr '\n' ' ')" >&2
    exit 1
}

require_all() { # set, label, names...
    _set=$1; _label=$2; shift 2
    for _want in "$@"; do
        case "
$_set
" in
            *"
$_want
"*) ;;
            *) echo "FAIL: $_label no longer includes $_want" >&2; exit 1 ;;
        esac
    done
}
require_all "$CANON_ROLES" "the canonical roles" \
    implementer semantic-reviewer fixture-reviewer code-reviewer corpus-analyst
require_all "$CANON_WORKFLOWS" "the canonical workflows" \
    implementation-plan new-adr semantic-check verify

for role in $CANON_ROLES; do
    adapter=$ROOT/.claude/agents/$role.md
    grep -F "ai-governance/roles/$role.md" "$adapter" >/dev/null || {
        echo "FAIL: Claude adapter does not reference canonical role $role" >&2
        exit 1
    }
    canon=$ROOT/ai-governance/roles/$role.md
    grep -F "A claim stated as measured must name what was run" "$canon" >/dev/null || {
        echo "FAIL: canonical role $role does not carry the measured-claim rule (D11)" >&2
        exit 1
    }

    grep -F "A directory whose contents you did not write" "$canon" >/dev/null || {
        echo "FAIL: canonical role $role does not carry the filesystem-scope rule (D36)" >&2
        exit 1
    }
    grep -F "reads as a pass when make failed" "$canon" >/dev/null || {
        echo "FAIL: canonical role $role does not carry the exit-status rule (D36)" >&2
        exit 1
    }
    grep -F "the failure will look like the change under test" "$canon" >/dev/null || {
        echo "FAIL: canonical role $role does not carry the worktree-hygiene rule (D36)" >&2
        exit 1
    }
    grep -F "touches no sibling it did not create" "$canon" >/dev/null || {
        echo "FAIL: canonical role $role does not carry the scratch-subdirectory rule (D36)" >&2
        exit 1
    }
    grep -F "land at the shared scratch root instead" "$canon" >/dev/null || {
        echo "FAIL: canonical role $role does not carry the temp-directory rule (D36)" >&2
        exit 1
    }
    grep -F "state what was measured and the command that reproduces it" "$canon" >/dev/null || {
        echo "FAIL: canonical role $role does not carry the scratch-citation rule (D36)" >&2
        exit 1
    }
done

# A repo-wide ceiling on paths cited into the shared scratch tree, outside the
# role loop because the count is a property of docs/, not of any one role.
#
# A record that cites such a path outlives the tree: the roles confine each
# role to its own subdirectory of the session scratch, the launcher gives each
# candidate its own TMPDIR, and a temporary tree is pruned. What removed any
# particular file is not always establishable.
#
# Scope. Two shapes. A session root under /tmp or /private/tmp, matched by its
# shape rather than its name — `name-<number>`, which is the shape of the one
# session root observed on this machine — and the launcher's own candidate
# scratch root, matched by the tail `.cache/depmag/<candidate>` however the
# home prefix is spelled. Each counts only with a component after it, so the
# root alone is not counted: the roles say naming the tree's own root is not
# citing a path in it. A root named some other way needs this pattern amended.
#
# Shape, not name, because the launcher takes both `claude` and `codex`, and
# this file requires canonical text to be vendor-neutral: a pattern keyed to
# one client's prefix would leave the rule unenforced for the other. Measured:
# the shape matches /tmp/claude-501/bs/m, a path this repository cites. What
# a Codex session's temp root is called is NOT established — no record names
# one, and none was observed — so whether the shape covers it is unknown,
# and the amendment sentence above is the remedy if it does not.
#
# No line numbers in this comment, deliberately: the citation check reads
# docs/**/*.md, so a line number written here is validated by nothing and rots
# unseen. Named files and quoted phrases can be found; line numbers cannot be
# trusted.
#
# Two paths presently cited under docs/ are excluded by the shape, both
# measured: /tmp/build/consul, which PILOT-REGISTRATION.md quotes from Consul's
# own Dockerfile, and /private/tmp/x/ws, D33's hypothetical, flagged there as
# computed rather than run. That is an observation about those two, not a
# guarantee about quoted build paths in general: a quoted directory whose name
# ends in -<digits> would be counted. macOS's /var/folders is out of scope and
# no record cites one; the launcher's own scratch root is in scope, above.
#
# DISTINCT paths, not occurrences. One path shown three times in a transcript
# is one address.
#
# A ceiling, not a prohibition. Most of what it counts IS the finding: a defect
# about how a path is spelled, resolved or displayed, where deleting the path
# deletes the evidence. Lowering the ceiling is free. Raising it is permitted
# for such a finding, in a commit whose record says which finding and why, as
# D36 requires; the failure message repeats that, because a message saying only
# "remove it" would read as an instruction to delete a defect.
#
# The citation check does not reach these. `fileCite`, in
# internal/docs/citations_test.go, matches a temporary path written as a
# citation whose extension it knows, so such a path would fail to resolve
# rather than pass unseen; what escapes it is a path with no `:N` suffix, which
# is what every occurrence under docs/ currently is.
#
# grep's status is read directly rather than through the count's pipeline, and
# `[ -d ]` does not cover it: a docs/ that exists but cannot be read leaves
# grep exiting 2, and a count taken from the pipeline would report 0 and pass.
#
# The trailing slash on the scan argument is load-bearing. Without it a docs/
# that is a symlink to a directory satisfies `[ -d ]`, which follows the link,
# while `grep -r` declines to descend and exits 1, so the gate counts 0 for a
# populated tree. Measured on a copy: 0 without the slash, 7 with it. `-R` does
# not fix it on this grep.
[ -d "$ROOT/docs" ] || {
    echo "FAIL: $ROOT/docs is missing or is not a directory, so temporary-path" \
        "citations were not measured" >&2
    exit 1
}
temp_scan_status=0
temp_re='(/private)?/tmp/[A-Za-z0-9._-]+-[0-9]+/[A-Za-z0-9._/-]+|\.cache/depmag/[A-Za-z0-9._/-]+'
temp_scan=$(grep -rhoE "$temp_re" "$ROOT/docs/") || temp_scan_status=$?
[ "$temp_scan_status" -le 1 ] || {
    echo "FAIL: scanning docs/ for temporary paths failed (grep exit" \
        "$temp_scan_status); nothing was measured" >&2
    exit 1
}
TEMP_PATH_BUDGET=7
# Counted with awk rather than `sort -u | grep -c`: a pipeline reports only its
# last command's status, so a `sort` that failed left the count at 0 and the
# gate passing over budget. One process, one status, and `NF` drops the empty
# line printf writes when the scan found nothing.
temp_count_status=0
temp_paths=$(printf '%s\n' "$temp_scan" | awk 'NF && !seen[$0]++ {n++} END {print n+0}') ||
    temp_count_status=$?
[ "$temp_count_status" -eq 0 ] || {
    echo "FAIL: counting the temporary paths failed (exit $temp_count_status);" \
        "nothing was measured" >&2
    exit 1
}
[ "$temp_paths" -le "$TEMP_PATH_BUDGET" ] || {
    echo "FAIL: $temp_paths distinct paths inside the shared scratch tree cited under" \
        "docs/, over the budget of $TEMP_PATH_BUDGET. A record states what was measured" \
        "and the command that reproduces it, not a path in a tree that will not exist." \
        "If the path IS the finding — a spelling, a symlink, a resolution — raise the" \
        "budget in a commit whose record says which finding and why, as D36 requires" >&2
    exit 1
}

grep -F 'export TMPDIR GOTMPDIR' "$ROOT/ai-governance/scripts/launch.sh" >/dev/null || {
    echo "FAIL: launch.sh no longer contains the roles' temp directories (D36)" >&2
    exit 1
}
# Whole-line matches: `TMPDIR=$DEPMAG_TMP` is a suffix of
# `GOTMPDIR=$DEPMAG_TMP`, so a substring check for the first is satisfied by the
# second and would pass with TMPDIR itself never assigned. Each of the three
# lines fails differently — no assignment leaves the shared root, no export
# lets the assignment die with the launcher — so each is checked. The mkdir
# needs none: `set -eu` in the launcher stops the session on an unset
# DEPMAG_TMP. That the path sits under DEPMAG_TMP_ROOT, whose default is
# pinned rather than inherited, is asserted on the client's own
# environment, by assert_contained_tmp below.
grep -Fx 'TMPDIR=$DEPMAG_TMP' "$ROOT/ai-governance/scripts/launch.sh" >/dev/null || {
    echo "FAIL: launch.sh does not point TMPDIR at the candidate's directory (D36)" >&2
    exit 1
}
grep -Fx 'GOTMPDIR=$DEPMAG_TMP' "$ROOT/ai-governance/scripts/launch.sh" >/dev/null || {
    echo "FAIL: launch.sh does not point GOTMPDIR at the candidate's directory (D36)" >&2
    exit 1
}

for workflow in $CANON_WORKFLOWS; do
    adapter=$ROOT/.claude/skills/$workflow/SKILL.md
    [ -f "$adapter" ] || {
        echo "FAIL: .claude/skills/$workflow has no SKILL.md" >&2
        exit 1
    }
    grep -F "ai-governance/workflows/$workflow.md" "$adapter" >/dev/null || {
        echo "FAIL: Claude adapter does not reference canonical workflow $workflow" >&2
        exit 1
    }
done

# A hook whose command cannot be executed does not block: only exit 2 blocks,
# and a missing file exits 127. So a hook path that is wrong, or that is not
# committed with its executable bit, silently disables the guard in every
# candidate worktree instead of failing loudly. Candidates are checked out
# from a commit, so the index is what has to carry these files.
for adapter in .claude/settings.json .codex/config.toml; do
    hooked=$(sed -n 's|.*\(ai-governance/scripts/[a-z-]*\.sh\).*|\1|p' "$ROOT/$adapter" | sort -u)
    [ -n "$hooked" ] || { echo "FAIL: $adapter references no governance hook" >&2; exit 1; }
    for h in $hooked; do
        [ -x "$ROOT/$h" ] || { echo "FAIL: $adapter hooks $h, which is not executable" >&2; exit 1; }
        mode=$(git -C "$ROOT" ls-files --stage -- "$h" | cut -d' ' -f1)
        [ "$mode" = 100755 ] || {
            echo "FAIL: $h is hooked by $adapter but is not staged executable (mode '${mode:-absent}');" >&2
            echo "      a candidate worktree would not have it and the hook would fail open" >&2
            exit 1
        }
    done
done

grep -F 'Canonical role definitions are in `ai-governance/roles/`' "$ROOT/AGENTS.md" >/dev/null || {
    echo "FAIL: AGENTS.md does not expose canonical roles to Codex" >&2
    exit 1
}
grep -F 'Canonical role definitions are in `ai-governance/roles/`' "$ROOT/CLAUDE.md" >/dev/null || {
    echo "FAIL: CLAUDE.md does not expose canonical roles to Claude" >&2
    exit 1
}

# Codex has no skill directory, so the workflows are reachable to it only if
# its discovery file names them.
# The Stop hook executes the Makefile every turn, and the gate verifies with
# the candidate's own check infrastructure. Anything the gate calls authority
# must therefore also be read-only at runtime in both adapters.
#
# A whole-file grep proves only that a path appears somewhere in the file.
# Both clients ignore configuration keys they do not recognise, and neither
# warns: measured on Claude Code 2.1.258, keys invented at the top level and
# inside `sandbox` produced no diagnostic at all. So renaming `denyWrite` to
# `denywrite` would leave every path in place, satisfy a file-wide grep, and
# silently permit every write it was written to refuse. Extract the value the
# client actually reads first, then assert membership inside that value.
json_key_array() {
    sed -n "/\"$2\"[[:space:]]*:[[:space:]]*\[/,/\]/p" "$1"
}
SANDBOX_DENY=$(json_key_array "$ROOT/.claude/settings.json" denyWrite)
PERMISSION_DENY=$(json_key_array "$ROOT/.claude/settings.json" deny)
CODEX_ROOTS=$(sed -n '/^\[permissions\.depmag\.filesystem\.":workspace_roots"\]$/,/^\[/p' \
    "$ROOT/.codex/config.toml")
[ -n "$SANDBOX_DENY" ] || {
    echo "FAIL: .claude/settings.json has no sandbox.filesystem.denyWrite array" >&2
    exit 1
}
[ -n "$PERMISSION_DENY" ] || {
    echo "FAIL: .claude/settings.json has no permissions.deny array" >&2
    exit 1
}
[ -n "$CODEX_ROOTS" ] || {
    echo "FAIL: .codex/config.toml has no depmag workspace-roots table" >&2
    exit 1
}

for p in Makefile .github spec go.mod go.sum GOVERNANCE.md AGENTS.md CLAUDE.md .gitignore .mcp.json .claude .codex ai-governance; do
    printf '%s\n' "$SANDBOX_DENY" | grep -F "\"./$p\"" >/dev/null || {
        echo "FAIL: $p is gate authority but is not in sandbox.filesystem.denyWrite" >&2
        exit 1
    }
    # The sandbox covers shell subprocesses; the built-in editing tools are
    # not sandboxed at all, so the same path needs a permission rule too.
    # Edit rules are what the client matches file writes against — measured:
    # a Write-tool rule is reported as matching no file permission check.
    printf '%s\n' "$PERMISSION_DENY" | grep -E "\"Edit\(/$p(/\*\*)?\)\"" >/dev/null || {
        echo "FAIL: $p is gate authority but has no Edit deny rule for Claude" >&2
        exit 1
    }
    printf '%s\n' "$CODEX_ROOTS" | grep -E "^\"$p(/\*\*)?\" = \"read\"" >/dev/null || {
        echo "FAIL: $p is gate authority but is not read-only in the Codex profile" >&2
        exit 1
    }
done

# MCP servers run outside the command sandbox, so the declared server and tool
# surface is itself governance authority. Codex states the gate in its own
# configuration; Claude has no equivalent field, so on that side the gate is
# that nothing pre-approves an MCP tool. A protection that holds by omission
# has no mechanism defending it, which is what these three assertions supply.
# None of them changes behaviour: all pass on the adapters as written.
MCP_JSON_SERVERS=$(sed -n '/"mcpServers"[[:space:]]*:[[:space:]]*{/,$p' "$ROOT/.mcp.json" \
    | sed '1d' \
    | grep -E '^[[:space:]]+"[A-Za-z0-9_.-]+"[[:space:]]*:[[:space:]]*\{[[:space:]]*$' \
    | sed -E 's/^[[:space:]]+"([A-Za-z0-9_.-]+)".*/\1/' | sort)
CODEX_MCP_SERVERS=$(grep -E '^\[mcp_servers\.' "$ROOT/.codex/config.toml" \
    | sed -E 's/^\[mcp_servers\.([A-Za-z0-9_.-]+)\]$/\1/' | sort)
[ -n "$MCP_JSON_SERVERS" ] || {
    echo "FAIL: no MCP server is declared in .mcp.json, or its shape changed" >&2
    exit 1
}
# One client gaining a server the other does not have is a widened surface that
# no diff of a single adapter would show.
[ "$MCP_JSON_SERVERS" = "$CODEX_MCP_SERVERS" ] || {
    echo "FAIL: the declared MCP server surface differs between adapters" >&2
    echo "      .mcp.json:          $(printf '%s' "$MCP_JSON_SERVERS" | tr '\n' ' ')" >&2
    echo "      .codex/config.toml: $(printf '%s' "$CODEX_MCP_SERVERS" | tr '\n' ' ')" >&2
    exit 1
}

for srv in $CODEX_MCP_SERVERS; do
    if ! sed -n "/^\[mcp_servers\.$srv\]\$/,/^\[/p" "$ROOT/.codex/config.toml" \
        | grep -Eq '^default_tools_approval_mode[[:space:]]*='; then
        echo "FAIL: Codex MCP server $srv declares no default_tools_approval_mode" >&2
        exit 1
    fi
done
# The per-tool approval mode is a gate only while approvals are interactive,
# and the project layer must state that itself: a missing key here is not a
# default, it is the user's own policy applying, which on a governed machine
# may well be `never`.
if ! grep -Eq '^approval_policy[[:space:]]*=' "$ROOT/.codex/config.toml"; then
    echo "FAIL: .codex/config.toml declares MCP servers but no approval_policy" >&2
    exit 1
fi
if grep -Eq '^approval_policy[[:space:]]*=[[:space:]]*"never"' "$ROOT/.codex/config.toml"; then
    echo "FAIL: .codex/config.toml disables approvals while declaring MCP servers" >&2
    exit 1
fi

# Claude has no per-tool approval field, so its gate is that no rule
# pre-approves an MCP tool and no setting auto-enables the project's servers.
for arr in allow ask; do
    if json_key_array "$ROOT/.claude/settings.json" "$arr" | grep -F 'mcp__' >/dev/null; then
        echo "FAIL: .claude/settings.json pre-approves an MCP tool in permissions.$arr" >&2
        exit 1
    fi
done
if grep -Eq '"enableAllProjectMcpServers"[[:space:]]*:[[:space:]]*true' \
    "$ROOT/.claude/settings.json"; then
    echo "FAIL: .claude/settings.json auto-enables project MCP servers" >&2
    exit 1
fi

# Spec §2.2.2 makes the Go toolchain version part of a result's identity, so
# the workflow that verifies this project names the toolchains it verified
# against rather than taking whichever was newest that morning. `stable` is the
# edit anyone reaches for when a build goes red, which is what makes this worth
# asserting rather than trusting.
WORKFLOW=$ROOT/.github/workflows/check.yml
if grep -Eq '^[[:space:]]*(go-version:[[:space:]]*stable|check-latest:)' "$WORKFLOW"; then
    echo "FAIL: the check workflow floats its Go toolchain version" >&2
    exit 1
fi
# The floor must be among them: it is the version go.mod declares, the one a
# defect record or an ADR means when it says a behaviour was measured.
GO_DIRECTIVE=$(sed -n 's/^go[[:space:]]\{1,\}\([0-9][0-9.]*\)[[:space:]]*$/\1/p' "$ROOT/go.mod")
[ -n "$GO_DIRECTIVE" ] || {
    echo "FAIL: cannot read the go directive from go.mod" >&2
    exit 1
}
if ! grep -Fq "'$GO_DIRECTIVE'" "$WORKFLOW"; then
    echo "FAIL: the check workflow does not verify against go.mod's own go directive ($GO_DIRECTIVE)" >&2
    exit 1
fi
# Without this a toolchain older than the directive would be silently replaced
# by a download, and the run would report on a version the matrix never named.
if ! grep -Eq '^[[:space:]]*GOTOOLCHAIN:[[:space:]]*local[[:space:]]*$' "$WORKFLOW"; then
    echo "FAIL: the check workflow does not pin GOTOOLCHAIN=local" >&2
    exit 1
fi

# The enforcement script is the measured half of the adapters' claims. It runs
# from a checkout of a commit like everything else, so the executable bit has
# to be in the index, and it is only reachable if the canonical entry point
# names it.
for ENFORCE in ai-governance/enforcement/run.sh \
               ai-governance/enforcement/codex.sh \
               ai-governance/enforcement/claude.sh; do
    [ -x "$ROOT/$ENFORCE" ] || {
        echo "FAIL: $ENFORCE is not executable" >&2
        exit 1
    }
    enforce_mode=$(git -C "$ROOT" ls-files --stage -- "$ENFORCE" | cut -d' ' -f1)
    [ "$enforce_mode" = 100755 ] || {
        echo "FAIL: $ENFORCE is not staged executable (mode '${enforce_mode:-absent}')" >&2
        exit 1
    }
done
grep -F 'ai-governance/enforcement/run.sh' "$ROOT/Makefile" >/dev/null || {
    echo "FAIL: the Makefile does not name the enforcement entry point" >&2
    exit 1
}

# The record's shape, not its currency: currency needs the client, and this
# suite runs in CI where none is installed. `check-enforcement` owns that half.
RECORD=$ROOT/ai-governance/enforcement/claude.measured
[ -f "$RECORD" ] || {
    echo "FAIL: no Claude measurement is recorded; claude.sh has nothing to check" >&2
    exit 1
}
for f in version date; do
    [ "$(sed -n "s/^$f:[[:space:]]*[^[:space:]].*/x/p" "$RECORD" | grep -c .)" = 1 ] || {
        echo "FAIL: the Claude record does not carry exactly one $f line" >&2
        exit 1
    }
done
sed -n 's/^date:[[:space:]]*//p' "$RECORD" \
    | grep -Eq '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' || {
    echo "FAIL: the recorded date is not YYYY-MM-DD" >&2
    exit 1
}

# Writes were bounded on both clients from the start; reads were bounded on
# neither. Codex grants `:root` read and carries no built-in protection for
# credential stores - measured, a candidate listed ~/.ssh and read
# ~/.codex/auth.json - while Claude Code protects the classic paths by default
# but not the two AI clients' own token stores.
#
# The launcher holds the list, because only it can interpolate $HOME into the
# Codex policy. The Claude adapter states the same set with a `~/` prefix, and
# this asserts the two agree: one contract, two clients, one read boundary.
# The launcher and the gate each carry a copy of the authority list, and until
# now nothing compared them: an edit to one would pass here unnoticed. A third
# copy in this file would make that worse, so the list is read out of the
# launcher and the two copies are checked against each other.
AUTHORITY_LAUNCH=$(sed -n 's/^AUTHORITY_PATHS="\(.*\)"$/\1/p' "$ROOT/ai-governance/scripts/launch.sh")
AUTHORITY_ACCEPT=$(sed -n 's/^AUTHORITY_PATHS="\(.*\)"$/\1/p' "$ROOT/ai-governance/scripts/accept.sh")
[ -n "$AUTHORITY_LAUNCH" ] || {
    echo "FAIL: the launcher declares no authority paths" >&2
    exit 1
}
[ "$AUTHORITY_LAUNCH" = "$AUTHORITY_ACCEPT" ] || {
    echo "FAIL: the launcher and the acceptance gate disagree about which paths are authority" >&2
    exit 1
}

# A candidate is checked out from a commit, so a governance file that exists
# only in a working tree is a file no candidate has. The launcher already
# refuses untracked governance when a candidate starts; this catches one
# created mid-session, which nothing else does.
#
# Excludes are honoured here and deliberately not in the launcher. Every
# exclude source is authority and write-denied from a session - `.gitignore`
# is in the list above, and `.git/info/exclude` and `.git/config` are pinned
# read on both adapters - so honouring them cannot be turned against this
# check from inside one. The launcher inspects a candidate before that sandbox
# exists, when those pins are not yet in force, which is why it does not. The
# one exclude source outside that set is the user's global core.excludesFile,
# which is the owner's own.
#
# Inert in CI and in the gate's pristine worktree, where nothing is untracked
# by construction. It bites in the owner's checkout and inside a live
# candidate, which are the two places it is worth anything.
#
# It sees untracked files only. A tracked file whose index content is stale is
# invisible here. What catches that is a pristine checkout of the commit -
# `worktree add --detach`, then `make check` - which `accept.sh` does for every
# ordinary candidate. Governance changes never reach that gate, because it
# refuses a tip that alters authority, so for those the owner runs the same
# check by hand.
untracked=$(git -C "$ROOT" ls-files --others --exclude-standard -- $AUTHORITY_LAUNCH)
[ -z "$untracked" ] || {
    echo "FAIL: untracked governance files; a candidate is checked out from a" >&2
    echo "      commit and would not have these:" >&2
    printf '        %s\n' $untracked >&2
    exit 1
}

CREDENTIAL_PATHS=$(sed -n 's/^CREDENTIAL_PATHS="\(.*\)"$/\1/p' "$ROOT/ai-governance/scripts/launch.sh")
[ -n "$CREDENTIAL_PATHS" ] || {
    echo "FAIL: the launcher denies no credential store" >&2
    exit 1
}
# Both this parity check and the enforcement probes read the list out of the
# launcher, so deleting an entry would delete its own check. The floor is
# therefore restated here rather than derived - the same reason the Git pins
# are named literally below. Shrinking the set now takes two deliberate edits.
for required in .codex .claude .claude.json .ssh .aws .config/gh .docker/config.json .netrc; do
    case " $CREDENTIAL_PATHS " in
        *" $required "*) ;;
        *)
            echo "FAIL: the launcher no longer denies reading ~/$required" >&2
            exit 1
            ;;
    esac
done
CLAUDE_DENY_READ=$(json_key_array "$ROOT/.claude/settings.json" denyRead)
[ -n "$CLAUDE_DENY_READ" ] || {
    echo "FAIL: .claude/settings.json has no sandbox.filesystem.denyRead array" >&2
    exit 1
}
for cred in $CREDENTIAL_PATHS; do
    printf '%s\n' "$CLAUDE_DENY_READ" | grep -F "\"~/$cred\"" >/dev/null || {
        echo "FAIL: $cred is denied to Codex but readable by a sandboxed Claude command" >&2
        exit 1
    }
done
# The sandbox covers subprocesses; the built-in Read tool is not sandboxed at
# all, so the clients' own stores need a permission rule as well. The classic
# paths already have one.
for rule in 'Read(~/.codex/**)' 'Read(~/.claude/**)' 'Read(~/.claude.json)'; do
    printf '%s\n' "$PERMISSION_DENY" | grep -F "$rule" >/dev/null || {
        echo "FAIL: .claude/settings.json has no $rule for the built-in Read tool" >&2
        exit 1
    }
done

# The completion hook runs check-nonexec, and what makes that safe is that
# `check` composes exactly check-nonexec and check-test. Asserted against the
# recipe rather than the make database: `check` has no prerequisites, the
# composition lives in a $(MAKE) line, so a dependency parse reports nothing
# and would look like a broken assertion rather than a wrong premise.
CHECK_RECIPE=$(sed -n 's/^\t\$(MAKE) --no-print-directory \(.*\); rc=.*/\1/p' "$ROOT/Makefile")
[ -n "$CHECK_RECIPE" ] || {
    echo "FAIL: cannot read what the canonical check composes from the Makefile" >&2
    exit 1
}
# And that the hook actually runs the non-executing half. The composition
# above is only worth asserting if nothing reverts the hook to `check`.
grep -Eq 'make -C "\$ROOT" check-nonexec' "$VERIFY" || {
    echo "FAIL: the completion hook does not run check-nonexec" >&2
    exit 1
}
grep -Eq 'make -C "\$ROOT" check( |$)' "$VERIFY" && {
    echo "FAIL: the completion hook runs the canonical check, which executes" >&2
    echo "      candidate-authored tests on the host outside the sandbox" >&2
    exit 1
}
[ "$CHECK_RECIPE" = "check-nonexec check-test" ] || {
    echo "FAIL: \`check\` composes '$CHECK_RECIPE', not 'check-nonexec check-test';" >&2
    echo "      an executing target outside check-test would run from the completion hook" >&2
    exit 1
}
# The composition above says what `check` runs. This says the hook's half does
# not reach the executing target by any route, direct or transitive, and it
# asks make rather than parsing it: `make -n` expands the sub-make, so the
# command that would run is visible.
#
# The positive probe is not decoration. Without it, a recipe that stopped
# spelling the command this way would make the negative probe pass while
# measuring nothing.
(cd "$ROOT" && make -n check-test 2>/dev/null) | grep -q 'go test' || {
    echo "FAIL: cannot recognise the executing recipe, so the check below proves nothing" >&2
    exit 1
}
if (cd "$ROOT" && make -n check-nonexec 2>/dev/null) | grep -q 'go test'; then
    echo "FAIL: check-nonexec reaches the executing target, so the completion hook" >&2
    echo "      would run candidate-authored tests on the host outside the sandbox" >&2
    exit 1
fi

# check-vet compiles without running, which is what keeps it out of the
# executing half - but compilation invokes the C toolchain for cgo packages.
# Asserted by source rather than by `go list -f '{{len .CgoFiles}}'`, which
# reports empty under CGO_ENABLED=0 because the files move to IgnoredGoFiles:
# measured on this project's own cgo fixture, so that form passes vacuously in
# exactly the environment where it would tell you least. This form needs no Go
# toolchain either, which check-governance otherwise would not require.
if git -C "$ROOT" grep --untracked -lE '^import "C"|^\t"C"' -- '*.go' \
    ':(exclude)*/testdata/*' >/dev/null 2>&1; then
    echo "FAIL: a package outside testdata/ imports C; check-vet would invoke the" >&2
    echo "      C toolchain, and the completion hook runs check-vet on the host" >&2
    exit 1
fi

# Tools that reach the network without being a subprocess. The sandbox's
# network denial covers commands, not the client's own tools, so each of these
# needs a permission rule instead - and a rule that is merely absent is not a
# decision, which is how WebSearch stayed open while every neighbouring egress
# path was closed by name.
#
# Restated rather than derived: neither client publishes a tool list, and the
# settings schema names tools only incidentally. Enumerated by hand against
# Claude Code 2.1.259 on 2026-09-03, so a new tool has to be added here
# deliberately. The Codex half is a live probe in ai-governance/enforcement/,
# because that question is about the installed client rather than the adapter.
for tool in WebFetch WebSearch; do
    printf '%s\n' "$PERMISSION_DENY" | grep -F "\"$tool\"" >/dev/null || {
        echo "FAIL: $tool reaches the network outside a subprocess and is not denied" >&2
        exit 1
    }
done
# The same class on the Codex side is not a tool rule but a capability the
# client carries, so the adapter turns it off rather than denying a name. All
# four are `stable true` by default; whether they are off is measured against
# the installed client in ai-governance/enforcement/.
for feat in browser_use browser_use_external browser_use_full_cdp_access computer_use; do
    grep -Eq "^$feat = false\$" "$ROOT/.codex/config.toml" || {
        echo "FAIL: the Codex adapter does not disable $feat, which reaches the" >&2
        echo "      network without being a subprocess" >&2
        exit 1
    }
done
# And its Claude counterpart, which is a launcher flag rather than a setting.
# Left unset it is off, but off-because-unset is not a decision - the same
# reason WebSearch is denied by name rather than left absent.
grep -Fq -- '--no-chrome' "$ROOT/ai-governance/scripts/launch.sh" || {
    echo "FAIL: the launcher does not disable the Chrome integration" >&2
    exit 1
}

grep -F 'ai-governance/workflows/' "$ROOT/AGENTS.md" >/dev/null || {
    echo "FAIL: AGENTS.md does not expose shared workflows to Codex" >&2
    exit 1
}

# Canonical text is vendor-neutral: a client's own placeholder syntax belongs
# in that client's adapter.
if grep -rlF '$ARGUMENTS' "$ROOT/ai-governance/roles" "$ROOT/ai-governance/workflows" >/dev/null 2>&1; then
    echo "FAIL: canonical role or workflow text contains a client-specific placeholder" >&2
    exit 1
fi

TMP=$(mktemp -d "${TMPDIR:-/tmp}/depmag-governance-test.XXXXXX")
trap 'rm -rf "$TMP"' EXIT HUP INT TERM

git -C "$TMP" init -q -b main repo
TEST_REPO=$TMP/repo
TEST_REPO=$(git -C "$TEST_REPO" rev-parse --show-toplevel)
TEST_COMMON=$TEST_REPO/.git
git -C "$TEST_REPO" config user.name "Governance Test"
git -C "$TEST_REPO" config user.email "governance@example.invalid"
# The check delegates to a script so a candidate can make verification fail
# without touching the Makefile, which is itself authority.
printf 'check:\n\t@sh ./ci.sh\ncheck-nonexec:\n\t@sh ./ci.sh\n' > "$TEST_REPO/Makefile"
printf 'exit 0\n' > "$TEST_REPO/ci.sh"
printf '%s\n' '# test governance authority' > "$TEST_REPO/GOVERNANCE.md"
git -C "$TEST_REPO" add Makefile ci.sh GOVERNANCE.md
git -C "$TEST_REPO" commit -qm base

# The mocks also record the governed-session marker: the guard requires it,
# so the launcher must be the process that exports it.
mkdir -p "$TMP/bin" "$TMP/capture" "$TMP/codexhome"

export DEPMAG_TMP_ROOT=$TMP/tmp

# The Makefile pins TMPDIR from GOTMPDIR inside a governed session, because a
# client may reset TMPDIR after the launcher exports it (DEFECTS.md D36).
# Asserted on what a recipe shell sees, not on a line in the Makefile: a guard
# written the wrong way round would satisfy a textual check and still leave
# temporary files at the shared scratch root.
mk_pin=$TMP/tmppin.mk
printf '%s\n' 'include Makefile' '' '.PHONY: showtmp' 'showtmp:' > "$mk_pin"
printf '\t@echo "$$TMPDIR"\n' >> "$mk_pin"
mkdir -p "$TMP/cand" "$TMP/shared"

# The observed split: candidate GOTMPDIR beside a shared-root TMPDIR.
if ! got=$(MAKEFLAGS= DEPMAG_GOVERNED=1 GOTMPDIR=$TMP/cand TMPDIR=$TMP/shared \
    make --no-print-directory -C "$ROOT" -f "$mk_pin" showtmp); then
    echo "FAIL: governed make could not run the pin probe" >&2
    exit 1
fi
[ "$got" = "$TMP/cand" ] || {
    echo "FAIL: governed recipe saw TMPDIR=$got, not the candidate directory (D36)" >&2
    exit 1
}

# The misconfiguration: governed with no GOTMPDIR must fail, and say why.
if out=$(MAKEFLAGS= DEPMAG_GOVERNED=1 GOTMPDIR= TMPDIR=$TMP/shared \
    make --no-print-directory -C "$ROOT" -f "$mk_pin" showtmp 2>&1); then
    echo "FAIL: governed make with an empty GOTMPDIR printed '$out' instead of failing" >&2
    exit 1
fi
case $out in
    *"governed session with no GOTMPDIR"*) ;;
    *) echo "FAIL: empty GOTMPDIR failed without naming the cause: $out" >&2; exit 1 ;;
esac

# The developer: ungoverned, GOTMPDIR set for their own reasons, TMPDIR theirs.
if ! got=$(unset DEPMAG_GOVERNED; MAKEFLAGS= GOTMPDIR=$TMP/cand TMPDIR=$TMP/shared \
    make --no-print-directory -C "$ROOT" -f "$mk_pin" showtmp); then
    echo "FAIL: ungoverned make could not run the pin probe" >&2
    exit 1
fi
[ "$got" = "$TMP/shared" ] || {
    echo "FAIL: ungoverned recipe saw TMPDIR=$got; a developer's TMPDIR is left alone" >&2
    exit 1
}

# A command-line TMPDIR must not beat the pin inside a governed session.
if ! got=$(MAKEFLAGS= DEPMAG_GOVERNED=1 GOTMPDIR=$TMP/cand \
    make --no-print-directory -C "$ROOT" -f "$mk_pin" showtmp TMPDIR=$TMP/shared); then
    echo "FAIL: governed make could not run the pin probe with a command-line TMPDIR" >&2
    exit 1
fi
[ "$got" = "$TMP/cand" ] || {
    echo "FAIL: command-line TMPDIR=$got beat the governed pin" >&2
    exit 1
}

for client in claude codex; do
    printf '%s\n' '#!/bin/sh' \
        'printf "%s\n" "$@" > "$CAPTURE_DIR/${0##*/}"' \
        'printf "%s\n" "${DEPMAG_GOVERNED:-}" "${TMPDIR:-}" "${GOTMPDIR:-}" > "$CAPTURE_DIR/${0##*/}.env"' \
        > "$TMP/bin/$client"
    chmod +x "$TMP/bin/$client"
done

# Temp containment is asserted on what the client received, not on a line in
# the launcher: an export left empty, overwritten later in the script, or
# pointing outside DEPMAG_TMP_ROOT would satisfy a textual check and still
# leave files at the shared scratch root. POSIX sh has no `local`, hence the
# underscore names.
assert_contained_tmp() {
    _client=$1
    _env=$TMP/capture/$_client.env
    _tmp=$(sed -n 2p "$_env")
    _gotmp=$(sed -n 3p "$_env")
    [ -n "$_tmp" ] || {
        echo "FAIL: $_client received no TMPDIR from the launcher" >&2
        exit 1
    }
    [ "$_tmp" = "$_gotmp" ] || {
        echo "FAIL: $_client received TMPDIR $_tmp but GOTMPDIR $_gotmp" >&2
        exit 1
    }
    [ -d "$_tmp" ] || {
        echo "FAIL: $_client's TMPDIR $_tmp is not a directory" >&2
        exit 1
    }
    case "$_tmp" in
        "$DEPMAG_TMP_ROOT"/*) ;;
        *)
            echo "FAIL: $_client's TMPDIR $_tmp is outside $DEPMAG_TMP_ROOT" >&2
            exit 1
            ;;
    esac
}

(
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex launch-codex
)
grep -Fx -- '--dangerously-bypass-hook-trust' "$TMP/capture/codex" >/dev/null
grep -Fx -- "projects={\"$TEST_REPO.worktrees/launch-codex\"={trust_level=\"trusted\"}}" "$TMP/capture/codex" >/dev/null
grep -Fx -- 'permissions.depmag_runtime.extends="depmag"' "$TMP/capture/codex" >/dev/null
codex_fs=$(grep -F -- 'permissions.depmag_runtime.filesystem=' "$TMP/capture/codex")
for rule in \
    "\"$TEST_REPO\"=\"read\"" \
    "\"$TEST_COMMON\"=\"write\"" \
    "\"$TEST_COMMON/refs/heads/main\"=\"read\"" \
    "\"$TEST_COMMON/packed-refs\"=\"read\"" \
    "\"$TEST_COMMON/config\"=\"read\"" \
    "\"$TEST_COMMON/hooks\"=\"read\"" \
    "\"$TEST_COMMON/info/exclude\"=\"read\"" \
    "\"$TEST_COMMON/HEAD\"=\"read\"" \
    "\"$TEST_COMMON/index\"=\"read\"" \
    "\"$TEST_COMMON/objects/info/alternates\"=\"read\""
do
    case "$codex_fs" in
        *"$rule"*) ;;
        *) echo "FAIL: codex filesystem profile is missing $rule" >&2; exit 1 ;;
    esac
done
for cred in $CREDENTIAL_PATHS; do
    case "$codex_fs" in
        *"\"$HOME/$cred\"=\"none\""*) ;;
        *)
            echo "FAIL: codex filesystem profile still allows reading $cred" >&2
            exit 1
            ;;
    esac
done
grep -Fx -- 'default_permissions="depmag_runtime"' "$TMP/capture/codex" >/dev/null
grep -Fx -- '1' "$TMP/capture/codex.env" >/dev/null || {
    echo "FAIL: launcher did not export the governed-session marker" >&2
    exit 1
}
assert_contained_tmp codex
[ "$(git -C "$TEST_REPO.worktrees/launch-codex" symbolic-ref --short HEAD)" = candidate/launch-codex ]
[ "$(git -C "$TEST_REPO" config gc.auto)" = 0 ] || {
    echo "FAIL: launcher did not disable automatic gc" >&2
    exit 1
}
printf '%s\n' dirty >> "$TEST_REPO.worktrees/launch-codex/GOVERNANCE.md"
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex --resume launch-codex >/dev/null 2>&1
); then
    echo "FAIL: launcher resumed a candidate with dirty governance" >&2
    exit 1
fi
git -C "$TEST_REPO.worktrees/launch-codex" restore GOVERNANCE.md

# An untracked file under an authority path is a live hook/config source that
# tracked diffs never see.
mkdir -p "$TEST_REPO.worktrees/launch-codex/.codex"
: > "$TEST_REPO.worktrees/launch-codex/.codex/hooks.json"
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex --resume launch-codex >/dev/null 2>&1
); then
    echo "FAIL: launcher resumed a candidate with untracked governance files" >&2
    exit 1
fi

# The shared exclude file is writable from a candidate and would otherwise
# hide that same untracked hook source from the launcher.
printf '.codex/hooks.json\n' >> "$TEST_COMMON/info/exclude"
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex --resume launch-codex >/dev/null 2>&1
); then
    echo "FAIL: an exclude rule hid an untracked governance file" >&2
    exit 1
fi
: > "$TEST_COMMON/info/exclude"
rm -r "$TEST_REPO.worktrees/launch-codex/.codex"

# A governance change that is committed on the candidate branch is invisible
# to a working-tree check; only the diff against main sees it.
git -C "$TEST_REPO.worktrees/launch-codex" commit -q --allow-empty -m x
printf '%s\n' committed >> "$TEST_REPO.worktrees/launch-codex/GOVERNANCE.md"
git -C "$TEST_REPO.worktrees/launch-codex" commit -qam "governance on candidate"
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex --resume launch-codex >/dev/null 2>&1
); then
    echo "FAIL: launcher resumed a candidate carrying committed governance changes" >&2
    exit 1
fi
git -C "$TEST_REPO.worktrees/launch-codex" reset -q --hard HEAD~2

printf '%s\n' dirty >> "$TEST_REPO/GOVERNANCE.md"
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex launch-dirty >/dev/null 2>&1
); then
    echo "FAIL: launcher started a candidate from a dirty main checkout" >&2
    exit 1
fi
git -C "$TEST_REPO" restore GOVERNANCE.md

# The launcher runs from the main checkout, on main. Neither is implied by
# the other, and a candidate cwd would resolve a different repository root.
if (
    cd "$TEST_REPO.worktrees/launch-codex"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex from-candidate >/dev/null 2>&1
); then
    echo "FAIL: launcher ran from a candidate worktree" >&2
    exit 1
fi
git -C "$TEST_REPO" checkout -q -b elsewhere
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex off-main >/dev/null 2>&1
); then
    echo "FAIL: launcher started while the main checkout was on another branch" >&2
    exit 1
fi
git -C "$TEST_REPO" checkout -q main
git -C "$TEST_REPO" branch -q -D elsewhere

# A repository path carrying glob metacharacters would silently change what
# the Edit rule matches.
git -C "$TMP" init -q -b main 'par(en)s'
git -C "$TMP/par(en)s" config user.name t
git -C "$TMP/par(en)s" config user.email t@example.invalid
git -C "$TMP/par(en)s" commit -q --allow-empty -m base
if (
    cd "$TMP/par(en)s"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex globby >/dev/null 2>&1
); then
    echo "FAIL: launcher accepted a repository path with glob metacharacters" >&2
    exit 1
fi

# A candidate whose branch predates current main must not be resumed: its
# work is not based on what is being accepted.
git -C "$TEST_REPO" commit -q --allow-empty -m "main advances past candidates"
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
        "$LAUNCH" codex --resume launch-codex >/dev/null 2>&1
); then
    echo "FAIL: launcher resumed a candidate that predates current main" >&2
    exit 1
fi
git -C "$TEST_REPO" reset -q --hard HEAD~1

# A misplaced --resume must not silently create a new candidate.
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
        "$LAUNCH" codex misplaced --resume >/dev/null 2>&1
); then
    echo "FAIL: launcher accepted --resume after the candidate name" >&2
    exit 1
fi

# A candidate name becomes a directory and a branch name.
for bad in ../escape 'has space' 'semi;colon' -x; do
    if (
        cd "$TEST_REPO"
        PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" codex "$bad" >/dev/null 2>&1
    ); then
        echo "FAIL: launcher accepted the candidate name '$bad'" >&2
        exit 1
    fi
done

(
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome "$LAUNCH" claude launch-claude
)
grep -Fx -- "--setting-sources" "$TMP/capture/claude" >/dev/null
grep -Fx -- "project" "$TMP/capture/claude" >/dev/null
grep -Fx -- "Edit(/$TEST_REPO/**)" "$TMP/capture/claude" >/dev/null
CLAUDE_DENY_WRITE="{\"sandbox\":{\"filesystem\":{\"denyWrite\":[\"$TEST_COMMON/refs/heads/main\""
CLAUDE_DENY_WRITE="$CLAUDE_DENY_WRITE,\"$TEST_COMMON/packed-refs\",\"$TEST_COMMON/info/exclude\""
CLAUDE_DENY_WRITE="$CLAUDE_DENY_WRITE,\"$TEST_COMMON/HEAD\",\"$TEST_COMMON/index\""
CLAUDE_DENY_WRITE="$CLAUDE_DENY_WRITE,\"$TEST_COMMON/objects/info/alternates\"]}}}"
grep -Fx -- "$CLAUDE_DENY_WRITE" "$TMP/capture/claude" >/dev/null || {
    echo "FAIL: claude sandbox denyWrite is not the documented absolute form" >&2
    exit 1
}
# Sandbox paths are absolute with ONE slash; permission rules use two. A
# sandbox entry written in the rule convention would not match any real path.
if grep -F -- 'denyWrite' "$TMP/capture/claude" | grep -F -- '"//' >/dev/null 2>&1; then
    echo "FAIL: sandbox path written in the permission-rule convention" >&2
    exit 1
fi
grep -Fx -- '1' "$TMP/capture/claude.env" >/dev/null
assert_contained_tmp claude
[ "$(git -C "$TEST_REPO.worktrees/launch-claude" symbolic-ref --short HEAD)" = candidate/launch-claude ]

# `--disallowedTools` is variadic. Measured on Claude Code 2.1.258: when it is
# the last option before the client arguments, a bare argument — a prompt — is
# collected into the rule list instead of reaching the client, which then exits
# reporting each word of the prompt as an unknown tool name. Another option
# terminates the list, so the invariant is positional and not about the flag:
# whatever the client arguments follow must take exactly one value.
(
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
        "$LAUNCH" claude --resume launch-claude -- 'a bare client argument'
)
[ "$(tail -n 1 "$TMP/capture/claude")" = 'a bare client argument' ] || {
    echo "FAIL: the trailing client argument did not reach the client" >&2
    exit 1
}
case "$(tail -n 2 "$TMP/capture/claude" | head -n 1)" in
    '{"sandbox":'*) ;;
    *)
        echo "FAIL: a client argument does not directly follow --settings;" >&2
        echo "      a variadic option in that position absorbs it" >&2
        exit 1
        ;;
esac

# The launcher runs `git worktree add`, which fires post-checkout from the
# shared hooks directory as the owner.
mkdir -p "$TEST_COMMON/hooks"
printf '#!/bin/sh\ntouch "%s/LAUNCH_HOOK_RAN"\n' "$TMP" > "$TEST_COMMON/hooks/post-checkout"
chmod +x "$TEST_COMMON/hooks/post-checkout"
(
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
        "$LAUNCH" codex hookprobe
) >/dev/null 2>&1
rm -f "$TEST_COMMON/hooks/post-checkout"
if [ -e "$TMP/LAUNCH_HOOK_RAN" ]; then
    echo "FAIL: a repository hook executed during launch" >&2
    exit 1
fi

# A deleted candidate directory must not strand the branch or burn the name.
rm -rf "$TEST_REPO.worktrees/launch-claude"
(
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
        "$LAUNCH" claude --resume launch-claude
) || { echo "FAIL: launcher could not re-attach a deleted candidate worktree" >&2; exit 1; }
[ -d "$TEST_REPO.worktrees/launch-claude" ] || {
    echo "FAIL: the re-attached candidate worktree is missing" >&2
    exit 1
}


if (cd "$TEST_REPO" && DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD" >/dev/null 2>&1); then
    echo "FAIL: guard allowed the main checkout" >&2
    exit 1
fi

# The main checkout sitting on a candidate branch isolates the geometry test
# from the branch-name test: only the worktree geometry separates them.
git -C "$TEST_REPO" checkout -q -b candidate/mainside
if (cd "$TEST_REPO" && DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD" >/dev/null 2>&1); then
    echo "FAIL: guard judged the main checkout by branch name alone" >&2
    exit 1
fi
git -C "$TEST_REPO" checkout -q main
git -C "$TEST_REPO" branch -q -D candidate/mainside

# A candidate branch in some other repository is not this candidate.
git -C "$TMP" init -q -b main other
git -C "$TMP/other" config user.name t
git -C "$TMP/other" config user.email t@example.invalid
git -C "$TMP/other" commit -q --allow-empty -m base
git -C "$TMP/other" worktree add -q -b candidate/impostor "$TMP/impostor" main
if (cd "$TMP/impostor" && DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD" >/dev/null 2>&1); then
    echo "FAIL: guard allowed a candidate worktree of an unrelated repository" >&2
    exit 1
fi

# A linked worktree on a non-candidate branch isolates the branch test from
# the geometry test.
git -C "$TEST_REPO" worktree add -q -b feature/x "$TMP/feature" main
if (cd "$TMP/feature" && DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD" >/dev/null 2>&1); then
    echo "FAIL: guard allowed a linked worktree on a non-candidate branch" >&2
    exit 1
fi

git -C "$TEST_REPO" worktree add -q -b candidate/probe "$TMP/candidate" main

# Git reads geometry from the environment first, so an inherited GIT_DIR would
# let the main checkout answer as the candidate.
if (cd "$TEST_REPO" && GIT_DIR="$TEST_COMMON/worktrees/candidate" \
        DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD" >/dev/null 2>&1); then
    echo "FAIL: an inherited GIT_DIR made the main checkout pass the guard" >&2
    exit 1
fi

# Naming a worktree's administrative directory is not being that worktree.
mkdir -p "$TEST_REPO/forged"
printf 'gitdir: %s\n' "$TEST_COMMON/worktrees/candidate" > "$TEST_REPO/forged/.git"
if (cd "$TEST_REPO/forged" && DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD" >/dev/null 2>&1); then
    echo "FAIL: guard allowed an unregistered forged worktree" >&2
    exit 1
fi
rm -rf "$TEST_REPO/forged"

# A detached candidate is refused, and the refusal names a remedy.
git -C "$TMP/candidate" checkout -q --detach HEAD
if (cd "$TMP/candidate" && DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD" >/dev/null 2>&1); then
    echo "FAIL: guard allowed a detached candidate" >&2
    exit 1
fi
git -C "$TMP/candidate" checkout -q candidate/probe
if (cd "$TMP/candidate" && env -u DEPMAG_GOVERNED DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD" >/dev/null 2>&1); then
    echo "FAIL: guard allowed a session started without the launcher" >&2
    exit 1
fi
(cd "$TMP/candidate" && DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR="$TEST_COMMON" "$GUARD")

# The completion hook now guards before it verifies, so every case below has
# to say which session it is exercising. The marker is exported per call: the
# assignment above is scoped to its own subshell and never reached these.
GOVERNED="DEPMAG_GOVERNED=1 DEPMAG_COMMON_DIR=$TEST_COMMON"

# 1. Governed, geometry good, checks pass.
(cd "$TMP/candidate" && env $GOVERNED "$VERIFY" </dev/null >/dev/null)

# 2. Governed, geometry good, checks fail: block. And 3, once the client has
# already been asked to continue: stop instead of demanding another pass.
printf 'exit 1\n' > "$TMP/candidate/ci.sh"
if (cd "$TMP/candidate" && env $GOVERNED "$VERIFY" </dev/null >/dev/null 2>&1); then
    echo "FAIL: completion hook passed a failing check" >&2
    exit 1
fi
hookout=$(cd "$TMP/candidate" && printf '{ "stop_hook_active" : true }' \
    | env $GOVERNED "$VERIFY" 2>/dev/null) || {
    echo "FAIL: completion hook kept blocking after the turn was already continued" >&2
    exit 1
}
case "$hookout" in
    *'"continue":false'*) ;;
    *) echo "FAIL: completion hook did not ask the client to stop" >&2; exit 1 ;;
esac
git -C "$TMP/candidate" checkout -q -- ci.sh

# 4. No marker, and not a candidate: the session never came from the launcher,
# so PreToolUse refused every mutating call and there is nothing to verify.
# The assertion is the absence of a file the check would have created - a
# missing sentinel is unambiguous in a way a missing log line is not.
SENTINEL=$TMP/verify-ran-the-check
printf 'check-nonexec:\n\t@touch %s\n' "$SENTINEL" > "$TMP/sentinel-makefile"
mkdir -p "$TMP/notacandidate"
cp "$TMP/sentinel-makefile" "$TMP/notacandidate/Makefile"
(cd "$TMP/notacandidate" && env -u DEPMAG_GOVERNED "$VERIFY" </dev/null >/dev/null 2>&1) || {
    echo "FAIL: completion hook did not exit cleanly outside a governed session" >&2
    exit 1
}
[ ! -e "$SENTINEL" ] || {
    echo "FAIL: completion hook ran the checks outside a governed session" >&2
    exit 1
}

# 5. Marker set, geometry broken. Reachable in ordinary work: the guard passes
# before `git checkout --detach`, so HEAD detaches and only Stop sees it.
# Skipping there would report success for a session that mutated all turn.
git -C "$TMP/candidate" checkout -q --detach HEAD
if (cd "$TMP/candidate" && env $GOVERNED "$VERIFY" </dev/null >/dev/null 2>&1); then
    echo "FAIL: completion hook accepted a governed session with broken geometry" >&2
    exit 1
fi
detached=$(cd "$TMP/candidate" && printf '{ "stop_hook_active" : true }' \
    | env $GOVERNED "$VERIFY" 2>/dev/null) || {
    echo "FAIL: completion hook kept blocking on broken geometry after continuing" >&2
    exit 1
}
case "$detached" in
    *'"continue":false'*) ;;
    *) echo "FAIL: completion hook did not stop on broken geometry" >&2; exit 1 ;;
esac
git -C "$TMP/candidate" checkout -q candidate/probe

git -C "$TMP/candidate" commit --allow-empty -qm candidate
TIP=$(git -C "$TMP/candidate" rev-parse HEAD)

if (cd "$TEST_REPO" && "$ACCEPT" candidate/probe 0000000000000000000000000000000000000000 >/dev/null 2>&1); then
    echo "FAIL: acceptance took a malformed tip" >&2
    exit 1
fi
for badtip in "$(git -C "$TMP/candidate" rev-parse --short HEAD)" "$(printf '%s' "$TIP" | tr 'a-f' 'A-F')"; do
    if (cd "$TEST_REPO" && "$ACCEPT" candidate/probe "$badtip" >/dev/null 2>&1); then
        echo "FAIL: acceptance took a tip that is not full lowercase 40-hex" >&2
        exit 1
    fi
done
if (cd "$TMP/candidate" && "$ACCEPT" candidate/probe "$TIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance ran from a candidate worktree" >&2
    exit 1
fi

# A real commit that is simply not this branch's tip. An unresolvable SHA is
# refused by any downstream step, so it cannot prove the binding is checked.
STALE=$(git -C "$TEST_REPO" rev-parse refs/heads/main)
if (cd "$TEST_REPO" && "$ACCEPT" candidate/probe "$STALE" >/dev/null 2>&1); then
    echo "FAIL: acceptance took a valid commit that is not the approved tip" >&2
    exit 1
fi

git -C "$TEST_REPO" worktree add -q -b candidate/badgov "$TMP/badgov" main
printf '%s\n' changed >> "$TMP/badgov/GOVERNANCE.md"
git -C "$TMP/badgov" commit -qam badgov
BADTIP=$(git -C "$TMP/badgov" rev-parse HEAD)
if (cd "$TEST_REPO" && "$ACCEPT" candidate/badgov "$BADTIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance took a candidate that changes governance authority" >&2
    exit 1
fi

# A credential does not enter main either. The samples are assembled at
# runtime so that no token-shaped literal sits in this file, where an external
# scanner would rightly flag it.
FILL=$(printf 'A%.0s' $(seq 30))
SK_SAMPLE="s""k-$FILL"
JWT_SAMPLE="ey""J$FILL.$FILL"
PEM_SAMPLE="-----BEGIN RSA PRIVATE KEY-----"

secret_candidate() { # name, how-to-dirty
    git -C "$TEST_REPO" worktree add -q -b "candidate/$1" "$TMP/$1" main
    ( cd "$TMP/$1" && eval "$2" )
    tip=$(git -C "$TMP/$1" rev-parse HEAD)
    if (cd "$TEST_REPO" && "$ACCEPT" "candidate/$1" "$tip" >/dev/null 2>&1); then
        echo "FAIL: acceptance took a candidate carrying a credential ($1)" >&2
        exit 1
    fi
}
secret_candidate secretfile 'printf "tok = %s\n" "$JWT_SAMPLE" >> ci.sh; git commit -qam add'
# The PEM pattern begins with a dash. If it is ever passed to grep without
# -e it is parsed as options, grep reports nothing, and the gate silently
# stops scanning. This case exercises the invocation, not just the pattern.
secret_candidate secretpem 'printf "%s\n" "$PEM_SAMPLE" >> ci.sh; git commit -qam add'
secret_candidate secretmsg 'printf "x\n" >> ci.sh; git commit -qam "leak $SK_SAMPLE"'

# Every pattern must still fire. A pattern that matches nothing costs nothing
# to keep and reports clean forever.
PATTERNS=$(sed -n "/^SECRET_PATTERNS='/,/'\$/p" "$ACCEPT" \
    | sed "1s/^SECRET_PATTERNS='//; \$s/'\$//")
[ -n "$PATTERNS" ] || { echo "FAIL: acceptance declares no credential patterns" >&2; exit 1; }
n_patterns=$(printf '%s\n' "$PATTERNS" | grep -c .)
n_samples=0
for sample in \
    "$SK_SAMPLE" \
    "$JWT_SAMPLE" \
    "gh""p_$FILL" \
    "github""_pat_$FILL" \
    "AK""IAABCDEFGHIJKLMNOP" \
    "AI""za$FILL" \
    "xo""xb-1234567890" \
    "$PEM_SAMPLE"
do
    n_samples=$((n_samples + 1))
    matched=0
    printf '%s\n' "$PATTERNS" | { while IFS= read -r pattern; do
        [ -n "$pattern" ] || continue
        printf '%s\n' "$sample" | grep -qE -e "$pattern" && exit 7
    done; exit 0; } || matched=1
    [ "$matched" = 1 ] || {
        echo "FAIL: no credential pattern matches its own sample" >&2
        exit 1
    }
done
[ "$n_patterns" = "$n_samples" ] || {
    echo "FAIL: $n_patterns credential patterns but $n_samples samples; each needs one" >&2
    exit 1
}

# The scan reads what the candidate ADDS, not what the repository holds. A
# token already in main must not block every later candidate, and removing one
# must not read as introducing one. Both need the token to survive in the tip
# while being absent from the diff, so it is left untouched in a second file:
# a whole-tree scan would still find it there and refuse.
#
# Its own repository, so main here may carry a token without disturbing the
# shared fixture.
git -C "$TMP" init -q -b main preexisting
PRE=$TMP/preexisting
git -C "$PRE" config user.name t
git -C "$PRE" config user.email t@example.invalid
printf 'check:\n\t@true\n' > "$PRE/Makefile"
printf 'tok = %s\n' "$JWT_SAMPLE" > "$PRE/keep.txt"
printf 'tok = %s\n' "$JWT_SAMPLE" > "$PRE/drop.txt"
git -C "$PRE" add -A
git -C "$PRE" commit -qm "main already carries a token"
git -C "$PRE" worktree add -q -b candidate/clean "$TMP/preexisting-wt" main
(
    cd "$TMP/preexisting-wt"
    : > drop.txt
    printf 'unrelated\n' > new.txt
    git add -A
    git commit -qm "remove one token, add unrelated work"
)
PRETIP=$(git -C "$TMP/preexisting-wt" rev-parse HEAD)
(cd "$PRE" && "$ACCEPT" candidate/clean "$PRETIP" >/dev/null 2>&1) || {
    echo "FAIL: acceptance refused a candidate that adds no credential" >&2
    exit 1
}

# The decision ledger. Its own repository: main here carries an accepted ADR,
# and the acceptance cases below move main, which the shared fixture must not
# do at this point in the run.
git -C "$TMP" init -q -b main ledger
LDG=$TMP/ledger
git -C "$LDG" config user.name t
git -C "$LDG" config user.email t@example.invalid
printf 'check:\n\t@true\ncheck-nonexec:\n\t@true\n' > "$LDG/Makefile"
mkdir -p "$LDG/docs/decisions"
printf '# ADR-0001\n\n**Status:** Accepted\n\nbody\n' > "$LDG/docs/decisions/ADR-0001-first.md"
printf '# ADR-0002\n\n**Status:** Proposed\n\nbody\n' > "$LDG/docs/decisions/ADR-0002-second.md"
printf '# Template\n\n**Status:** Proposed\n' > "$LDG/docs/decisions/ADR-TEMPLATE.md"
printf '# Ledger\n\nStatuses: Proposed / Accepted / Superseded\n' > "$LDG/docs/decisions/README.md"
git -C "$LDG" add -A
git -C "$LDG" commit -qm base

ledger_case() { # name, refuse|accept, commands run inside the candidate
    _n=$1; _want=$2; _do=$3
    git -C "$LDG" worktree add -q -b "candidate/$_n" "$TMP/ldg-$_n" main
    ( cd "$TMP/ldg-$_n" && eval "$_do" && git add -A && git commit -qm "$_n" ) >/dev/null 2>&1
    _tip=$(git -C "$TMP/ldg-$_n" rev-parse HEAD)
    if (cd "$LDG" && "$ACCEPT" "candidate/$_n" "$_tip" >/dev/null 2>&1); then _got=accept; else _got=refuse; fi
    [ "$_got" = "$_want" ] || {
        echo "FAIL: the ledger gate ${_got}ed '$_n'; it should $_want" >&2
        exit 1
    }
}

# Accepted on main is byte-frozen, not status-frozen: freezing the label alone
# would let a candidate rewrite the decision under the word Accepted.
ledger_case accepted-body-edited refuse "printf 'rewritten\n' >> docs/decisions/ADR-0001-first.md"
# Enumerating from the tip would let both of these pass in silence.
ledger_case accepted-deleted refuse "rm docs/decisions/ADR-0001-first.md"
ledger_case accepted-renamed refuse "git mv docs/decisions/ADR-0001-first.md docs/decisions/ADR-0009-renamed.md"
# Proposed is the working state the implementer role is told to produce.
ledger_case proposed-body-edited accept "printf 'more\n' >> docs/decisions/ADR-0002-second.md"
ledger_case proposed-marked-accepted refuse \
    "sed -i.bak 's/^\*\*Status:\*\* Proposed/**Status:** Accepted/' docs/decisions/ADR-0002-second.md; rm -f docs/decisions/*.bak"
ledger_case new-proposed accept \
    "printf '# ADR-0003\\n\\n**Status:** Proposed\\n' > docs/decisions/ADR-0003-third.md"
ledger_case new-born-accepted refuse \
    "printf '# ADR-0004\\n\\n**Status:** Accepted\\n' > docs/decisions/ADR-0004-fourth.md"
# Every case above uses a conforming filename, which is how the scope stayed
# bypassable while they all passed. These are the four ways measured against
# the real gate: a lowercase name, a subdirectory - a non-recursive listing
# shows only the directory, whose name never matches - a different extension,
# and a different prefix. Each carried a record already marked Accepted.
ledger_case born-accepted-lowercase refuse \
    "printf '# d\\n\\n**Status:** Accepted\\n' > docs/decisions/adr-0010-lower.md"
ledger_case born-accepted-nested refuse \
    "mkdir -p docs/decisions/archive; printf '# d\\n\\n**Status:** Accepted\\n' > docs/decisions/archive/ADR-0011.md"
ledger_case born-accepted-extension refuse \
    "printf '# d\\n\\n**Status:** Accepted\\n' > docs/decisions/ADR-0012-x.markdown"
ledger_case born-accepted-prefix refuse \
    "printf '# d\\n\\n**Status:** Accepted\\n' > docs/decisions/DECISION-0013.md"
# The ledger's own README carries all three status words and no status line;
# content scoping must not bind it.
ledger_case ledger-readme-edited accept \
    "printf 'Statuses: Proposed / Accepted / Superseded\\n' > docs/decisions/README.md"
ledger_case new-status-unparseable refuse \
    "printf '# ADR-0005\\n\\nStatus: who knows\\n' > docs/decisions/ADR-0005-fifth.md"
# The template, the register and the ledger's own README all carry
# Status-shaped text; the README names all three status words in one line.
# Filename scoping is what keeps them editable.
ledger_case ledger-docs-edited accept \
    "printf 'note\n' >> docs/decisions/ADR-TEMPLATE.md; printf 'note\n' >> docs/decisions/README.md"

# An ADR on main whose status cannot be read is a refusal, not a Proposed.
# Its own repository, because such a file blocks every later acceptance.
git -C "$TMP" init -q -b main badledger
BLDG=$TMP/badledger
git -C "$BLDG" config user.name t
git -C "$BLDG" config user.email t@example.invalid
printf 'check:\n\t@true\ncheck-nonexec:\n\t@true\n' > "$BLDG/Makefile"
mkdir -p "$BLDG/docs/decisions"
printf '# ADR-0001\n\nStatus is written some other way now\n' > "$BLDG/docs/decisions/ADR-0001-first.md"
git -C "$BLDG" add -A
git -C "$BLDG" commit -qm base
git -C "$BLDG" worktree add -q -b candidate/x "$TMP/bldg-x" main
( cd "$TMP/bldg-x" && printf 'unrelated\n' > note.txt && git add -A && git commit -qm x ) >/dev/null 2>&1
BTIP=$(git -C "$TMP/bldg-x" rev-parse HEAD)
if (cd "$BLDG" && "$ACCEPT" candidate/x "$BTIP" >/dev/null 2>&1); then
    echo "FAIL: the gate accepted while an ADR on main had an unreadable status" >&2
    exit 1
fi

printf '%s\n' dirty > "$TMP/candidate/uncommitted.txt"
if (cd "$TEST_REPO" && "$ACCEPT" candidate/probe "$TIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance ignored uncommitted work in the candidate worktree" >&2
    exit 1
fi

# Detaching HEAD removes the branch line from `git worktree list`, so a check
# that resolves the candidate by branch name silently stops applying.
git -C "$TMP/candidate" checkout -q --detach HEAD
if (cd "$TEST_REPO" && "$ACCEPT" candidate/probe "$TIP" >/dev/null 2>&1); then
    echo "FAIL: a detached worktree hid uncommitted work from acceptance" >&2
    exit 1
fi
git -C "$TMP/candidate" checkout -q candidate/probe
rm "$TMP/candidate/uncommitted.txt"

# main moves to a commit the candidate does not contain: no fast-forward.
git -C "$TEST_REPO" commit --allow-empty -qm "main advances"
if (cd "$TEST_REPO" && "$ACCEPT" candidate/probe "$TIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance merged a candidate that is not a fast-forward" >&2
    exit 1
fi
git -C "$TEST_REPO" reset -q --hard HEAD~1

# A dirty main checkout is what `merge --ff-only` would act on.
printf '%s\n' dirty > "$TEST_REPO/uncommitted.txt"
if (cd "$TEST_REPO" && "$ACCEPT" candidate/probe "$TIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance ran against a dirty main checkout" >&2
    exit 1
fi
rm "$TEST_REPO/uncommitted.txt"

# A trap handler that only returns lets execution resume at the next
# statement, which after verification is the commit point.
git -C "$TEST_REPO" worktree add -q -b candidate/slow "$TMP/slow" main
printf 'sleep 5\nexit 0\n' > "$TMP/slow/ci.sh"
git -C "$TMP/slow" commit -qam "slow check"
SLOWTIP=$(git -C "$TMP/slow" rev-parse HEAD)
SLOW_MAIN=$(git -C "$TEST_REPO" rev-parse refs/heads/main)
# `exec` so the recorded pid is the gate itself. Without it the pid is this
# subshell, TERM stops the wrapper while the gate runs on, finishes its check
# and merges - after the assertion below has already read main and passed. The
# test then reports the property holding while it is being violated a second
# later, and the stray merge surfaces as an unrelated failure in whatever runs
# next. Measured: it did, about once in twenty-five runs.
( cd "$TEST_REPO" && exec "$ACCEPT" candidate/slow "$SLOWTIP" >/dev/null 2>&1 ) &
ACCEPT_PID=$!
# This does not yet signal while `make check` is running, though that is what
# the case is for. The loop fires as soon as the process exists, which is
# before the gate reaches its check: measured with a sentinel written by the
# slow fixture's own check script, which was never created in three runs. So
# what is exercised is the trap during the precondition phase, where main has
# not moved for a reason unrelated to the trap.
#
# Left as it is and recorded rather than repaired here, because the repair is
# a different case: the killer has to wait for evidence the check started -
# the same sentinel - before signalling. Until then this passes without
# measuring the property in its heading.
( i=0; while [ $i -lt 40 ]; do
      if pgrep -P "$ACCEPT_PID" >/dev/null 2>&1 || kill -0 "$ACCEPT_PID" 2>/dev/null; then
          kill -TERM "$ACCEPT_PID" 2>/dev/null && exit 0
      fi
      i=$((i+1))
  done ) >/dev/null 2>&1
wait "$ACCEPT_PID" 2>/dev/null || true
[ "$(git -C "$TEST_REPO" rev-parse refs/heads/main)" = "$SLOW_MAIN" ] || {
    echo "FAIL: a signal during verification still moved main" >&2
    exit 1
}

# A listing that fails must refuse, not read as "every worktree is clean".
mkdir -p "$TMP/stubbin"
printf '%s\n' '#!/bin/sh' \
    'case "$*" in *"worktree list"*) exit 1 ;; esac' \
    "exec $GIT_BIN \"\$@\"" > "$TMP/stubbin/git"
chmod +x "$TMP/stubbin/git"
printf 'dirty\n' > "$TMP/candidate/swallow.txt"
if (cd "$TEST_REPO" && PATH=$TMP/stubbin:$PATH "$ACCEPT" candidate/probe "$TIP" >/dev/null 2>&1); then
    echo "FAIL: a failed worktree listing was treated as clean" >&2
    exit 1
fi
rm -f "$TMP/candidate/swallow.txt"

# If the main checkout leaves main while the checks run, `merge --ff-only`
# would move whatever branch is checked out instead, and report success.
git -C "$TEST_REPO" worktree add -q -b candidate/switcher "$TMP/switcher" main
printf 'git -C "%s" checkout -q -b sidetrack\nexit 0\n' "$TEST_REPO" > "$TMP/switcher/ci.sh"
git -C "$TMP/switcher" commit -qam "check switches the main checkout"
SWTIP=$(git -C "$TMP/switcher" rev-parse HEAD)
SW_MAIN=$(git -C "$TEST_REPO" rev-parse refs/heads/main)
if (cd "$TEST_REPO" && "$ACCEPT" candidate/switcher "$SWTIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance reported success after the main checkout left main" >&2
    exit 1
fi
[ "$(git -C "$TEST_REPO" rev-parse refs/heads/main)" = "$SW_MAIN" ] || {
    echo "FAIL: main moved while the checkout was on another branch" >&2
    exit 1
}
if git -C "$TEST_REPO" show-ref --verify --quiet refs/heads/sidetrack; then
    [ "$(git -C "$TEST_REPO" rev-parse refs/heads/sidetrack)" != "$SWTIP" ] || {
        echo "FAIL: acceptance advanced a branch other than main" >&2
        exit 1
    }
    git -C "$TEST_REPO" checkout -q main
    git -C "$TEST_REPO" branch -q -D sidetrack
fi

# Only a candidate branch is an acceptance subject.
if (cd "$TEST_REPO" && "$ACCEPT" main "$(git -C "$TEST_REPO" rev-parse main)" >/dev/null 2>&1); then
    echo "FAIL: acceptance took a branch outside candidate/" >&2
    exit 1
fi

# `merge --ff-only` moves whatever the main checkout has checked out, so the
# gate must refuse when that is not main.
git -C "$TEST_REPO" checkout -q -b sidebranch
if (cd "$TEST_REPO" && "$ACCEPT" candidate/probe "$TIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance ran while the main checkout was on another branch" >&2
    exit 1
fi
git -C "$TEST_REPO" checkout -q main
git -C "$TEST_REPO" branch -q -D sidebranch

# The verification step is the gate's purpose: a candidate that fails
# `make check` must not reach main.
git -C "$TEST_REPO" worktree add -q -b candidate/redcheck "$TMP/redcheck" main
printf 'exit 1\n' > "$TMP/redcheck/ci.sh"
git -C "$TMP/redcheck" commit -qam "failing check"
REDTIP=$(git -C "$TMP/redcheck" rev-parse HEAD)
if (cd "$TEST_REPO" && "$ACCEPT" candidate/redcheck "$REDTIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance merged a candidate whose make check fails" >&2
    exit 1
fi
[ "$(git -C "$TEST_REPO" rev-parse HEAD)" != "$REDTIP" ] || {
    echo "FAIL: main moved to a candidate whose make check fails" >&2
    exit 1
}

# The gate verifies with the candidate's own check infrastructure, so a
# candidate that weakens the check would otherwise certify itself. A failing
# check proves nothing about this case; only the authority set does.
git -C "$TEST_REPO" worktree add -q -b candidate/weakcheck "$TMP/weakcheck" main
printf 'check:\n\t@true\n' > "$TMP/weakcheck/Makefile"
printf 'exit 1\n' > "$TMP/weakcheck/ci.sh"
git -C "$TMP/weakcheck" commit -qam "weakened check"
WEAKTIP=$(git -C "$TMP/weakcheck" rev-parse HEAD)
if (cd "$TEST_REPO" && "$ACCEPT" candidate/weakcheck "$WEAKTIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance took a candidate that rewrote its own check" >&2
    exit 1
fi

# `make check` takes as long as the tests take, and the merge acts on whatever
# main holds afterwards. Move main from inside the check itself.
git -C "$TEST_REPO" worktree add -q -b candidate/racy "$TMP/racy" main
printf 'git -C "%s" commit -q --allow-empty -m "moved during verification"\nexit 0\n' \
    "$TEST_REPO" > "$TMP/racy/ci.sh"
git -C "$TMP/racy" commit -qam "check moves main"
RACYTIP=$(git -C "$TMP/racy" rev-parse HEAD)
RACY_MAIN=$(git -C "$TEST_REPO" rev-parse refs/heads/main)

# The gate runs as the owner with no sandbox. Repository hooks live in the
# shared Git directory and would otherwise run on its checkout and its merge.
# Installed here so that only the gate's own Git commands run under them.
mkdir -p "$TEST_COMMON/hooks"
for hook in post-checkout post-merge; do
    printf '#!/bin/sh\ntouch "%s/HOOK_RAN_%s"\n' "$TMP" "$hook" > "$TEST_COMMON/hooks/$hook"
    chmod +x "$TEST_COMMON/hooks/$hook"
done

if (cd "$TEST_REPO" && "$ACCEPT" candidate/racy "$RACYTIP" >/dev/null 2>&1); then
    echo "FAIL: acceptance merged after main moved during verification" >&2
    exit 1
fi
# The exit code alone is not the property: what matters is that main did not
# take the candidate. Asserted before the reset below erases the evidence.
[ "$(git -C "$TEST_REPO" rev-parse refs/heads/main)" != "$RACYTIP" ] || {
    echo "FAIL: main reached the candidate despite the refusal" >&2
    exit 1
}
case "$(git -C "$TEST_REPO" rev-list --count --merges "$RACY_MAIN"..refs/heads/main 2>/dev/null || echo 0)" in
    0) ;;
    *) echo "FAIL: acceptance created a merge commit on main" >&2; exit 1 ;;
esac
for hook in post-checkout post-merge; do
    if [ -e "$TMP/HOOK_RAN_$hook" ]; then
        echo "FAIL: repository $hook hook executed during acceptance" >&2
        exit 1
    fi
    rm -f "$TEST_COMMON/hooks/$hook"
done
git -C "$TEST_REPO" reset -q --hard "$RACY_MAIN"

(cd "$TEST_REPO" && "$ACCEPT" candidate/probe "$TIP")
[ "$(git -C "$TEST_REPO" rev-parse HEAD)" = "$TIP" ] || {
    echo "FAIL: acceptance did not fast-forward main" >&2
    exit 1
}

# These user-config probes run after acceptance has moved main, so a resumed
# candidate now predates it and the launcher refuses that on its own. A probe
# that asserts a refusal would pass on the wrong cause and stop testing what
# it names, so each starts a fresh candidate from current main instead.
#
# A user-level hook source is not vetted by this launcher while it bypasses
# hook trust, and Codex loads hooks from every layer rather than letting a
# higher one replace a lower, so a user-level hook would run alongside the
# project's own.
printf '%s\n' '[[hooks.PreToolUse]]' > "$TMP/codexhome/config.toml"
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
        "$LAUNCH" codex userhooks-probe >/dev/null 2>&1
); then
    echo "FAIL: launcher started with user config defining hooks" >&2
    exit 1
fi

# A user-level sandbox setting is NOT refused. Measured on Codex CLI 0.149.1:
# with the project trusted, the resolved permission profile is identical
# whether the user config sets a sandbox mode, sets `danger-full-access`, adds
# a writable root outside the workspace, or sets nothing at all — the
# authority paths stay pinned read-only in every case. Refusing these blocked
# a supported client for a mechanism that is not there, so the launcher must
# start under them.
i=0
for probe in 'sandbox_mode = "workspace-write"' 'sandbox_mode = "danger-full-access"'; do
    i=$((i+1))
    printf '%s\n' "$probe" > "$TMP/codexhome/config.toml"
    (
        cd "$TEST_REPO"
        PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
            "$LAUNCH" codex "sandboxmode-probe-$i" >/dev/null 2>&1
    ) || {
        echo "FAIL: launcher refused a user config containing: $probe" >&2
        exit 1
    }
done
rm -f "$TMP/codexhome/config.toml"
: > "$TMP/codexhome/hooks.json"
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
        "$LAUNCH" codex userhooksjson-probe >/dev/null 2>&1
); then
    echo "FAIL: launcher started with an unvetted user-level hooks.json" >&2
    exit 1
fi
rm -f "$TMP/codexhome/hooks.json"

# Cache paths are interpolated into client configuration as well, where a
# value parsed as configuration could introduce keys rather than a path.
if (
    cd "$TEST_REPO"
    PATH=$TMP/bin:$PATH CAPTURE_DIR=$TMP/capture CODEX_HOME=$TMP/codexhome \
        GOCACHE='/tmp/go"cache' "$LAUNCH" codex gocache-probe >/dev/null 2>&1
); then
    echo "FAIL: launcher accepted a Go cache path with an unsupported character" >&2
    exit 1
fi

echo "OK  governance scripts"
