# Quality Report

Updated: `2026-12-28T03:26:15Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10325` |
| Tested this run | `3000` |
| Working this run | `1548` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `5m18s` |
| Working configs (recent) | `1921` |
| Removed after consecutive failures | `6368` |
| Countries (working, by exit IP) | `62` |
| best_50 entries | `50` (ss 20, vless 12, vmess 9, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `1921` (ss 1310, vless 518, vmess 52, hysteria2 34, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (777), 🇳🇱 NL (180), 🇩🇪 DE (157), 🇬🇧 GB (109), 🇫🇷 FR (81), 🇯🇵 JP (77), 🇨🇭 CH (71), 🇮🇹 IT (45)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `801` on `734` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `173.232.201.27` | 🇺🇸 US | GTHost | `39ms` | hosting |
| `173.232.201.63` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `95.215.201.18` | 🇺🇸 US | GTHost | `47ms` | hosting |
| `173.232.201.9` | 🇺🇸 US | GTHost | `50ms` | hosting |
| `45.43.206.90` | 🇺🇸 US | GTHost | `50ms` | hosting |
| `45.43.206.108` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `45.43.206.117` | 🇺🇸 US | GTHost | `57ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `45.43.192.90` | 🇺🇸 US | Datacamp Limited | `61ms` | hosting |
| `173.232.201.52` | 🇺🇸 US | GTHost | `63ms` | hosting |
| `45.43.206.135` | 🇺🇸 US | GTHost | `63ms` | hosting |
| `45.43.206.144` | 🇺🇸 US | GTHost | `64ms` | hosting |
| `45.43.206.162` | 🇺🇸 US | GTHost | `66ms` | hosting |
| `172.252.128.27` | 🇺🇸 US | GTHost | `77ms` | hosting |
| `172.252.128.18` | 🇺🇸 US | GTHost | `80ms` | hosting |
| `50.3.39.34` | 🇺🇸 US | GTHost | `81ms` | hosting |
| `45.86.49.9` | 🇺🇸 US | Santa Clara | `82ms` | hosting |
| `31.59.70.9` | 🇺🇸 US | Datacamp Limited | `85ms` | residential/business |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `8 of 11` |
| Working configs with a known exit IP | `1860` |
| Residential exits | `100` |
| Datacenter exits | `804` |
| Flagged exits (proxy/DNSBL) | `956` |
| Clean residential configs | `96 on 55 IPs` |
| AI checks this run | `14 (ok 13, blocked 1, unknown 0, tunnel failed 1, not reached 0)` |
| ai_ok configs | `826` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 485 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 650 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 572 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `119 working of 300 tested (780 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 30` |
| Duration | `17s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `75` | `77%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `105` | `64` | `61%` |
| `cybrix_network` | yes | `43` | `26` | `60%` |
| `v2ray_alpha` | yes | `227` | `137` | `60%` |
| `v2all` | yes | `460` | `263` | `57%` |
| `tuunnel_net` | yes | `18` | `8` | `44%` |
| `v2ray313` | yes | `129` | `45` | `35%` |
| `configx2ray` | yes | `86` | `29` | `34%` |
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
