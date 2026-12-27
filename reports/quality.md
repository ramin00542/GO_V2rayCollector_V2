# Quality Report

Updated: `2026-12-27T12:02:07Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4067` |
| Tested this run | `998` |
| Working this run | `748` |
| Unsupported (skipped) | `2` |
| Not reached (time budget) | `0` |
| Test duration | `2m44s` |
| Working configs (recent) | `1201` |
| Removed after consecutive failures | `0` |
| Countries | `74` |
| best_50 entries | `50` (ss 20, vless 16, trojan 7, vmess 7) |
| best_200 entries | `200` (vless 82, ss 80, vmess 30, trojan 7, hysteria2 1) |

Top countries among working configs: 🇺🇸 US (501), 🇩🇪 DE (104), 🇳🇱 NL (85), 🇯🇵 JP (74), 🇬🇧 GB (60), 🇫🇷 FR (59), 🇨🇭 CH (38), 🇮🇹 IT (35)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `434` on `421` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `38.107.226.37` | 🇺🇸 US | GTHost | `33ms` | residential/business |
| `23.154.136.130` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `23.154.136.42` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `23.154.136.113` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `23.154.136.117` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `36ms` | residential/business |
| `23.154.136.231` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `23.154.136.22` | 🇺🇸 US | GTHost | `39ms` | hosting |
| `38.107.226.124` | 🇺🇸 US | GTHost | `39ms` | residential/business |
| `67.220.73.211` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `216.152.155.240` | 🇺🇸 US | GTHost | `52ms` | hosting |
| `67.220.73.184` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `38.91.100.228` | 🇺🇸 US | GTHost | `57ms` | hosting |
| `38.91.101.90` | 🇺🇸 US | GTHost | `59ms` | hosting |
| `216.106.178.224` | 🇺🇸 US | GTHost | `60ms` | residential/business |
| `216.152.155.200` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `216.106.178.238` | 🇺🇸 US | GTHost | `61ms` | residential/business |
| `38.91.101.65` | 🇺🇸 US | GTHost | `61ms` | hosting |
| `38.99.82.160` | 🇺🇸 US | GTHost | `61ms` | residential/business |
| `38.99.82.25` | 🇺🇸 US | GTHost | `61ms` | residential/business |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `267 of 269` |
| Working configs with a known exit IP | `982` |
| Residential exits | `43` |
| Datacenter exits | `418` |
| Flagged exits (proxy/DNSBL) | `521` |
| Clean residential configs | `39 on 22 IPs` |
| AI checks this run | `100 (ok 98, blocked 2, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `328` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 21` |
| Duration | `24s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `31` | `26` | `84%` |
| `gang_connect` | yes | `68` | `53` | `78%` |
| `cybrix_network` | yes | `20` | `15` | `75%` |
| `v2ray_alpha` | yes | `146` | `102` | `70%` |
| `makbitvpn` | yes | `9` | `6` | `67%` |
| `v2all` | yes | `75` | `49` | `65%` |
| `configx2ray` | yes | `48` | `26` | `54%` |
| `v2ray313` | yes | `74` | `38` | `51%` |
| `vpn_ete` | yes | `67` | `11` | `16%` |
| `prrofile_purple` | yes | `102` | `16` | `16%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
