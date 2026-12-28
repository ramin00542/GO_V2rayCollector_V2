# Quality Report

Updated: `2026-12-28T00:04:20Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10113` |
| Tested this run | `2998` |
| Working this run | `1738` |
| Unsupported (skipped) | `2` |
| Not reached (time budget) | `0` |
| Test duration | `4m30s` |
| Working configs (recent) | `1884` |
| Removed after consecutive failures | `2889` |
| Countries (working, by exit IP) | `65` |
| best_50 entries | `50` (ss 20, vless 13, vmess 8, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `1884` (ss 1288, vless 508, vmess 48, hysteria2 33, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (802), 🇳🇱 NL (172), 🇩🇪 DE (144), 🇬🇧 GB (106), 🇫🇷 FR (82), 🇨🇭 CH (67), 🇯🇵 JP (50), 🇮🇹 IT (45)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `849` on `770` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `216.106.176.197` | 🇺🇸 US | GTHost | `20ms` | residential/business |
| `23.154.136.231` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `173.232.201.63` | 🇺🇸 US | GTHost | `30ms` | hosting |
| `173.232.201.54` | 🇺🇸 US | GTHost | `32ms` | hosting |
| `173.232.201.9` | 🇺🇸 US | GTHost | `32ms` | hosting |
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `173.232.201.27` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `45.86.50.9` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `173.232.201.52` | 🇺🇸 US | GTHost | `42ms` | hosting |
| `38.143.66.204` | 🇺🇸 US | GTHost | `43ms` | residential/business |
| `173.232.201.7` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `173.232.186.9` | 🇺🇸 US | Datacamp Limited | `48ms` | hosting |
| `45.86.50.18` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `173.232.201.36` | 🇺🇸 US | GTHost | `55ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `23.154.136.117` | 🇺🇸 US | GTHost | `63ms` | hosting |
| `67.220.73.222` | 🇺🇸 US | GTHost | `80ms` | hosting |
| `185.122.130.18` | 🇬🇧 GB | Next Global Services L.P. | `84ms` | residential/business |
| `31.59.70.9` | 🇺🇸 US | Datacamp Limited | `86ms` | residential/business |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `9 of 11` |
| Working configs with a known exit IP | `1641` |
| Residential exits | `71` |
| Datacenter exits | `692` |
| Flagged exits (proxy/DNSBL) | `878` |
| Clean residential configs | `68 on 48 IPs` |
| AI checks this run | `89 (ok 88, blocked 1, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `692` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 474 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 592 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 554 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `123 working of 300 tested (781 found)` |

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
| `v2raysaman` | yes | `100` | `75` | `75%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `105` | `64` | `61%` |
| `cybrix_network` | yes | `42` | `25` | `60%` |
| `v2ray_alpha` | yes | `226` | `134` | `59%` |
| `v2all` | yes | `372` | `203` | `55%` |
| `tuunnel_net` | yes | `18` | `7` | `39%` |
| `v2ray313` | yes | `129` | `43` | `33%` |
| `configx2ray` | yes | `85` | `27` | `32%` |
| `vpn_ete` | yes | `113` | `21` | `19%` |
| `prrofile_purple` | yes | `163` | `25` | `15%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
