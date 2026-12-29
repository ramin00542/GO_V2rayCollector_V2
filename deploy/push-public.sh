#!/usr/bin/env bash
# Force-push the current commit to the public repository's branch.
#
# The token is passed as an HTTP Authorization header through the
# environment (GIT_CONFIG_*), never inside the remote URL: a URL token ends
# up in error messages and git logs. The push uses --force-with-lease with
# the sha read from the remote right before pushing, so a concurrent update
# to the public branch makes the push fail instead of being overwritten
# silently (history stays a single orphan commit either way).
#
# Required environment:
#   PUBLIC_REPO         owner/name of the public repository
#   PUBLIC_REPO_TOKEN   fine-grained PAT with Contents read/write there
# Optional:
#   PUBLIC_REMOTE_URL   override the git remote URL (tests)
#   PUBLIC_BRANCH       branch to publish to (default: main)
set -euo pipefail

: "${PUBLIC_REPO_TOKEN:?PUBLIC_REPO_TOKEN is not set}"
remote_url="${PUBLIC_REMOTE_URL:-https://github.com/${PUBLIC_REPO:?PUBLIC_REPO is not set}.git}"
branch="${PUBLIC_BRANCH:-main}"

# Never prompt for credentials and never let a helper store them.
export GIT_TERMINAL_PROMPT=0
export GIT_ASKPASS=true
export GIT_CONFIG_NOSYSTEM=1

# Authorization: basic base64("x-access-token:<token>") as an env-supplied
# git config entry so the secret is not on the command line either.
auth="$(printf 'x-access-token:%s' "$PUBLIC_REPO_TOKEN" | base64 | tr -d '\r\n')"
export GIT_CONFIG_COUNT=1
export GIT_CONFIG_KEY_0=http.extraHeader
export GIT_CONFIG_VALUE_0="Authorization: basic ${auth}"

remote_sha="$(git ls-remote "$remote_url" "refs/heads/${branch}" | awk 'NR==1 {print $1}')"
if [ -n "$remote_sha" ]; then
  lease="refs/heads/${branch}:${remote_sha}"
else
  # Empty expectation: the branch must still not exist at push time.
  lease="refs/heads/${branch}:"
fi
echo "pushing to ${remote_url} (${branch}); lease on ${remote_sha:-<absent>}"
git push --porcelain --force-with-lease="$lease" "$remote_url" "HEAD:refs/heads/${branch}"
