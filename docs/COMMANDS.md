# Command reference

All commands run as `v2collector [-root PATH] <command> [args]` (or `go run ./cmd/v2collector <command>`). `-root` is the project folder that contains `config/` (default: current directory).

| Command | What it does | Arguments |
|---|---|---|
| `check-config` | Validates `config/channels.csv`, `sources.json`, `collector.json`, `github.json` | – |
| `collect` | Fetches every channel and subscription, runs discovery, writes `output/temporary` and `archive/`, then runs the quality phase and refreshes `reports/` | – |
| `quality` | Runs only the quality phase (real tests, exit IP, residential, AI check, outputs, `reports/README.md`) on the saved state | – |
| `reenable-channels` | Re-enables channels that the quality phase auto-disabled | – |
| `scan-channels` | Health check of all Telegram channels → `reports/channels-health.md` | – |
| `revive-channels` | Health check of disabled/dormant channels only | – |
| `check-sources` | Health check of all subscription sources → `reports/sources-health.md` | – |
| `test-configs` | Tests collected configs against `config/target_sites.json` | `[max_configs]` (default 50) |
| `test-subscription` | Downloads one subscription URL and tests its configs | `<url>` |
| `test-file` | Tests configs from a local file | `<path>` |
| `test-manual` | Tests one config link or one subscription URL | `<link or url>` |
| `web` | Starts the web dashboard (localhost only by default) | `-host`, `-port`, `-token` |
| `update` | Runs the subscription updater (`config/updater.json`) | – |
| `compare` | Compares saved test reports | `<report> [report…]` |
| `upload-cdn` | Uploads outputs to the CDN configured in `config/cdn.json` | – |

## Common examples

```bash
go build -o v2collector ./cmd/v2collector

./v2collector check-config                 # validate configuration
./v2collector collect                      # full run, same as the GitHub Action
./v2collector quality                      # re-run tests/outputs on saved state
XRAY_PATH=/usr/local/bin/xray ./v2collector quality   # use a specific Xray binary

./v2collector test-subscription "https://example.com/sub.txt"
./v2collector test-manual "vless://uuid@host:443?security=tls&type=ws#name"
./v2collector test-configs 100

./v2collector web -port 8080                                  # http://localhost:8080
./v2collector web -host 0.0.0.0 -port 8080 -token "long-random-secret"
```

## What `collect` writes

| Path | Content |
|---|---|
| `data/state/configs.json` | every collected config with first/last seen and where it was seen |
| `data/state/candidates.json` | discovery queue (channel and subscription candidates) |
| `data/state/quality.json` | per-config test history, exit IP and AI results |
| `data/state/ipintel.json` | DNS, GeoIP, DNSBL cache |
| `data/state/health.json` | channel and source health |
| `output/temporary/` | today's raw collection (by source and protocol) |
| `output/best`, `working`, `split`, `residential`, `ai`, `clean_ip`, `clash`, `singbox` | quality outputs, see the README |
| `archive/daily/<date>/`, `archive/all/` | daily snapshots (30 days) and a 7-day rolling snapshot |
| `reports/README.md` | the user-friendly page (Persian + English) |
| `reports/quality.md`, `collector_stats.md`, `discovery_report.md`, `channels_report.md`, `sources_report.md`, `links.md`, `manifest.json`, `history.csv` | technical reports |

## Troubleshooting

- **`configuration invalid`** – run `check-config`; it names the field that is wrong.
- **No working configs** – check `reports/quality.md` (test engine line). Without Xray the built-in dialers test fewer protocols; set `XRAY_PATH` or `quality.tester.xray_path`.
- **Slow local runs** – lower `quality.tester.max_tests_per_run`, `budget_seconds` and `quality.ai_check.max_per_run` in `config/collector.json`.
- **GeoIP stopped early** – ip-api.com allows 15 batch requests per minute; the rest continues on the next run.
