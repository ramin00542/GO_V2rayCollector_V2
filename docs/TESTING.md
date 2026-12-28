# Testing

## Unit tests (no network)

Every network piece (Telegram, subscriptions, ip-api.com, DNSBL, GitHub code search, exit IP and AI probes, Xray and sing-box tunnels, the Cloudflare range list and edge handshakes) is replaced by fakes in the tests, so they run offline. The Cloudflare scanner is tested against a local TLS server; pipeline tests pass `Options.CDNScanner` / `CDNHTTPClient`, never the real network:

```bash
test -z "$(gofmt -l $(find . -name '*.go'))"
go vet ./...
go test ./...
go test -race -count=1 ./...
go run ./cmd/v2collector check-config
go run ./cmd/v2collector build-site -out /tmp/site
```

The `Validate` workflow runs exactly these on every push and pull request, plus short fuzzing of the share-link parsers and a `staticcheck` / `govulncheck` lint job.

The QR encoder (`internal/qr`) is pinned by golden symbols that were decoded with an independent reader when it was written.

## Real connectivity tests

The quality phase tests each config for real:

1. **Xray-core** (preferred): a temporary Xray config with a local SOCKS inbound is started per link and `generate_204` is fetched through it. Install Xray and point to it with `XRAY_PATH` or `quality.tester.xray_path`. The collect workflow downloads a pinned, checksum-verified release.
2. **sing-box** for Hysteria2 and TUIC (Xray cannot run them): point to it with `SING_BOX_PATH` or `quality.tester.sing_box_path`. The collect workflow downloads a pinned, checksum-verified release; without it those protocols stay untested.
3. **mihomo** validates the Clash profiles (`mihomo -t`): point to it with `MIHOMO_PATH` (or `CLASH_PATH`, `quality.client_formats.clash_path`). The collect workflow downloads a pinned, checksum-verified release; configs the binary rejects are dropped from the profile. sing-box profiles are checked with `sing-box check` the same way.
4. **Built-in Go dialers** (fallback): used for links Xray cannot run, or when Xray is missing (`quality.tester.mode`: `auto`, `xray` or `native`).

After a successful test the same tunnel is used for the exit IP lookup (`quality.exit_ip`) and, for the best unflagged configs, the anonymous AI-readiness probes (`quality.ai_check`).

## Testing your own links

```bash
./v2collector test-manual "trojan://password@host:443?sni=host#name"
./v2collector test-subscription "https://example.com/sub.txt"
./v2collector test-file ./my-configs.txt
./v2collector test-configs 50        # against config/target_sites.json
```

`test-configs` writes `reports/config_test_<time>.json` and `.md`. Target sites are listed in `config/target_sites.json` (name, URL, category, expected status); add or remove entries there.

## Notes

- Tests run from wherever the binary runs. In GitHub Actions that is outside Iran, so results inside Iran may differ.
- Each test has a timeout (`quality.tester.timeout_seconds`), the tests a budget (`budget_seconds`), and all network stages together `quality.total_budget_seconds`, so a run always finishes in time.
- The Cloudflare clean-IP scan (`quality.cdn_clean`) also runs outside Iran: the IPs that are fastest from an Iranian ISP can differ, so treat `output/cdn_clean/ips.txt` as candidates to try on your own connection.
