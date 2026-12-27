# Quality Report

Updated: `2026-12-27T21:34:18Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10077` |
| Tested this run | `2980` |
| Working this run | `1519` |
| Unsupported (skipped) | `20` |
| Not reached (time budget) | `0` |
| Test duration | `5m29s` |
| Working configs (recent) | `2295` |
| Removed after consecutive failures | `2209` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 12, vmess 10, trojan 6, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 74, vmess 30, hysteria2 10, trojan 6) |
| Working protocol mix | `2295` (ss 1319, vless 899, vmess 47, hysteria2 24, trojan 6) |
| Protocol balance | best_50: trojan reserved 7 slots but only 6 working configs pass the quality floor |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 6 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (932), 🇳🇱 NL (207), 🇩🇪 DE (202), 🇬🇧 GB (129), 🇫🇷 FR (104), 🇨🇭 CH (76), 🇯🇵 JP (65), 🇮🇹 IT (53)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `970` on `898` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `173.232.201.27` | 🇺🇸 US | GTHost | `30ms` | hosting |
| `173.232.201.36` | 🇺🇸 US | GTHost | `32ms` | hosting |
| `173.232.201.63` | 🇺🇸 US | GTHost | `32ms` | hosting |
| `173.232.201.54` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `45.86.50.9` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `173.232.201.9` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `45.86.50.18` | 🇺🇸 US | GTHost | `46ms` | hosting |
| `38.143.66.204` | 🇺🇸 US | GTHost | `54ms` | residential/business |
| `67.220.85.8` | 🇺🇸 US | GTHost | `62ms` | hosting |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `173.232.201.7` | 🇺🇸 US | GTHost | `70ms` | hosting |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `66.163.123.121` | 🇺🇸 US | GTHost | `80ms` | residential/business |
| `185.122.130.18` | 🇬🇧 GB | Next Global Services L.P. | `84ms` | residential/business |
| `31.59.70.18` | 🇺🇸 US | Datacamp Limited | `85ms` | residential/business |
| `67.220.73.222` | 🇺🇸 US | GTHost | `87ms` | hosting |
| `176.116.34.18` | 🇺🇸 US | Datacamp Limited | `88ms` | residential/business |
| `45.43.206.117` | 🇺🇸 US | GTHost | `90ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `3 of 4` |
| Working configs with a known exit IP | `2282` |
| Residential exits | `142` |
| Datacenter exits | `968` |
| Flagged exits (proxy/DNSBL) | `1172` |
| Clean residential configs | `134 on 79 IPs` |
| AI checks this run | `1 (ok 0, blocked 1, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `1011` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 871 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 680 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 942 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `121 working of 300 tested (778 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 22` |
| Duration | `20s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `79` | `81%` |
| `cybrix_network` | yes | `42` | `26` | `62%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `103` | `62` | `60%` |
| `v2ray_alpha` | yes | `223` | `132` | `59%` |
| `v2all` | yes | `350` | `203` | `58%` |
| `tuunnel_net` | yes | `13` | `5` | `38%` |
| `v2ray313` | yes | `130` | `46` | `35%` |
| `configx2ray` | yes | `82` | `26` | `32%` |
| `vpn_ete` | yes | `115` | `26` | `23%` |
| `prrofile_purple` | yes | `155` | `19` | `12%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |

## Notes

- GeoIP: 867 IPs left for the next runs (per-run cap).
