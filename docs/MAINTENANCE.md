# Maintenance notes

## Dependency and vulnerability checks

Dependabot is configured in `.github/dependabot.yml` (Go modules and
GitHub Actions, weekly). The `go` directive in `go.mod` tracks the CI
toolchain family instead of lagging several releases behind.

`govulncheck` currently runs with `continue-on-error: true` in the
validate workflow, so a known vulnerability does not fail CI. To make it
blocking, remove `continue-on-error: true` from the govulncheck step in
`.github/workflows/validate.yml`.

`staticcheck` runs at the version pinned in `validate.yml`. The legacy
Shadowsocks `aes-*-cfb` methods need `cipher.NewCFBEncrypter/Decrypter`
(deprecated since Go 1.24); those two calls carry a targeted
`//lint:ignore SA1019` because CFB servers cannot be tested any other way.

## Freshness alerting

Collect is dispatched every hour by the Cloudflare scheduler
Worker, with the freshness watchdog workflow as fallback (collect.yml
itself has no schedule cron, so runs are not duplicated). If output
stops refreshing for over ~2.5 hours, the usual causes
are expired tokens, in this order: the scheduler Worker's GitHub token,
the public-repo publish token, then the Cloudflare deploy token. The
public proof of health is the `Updated:` line in
`reports/quality.md` of the public configs repository and the
`generated_at` field of `output/index.json`; either can be watched by
any uptime monitor without credentials.

## Where generated files live

Configs, subscription links, reports and the archive are never committed
to this repository (`output/`, `reports/`, `archive/` are git-ignored).
Collect restores them from the public repository at the start of a run and
publishes them back with `deploy/publish-public.sh`; see
`docs/PUBLIC-SPLIT.md`. Old commits of this repository from before the
split still contain generated files in their history.
