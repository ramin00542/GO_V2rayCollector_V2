# Quality Report

Updated: `2026-12-27T19:24:22Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3887` |
| Tested this run | `1739` |
| Working this run | `1639` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m23s` |
| Working configs (recent) | `2324` |
| Removed after consecutive failures | `2155` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 15, vmess 8, trojan 7) |
| best_200 entries | `200` (ss 80, vless 80, vmess 30, trojan 7, hysteria2 3) |

Top countries among working configs: 🇺🇸 US (944), 🇳🇱 NL (200), 🇩🇪 DE (196), 🇬🇧 GB (132), 🇫🇷 FR (104), 🇨🇭 CH (75), 🇯🇵 JP (73), 🇮🇹 IT (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `974` on `900` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.51.9` | 🇺🇸 US | GTHost | `20ms` | hosting |
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `216.106.176.197` | 🇺🇸 US | GTHost | `26ms` | residential/business |
| `142.202.49.74` | 🇺🇸 US | GTHost | `28ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `30ms` | residential/business |
| `23.154.136.130` | 🇺🇸 US | GTHost | `31ms` | hosting |
| `23.154.136.22` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `37ms` | hosting |
| `172.111.38.151` | 🇺🇸 US | GTHost | `38ms` | hosting |
| `45.86.51.18` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `23.154.136.231` | 🇺🇸 US | GTHost | `41ms` | hosting |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `43ms` | residential/business |
| `38.107.226.37` | 🇺🇸 US | GTHost | `45ms` | residential/business |
| `172.111.38.69` | 🇺🇸 US | GTHost | `46ms` | hosting |
| `176.116.33.18` | 🇺🇸 US | Datacamp Limited | `46ms` | residential/business |
| `23.154.136.117` | 🇺🇸 US | GTHost | `46ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `47ms` | hosting |
| `172.111.38.112` | 🇺🇸 US | GTHost | `48ms` | hosting |
| `172.111.38.170` | 🇺🇸 US | GTHost | `48ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `1 of 3` |
| Working configs with a known exit IP | `2313` |
| Residential exits | `144` |
| Datacenter exits | `991` |
| Flagged exits (proxy/DNSBL) | `1178` |
| Clean residential configs | `136 on 78 IPs` |
| AI checks this run | `2 (ok 1, blocked 0, unknown 1, tunnel failed 1, not reached 0)` |
| ai_ok configs | `1028` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 18` |
| Duration | `23s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `99` | `75` | `76%` |
| `gang_connect` | yes | `103` | `70` | `68%` |
| `v2all` | yes | `303` | `192` | `63%` |
| `v2ray_alpha` | yes | `223` | `140` | `63%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `cybrix_network` | yes | `42` | `25` | `60%` |
| `v2ray313` | yes | `130` | `50` | `38%` |
| `configx2ray` | yes | `85` | `30` | `35%` |
| `vpn_ete` | yes | `114` | `20` | `18%` |
| `prrofile_purple` | yes | `144` | `15` | `10%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
