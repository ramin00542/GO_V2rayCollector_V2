# Quality Report

Updated: `2026-12-28T01:33:29Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10270` |
| Tested this run | `3000` |
| Working this run | `1540` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `5m33s` |
| Working configs (recent) | `1901` |
| Removed after consecutive failures | `2890` |
| Countries (working, by exit IP) | `63` |
| best_50 entries | `50` (ss 20, vless 12, vmess 9, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `1901` (ss 1300, vless 510, vmess 49, hysteria2 35, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (777), 🇳🇱 NL (182), 🇩🇪 DE (159), 🇬🇧 GB (110), 🇫🇷 FR (81), 🇨🇭 CH (65), 🇯🇵 JP (64), 🇮🇹 IT (43)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `797` on `732` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `45.43.206.108` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `45.43.206.171` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `216.152.155.200` | 🇺🇸 US | GTHost | `51ms` | hosting |
| `45.43.206.54` | 🇺🇸 US | GTHost | `51ms` | hosting |
| `50.3.39.18` | 🇺🇸 US | GTHost | `52ms` | hosting |
| `45.43.206.90` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `45.43.192.36` | 🇺🇸 US | Datacamp Limited | `55ms` | hosting |
| `45.43.206.18` | 🇺🇸 US | GTHost | `55ms` | hosting |
| `67.220.70.102` | 🇺🇸 US | GTHost | `55ms` | hosting |
| `45.43.206.63` | 🇺🇸 US | GTHost | `56ms` | hosting |
| `162.251.60.11` | 🇺🇸 US | GTHost | `58ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `38.68.134.94` | 🇺🇸 US | GTHost | `65ms` | residential/business |
| `216.106.178.234` | 🇺🇸 US | GTHost | `66ms` | residential/business |
| `38.64.138.197` | 🇺🇸 US | GTHost | `66ms` | residential/business |
| `45.43.206.124` | 🇺🇸 US | GTHost | `68ms` | hosting |
| `45.43.206.81` | 🇺🇸 US | GTHost | `68ms` | hosting |
| `185.122.130.9` | 🇬🇧 GB | Next Global Services L.P. | `79ms` | residential/business |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `117 of 122` |
| Working configs with a known exit IP | `1850` |
| Residential exits | `99` |
| Datacenter exits | `811` |
| Flagged exits (proxy/DNSBL) | `940` |
| Clean residential configs | `95 on 54 IPs` |
| AI checks this run | `98 (ok 85, blocked 11, unknown 2, tunnel failed 2, not reached 0)` |
| ai_ok configs | `743` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 477 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 677 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 561 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `129 working of 300 tested (781 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 34` |
| Duration | `19s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `76` | `78%` |
| `cybrix_network` | yes | `42` | `27` | `64%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `105` | `64` | `61%` |
| `v2ray_alpha` | yes | `226` | `136` | `60%` |
| `v2all` | yes | `418` | `229` | `55%` |
| `tuunnel_net` | yes | `18` | `7` | `39%` |
| `configx2ray` | yes | `85` | `29` | `34%` |
| `v2ray313` | yes | `129` | `43` | `33%` |
| `vpn_ete` | yes | `113` | `24` | `21%` |
| `prrofile_purple` | yes | `163` | `26` | `16%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
