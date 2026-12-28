# Quality Report

Updated: `2026-12-28T04:05:16Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `14793` |
| Tested this run | `2957` |
| Working this run | `1523` |
| Unsupported (skipped) | `43` |
| Not reached (time budget) | `0` |
| Test duration | `6m22s` |
| Working configs (recent) | `1905` |
| Removed after consecutive failures | `6368` |
| Countries (working, by exit IP) | `62` |
| best_50 entries | `50` (ss 20, vless 12, vmess 9, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `1905` (ss 1304, vless 505, vmess 55, hysteria2 34, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (776), 🇳🇱 NL (180), 🇩🇪 DE (156), 🇬🇧 GB (109), 🇫🇷 FR (81), 🇨🇭 CH (71), 🇯🇵 JP (70), 🇮🇹 IT (45)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `b.barracudacentral.org`

Clean configs: `793` on `728` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `45.43.206.90` | 🇺🇸 US | GTHost | `50ms` | hosting |
| `45.43.206.108` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `45.86.51.9` | 🇺🇸 US | GTHost | `54ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `56ms` | hosting |
| `45.86.51.18` | 🇺🇸 US | GTHost | `57ms` | hosting |
| `67.220.95.127` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `172.111.38.69` | 🇺🇸 US | GTHost | `62ms` | hosting |
| `172.111.38.114` | 🇺🇸 US | GTHost | `65ms` | hosting |
| `23.154.136.130` | 🇺🇸 US | GTHost | `65ms` | hosting |
| `66.163.125.62` | 🇺🇸 US | GTHost | `65ms` | residential/business |
| `68.67.199.108` | 🇺🇸 US | GTHost | `65ms` | hosting |
| `23.108.41.78` | 🇺🇸 US | Leaseweb USA, Inc. | `66ms` | hosting |
| `38.107.226.37` | 🇺🇸 US | GTHost | `66ms` | residential/business |
| `67.220.74.86` | 🇺🇸 US | GTHost | `66ms` | hosting |
| `68.67.199.225` | 🇺🇸 US | GTHost | `66ms` | hosting |
| `172.111.38.170` | 🇺🇸 US | GTHost | `67ms` | hosting |
| `23.154.136.117` | 🇺🇸 US | GTHost | `67ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `1 of 3` |
| Working configs with a known exit IP | `1843` |
| Residential exits | `96` |
| Datacenter exits | `799` |
| Flagged exits (proxy/DNSBL) | `948` |
| Clean residential configs | `92 on 55 IPs` |
| AI checks this run | `5 (ok 4, blocked 1, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `818` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 473 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 676 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 562 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `110 working of 300 tested (777 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 24` |
| Duration | `20s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `75` | `77%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `105` | `63` | `60%` |
| `v2ray_alpha` | yes | `227` | `136` | `60%` |
| `cybrix_network` | yes | `43` | `25` | `58%` |
| `v2all` | yes | `477` | `274` | `57%` |
| `tuunnel_net` | yes | `18` | `8` | `44%` |
| `v2ray313` | yes | `129` | `45` | `35%` |
| `configx2ray` | yes | `86` | `29` | `34%` |
| `vpn_ete` | yes | `113` | `24` | `21%` |
| `prrofile_purple` | yes | `163` | `25` | `15%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `3` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |

## Notes

- GeoIP: 2223 IPs left for the next runs (per-run cap).
- DNSBL: 3 of 4 zones answered their test entry and were used.
