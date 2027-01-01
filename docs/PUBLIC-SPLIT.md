# Source/output split

This source repository is **public** at the owner's choice (2027-01-01),
so its code, configuration and `data/state/` — including the discovered
config values the state keeps between runs — are visible to everyone.
Generated configs, subscription links, reports and the archive are still
published to the separate public repository `ramin00542/v2ray-configs`
(single orphan commit, no history) and the Cloudflare site, refreshed
every 8 hours. Secrets are never in either repository: they live only in
GitHub Actions secrets and the scheduler Worker's secret store.

## Layout

| Where | Holds | Never holds |
|---|---|---|
| **Public source** `ramin00542/GO_V2rayCollector_V2` (this repository) | source, `config/`, `data/state/`, `data/reports/` (health reports), workflows, docs | `output/`, `reports/`, `archive/`, a links README (all git-ignored) |
| **Public output** `ramin00542/v2ray-configs` | `output/`, `reports/`, `archive/`, the built site (`index.html`, `sub/`, `qr/`), generated `README.md` | source, config, state |
| **Cloudflare** `v2collector.ramin0057.workers.dev` | the same built site, redeployed every Collect run | — |

Every publish is a single orphan commit (`deploy/publish-public.sh`), so the
public repository never accumulates history and never contains source.

### Link layout in the public repository

- raw: `https://raw.githubusercontent.com/ramin00542/v2ray-configs/main/output/<path>`
- jsDelivr: `https://cdn.jsdelivr.net/gh/ramin00542/v2ray-configs@main/output/<path>`
- GitHub Pages (branch `main`, folder `/`): `https://ramin00542.github.io/v2ray-configs/sub/<path>`
  (the site mirrors `output/<path>` as `sub/<path>`; `output/<path>` is also served).

Every generated link (reports, site, public README) uses the public
repository. The repository is configurable: `PUBLIC_REPO` (default
`ramin00542/v2ray-configs`), `PUBLIC_BRANCH` (default `main`),
`PUBLIC_PAGES_URL` (default derived from the repository) and
`PUBLIC_SITE_URL` (default the Cloudflare site). `GITHUB_REPOSITORY` is
never used for links: in Actions it names this source repository. Tests in
`internal/userreport` and `internal/site` fail if a generated link points at
the source repository, and the publish script refuses to push such a tree.

## How a Collect run uses both repositories

1. **Restore**: shallow-clone the public repository and copy its `output/`,
   `reports/` and `archive/` into the workspace. This keeps
   `reports/history.csv` and `archive/daily/` continuous, since they are
   not committed here. Best effort: if the clone fails they start fresh.
   When the public copy has no `archive/daily/` (it was never copied
   there at the split), the step restores it once from the newest commit
   of this repository that still had it, into the workspace only;
   `archive/` stays git-ignored here.
2. **Purge**: `v2collector purge-nonconfigs` drops web/subscription links
   that older versions kept as configs (see below) from `data/state/` and
   from the restored `output/`, `archive/`, `reports/` and `data/reports/`.
   It prints counts only and does nothing when the folders are missing.
3. **Collect**: fetch, test, write `output/`, `reports/`, `archive/`.
4. **Commit state**: only `config/channels.csv`, `config/sources.json` and
   `data/state/` are committed to this repository.
5. **Publish**: `deploy/publish-public.sh` assembles `output/`, `reports/`
   (plus the health reports from `data/reports/`), `archive/`, the site and
   `README.md` (`v2collector public-readme`) and force-pushes one orphan commit.
6. **Cloudflare**: the same site is deployed with wrangler.

The channel/source health workflows write `reports/*-health.md` and commit
only `data/state/` and a copy in `data/reports/` (no configs); the next
Collect run publishes them.

### Why `data/state/` keeps config values

`data/state/configs.json` and `data/state/quality.json` store the config
links themselves, not only hashes. They are the collector's memory: each run
only sees the newest channel posts, so configs seen in earlier runs inside
the retention window are re-tested and re-published from these values.
Replacing them by hashes would make every run start from scratch and lose
most working configs. Since this repository is public, those values are
visible here too; they are the same public-source configs that get
published after testing, and no credential of the owner's is among them.

### Web links, subscription links and http(s) proxies

- **Parser rule.** An `http://` / `https://` link is a config only when it
  is a proxy: `user:pass@host:port`, path empty or `/`, no query except the
  remark keys (`remarks`, `remark`, `ps`, `name`) and `sni`; a fragment is
  allowed. Every other http(s) link (web pages, subscription-panel links
  `host:port/sub/<token>`, bare `host:port`) is skipped with
  `parser.ErrNotConfig`. Skipped links are not counted as "Rejected
  candidates"; `reports/collector_stats.md` shows their count separately
  (never the links). `t.me/proxy` and `t.me/socks` links are unchanged.
  Subscription-panel links (`/sub/<token>`) never enter the discovery queue.
- **Held proxies.** `output.publish_http_proxies` in `config/collector.json`
  (default `false`) decides whether http(s) proxies with credentials are
  published. While it is off they stay in `data/state/` but no
  `http.txt`/`https.txt` is written for any folder; the run logs the count
  and `collector_stats.md` shows "HTTP/HTTPS proxies with credentials (held,
  not published)". `check-config` prints the current value.
- **purge-nonconfigs / Collect.** Both remove values that fail the rule (and
  any value carrying a `/sub/<token>` link) from `configs.json` and
  `quality.json`, remove `/sub/<token>` candidates from `candidates.json`,
  and redact saved fetch errors in `health.json`. The command also cleans the
  generated text files (`.txt`, `.md`, `.csv`, `.json`, `.yaml`; base64
  subscription files are decoded, cleaned and re-encoded in their own
  encoding). Running it twice changes nothing.
- **No source URLs in logs or reports.** Sources are named by
  `domain.SourceID` (`src-xxxxxxxxxx`); fetch errors pass through
  `domain.RedactSourceURL` before they reach logs, reports or state.
  `config/sources.json` and the keys of `data/state/health.json` keep the
  URLs because the collector needs them.
- **Safety net.** `deploy/publish-public.sh` runs
  `deploy/check-subscription-tokens.sh` on the assembled tree and refuses to
  publish (exit 1, `::error::`) when any file holds an http(s) link with a
  `/sub/<token>` path (one segment of 16+ `[A-Za-z0-9_-]`, optionally with
  dot-separated parts of 8+ characters as signed tokens have, not followed
  by `/` or a short extension) on a host other than the project's own
  (`ramin00542.github.io`, `raw.githubusercontent.com/ramin00542/v2ray-configs`,
  `cdn.jsdelivr.net/gh/ramin00542/v2ray-configs`,
  `v2collector.ramin0057.workers.dev`). It prints file paths and counts
  only. `bash deploy/check-subscription-tokens_test.sh` tests it.

### Archive

`archive/` (daily snapshots for `retention.daily_days` plus a rolling set,
about 10 MB) is published to the public repository. The public repository
is a single orphan commit, so the archive does not grow its history.

## Secrets (Actions secrets of this repository)

- `PUBLIC_REPO_TOKEN`: fine-grained PAT, only `v2ray-configs`,
  Contents read/write.
- `CLOUDFLARE_API_TOKEN` (Workers Scripts edit) and `CLOUDFLARE_ACCOUNT_ID`.
- The scheduler Worker's own token is described in `docs/SCHEDULING.md`.

## Checking a publish locally

```bash
go build -o /tmp/v2collector ./cmd/v2collector
PUBLIC_REPO=ramin00542/v2ray-configs V2COLLECTOR_BIN=/tmp/v2collector \
  PUBLISH_DRY_RUN=1 PUBLISH_KEEP_TREE=/tmp/public-tree \
  bash deploy/publish-public.sh
```

This needs a local `output/` (from `v2collector collect`, or copied from
the public repository) and pushes nothing.
