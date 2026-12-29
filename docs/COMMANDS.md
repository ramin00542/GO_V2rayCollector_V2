# Command reference

All commands run as `v2collector [-root PATH] <command> [args]` (or `go run ./cmd/v2collector <command>`). `-root` is the project folder that contains `config/` (default: current directory).

| Command | What it does | Arguments |
|---|---|---|
| `check-config` | Validates `config/channels.csv`, `sources.json`, `collector.json`, `github.json` | – |
| `collect` | Fetches every channel and subscription, runs discovery, writes `output/temporary` and `archive/`, then runs the quality phase and refreshes `reports/` | – |
| `purge-nonconfigs` | Removes http(s) web/subscription links that are not configs from `data/state/` and from `output/`, `archive/`, `reports/`, `data/reports/`; prints counts only (see `docs/PUBLIC-SPLIT.md`) | – |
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
| `build-site` | Builds the static GitHub Pages site from `output/` (no network): Persian page, copy buttons, QR codes, filter, mirrored files under `sub/` | `-out DIR` (default `site/`), `-repo owner/name` (default `PUBLIC_REPO` or `ramin00542/v2ray-configs`), `-branch`, `-pages-url` |
| `public-readme` | Writes the README of the public configs repository from `output/`: Persian-first page with every existing file (raw / jsDelivr / Pages), counts, last update in Tehran time, short English and Russian sections | `-out FILE`, `-repo`, `-branch`, `-pages-url` |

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

./v2collector build-site -out /tmp/site               # then open /tmp/site/index.html

./v2collector web -port 8080                                  # http://localhost:8080
./v2collector web -port 0                                     # let the OS pick a free port (printed on start)
./v2collector web -host 0.0.0.0 -port 8080 -token "long-random-secret"
```

## What `collect` writes

`output/`, `reports/` and `archive/` are git-ignored in this repository and
published only to the public repository `ramin00542/v2ray-configs`
(see `docs/PUBLIC-SPLIT.md`). Every generated link points there; set
`PUBLIC_REPO` (and optionally `PUBLIC_BRANCH`, `PUBLIC_PAGES_URL`,
`PUBLIC_SITE_URL`) to target another repository.

| Path | Content |
|---|---|
| `data/state/configs.json` | every collected config with first/last seen and where it was seen |
| `data/state/candidates.json` | discovery queue (channel and subscription candidates) |
| `data/state/quality.json` | per-config test history, exit IP and AI results |
| `data/state/ipintel.json` | DNS, GeoIP, DNSBL cache |
| `data/state/health.json` | channel and source health |
| `output/temporary/` | today's raw collection (by source and protocol) |
| `output/best`, `working`, `split`, `residential`, `ai`, `clean_ip`, `clash`, `singbox` | quality outputs, see the public repository's README |
| `output/working/chunks/sub<N>.txt` / `sub<N>_base64.txt` | `working/all` cut into files of 500 configs, best first (`sub1` holds the best), for clients that refuse or choke on one large subscription; listed in `output/index.json` (`chunks`, `chunk_size`) |
| `output/cdn_clean/` | `ips.txt` / `ips.json` (fastest Cloudflare IPs with handshake latency) and `configs.txt` / `configs_base64.txt` (working CDN-fronted configs rewritten to those IPs) |
| `archive/daily/<date>/`, `archive/all/` | daily snapshots (30 days) and a 7-day rolling snapshot |
| `reports/README.md` | the user page (Persian RTL + short English): every subscription file that exists after the run, with counts, raw / jsDelivr / GitHub Pages links and sample configs |
| `reports/quality.md`, `collector_stats.md` (run + discovery queue), `history.csv` (last 1000 runs) | technical reports written by `collect` |
| `reports/channels-health.md`, `sources-health.md` | written by `scan-channels` / `check-sources`; the health workflows keep a copy in `data/reports/`, which the publish step copies into the public `reports/` |

Curated lists (`best/*`, `clash/*`, `singbox/*`) list each server account
once: links that share host, port and credential (for CDN transports also
the Host header) count as one server, so reposts of one inbound with a
random SNI subdomain do not fill several slots. `working/` keeps every
distinct link. Client profiles, deep links and site headers: see
`docs/CLIENTS.md`.

Every `collect` rebuilds each output folder atomically (a country or protocol that disappeared loses its file), deletes folders under `output/` that the current settings no longer produce, prunes `archive/daily/` to `retention.daily_days`, and deletes the legacy reports `links.md`, `manifest.json`, `channels_report.md`, `sources_report.md` and `discovery_report.md`.

## Troubleshooting

- **`configuration invalid`** – run `check-config`; it names the field that is wrong.
- **No working configs** – check `reports/quality.md` (test engine line). Without Xray the built-in dialers test fewer protocols; set `XRAY_PATH` or `quality.tester.xray_path`.
- **Slow local runs** – lower `quality.tester.max_tests_per_run`, `budget_seconds` and `quality.ai_check.max_per_run` in `config/collector.json`.
- **Run takes too long** – everything network-bound in the quality phase stops at `quality.total_budget_seconds`; stages that did not fit are noted in `reports/quality.md` and keep their previous files.
- **Hysteria2 / TUIC never tested** – install sing-box and set `SING_BOX_PATH` or `quality.tester.sing_box_path`.
- **`output/cdn_clean` is empty** – no working config goes through Cloudflare with TLS on a CDN transport (ws, grpc, httpupgrade, xhttp), or the budget ran out first; `ips.txt` is still written.
- **Pages site not updating** – Settings → Pages → Source must be **GitHub Actions**; the `Pages` workflow only runs after a *successful* Collect run on `main`.
- **GeoIP stopped early** – ip-api.com allows 15 batch requests per minute; the rest continues on the next run.
- **GeoIP skipped: allow_insecure_http** – the endpoint is `http://` and `quality.geoip.allow_insecure_http` is false. Either opt in, use an `https://` endpoint, or set an ip-api Pro key in the env var named by `quality.geoip.api_key_env` (default `IP_API_KEY`): with a key the free endpoint is upgraded to `https://pro.ip-api.com/batch` automatically.
