# Maintenance notes

## Dependency and vulnerability checks

Dependabot is configured in `.github/dependabot.yml` (Go modules and
GitHub Actions, weekly). The `go` directive in `go.mod` tracks the CI
toolchain family instead of lagging several releases behind.

`govulncheck` currently runs with `continue-on-error: true` in the
validate workflow, so a known vulnerability does not fail CI. Making it
fail requires editing `.github/workflows/validate.yml` (remove
`continue-on-error: true` from the govulncheck step); that file can only
be changed from the GitHub web UI by the repository owner.

## Freshness alerting

Collect is dispatched every 20 minutes by the Cloudflare scheduler
Worker, with the GitHub schedule and the freshness watchdog workflow as
fallbacks. If output stops refreshing for over an hour, the usual causes
are expired tokens, in this order: the scheduler Worker's GitHub token,
the public-repo publish token, then the Cloudflare deploy token. The
public proof of health is the `Updated:` line in
`reports/quality.md` of the public configs repository and the
`generated_at` field of `output/index.json`; either can be watched by
any uptime monitor without credentials.
