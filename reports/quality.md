# Quality Report

Updated: `2026-12-27T23:25:17Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10127` |
| Tested this run | `2998` |
| Working this run | `1560` |
| Unsupported (skipped) | `2` |
| Not reached (time budget) | `0` |
| Test duration | `4m37s` |
| Working configs (recent) | `1641` |
| Removed after consecutive failures | `2213` |
| Countries (working, by exit IP) | `62` |
| best_50 entries | `50` (ss 20, vless 12, vmess 11, trojan 5, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 75, vmess 30, hysteria2 10, trojan 5) |
| Working protocol mix | `1641` (ss 1290, vless 272, vmess 48, hysteria2 26, trojan 5) |
| Protocol balance | best_50: trojan reserved 7 slots but only 5 working configs pass the quality floor |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 5 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (716), 🇳🇱 NL (140), 🇩🇪 DE (119), 🇬🇧 GB (101), 🇫🇷 FR (81), 🇨🇭 CH (64), 🇯🇵 JP (52), 🇮🇹 IT (43)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `648` on `625` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.42` | 🇺🇸 US | GTHost | `17ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `18ms` | residential/business |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `19ms` | hosting |
| `216.106.176.197` | 🇺🇸 US | GTHost | `20ms` | residential/business |
| `23.154.136.231` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `22ms` | residential/business |
| `23.154.136.113` | 🇺🇸 US | GTHost | `24ms` | hosting |
| `172.111.38.112` | 🇺🇸 US | GTHost | `26ms` | hosting |
| `172.111.38.170` | 🇺🇸 US | GTHost | `26ms` | hosting |
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `172.111.38.133` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `169.197.141.74` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `173.232.186.18` | 🇺🇸 US | Datacamp Limited | `38ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `38ms` | hosting |
| `169.197.141.169` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `172.111.38.143` | 🇺🇸 US | GTHost | `41ms` | hosting |
| `193.151.163.9` | 🇺🇸 US | New Jersey | `43ms` | hosting |
| `38.91.101.65` | 🇺🇸 US | GTHost | `43ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `4 of 5` |
| Working configs with a known exit IP | `1630` |
| Residential exits | `70` |
| Datacenter exits | `688` |
| Flagged exits (proxy/DNSBL) | `872` |
| Clean residential configs | `67 on 48 IPs` |
| AI checks this run | `81 (ok 79, blocked 2, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `694` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 260 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 671 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 318 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `122 working of 300 tested (778 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `6` |
| Variants tested / working | `30 / 15` |
| Duration | `19s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `76` | `78%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `103` | `62` | `60%` |
| `cybrix_network` | yes | `42` | `25` | `60%` |
| `v2ray_alpha` | yes | `223` | `132` | `59%` |
| `v2all` | yes | `400` | `231` | `58%` |
| `tuunnel_net` | yes | `18` | `8` | `44%` |
| `v2ray313` | yes | `130` | `44` | `34%` |
| `configx2ray` | yes | `82` | `25` | `30%` |
| `vpn_ete` | yes | `115` | `23` | `20%` |
| `prrofile_purple` | yes | `165` | `26` | `16%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
