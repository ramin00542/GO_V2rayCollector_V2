# Testing

## Unit tests (no network)

Every network piece (Telegram, subscriptions, ip-api.com, DNSBL, GitHub code search, exit IP and AI probes, Xray tunnels) is replaced by fakes in the tests, so they run offline:

```bash
test -z "$(gofmt -l $(find . -name '*.go'))"
go vet ./...
go test ./...
go test -race -count=1 ./...
go run ./cmd/v2collector check-config
```

The `Validate` workflow runs exactly these on every push and pull request.

## Real connectivity tests

The quality phase tests each config for real:

1. **Xray-core** (preferred): a temporary Xray config with a local SOCKS inbound is started per link and `generate_204` is fetched through it. Install Xray and point to it with `XRAY_PATH` or `quality.tester.xray_path`. The collect workflow downloads a pinned, checksum-verified release.
2. **Built-in Go dialers** (fallback): used for links Xray cannot run, or when Xray is missing (`quality.tester.mode`: `auto`, `xray` or `native`).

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
- Each test has a timeout (`quality.tester.timeout_seconds`) and the whole phase a budget (`budget_seconds`), so a run always finishes in time.
