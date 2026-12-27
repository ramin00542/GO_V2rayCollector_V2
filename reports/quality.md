# Quality Report

Updated: `2026-12-27T20:04:00Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3893` |
| Tested this run | `1706` |
| Working this run | `1655` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m23s` |
| Working configs (recent) | `2339` |
| Removed after consecutive failures | `2193` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 12, vmess 9, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `2339` (ss 1334, vless 922, vmess 47, hysteria2 29, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (940), 🇳🇱 NL (205), 🇩🇪 DE (201), 🇬🇧 GB (132), 🇫🇷 FR (104), 🇯🇵 JP (78), 🇨🇭 CH (75), 🇮🇹 IT (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `b.barracudacentral.org`

Clean configs: `978` on `905` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `173.232.182.153` | 🇺🇸 US | GTHost | `82ms` | hosting |
| `173.232.182.108` | 🇺🇸 US | GTHost | `83ms` | hosting |
| `173.232.182.162` | 🇺🇸 US | GTHost | `83ms` | hosting |
| `173.232.182.117` | 🇺🇸 US | GTHost | `87ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `87ms` | hosting |
| `167.88.62.39` | 🇺🇸 US | GTHost | `89ms` | hosting |
| `167.88.62.7` | 🇺🇸 US | GTHost | `89ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `89ms` | hosting |
| `173.232.182.45` | 🇺🇸 US | GTHost | `89ms` | hosting |
| `173.232.182.81` | 🇺🇸 US | GTHost | `93ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `94ms` | hosting |
| `173.232.182.90` | 🇺🇸 US | GTHost | `94ms` | hosting |
| `173.232.182.144` | 🇺🇸 US | GTHost | `95ms` | hosting |
| `173.232.182.36` | 🇺🇸 US | GTHost | `95ms` | hosting |
| `173.232.182.72` | 🇺🇸 US | GTHost | `95ms` | hosting |
| `38.68.134.139` | 🇺🇸 US | GTHost | `98ms` | residential/business |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `136 of 140` |
| Working configs with a known exit IP | `2327` |
| Residential exits | `145` |
| Datacenter exits | `998` |
| Flagged exits (proxy/DNSBL) | `1184` |
| Clean residential configs | `137 on 79 IPs` |
| AI checks this run | `39 (ok 35, blocked 2, unknown 2, tunnel failed 3, not reached 0)` |
| ai_ok configs | `1034` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 891 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 681 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 970 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 21` |
| Duration | `20s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `99` | `79` | `80%` |
| `gang_connect` | yes | `103` | `71` | `69%` |
| `v2ray_alpha` | yes | `224` | `146` | `65%` |
| `cybrix_network` | yes | `42` | `27` | `64%` |
| `v2all` | yes | `316` | `201` | `64%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `configx2ray` | yes | `85` | `33` | `39%` |
| `v2ray313` | yes | `130` | `50` | `38%` |
| `vpn_ete` | yes | `114` | `25` | `22%` |
| `prrofile_purple` | yes | `151` | `22` | `15%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |

## Notes

- DNSBL: 3 of 4 zones answered their test entry and were used.
