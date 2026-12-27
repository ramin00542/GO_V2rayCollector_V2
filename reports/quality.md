# Quality Report

Updated: `2026-12-27T18:03:18Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3434` |
| Tested this run | `1000` |
| Working this run | `931` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m24s` |
| Working configs (recent) | `2012` |
| Removed after consecutive failures | `2090` |
| Countries | `71` |
| best_50 entries | `50` (ss 20, vless 14, vmess 10, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (787), 🇳🇱 NL (183), 🇩🇪 DE (179), 🇬🇧 GB (106), 🇯🇵 JP (89), 🇫🇷 FR (81), 🇨🇭 CH (62), 🇮🇹 IT (47)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `821` on `766` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `216.106.178.221` | 🇺🇸 US | GTHost | `53ms` | residential/business |
| `38.128.66.160` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `67.220.73.184` | 🇺🇸 US | GTHost | `58ms` | hosting |
| `216.152.155.199` | 🇺🇸 US | GTHost | `63ms` | hosting |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `216.152.155.211` | 🇺🇸 US | GTHost | `64ms` | hosting |
| `162.251.60.11` | 🇺🇸 US | GTHost | `65ms` | hosting |
| `173.232.182.162` | 🇺🇸 US | GTHost | `66ms` | hosting |
| `216.152.155.209` | 🇺🇸 US | GTHost | `67ms` | hosting |
| `162.251.60.45` | 🇺🇸 US | GTHost | `68ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `167.88.62.39` | 🇺🇸 US | GTHost | `71ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `71ms` | hosting |
| `173.232.182.36` | 🇺🇸 US | GTHost | `71ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `71ms` | hosting |
| `38.68.134.139` | 🇺🇸 US | GTHost | `73ms` | residential/business |
| `173.232.182.117` | 🇺🇸 US | GTHost | `74ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `76ms` | hosting |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `4 of 7` |
| Working configs with a known exit IP | `1998` |
| Residential exits | `126` |
| Datacenter exits | `861` |
| Flagged exits (proxy/DNSBL) | `1011` |
| Clean residential configs | `118 on 72 IPs` |
| AI checks this run | `1 (ok 0, blocked 1, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `891` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 15` |
| Duration | `27s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `95` | `76` | `80%` |
| `gang_connect` | yes | `103` | `74` | `72%` |
| `v2ray_alpha` | yes | `215` | `146` | `68%` |
| `v2all` | yes | `267` | `177` | `66%` |
| `cybrix_network` | yes | `41` | `27` | `66%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2ray313` | yes | `124` | `50` | `40%` |
| `configx2ray` | yes | `85` | `32` | `38%` |
| `vpn_ete` | yes | `107` | `19` | `18%` |
| `prrofile_purple` | yes | `144` | `15` | `10%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
