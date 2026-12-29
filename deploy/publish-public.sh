#!/usr/bin/env bash
# Publish configs + site to the public configs-only repository.
#
# The source repository is private and never stores configs, subscription
# links, reports or archives; this script is the only bridge. It assembles a
# fresh tree (output/, reports/, archive/, built site, README) and
# force-pushes it as a single orphan commit, so the public repository never
# accumulates history and never contains source code, config or state.
#
# Required environment:
#   PUBLIC_REPO         owner/name of the public repository
#   PUBLIC_REPO_TOKEN   fine-grained PAT, Contents read/write on PUBLIC_REPO only
#                       (sent as an Authorization header by push-public.sh,
#                       never embedded in the remote URL)
#   V2COLLECTOR_BIN     path to the built v2collector binary
# Optional:
#   PUBLISH_DRY_RUN=1   assemble the tree and print it, push nothing
#   PUBLISH_KEEP_TREE   with PUBLISH_DRY_RUN=1: directory to copy the tree to
set -euo pipefail

: "${PUBLIC_REPO:?PUBLIC_REPO is not set}"
: "${V2COLLECTOR_BIN:?V2COLLECTOR_BIN is not set}"
if [ "${PUBLISH_DRY_RUN:-}" != "1" ]; then
  : "${PUBLIC_REPO_TOKEN:?PUBLIC_REPO_TOKEN is not set}"
fi
export PUBLIC_REPO
script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ ! -d output ]; then
  echo "::error::output/ does not exist; nothing to publish" >&2
  exit 1
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
tree="$work/tree"
mkdir -p "$tree"

# Configs, reports and the archive, exactly as generated. The archive
# (daily snapshots + rolling 7-day set, ~10 MB) lives only here.
cp -a output "$tree/"
mkdir -p "$tree/reports"
if [ -d reports ]; then
  cp -a reports/. "$tree/reports/"
fi
if [ -d archive ]; then
  cp -a archive "$tree/"
fi
# Health reports written by the channel/source health workflows (kept in
# data/reports/ because reports/ is never committed to the source repo).
if [ -d data/reports ]; then
  find data/reports -maxdepth 1 -name '*.md' -exec cp {} "$tree/reports/" \;
fi

# Site built against the public repository so raw/jsDelivr/Pages links
# point at public files, never at the private source repository.
"$V2COLLECTOR_BIN" build-site -out "$work/site" -repo "$PUBLIC_REPO" -branch main
cp -a "$work/site/." "$tree/"

# README: Persian-first page with every existing subscription file
# (raw + jsDelivr + Pages), counts, last update (Jalali + Gregorian Tehran),
# then short English and Russian sections. Built from the files that exist.
"$V2COLLECTOR_BIN" public-readme -out "$tree/README.md" -repo "$PUBLIC_REPO" -branch main

# Safety nets: refuse to publish source/state, or links to the source repo.
if find "$tree" -name '*.go' -o -name 'go.mod' -o -path '*/data/state/*' -o -path '*/config/*' | grep -q .; then
  echo "::error::refusing to publish: source/state files in public tree" >&2
  find "$tree" -name '*.go' -o -name 'go.mod' -o -path '*/data/state/*' -o -path '*/config/*' >&2
  exit 1
fi
source_repo="${SOURCE_REPO:-${GITHUB_REPOSITORY:-ramin00542/GO_V2rayCollector_V2}}"
source_owner="${source_repo%%/*}"
source_name="${source_repo#*/}"
private_links="(github\.com|raw\.githubusercontent\.com|cdn\.jsdelivr\.net/gh)/${source_repo}([/@]|$)|${source_owner,,}\.github\.io/${source_name}/"
if [ "$source_repo" != "$PUBLIC_REPO" ] && grep -rlIE "$private_links" "$tree" | grep -q .; then
  echo "::error::refusing to publish: generated files link the private source repository" >&2
  grep -rlIE "$private_links" "$tree" >&2
  exit 1
fi

# Safety net: never publish a third-party subscription link with a personal
# token (/sub/<token>). Prints file paths and counts only.
bash "$script_dir/check-subscription-tokens.sh" "$tree"

if [ "${PUBLISH_DRY_RUN:-}" = "1" ]; then
  echo "dry run: public tree assembled"
  find "$tree" -type f | wc -l
  du -sh "$tree"
  if [ -n "${PUBLISH_KEEP_TREE:-}" ]; then
    mkdir -p "$PUBLISH_KEEP_TREE"
    cp -a "$tree/." "$PUBLISH_KEEP_TREE/"
    echo "tree copied to $PUBLISH_KEEP_TREE"
  fi
  exit 0
fi

cd "$tree"
git init -q -b main
git config user.name 'github-actions[bot]'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
git add -A
git commit -q -m "chore: refresh tested configs $(date -u +%Y-%m-%dT%H:%MZ)"
# Single orphan commit every time: history stays flat, repo stays small.
# push-public.sh authenticates with a header and refuses to overwrite a
# concurrent update (--force-with-lease) instead of blindly force-pushing.
bash "$script_dir/push-public.sh"
echo "published to ${PUBLIC_REPO}"
