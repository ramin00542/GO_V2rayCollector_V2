# Quality Report

Updated: `2026-12-27T19:43:38Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3888` |
| Tested this run | `1729` |
| Working this run | `1645` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m17s` |
| Working configs (recent) | `2329` |
| Removed after consecutive failures | `2183` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 16, vmess 9, trojan 5) |
| best_200 entries | `200` (vless 82, ss 80, vmess 30, trojan 5, hysteria2 3) |

Top countries among working configs: 🇺🇸 US (942), 🇩🇪 DE (203), 🇳🇱 NL (201), 🇬🇧 GB (129), 🇫🇷 FR (105), 🇯🇵 JP (80), 🇨🇭 CH (74), 🇮🇹 IT (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `b.barracudacentral.org`

Clean configs: `975` on `902` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.86.51.9` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `23.154.136.130` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `23.154.136.113` | 🇺🇸 US | GTHost | `38ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `38ms` | residential/business |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `39ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `39ms` | residential/business |
| `216.106.176.197` | 🇺🇸 US | GTHost | `39ms` | residential/business |
| `38.107.226.37` | 🇺🇸 US | GTHost | `39ms` | residential/business |
| `142.202.49.74` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `172.111.38.151` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `23.154.136.117` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `23.154.136.22` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `172.111.38.112` | 🇺🇸 US | GTHost | `46ms` | hosting |
| `172.111.38.170` | 🇺🇸 US | GTHost | `47ms` | hosting |
| `142.202.49.80` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `172.111.38.130` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `23.154.136.231` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `51ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `0 of 2` |
| Working configs with a known exit IP | `2318` |
| Residential exits | `143` |
| Datacenter exits | `998` |
| Flagged exits (proxy/DNSBL) | `1177` |
| Clean residential configs | `135 on 77 IPs` |
| AI checks this run | `0 (ok 0, blocked 0, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `1037` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 12` |
| Duration | `23s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `99` | `77` | `78%` |
| `gang_connect` | yes | `103` | `70` | `68%` |
| `v2ray_alpha` | yes | `224` | `146` | `65%` |
| `v2all` | yes | `316` | `196` | `62%` |
| `cybrix_network` | yes | `42` | `26` | `62%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `configx2ray` | yes | `85` | `32` | `38%` |
| `v2ray313` | yes | `130` | `47` | `36%` |
| `vpn_ete` | yes | `114` | `23` | `20%` |
| `prrofile_purple` | yes | `144` | `15` | `10%` |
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
