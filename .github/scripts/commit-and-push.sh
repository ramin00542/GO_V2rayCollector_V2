#!/usr/bin/env bash
# Commit the given paths (if they changed) and push to the current branch,
# rebasing on top of concurrent pushes. Generated files win a conflicting
# hunk ("-X theirs" keeps the commit being replayed, i.e. this run's output).
#
# usage: commit-and-push.sh "commit message" path [path ...]
set -euo pipefail

message="$1"
shift
branch="${GITHUB_REF_NAME:?GITHUB_REF_NAME is not set}"

git config user.name 'github-actions[bot]'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'

# Only stage paths that exist; `git add` fails on a missing pathspec.
existing=()
for path in "$@"; do
  if [ -e "$path" ] || git ls-files --error-unmatch "$path" >/dev/null 2>&1; then
    existing+=("$path")
  fi
done
if [ "${#existing[@]}" -eq 0 ]; then
  echo "Nothing to stage."
  exit 0
fi
git add -A -- "${existing[@]}"
if git diff --staged --quiet; then
  echo 'No generated changes to commit.'
  exit 0
fi
git commit -q -m "$message"

for attempt in 1 2 3 4 5; do
  if git push origin "HEAD:${branch}"; then
    echo "Pushed on attempt ${attempt}."
    exit 0
  fi
  echo "Push rejected (attempt ${attempt}); rebasing on origin/${branch}."
  sleep $((attempt * 3))
  git fetch origin "${branch}"
  if ! git rebase -X theirs "origin/${branch}"; then
    git rebase --abort || true
    echo "::error::Rebase failed; giving up so nothing is overwritten."
    exit 1
  fi
done
echo "::error::Push failed after 5 attempts."
exit 1
