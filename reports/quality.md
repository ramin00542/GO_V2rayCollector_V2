# Quality Report

Updated: `2026-12-27T20:23:03Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3903` |
| Tested this run | `1706` |
| Working this run | `1660` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m5s` |
| Working configs (recent) | `2343` |
| Removed after consecutive failures | `2194` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 12, vmess 9, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `2343` (ss 1336, vless 925, vmess 45, hysteria2 30, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (943), 🇩🇪 DE (204), 🇳🇱 NL (203), 🇬🇧 GB (133), 🇫🇷 FR (105), 🇯🇵 JP (81), 🇨🇭 CH (74), 🇮🇹 IT (53)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `977` on `905` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `167.88.62.39` | 🇺🇸 US | GTHost | `67ms` | hosting |
| `173.232.182.45` | 🇺🇸 US | GTHost | `68ms` | hosting |
| `167.88.62.7` | 🇺🇸 US | GTHost | `69ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `173.232.182.144` | 🇺🇸 US | GTHost | `70ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `71ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `72ms` | hosting |
| `216.152.155.209` | 🇺🇸 US | GTHost | `75ms` | hosting |
| `38.68.134.94` | 🇺🇸 US | GTHost | `76ms` | residential/business |
| `67.220.73.115` | 🇺🇸 US | GTHost | `76ms` | hosting |
| `67.220.73.211` | 🇺🇸 US | GTHost | `76ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `77ms` | hosting |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `173.232.182.99` | 🇺🇸 US | GTHost | `82ms` | hosting |
| `38.68.134.139` | 🇺🇸 US | GTHost | `82ms` | residential/business |
| `38.114.121.31` | 🇺🇸 US | GTHost | `83ms` | residential/business |
| `173.232.182.72` | 🇺🇸 US | GTHost | `93ms` | hosting |
| `173.232.182.117` | 🇺🇸 US | GTHost | `100ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `5 of 8` |
| Working configs with a known exit IP | `2332` |
| Residential exits | `145` |
| Datacenter exits | `999` |
| Flagged exits (proxy/DNSBL) | `1188` |
| Clean residential configs | `137 on 79 IPs` |
| AI checks this run | `4 (ok 4, blocked 0, unknown 0, tunnel failed 1, not reached 0)` |
| ai_ok configs | `1040` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 900 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 732 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 975 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 22` |
| Duration | `23s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `99` | `75` | `76%` |
| `gang_connect` | yes | `103` | `69` | `67%` |
| `v2ray_alpha` | yes | `224` | `144` | `64%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2all` | yes | `330` | `203` | `62%` |
| `cybrix_network` | yes | `42` | `25` | `60%` |
| `v2ray313` | yes | `130` | `49` | `38%` |
| `configx2ray` | yes | `85` | `31` | `36%` |
| `vpn_ete` | yes | `115` | `23` | `20%` |
| `prrofile_purple` | yes | `154` | `17` | `11%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
