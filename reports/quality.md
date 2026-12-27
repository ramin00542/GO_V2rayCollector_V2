# Quality Report

Updated: `2026-12-27T18:43:41Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3878` |
| Tested this run | `1769` |
| Working this run | `1656` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m38s` |
| Working configs (recent) | `2341` |
| Removed after consecutive failures | `2113` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 12, vmess 11, trojan 7) |
| best_200 entries | `200` (vless 81, ss 80, vmess 30, trojan 9) |

Top countries among working configs: 🇺🇸 US (944), 🇩🇪 DE (199), 🇳🇱 NL (197), 🇬🇧 GB (134), 🇫🇷 FR (107), 🇯🇵 JP (76), 🇨🇭 CH (74), 🇮🇹 IT (52)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `979` on `906` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.86.50.9` | 🇺🇸 US | GTHost | `39ms` | hosting |
| `173.232.201.54` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `173.232.201.36` | 🇺🇸 US | GTHost | `41ms` | hosting |
| `173.232.201.9` | 🇺🇸 US | GTHost | `42ms` | hosting |
| `45.86.50.18` | 🇺🇸 US | GTHost | `42ms` | hosting |
| `173.232.201.63` | 🇺🇸 US | GTHost | `51ms` | hosting |
| `173.232.201.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `38.143.66.204` | 🇺🇸 US | GTHost | `68ms` | residential/business |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `67.220.95.197` | 🇺🇸 US | GTHost | `107ms` | hosting |
| `67.220.95.38` | 🇺🇸 US | GTHost | `109ms` | hosting |
| `38.110.1.250` | 🇺🇸 US | GTHost | `111ms` | residential/business |
| `172.111.38.60` | 🇺🇸 US | GTHost | `112ms` | hosting |
| `23.154.136.233` | 🇺🇸 US | GTHost | `113ms` | hosting |
| `169.197.142.21` | 🇺🇸 US | GTHost | `119ms` | hosting |
| `172.252.128.45` | 🇺🇸 US | GTHost | `119ms` | hosting |
| `172.252.128.18` | 🇺🇸 US | GTHost | `124ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `3 of 8` |
| Working configs with a known exit IP | `2327` |
| Residential exits | `147` |
| Datacenter exits | `1013` |
| Flagged exits (proxy/DNSBL) | `1167` |
| Clean residential configs | `139 on 80 IPs` |
| AI checks this run | `83 (ok 71, blocked 12, unknown 0, tunnel failed 2, not reached 0)` |
| ai_ok configs | `1051` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 23` |
| Duration | `22s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `99` | `73` | `74%` |
| `gang_connect` | yes | `103` | `73` | `71%` |
| `v2ray_alpha` | yes | `216` | `145` | `67%` |
| `v2all` | yes | `281` | `182` | `65%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `cybrix_network` | yes | `42` | `25` | `60%` |
| `v2ray313` | yes | `130` | `50` | `38%` |
| `configx2ray` | yes | `85` | `32` | `38%` |
| `vpn_ete` | yes | `107` | `18` | `17%` |
| `prrofile_purple` | yes | `144` | `15` | `10%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
