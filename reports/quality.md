# Quality Report

Updated: `2026-12-27T22:05:32Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10101` |
| Tested this run | `2967` |
| Working this run | `1515` |
| Unsupported (skipped) | `33` |
| Not reached (time budget) | `0` |
| Test duration | `5m17s` |
| Working configs (recent) | `1945` |
| Removed after consecutive failures | `2209` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 14, vmess 9, trojan 5, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 75, vmess 30, hysteria2 10, trojan 5) |
| Working protocol mix | `1945` (ss 1308, vless 562, vmess 46, hysteria2 24, trojan 5) |
| Protocol balance | best_50: trojan reserved 7 slots but only 5 working configs pass the quality floor |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 5 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (776), 🇳🇱 NL (188), 🇩🇪 DE (167), 🇬🇧 GB (118), 🇫🇷 FR (93), 🇨🇭 CH (75), 🇯🇵 JP (50), 🇮🇹 IT (48)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `813` on `761` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `95.215.201.18` | 🇺🇸 US | GTHost | `23ms` | hosting |
| `45.43.192.90` | 🇺🇸 US | Datacamp Limited | `41ms` | hosting |
| `45.43.206.135` | 🇺🇸 US | GTHost | `51ms` | hosting |
| `45.43.206.18` | 🇺🇸 US | GTHost | `52ms` | hosting |
| `45.43.206.144` | 🇺🇸 US | GTHost | `56ms` | hosting |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `45.43.206.117` | 🇺🇸 US | GTHost | `63ms` | hosting |
| `45.43.206.162` | 🇺🇸 US | GTHost | `66ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `45.43.206.9` | 🇺🇸 US | GTHost | `75ms` | hosting |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `67.220.70.102` | 🇺🇸 US | GTHost | `78ms` | hosting |
| `185.122.130.18` | 🇬🇧 GB | Next Global Services L.P. | `80ms` | residential/business |
| `176.116.34.18` | 🇺🇸 US | Datacamp Limited | `82ms` | residential/business |
| `176.116.34.9` | 🇺🇸 US | Datacamp Limited | `84ms` | residential/business |
| `31.59.70.9` | 🇺🇸 US | Datacamp Limited | `84ms` | residential/business |
| `172.252.128.18` | 🇺🇸 US | GTHost | `86ms` | hosting |
| `173.232.182.117` | 🇺🇸 US | GTHost | `86ms` | hosting |
| `173.232.182.153` | 🇺🇸 US | GTHost | `87ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `7 of 8` |
| Working configs with a known exit IP | `1931` |
| Residential exits | `122` |
| Datacenter exits | `811` |
| Flagged exits (proxy/DNSBL) | `998` |
| Clean residential configs | `116 on 68 IPs` |
| AI checks this run | `5 (ok 4, blocked 1, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `845` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 536 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 653 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 606 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `122 working of 300 tested (777 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 20` |
| Duration | `23s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `76` | `78%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `cybrix_network` | yes | `42` | `25` | `60%` |
| `gang_connect` | yes | `103` | `61` | `59%` |
| `v2ray_alpha` | yes | `223` | `130` | `58%` |
| `v2all` | yes | `355` | `197` | `55%` |
| `tuunnel_net` | yes | `15` | `7` | `47%` |
| `v2ray313` | yes | `130` | `44` | `34%` |
| `configx2ray` | yes | `82` | `26` | `32%` |
| `vpn_ete` | yes | `115` | `23` | `20%` |
| `prrofile_purple` | yes | `155` | `19` | `12%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
