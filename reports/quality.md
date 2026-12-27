# Quality Report

Updated: `2026-12-27T15:42:29Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4159` |
| Tested this run | `1000` |
| Working this run | `498` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `3m46s` |
| Working configs (recent) | `2021` |
| Removed after consecutive failures | `1210` |
| Countries | `74` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (774), 🇳🇱 NL (187), 🇩🇪 DE (186), 🇬🇧 GB (102), 🇯🇵 JP (85), 🇫🇷 FR (77), 🇨🇭 CH (61), 🇸🇬 SG (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `833` on `775` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `172.111.38.60` | 🇺🇸 US | GTHost | `24ms` | hosting |
| `216.106.176.28` | 🇺🇸 US | GTHost | `24ms` | residential/business |
| `67.220.95.38` | 🇺🇸 US | GTHost | `28ms` | hosting |
| `216.106.176.123` | 🇺🇸 US | GTHost | `29ms` | residential/business |
| `67.220.95.197` | 🇺🇸 US | GTHost | `31ms` | hosting |
| `172.111.38.129` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `38.91.100.228` | 🇺🇸 US | GTHost | `42ms` | hosting |
| `38.91.100.30` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `38.91.101.65` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `45.86.50.9` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `38.91.100.67` | 🇺🇸 US | GTHost | `46ms` | hosting |
| `45.86.50.18` | 🇺🇸 US | GTHost | `46ms` | hosting |
| `38.91.100.77` | 🇺🇸 US | GTHost | `54ms` | hosting |
| `38.91.101.150` | 🇺🇸 US | GTHost | `54ms` | hosting |
| `151.245.168.2` | 🇺🇸 US | Zenex 5ive Limited | `56ms` | residential/business |
| `38.91.101.50` | 🇺🇸 US | GTHost | `56ms` | hosting |
| `38.99.82.231` | 🇺🇸 US | GTHost | `56ms` | residential/business |
| `216.106.176.180` | 🇺🇸 US | GTHost | `60ms` | residential/business |
| `67.220.73.115` | 🇺🇸 US | GTHost | `61ms` | hosting |
| `38.91.101.90` | 🇺🇸 US | GTHost | `62ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `27 of 33` |
| Working configs with a known exit IP | `1983` |
| Residential exits | `117` |
| Datacenter exits | `867` |
| Flagged exits (proxy/DNSBL) | `999` |
| Clean residential configs | `111 on 70 IPs` |
| AI checks this run | `9 (ok 9, blocked 0, unknown 0, tunnel failed 5, not reached 0)` |
| ai_ok configs | `887` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 14` |
| Duration | `27s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `96` | `77` | `80%` |
| `gang_connect` | yes | `103` | `74` | `72%` |
| `cybrix_network` | yes | `35` | `24` | `69%` |
| `v2ray_alpha` | yes | `213` | `143` | `67%` |
| `v2all` | yes | `217` | `144` | `66%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `configx2ray` | yes | `88` | `37` | `42%` |
| `v2ray313` | yes | `124` | `50` | `40%` |
| `vpn_ete` | yes | `107` | `19` | `18%` |
| `prrofile_purple` | yes | `144` | `16` | `11%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
