# Quality Report

Updated: `2026-12-27T22:45:16Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10118` |
| Tested this run | `2982` |
| Working this run | `1527` |
| Unsupported (skipped) | `18` |
| Not reached (time budget) | `0` |
| Test duration | `4m38s` |
| Working configs (recent) | `1645` |
| Removed after consecutive failures | `2209` |
| Countries (working, by exit IP) | `63` |
| best_50 entries | `50` (ss 20, vless 12, vmess 11, trojan 5, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 75, vmess 30, hysteria2 10, trojan 5) |
| Working protocol mix | `1645` (ss 1277, vless 296, vmess 46, hysteria2 21, trojan 5) |
| Protocol balance | best_50: trojan reserved 7 slots but only 5 working configs pass the quality floor |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 5 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (718), 🇳🇱 NL (142), 🇩🇪 DE (125), 🇬🇧 GB (99), 🇫🇷 FR (81), 🇨🇭 CH (65), 🇮🇹 IT (44), 🇯🇵 JP (43)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `659` on `632` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.51.18` | 🇺🇸 US | GTHost | `18ms` | hosting |
| `45.86.51.9` | 🇺🇸 US | GTHost | `18ms` | hosting |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `19ms` | hosting |
| `23.154.136.231` | 🇺🇸 US | GTHost | `20ms` | hosting |
| `38.107.226.124` | 🇺🇸 US | GTHost | `20ms` | residential/business |
| `23.154.136.42` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `23.154.136.22` | 🇺🇸 US | GTHost | `23ms` | hosting |
| `172.111.38.170` | 🇺🇸 US | GTHost | `25ms` | hosting |
| `172.111.38.69` | 🇺🇸 US | GTHost | `25ms` | hosting |
| `142.202.49.108` | 🇺🇸 US | GTHost | `26ms` | hosting |
| `23.154.136.117` | 🇺🇸 US | GTHost | `27ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `27ms` | residential/business |
| `38.107.226.37` | 🇺🇸 US | GTHost | `30ms` | residential/business |
| `142.202.49.74` | 🇺🇸 US | GTHost | `31ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `31ms` | hosting |
| `172.111.38.161` | 🇺🇸 US | GTHost | `31ms` | hosting |
| `172.111.38.151` | 🇺🇸 US | GTHost | `32ms` | hosting |
| `172.111.38.241` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `23.154.136.130` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `172.111.38.143` | 🇺🇸 US | GTHost | `39ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `15 of 16` |
| Working configs with a known exit IP | `1638` |
| Residential exits | `72` |
| Datacenter exits | `699` |
| Flagged exits (proxy/DNSBL) | `867` |
| Clean residential configs | `69 on 50 IPs` |
| AI checks this run | `100 (ok 96, blocked 4, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `709` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 282 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 645 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 337 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `121 working of 300 tested (775 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `6` |
| Variants tested / working | `30 / 13` |
| Duration | `19s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `76` | `78%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `cybrix_network` | yes | `42` | `25` | `60%` |
| `gang_connect` | yes | `103` | `61` | `59%` |
| `v2ray_alpha` | yes | `223` | `130` | `58%` |
| `v2all` | yes | `376` | `207` | `55%` |
| `tuunnel_net` | yes | `18` | `8` | `44%` |
| `v2ray313` | yes | `130` | `44` | `34%` |
| `configx2ray` | yes | `82` | `26` | `32%` |
| `vpn_ete` | yes | `115` | `23` | `20%` |
| `prrofile_purple` | yes | `165` | `26` | `16%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
