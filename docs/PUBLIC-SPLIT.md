# Public/private split

Goal: source code, configuration and state stay in this **private**
repository; every config, subscription link, report and archive is
published **only** to the public repository, refreshed every 20 minutes.

## Layout

| Where | Holds | Never holds |
|---|---|---|
| **Private** `ramin00542/GO_V2rayCollector_V2` (this repository) | source, `config/`, `data/state/`, `data/reports/` (health reports), workflows, docs | `output/`, `reports/`, `archive/`, a links README (all git-ignored) |
| **Public** `ramin00542/v2ray-configs` | `output/`, `reports/`, `archive/`, the built site (`index.html`, `sub/`, `qr/`), generated `README.md` | source, config, state |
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
never used for links: in Actions it names this private repository. Tests in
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
2. **Collect**: fetch, test, write `output/`, `reports/`, `archive/`.
3. **Commit state**: only `config/channels.csv`, `config/sources.json` and
   `data/state/` are committed to this repository.
4. **Publish**: `deploy/publish-public.sh` assembles `output/`, `reports/`
   (plus the health reports from `data/reports/`), `archive/`, the site and
   `README.md` (`v2collector public-readme`) and force-pushes one orphan commit.
5. **Cloudflare**: the same site is deployed with wrangler.

The channel/source health workflows write `reports/*-health.md` and commit
only `data/state/` and a copy in `data/reports/` (no configs); the next
Collect run publishes them.

### Why `data/state/` keeps config values

`data/state/configs.json` and `data/state/quality.json` store the config
links themselves, not only hashes. They are the collector's memory: each run
only sees the newest channel posts, so configs seen in earlier runs inside
the retention window are re-tested and re-published from these values.
Replacing them by hashes would make every run start from scratch and lose
most working configs. They stay in this private repository only.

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
