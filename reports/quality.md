# Quality Report

Updated: `2026-12-27T17:43:18Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3434` |
| Tested this run | `999` |
| Working this run | `913` |
| Unsupported (skipped) | `1` |
| Not reached (time budget) | `0` |
| Test duration | `1m34s` |
| Working configs (recent) | `1873` |
| Removed after consecutive failures | `2067` |
| Countries | `71` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (682), 🇳🇱 NL (186), 🇩🇪 DE (181), 🇬🇧 GB (105), 🇫🇷 FR (80), 🇯🇵 JP (76), 🇨🇭 CH (57), 🇮🇹 IT (47)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `775` on `720` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `38.128.66.160` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `67.220.73.184` | 🇺🇸 US | GTHost | `58ms` | hosting |
| `216.106.178.234` | 🇺🇸 US | GTHost | `61ms` | residential/business |
| `216.152.155.195` | 🇺🇸 US | GTHost | `62ms` | hosting |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `173.232.182.162` | 🇺🇸 US | GTHost | `66ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `173.232.182.180` | 🇺🇸 US | GTHost | `71ms` | hosting |
| `173.232.182.36` | 🇺🇸 US | GTHost | `71ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `71ms` | hosting |
| `173.232.182.117` | 🇺🇸 US | GTHost | `74ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `76ms` | hosting |
| `216.152.155.210` | 🇺🇸 US | GTHost | `76ms` | hosting |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `173.232.182.72` | 🇺🇸 US | GTHost | `78ms` | hosting |
| `173.232.182.90` | 🇺🇸 US | GTHost | `78ms` | hosting |
| `173.232.182.81` | 🇺🇸 US | GTHost | `82ms` | hosting |
| `216.106.178.79` | 🇺🇸 US | GTHost | `82ms` | residential/business |
| `216.152.155.199` | 🇺🇸 US | GTHost | `86ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `27 of 31` |
| Working configs with a known exit IP | `1857` |
| Residential exits | `127` |
| Datacenter exits | `800` |
| Flagged exits (proxy/DNSBL) | `930` |
| Clean residential configs | `119 on 73 IPs` |
| AI checks this run | `6 (ok 6, blocked 0, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `834` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 18` |
| Duration | `28s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `95` | `73` | `77%` |
| `gang_connect` | yes | `103` | `71` | `69%` |
| `v2ray_alpha` | yes | `215` | `139` | `65%` |
| `v2all` | yes | `267` | `172` | `64%` |
| `cybrix_network` | yes | `41` | `26` | `63%` |
| `makbitvpn` | yes | `13` | `7` | `54%` |
| `v2ray313` | yes | `124` | `49` | `40%` |
| `configx2ray` | yes | `85` | `31` | `36%` |
| `vpn_ete` | yes | `107` | `17` | `16%` |
| `prrofile_purple` | yes | `144` | `13` | `9%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
