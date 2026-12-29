#!/usr/bin/env bash
# Offline tests for deploy/push-public.sh and the publish-path safety nets.
# Uses local bare repositories as the "public" remote; no network, no token.
set -euo pipefail

root="$(mktemp -d)"
trap 'rm -rf "$root"' EXIT
script="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/push-public.sh"
publish="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/publish-public.sh"
fail() { echo "FAIL: $*" >&2; exit 1; }
pass() { echo "ok - $*"; }

export GIT_AUTHOR_NAME=test GIT_AUTHOR_EMAIL=test@example.com
export GIT_COMMITTER_NAME=test GIT_COMMITTER_EMAIL=test@example.com

new_commit_repo() { # dir message
  mkdir -p "$1"
  git -C "$1" init -q -b main
  echo "$2" > "$1/file.txt"
  git -C "$1" add -A
  git -C "$1" commit -q -m "$2"
}

# 1. Push to an empty remote creates main with the orphan commit.
remote="$root/remote.git"
git init -q --bare "$remote"
work="$root/work1"
new_commit_repo "$work" "first"
(cd "$work" && PUBLIC_REPO_TOKEN=test-token PUBLIC_REPO=example/public \
  PUBLIC_REMOTE_URL="file://$remote" bash "$script" >/dev/null)
sha1="$(git --git-dir="$remote" rev-parse refs/heads/main)"
[ "$sha1" = "$(git -C "$work" rev-parse HEAD)" ] || fail "first push sha mismatch"
pass "push to empty remote creates main"

# 2. A second orphan commit replaces history (force-with-lease holds because
#    the lease is read right before pushing).
work2="$root/work2"
new_commit_repo "$work2" "second"
(cd "$work2" && PUBLIC_REPO_TOKEN=test-token PUBLIC_REPO=example/public \
  PUBLIC_REMOTE_URL="file://$remote" bash "$script" >/dev/null)
sha2="$(git --git-dir="$remote" rev-parse refs/heads/main)"
[ "$sha2" = "$(git -C "$work2" rev-parse HEAD)" ] || fail "second push sha mismatch"
[ "$(git --git-dir="$remote" rev-list --count refs/heads/main)" = "1" ] || fail "history is not a single orphan commit"
pass "second push keeps a single-commit history"

# 3. A stale lease is rejected: if the remote moves after the lease sha was
#    read, git refuses the update and leaves the remote untouched.
git clone -q -b main "$remote" "$root/other"
mkdir -p "$root/other"
git -C "$root/other" config user.email test@example.com
git -C "$root/other" config user.name test
echo concurrent > "$root/other/concurrent.txt"
git -C "$root/other" add -A && git -C "$root/other" commit -q -m concurrent
git -C "$root/other" push -q origin main
moved="$(git --git-dir="$remote" rev-parse refs/heads/main)"
[ "$moved" != "$sha2" ] || fail "setup: remote did not move"
work3="$root/work3"
new_commit_repo "$work3" "third"
if git -C "$work3" push -q --force-with-lease="refs/heads/main:${sha2}" "file://$remote" HEAD:refs/heads/main 2>/dev/null; then
  fail "stale lease push should have been rejected"
fi
[ "$(git --git-dir="$remote" rev-parse refs/heads/main)" = "$moved" ] || fail "rejected push changed the remote"
pass "stale lease is rejected and remote is untouched"

# 4. The token never appears in the URL or script output (fails against an
#    unreachable https host; output must not contain the secret).
secret="SUPERSECRET-TOKEN-9f8e7d"
out="$(cd "$work3" && PUBLIC_REPO_TOKEN="$secret" PUBLIC_REPO=example/public \
  PUBLIC_REMOTE_URL="https://127.0.0.1:9/example/public.git" GIT_HTTP_LOW_SPEED_LIMIT=1 GIT_HTTP_LOW_SPEED_TIME=5 \
  timeout 25 bash "$script" 2>&1 || true)"
if printf '%s' "$out" | grep -q "$secret"; then
  printf '%s\n' "$out" >&2
  fail "token leaked into push output"
fi
pass "token is not printed on failure"

if grep -nE 'x-access-token[^:]*:? *\$\{?PUBLIC_REPO_TOKEN' "$publish" "$script" | grep -q '@'; then
  fail "token embedded in a URL"
fi
grep -q -- '--force-with-lease' "$script" || fail "push script does not use --force-with-lease"
if grep -q -- '--force \\' "$publish"; then fail "publish script still force-pushes directly"; fi
grep -q 'push-public.sh' "$publish" || fail "publish script does not call push-public.sh"
pass "publish path uses push-public.sh, not an inline token URL"
echo "all push-public tests passed"
