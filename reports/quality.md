# Quality Report

Updated: `2026-12-28T04:46:22Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `22728` |
| Tested this run | `2998` |
| Working this run | `1512` |
| Unsupported (skipped) | `2` |
| Not reached (time budget) | `0` |
| Test duration | `5m52s` |
| Working configs (recent) | `1883` |
| Removed after consecutive failures | `6368` |
| Countries (working, by exit IP) | `62` |
| best_50 entries | `50` (ss 20, vless 12, vmess 9, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `1883` (ss 1300, vless 488, vmess 54, hysteria2 34, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (771), 🇳🇱 NL (177), 🇩🇪 DE (155), 🇬🇧 GB (108), 🇫🇷 FR (81), 🇨🇭 CH (69), 🇯🇵 JP (66), 🇮🇹 IT (44)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `786` on `722` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `45.86.51.18` | 🇺🇸 US | GTHost | `57ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `172.111.38.170` | 🇺🇸 US | GTHost | `67ms` | hosting |
| `172.111.38.151` | 🇺🇸 US | GTHost | `68ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `79ms` | hosting |
| `38.99.82.78` | 🇺🇸 US | GTHost | `84ms` | residential/business |
| `176.116.33.9` | 🇺🇸 US | Datacamp Limited | `85ms` | residential/business |
| `172.111.36.178` | 🇺🇸 US | GTHost | `86ms` | hosting |
| `23.154.136.117` | 🇺🇸 US | GTHost | `90ms` | hosting |
| `169.197.140.227` | 🇺🇸 US | GTHost | `92ms` | hosting |
| `169.197.141.169` | 🇺🇸 US | GTHost | `97ms` | hosting |
| `38.91.101.42` | 🇺🇸 US | GTHost | `97ms` | hosting |
| `66.163.125.167` | 🇺🇸 US | GTHost | `98ms` | residential/business |
| `62.169.132.209` | 🇺🇸 US | Datacamp Limited | `99ms` | hosting |
| `38.91.100.30` | 🇺🇸 US | GTHost | `101ms` | hosting |
| `173.232.182.144` | 🇺🇸 US | GTHost | `102ms` | hosting |
| `38.91.101.150` | 🇺🇸 US | GTHost | `102ms` | hosting |
| `38.91.101.90` | 🇺🇸 US | GTHost | `103ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `1 of 3` |
| Working configs with a known exit IP | `1826` |
| Residential exits | `94` |
| Datacenter exits | `795` |
| Flagged exits (proxy/DNSBL) | `937` |
| Clean residential configs | `90 on 54 IPs` |
| AI checks this run | `7 (ok 5, blocked 1, unknown 1, tunnel failed 0, not reached 0)` |
| ai_ok configs | `811` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 457 eligible` |
| Fast tier (latency <= 250ms, stable) | `114 published of 114 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 545 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `118 working of 300 tested (780 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 25` |
| Duration | `18s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `75` | `77%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2ray_alpha` | yes | `228` | `137` | `60%` |
| `gang_connect` | yes | `105` | `63` | `60%` |
| `cybrix_network` | yes | `43` | `25` | `58%` |
| `v2all` | yes | `485` | `273` | `56%` |
| `tuunnel_net` | yes | `18` | `8` | `44%` |
| `configx2ray` | yes | `86` | `29` | `34%` |
| `v2ray313` | yes | `129` | `43` | `33%` |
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

- GeoIP: 3410 IPs left for the next runs (per-run cap).
