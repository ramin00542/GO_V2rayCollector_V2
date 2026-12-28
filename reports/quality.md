# Quality Report

Updated: `2026-12-28T01:04:31Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10260` |
| Tested this run | `2998` |
| Working this run | `1541` |
| Unsupported (skipped) | `2` |
| Not reached (time budget) | `0` |
| Test duration | `5m19s` |
| Working configs (recent) | `1903` |
| Removed after consecutive failures | `2889` |
| Countries (working, by exit IP) | `65` |
| best_50 entries | `50` (ss 20, vless 13, vmess 8, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `1903` (ss 1298, vless 515, vmess 48, hysteria2 35, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (793), 🇳🇱 NL (178), 🇩🇪 DE (150), 🇬🇧 GB (108), 🇫🇷 FR (83), 🇨🇭 CH (65), 🇯🇵 JP (56), 🇮🇹 IT (45)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `836` on `759` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `173.232.201.54` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `173.232.201.36` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `45.86.50.9` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `216.152.155.200` | 🇺🇸 US | GTHost | `51ms` | hosting |
| `38.114.121.31` | 🇺🇸 US | GTHost | `53ms` | residential/business |
| `173.232.182.45` | 🇺🇸 US | GTHost | `55ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `55ms` | hosting |
| `173.232.182.99` | 🇺🇸 US | GTHost | `56ms` | hosting |
| `173.232.182.108` | 🇺🇸 US | GTHost | `57ms` | hosting |
| `162.251.60.11` | 🇺🇸 US | GTHost | `58ms` | hosting |
| `38.128.66.93` | 🇺🇸 US | GTHost | `58ms` | hosting |
| `38.64.138.108` | 🇺🇸 US | GTHost | `58ms` | residential/business |
| `173.232.182.54` | 🇺🇸 US | GTHost | `59ms` | hosting |
| `173.232.182.162` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `173.232.182.36` | 🇺🇸 US | GTHost | `61ms` | hosting |
| `67.220.73.222` | 🇺🇸 US | GTHost | `61ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `76 of 81` |
| Working configs with a known exit IP | `1734` |
| Residential exits | `82` |
| Datacenter exits | `743` |
| Flagged exits (proxy/DNSBL) | `909` |
| Clean residential configs | `78 on 53 IPs` |
| AI checks this run | `100 (ok 94, blocked 6, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `707` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 481 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 664 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 564 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `124 working of 300 tested (775 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 32` |
| Duration | `16s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `76` | `78%` |
| `cybrix_network` | yes | `42` | `27` | `64%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `105` | `64` | `61%` |
| `v2ray_alpha` | yes | `226` | `136` | `60%` |
| `v2all` | yes | `401` | `221` | `55%` |
| `tuunnel_net` | yes | `18` | `7` | `39%` |
| `configx2ray` | yes | `85` | `29` | `34%` |
| `v2ray313` | yes | `129` | `43` | `33%` |
| `vpn_ete` | yes | `113` | `24` | `21%` |
| `prrofile_purple` | yes | `163` | `25` | `15%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
