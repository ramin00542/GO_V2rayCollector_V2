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
bash deploy/check-subscription-tokens_test.sh
```

Web/subscription links (`parser.ErrNotConfig`), held http(s) proxies (`output.publish_http_proxies`), `purge-nonconfigs`, source-URL redaction and the publish safety net are covered by `internal/parser/notconfig_test.go`, `internal/output/snapshot_test.go`, `internal/purge`, `internal/domain/nonconfig_test.go`, the report tests and `deploy/check-subscription-tokens_test.sh`; the rules are described in `docs/PUBLIC-SPLIT.md`. Test data uses only fake hosts (`example.com`, `192.0.2.x`) and fake tokens.

The `Validate` workflow runs exactly these on every push and pull request, plus short fuzzing of the share-link parsers and a `staticcheck` / `govulncheck` lint job.

The QR encoder (`internal/qr`) is pinned by golden symbols that were decoded with an independent reader when it was written.

## Real connectivity tests

The quality phase tests each config for real:

1. **Xray-core** (preferred): a temporary Xray config with a local SOCKS inbound is started per link and `generate_204` is fetched through it. Install Xray and point to it with `XRAY_PATH` or `quality.tester.xray_path`. The collect workflow downloads a pinned, checksum-verified release.
2. **sing-box** for Hysteria2 and TUIC (Xray cannot run them): point to it with `SING_BOX_PATH` or `quality.tester.sing_box_path`. The collect workflow downloads a pinned, checksum-verified release; without it those protocols stay untested. The binary must be built with QUIC support: the official release is, but a plain `go install github.com/sagernet/sing-box/cmd/sing-box` is not and every Hysteria2/TUIC probe then fails with `sing-box exited before listening: ... QUIC is not included in this build ...` (the runner now includes the tool's own error line); build with `-tags with_quic,with_utls` instead. Hysteria2/TUIC also need outgoing UDP to the server, so a network that drops UDP cannot test them.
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

## Strict tier and IP range lists

ip-api.com labels many VPS, IP-leasing and VPN ranges as ordinary
residential ISPs. Each run therefore also downloads two public CIDR lists
(X4BNet `lists_vpn`, updated daily; configurable in `quality.ip_lists`):

- an exit IP in the **datacenter** list is classified `datacenter`, never
  residential;
- an exit IP in the **VPN** list is `flagged` and also leaves `clean_ip`.

If a list cannot be downloaded, classification falls back to ip-api only and
`output/strict/` stays empty for that run (a note is written to the report).

`output/strict/configs.txt` (and `_base64.txt`) is the hardest tier. A config
is listed only when all of these hold:

1. working in a real test, with the exit IP read through the tunnel;
2. residential by ip-api and not in either range list;
3. no DNSBL listing, with every answering zone checked;
4. every AI probe answered ok (not just `min_ok` of them);
5. the last `strict.min_tests` tests (default 3) passed and at least
   `strict.min_success_rate` (default 90%) of the kept history passed;
6. proxycheck.io (`quality.risk_check`) calls the exit IP a `Residential`
   or `Wireless` line, with no VPN or proxy flag, no attack history and a
   risk score of at most 33 out of 100.

The risk lookup is the same kind of per-IP profile that IP-quality sites
show (connection type, VPN/anonymizer, abuse, risk score). It runs only for
configs that already pass checks 1 to 5, the verdict is cached for 72 h, and
anonymous use is capped at 90 lookups per UTC day (proxycheck.io allows
about 100). Set the optional `PROXYCHECK_API_KEY` secret (free account) to
raise the cap to 900. If the quota is used up, candidates wait for the next
day and keep any cached verdict.

`status.json` in the same folder records the definition and counts. All
checks are anonymous and run from GitHub Actions outside Iran; no site can be
guaranteed to accept an IP.

### What happens to a working config on the next run

A config stays published while its latest test passed within
`tester.working_max_age_hours` (8 h). Each run re-tests up to
`max_tests_per_run` configs; one failed test does not remove a config, it is
removed after `history.remove_after_failures` (3) failures in a row and
re-tested again after `retest_removed_after_hours` (24 h). Records not seen
in any source for `history.retention_days` (7) are dropped.

AI probes also accept `blocked_headers` (for example
`{"cf-mitigated": "challenge"}`) to treat a Cloudflare bot challenge as
blocked; it is not enabled by default because challenges also hit
non-browser clients on good IPs.

## Which source a config came from

`data/state/configs.json` records each sighting under `observations`:
`telegram:<channel>` for a Telegram channel and `subscription:src-xxxxxxxxxx`
for a subscription source. The `src-` label is the first 10 hex digits of
the SHA-256 of the source URL in `config/sources.json`, so state files never
store subscription links. Sightings saved before this change show only
`subscription:`.
