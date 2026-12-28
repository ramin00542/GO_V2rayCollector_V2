# Quality Report

Updated: `2026-12-28T02:05:14Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10309` |
| Tested this run | `3000` |
| Working this run | `1564` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `5m18s` |
| Working configs (recent) | `1924` |
| Removed after consecutive failures | `3508` |
| Countries (working, by exit IP) | `63` |
| best_50 entries | `50` (ss 20, vless 12, vmess 9, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 72, vmess 30, hysteria2 10, trojan 8) |
| Working protocol mix | `1924` (ss 1310, vless 523, vmess 48, hysteria2 35, trojan 8) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 8 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (782), 🇳🇱 NL (182), 🇩🇪 DE (159), 🇬🇧 GB (108), 🇫🇷 FR (82), 🇯🇵 JP (71), 🇨🇭 CH (67), 🇮🇹 IT (44)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `807` on `740` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `173.232.182.108` | 🇺🇸 US | GTHost | `42ms` | hosting |
| `173.232.182.153` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `173.232.182.45` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `50ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `50ms` | hosting |
| `173.232.182.90` | 🇺🇸 US | GTHost | `56ms` | hosting |
| `173.232.182.162` | 🇺🇸 US | GTHost | `58ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `173.232.182.117` | 🇺🇸 US | GTHost | `62ms` | hosting |
| `173.232.182.81` | 🇺🇸 US | GTHost | `64ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `73ms` | hosting |
| `173.232.182.144` | 🇺🇸 US | GTHost | `76ms` | hosting |
| `173.232.182.36` | 🇺🇸 US | GTHost | `77ms` | hosting |
| `173.232.182.80` | 🇺🇸 US | GTHost | `78ms` | hosting |
| `173.232.182.99` | 🇺🇸 US | GTHost | `82ms` | hosting |
| `173.249.164.45` | 🇺🇸 US | Atlas Networks Corporation | `83ms` | residential/business |
| `38.68.134.139` | 🇺🇸 US | GTHost | `85ms` | residential/business |
| `172.252.128.18` | 🇺🇸 US | GTHost | `87ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `14 of 19` |
| Working configs with a known exit IP | `1863` |
| Residential exits | `101` |
| Datacenter exits | `812` |
| Flagged exits (proxy/DNSBL) | `950` |
| Clean residential configs | `96 on 55 IPs` |
| AI checks this run | `100 (ok 91, blocked 8, unknown 1, tunnel failed 0, not reached 0)` |
| ai_ok configs | `792` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 488 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 667 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 575 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `125 working of 300 tested (778 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 31` |
| Duration | `20s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `76` | `78%` |
| `cybrix_network` | yes | `42` | `26` | `62%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `105` | `64` | `61%` |
| `v2ray_alpha` | yes | `226` | `137` | `61%` |
| `v2all` | yes | `431` | `236` | `55%` |
| `tuunnel_net` | yes | `18` | `8` | `44%` |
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
