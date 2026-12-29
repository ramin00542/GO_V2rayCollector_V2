#!/usr/bin/env bash
# Test for check-subscription-tokens.sh: the project's own /sub/ links pass,
# a third-party /sub/<token> link (fake host and token) fails, and the
# failure output never contains the matched text.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
check="$here/check-subscription-tokens.sh"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
fail() { echo "FAIL: $*" >&2; exit 1; }

token="FAKEtoken0123456789abcdefFAKE"

mkdir -p "$work/clean/reports" "$work/clean/output"
cat > "$work/clean/reports/README.md" <<TXT
https://ramin00542.github.io/v2ray-configs/sub/best/best_200_base64.txt
https://ramin00542.github.io/v2ray-configs/sub/working/chunks/sub1_base64.txt
https://raw.githubusercontent.com/ramin00542/v2ray-configs/main/sub/${token}
https://cdn.jsdelivr.net/gh/ramin00542/v2ray-configs@main/sub/${token}
https://v2collector.ramin0057.workers.dev/sub/${token}
https://example.com/sub/short
https://example.com/sub/a_long_file_name_here_1234.txt
https://example.com/sub/${token}/more
https://example.com/subscription/${token}
TXT
echo "vless://id@example.com:443?security=tls#ok" > "$work/clean/output/vless.txt"
bash "$check" "$work/clean" || fail "own and harmless links must pass"
bash "$check" "$work/does-not-exist" || fail "a missing directory must pass"

for line in \
  "https://panel.example.com:2096/sub/${token}" \
  "http://192.0.2.5:8080/sub/${token}#name" \
  "failed: \`https://panel.example.com/sub/abcdEFGH12345678.ijklMNOP_qrstuvwx-yz\`" \
  "https://ramin00542.github.io/x/?u=https://panel.example.com/sub/${token}"; do
  rm -rf "$work/bad"
  mkdir -p "$work/bad/output"
  printf '%s\n' "$line" > "$work/bad/output/https.txt"
  if bash "$check" "$work/bad" 2> "$work/err"; then
    fail "a token link passed"
  fi
  grep -q '::error::' "$work/err" || fail "no ::error:: line"
  grep -q '^output/https.txt: 1$' "$work/err" || fail "missing path/count line"
  if grep -qE "FAKEtoken|ijklMNOP|panel\.example" "$work/err"; then
    fail "the failure output shows the matched text"
  fi
done
echo "check-subscription-tokens: ok"
