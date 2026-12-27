#!/usr/bin/env bash
# Publish configs + site to the public configs-only repository.
#
# The source repository stays private; this script is the only bridge.
# It assembles a fresh tree (output/, reports/, built site) and force-pushes
# it as a single orphan commit, so the public repository never accumulates
# history and never contains source code, config or state.
#
# Required environment:
#   PUBLIC_REPO         owner/name of the public repository
#   PUBLIC_REPO_TOKEN   fine-grained PAT, Contents read/write on PUBLIC_REPO only
#   V2COLLECTOR_BIN     path to the built v2collector binary
# Optional:
#   PUBLISH_DRY_RUN=1   assemble the tree and print it, push nothing
set -euo pipefail

: "${PUBLIC_REPO:?PUBLIC_REPO is not set}"
: "${V2COLLECTOR_BIN:?V2COLLECTOR_BIN is not set}"
if [ "${PUBLISH_DRY_RUN:-}" != "1" ]; then
  : "${PUBLIC_REPO_TOKEN:?PUBLIC_REPO_TOKEN is not set}"
fi

work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT
tree="$work/tree"
mkdir -p "$tree"

# Configs and reports, exactly as generated.
cp -a output reports "$tree/"

# Site built against the public repository so raw/jsDelivr/Pages links
# point at public files, never at the private source repository.
"$V2COLLECTOR_BIN" build-site -out "$work/site" -repo "$PUBLIC_REPO" -branch main
cp -a "$work/site/." "$tree/"

cat > "$tree/README.md" <<'EOF'
# V2Ray Configs

Tested free V2Ray subscription configs, refreshed every 20 minutes.

- Website: https://v2collector.ramin0057.workers.dev/
- Light pack, 20 configs (base64): `output/best/light_base64.txt`
- Best 200 (base64): `output/best/best_200_base64.txt`
- Iran tier, estimated reachability (base64): `output/best/iran_base64.txt`
- Fast tier (base64): `output/best/fast_base64.txt`
- Secure tier (base64): `output/best/secure_base64.txt`
- All working (base64): `output/working/all_base64.txt`
- Telegram MTProto proxies: `output/mtproto/proxies.txt`
- Machine-readable index: `output/index.json`

Configs are collected from public sources and connectivity-tested before
publishing. Tests run from servers outside Iran; reachability inside Iran
may differ. This repository contains generated output only.

## فارسی

کانفیگ‌های رایگان و تست‌شده‌ی V2Ray که هر ۲۰ دقیقه تازه می‌شوند. برای شروع
سریع «بسته‌ی سبک» و برای احتمال دسترسی بیشتر «سطح ایران» را از سایت بردارید:
https://v2collector.ramin0057.workers.dev/

## Русский

Бесплатные проверенные конфигурации V2Ray, обновляются каждые 20 минут.
Подписки: `output/best/light_base64.txt` (лёгкий пакет),
`output/best/best_200_base64.txt` (лучшие 200),
`output/best/fast_base64.txt` (быстрые). Сайт:
https://v2collector.ramin0057.workers.dev/

## 中文

免费且经过连通性测试的 V2Ray 配置，每 20 分钟更新。订阅：
`output/best/light_base64.txt`（轻量包）、
`output/best/best_200_base64.txt`（最佳 200）、
`output/best/fast_base64.txt`（快速）。网站：
https://v2collector.ramin0057.workers.dev/
EOF

# Safety net: refuse to publish anything that looks like source or state.
if find "$tree" -name '*.go' -o -name 'go.mod' -o -path '*/data/state/*' -o -path '*/config/*' | grep -q .; then
  echo "::error::refusing to publish: source/state files in public tree" >&2
  find "$tree" -name '*.go' -o -name 'go.mod' -o -path '*/data/state/*' -o -path '*/config/*' >&2
  exit 1
fi

if [ "${PUBLISH_DRY_RUN:-}" = "1" ]; then
  echo "dry run: public tree assembled at $tree"
  find "$tree" -type f | wc -l
  du -sh "$tree"
  trap - EXIT
  exit 0
fi

cd "$tree"
git init -q -b main
git config user.name 'github-actions[bot]'
git config user.email '41898282+github-actions[bot]@users.noreply.github.com'
git add -A
git commit -q -m "chore: refresh tested configs $(date -u +%Y-%m-%dT%H:%MZ)"
# Single orphan commit every time: history stays flat, repo stays small.
git push -q --force \
  "https://x-access-token:${PUBLIC_REPO_TOKEN}@github.com/${PUBLIC_REPO}.git" main
echo "published to ${PUBLIC_REPO}"
