# Quality Report

Updated: `2026-12-27T20:45:02Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3719` |
| Tested this run | `1699` |
| Working this run | `1630` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m12s` |
| Working configs (recent) | `2318` |
| Removed after consecutive failures | `2194` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 13, vmess 8, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `2318` (ss 1326, vless 910, vmess 45, hysteria2 30, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (942), 🇩🇪 DE (203), 🇳🇱 NL (196), 🇬🇧 GB (128), 🇫🇷 FR (103), 🇨🇭 CH (74), 🇯🇵 JP (72), 🇮🇹 IT (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `974` on `901` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.86.51.9` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `45.86.51.18` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `38ms` | residential/business |
| `172.111.38.170` | 🇺🇸 US | GTHost | `42ms` | hosting |
| `67.220.95.127` | 🇺🇸 US | GTHost | `42ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `43ms` | hosting |
| `23.154.136.22` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `45ms` | residential/business |
| `38.107.226.37` | 🇺🇸 US | GTHost | `45ms` | residential/business |
| `172.111.38.157` | 🇺🇸 US | GTHost | `47ms` | hosting |
| `172.111.38.129` | 🇺🇸 US | GTHost | `48ms` | hosting |
| `142.202.49.74` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `23.154.136.42` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `50ms` | hosting |
| `142.202.49.80` | 🇺🇸 US | GTHost | `51ms` | hosting |
| `38.107.226.124` | 🇺🇸 US | GTHost | `51ms` | residential/business |
| `216.106.176.197` | 🇺🇸 US | GTHost | `52ms` | residential/business |
| `172.111.38.151` | 🇺🇸 US | GTHost | `56ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `1 of 3` |
| Working configs with a known exit IP | `2307` |
| Residential exits | `144` |
| Datacenter exits | `996` |
| Flagged exits (proxy/DNSBL) | `1167` |
| Clean residential configs | `136 on 78 IPs` |
| AI checks this run | `0 (ok 0, blocked 0, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `1037` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 886 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 672 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 959 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `116 working of 300 tested (774 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 18` |
| Duration | `25s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `72` | `73%` |
| `gang_connect` | yes | `103` | `69` | `67%` |
| `v2ray_alpha` | yes | `223` | `141` | `63%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2all` | yes | `330` | `196` | `59%` |
| `cybrix_network` | yes | `42` | `24` | `57%` |
| `v2ray313` | yes | `130` | `46` | `35%` |
| `configx2ray` | yes | `82` | `26` | `32%` |
| `vpn_ete` | yes | `115` | `23` | `20%` |
| `prrofile_purple` | yes | `154` | `18` | `12%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
