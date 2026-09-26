#!/bin/sh
# Derive the confirmatory-corpus admissible pools from the two pinned basis
# files, by the owner's fifth rulings of 2026-09-26 as amended by the sixth
# and seventh (PENDING-DECISIONS.md O2).
#
#   scripts/derive-corpus.sh OUTDIR
#
# Reads docs/implementation/corpus-basis/cncf-landscape/landscape.yml and
# docs/implementation/corpus-basis/awesome-go/README.md, verifies both against
# the sha256 values recorded in docs/implementation/corpus-basis/PINS.txt,
# and writes into OUTDIR:
#
#   raw-urls.tsv         source  url          every URL extracted, in file order
#   out-of-scope.tsv     source  url  reason  every extracted URL that does
#                        not name a github.com repository: other hosts,
#                        in-page anchors, owner-only paths, reserved paths
#   candidates-raw.tsv   source  owner/repo   one line per in-scope URL
#   candidates-distinct.tsv                   the same, distinct and sorted
#   candidates.tsv       source  owner/repo  sha256(owner/repo)
#                        one line per distinct (source, repository) pair; a
#                        repository in both files appears once per source
#   pool-landscape.txt, pool-awesome-go.txt
#                        one normalised owner/repo per line, the distinct
#                        repositories of each source in ascending order of
#                        the hash; the line number is the position. These two
#                        are the files the sixth rulings commit and pin; the
#                        committed copies are authoritative and this script
#                        is their provenance, not the source of truth.
#
# Extraction, as ruled: from landscape.yml every repo_url value, which
# includes the "- repo_url:" entries under additional_repos as well as the
# one under each item (the rule says every repo_url; the owner's description
# of the file named only the item's); from the awesome-go README the first
# link of every bullet under a ## or ### heading, indented bullets and the
# table of contents included, since the rule says every bullet; the table of
# contents' in-page anchors then fall out of scope, naming no repository.
# Scope, as ruled and answered: keep https://github.com/<owner>/<repo> and,
# by the sixth rulings' answer to leak 5, http://github.com/<owner>/<repo>;
# by the answer to leak 6, marketplace/actions, owner-only paths and
# trending?l=go are out of scope, which this script implements as: no
# repository segment, or a first segment from a list of reserved GitHub
# names (the list is this script's, not the ruling's; only marketplace and
# trending occur in the pinned files); other hosts are out of scope.
# Normalisation, as ruled: lowercase; scheme and host stripped; a trailing
# "/" or ".git" stripped; any path below <owner>/<repo> truncated. Order, as
# ruled: ascending by the lowercase hexadecimal SHA-256 of the normalised
# owner/repo string with no trailing newline (printf '%s' X | shasum -a 256).
#
# Nothing here fetches anything. Every fact comes from the two files present.
set -eu
LC_ALL=C; export LC_ALL
TAB=$(printf '\t')

die() { echo "derive-corpus: $*" >&2; exit 1; }
[ $# -eq 1 ] || die "usage: $0 OUTDIR"
OUT=$1
ROOT=$(cd "$(dirname "$0")/.." && pwd)
BASIS=$ROOT/docs/implementation/corpus-basis
LAND=$BASIS/cncf-landscape/landscape.yml
AWE=$BASIS/awesome-go/README.md
[ -f "$LAND" ] || die "missing $LAND"
[ -f "$AWE" ]  || die "missing $AWE"

# Digests: PINS.txt records the pins; a file that does not match is not the
# pinned file, and the derivation stops rather than run on it.
PINS=$BASIS/PINS.txt
[ -f "$PINS" ] || die "missing $PINS"
LAND_SHA=$(awk '$1=="cncf/landscape" && $2=="sha256"{print $3}' "$PINS")
AWE_SHA=$(awk '$1=="avelino/awesome-go" && $2=="sha256"{print $3}' "$PINS")
[ -n "$LAND_SHA" ] && [ -n "$AWE_SHA" ] || die "PINS.txt does not record both source digests"
have=$(shasum -a 256 "$LAND" | cut -d' ' -f1); [ "$have" = "$LAND_SHA" ] || die "landscape.yml digest $have != pinned $LAND_SHA"
have=$(shasum -a 256 "$AWE"  | cut -d' ' -f1); [ "$have" = "$AWE_SHA"  ] || die "README.md digest $have != pinned $AWE_SHA"
mkdir -p "$OUT"

# Raw URLs, one per line, prefixed with the source name.
raw=$OUT/raw-urls.tsv
{
  # landscape: every repo_url value, under an item or under additional_repos.
  sed -nE 's/^[[:space:]]*(- )?repo_url:[[:space:]]*//p' "$LAND" | sed -E 's/[[:space:]]+$//' | awk -v t="$TAB" '{print "landscape" t $0}'
  # awesome-go: the first link of every bullet under a ## or ### heading.
  # A #### heading resets nothing: its bullets are under the nearest ## or
  # ### above. Bullets before the first ## or ### (none in this file) are
  # skipped. Indented bullets count as bullets; the table of contents under
  # "## Contents" is therefore extracted too, and its in-page anchors fall
  # out of scope below with their own reason.
  awk -v t="$TAB" '
    /^##[#]? /      { under=1; next }
    /^#/            { next }
    under && /^[[:space:]]*[-*] \[[^]]*\]\([^)]+\)/ {
      s=$0; sub(/^[[:space:]]*[-*] \[[^]]*\]\(/, "", s); sub(/\).*$/, "", s);
      print "awesome-go" t s
    }' "$AWE"
} > "$raw"

# Normalise. Keep github.com/<owner>/<repo> over https or http; everything
# else is out of scope with its reason.
: > "$OUT/candidates-raw.tsv"; : > "$OUT/out-of-scope.tsv"
while IFS="$TAB" read -r src url; do
  lc=$(printf '%s' "$url" | tr 'A-Z' 'a-z')
  case "$lc" in
    https://github.com/*) path=${lc#https://github.com/} ;;
    http://github.com/*)  path=${lc#http://github.com/} ;;
    \#*) printf '%s\t%s\t%s\n' "$src" "$url" "in-page anchor" >> "$OUT/out-of-scope.tsv"; continue ;;
    *) printf '%s\t%s\t%s\n' "$src" "$url" "not a github.com URL" >> "$OUT/out-of-scope.tsv"; continue ;;
  esac
  path=${path%%\?*}; path=${path%%#*}
  owner=${path%%/*}; rest=${path#*/}
  case "$owner" in
    marketplace|trending|orgs|topics|search|features|sponsors|apps|settings|login|about|pricing|explore|collections|events|notifications|site|enterprise|security|readme|users|new|organizations|codespaces|copilot)
      printf '%s\t%s\t%s\n' "$src" "$url" "reserved GitHub path, not a repository" >> "$OUT/out-of-scope.tsv"; continue ;;
  esac
  if [ "$rest" = "$path" ] || [ -z "$rest" ]; then
    printf '%s\t%s\t%s\n' "$src" "$url" "no repository segment" >> "$OUT/out-of-scope.tsv"; continue
  fi
  repo=${rest%%/*}
  repo=${repo%.git}
  if [ -z "$owner" ] || [ -z "$repo" ]; then
    printf '%s\t%s\t%s\n' "$src" "$url" "empty owner or repository" >> "$OUT/out-of-scope.tsv"; continue
  fi
  printf '%s\t%s/%s\n' "$src" "$owner" "$repo" >> "$OUT/candidates-raw.tsv"
done < "$raw"

# Distinct per source, then hashed.
sort -u "$OUT/candidates-raw.tsv" > "$OUT/candidates-distinct.tsv"
: > "$OUT/candidates.tsv"
while IFS="$TAB" read -r src name; do
  h=$(printf '%s' "$name" | shasum -a 256 | cut -d' ' -f1)
  printf '%s\t%s\t%s\n' "$src" "$name" "$h" >> "$OUT/candidates.tsv"
done < "$OUT/candidates-distinct.tsv"

for src in landscape awesome-go; do
  awk -F'\t' -v s="$src" '$1==s {print $3 "\t" $2}' "$OUT/candidates.tsv" | sort | cut -f2 > "$OUT/pool-$src.txt"
done

echo "raw urls:        $(wc -l < "$raw")  (landscape $(grep -c '^landscape' "$raw"), awesome-go $(grep -c '^awesome-go' "$raw"))"
echo "out of scope:    $(wc -l < "$OUT/out-of-scope.tsv")"
echo "(source, repo) pairs: $(wc -l < "$OUT/candidates.tsv")  (landscape $(grep -c '^landscape' "$OUT/candidates.tsv"), awesome-go $(grep -c '^awesome-go' "$OUT/candidates.tsv"))"
echo "distinct repos:  $(cut -f2 "$OUT/candidates.tsv" | sort -u | wc -l)"
echo "in both sources: $(cut -f2 "$OUT/candidates.tsv" | sort | uniq -d | wc -l)"
