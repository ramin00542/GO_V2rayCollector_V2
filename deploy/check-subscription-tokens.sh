#!/usr/bin/env bash
# Safety net: refuse a public tree that contains a third-party subscription
# link with a personal token (http(s)://host[:port]/.../sub/<token>).
#
# Usage: check-subscription-tokens.sh DIR
#
# A token is one path segment of 16+ characters [A-Za-z0-9_-] (signed
# tokens may add dot-separated parts of 8+ characters) right after /sub/,
# not followed by another segment or a short file extension. Links on the
# project's own public hosts are allowed (their /sub/ paths are published
# subscription files such as /sub/best/best_200_base64.txt).
#
# On failure it prints only file paths and match counts, never the matched
# text, and exits 1. Exits 0 when DIR is clean or does not exist.
set -euo pipefail

dir="${1:?usage: check-subscription-tokens.sh DIR}"
if [ ! -d "$dir" ]; then
  exit 0
fi

token_re='https?://[^[:space:]"'"'"'<>]+/sub/[A-Za-z0-9_-]{16,}(\.[A-Za-z0-9_-]{8,})*([^A-Za-z0-9_./-]|$)'
own_re='^https?://(ramin00542\.github\.io/|raw\.githubusercontent\.com/ramin00542/v2ray-configs/|cdn\.jsdelivr\.net/gh/ramin00542/v2ray-configs|v2collector\.ramin0057\.workers\.dev/)'

# count_matches FILE: third-party token links in FILE. Every match is split
# at each embedded http(s):// so a URL nested in another is judged on its own.
count_matches() {
  { grep -oE "$token_re" "$1" 2>/dev/null || true; } \
    | sed -E 's#(https?://)#\n\1#g' \
    | { grep -E "^${token_re}" || true; } \
    | { grep -cvE "$own_re" || true; }
}

total=0
files=0
while IFS= read -r -d '' file; do
  n="$(count_matches "$file")"
  n="${n:-0}"
  if [ "$n" -gt 0 ]; then
    echo "${file#"$dir"/}: $n" >&2
    total=$((total + n))
    files=$((files + 1))
  fi
done < <(grep -rlIZE "$token_re" "$dir" 2>/dev/null || true)

if [ "$total" -gt 0 ]; then
  echo "::error::refusing to publish: ${total} third-party subscription link(s) with a token in ${files} file(s)" >&2
  exit 1
fi
