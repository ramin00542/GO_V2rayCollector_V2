# Quality Report

Updated: `2026-12-27T16:56:48Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3362` |
| Tested this run | `1000` |
| Working this run | `923` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m36s` |
| Working configs (recent) | `2035` |
| Removed after consecutive failures | `2042` |
| Countries | `71` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (779), 🇳🇱 NL (189), 🇩🇪 DE (182), 🇬🇧 GB (105), 🇯🇵 JP (101), 🇫🇷 FR (80), 🇨🇭 CH (61), 🇸🇬 SG (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `827` on `770` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.86.50.9` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `45.86.50.18` | 🇺🇸 US | GTHost | `41ms` | hosting |
| `67.220.70.102` | 🇺🇸 US | GTHost | `41ms` | hosting |
| `38.143.66.204` | 🇺🇸 US | GTHost | `56ms` | residential/business |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `31.59.70.9` | 🇺🇸 US | Datacamp Limited | `98ms` | residential/business |
| `31.59.70.18` | 🇺🇸 US | Datacamp Limited | `102ms` | residential/business |
| `176.116.34.9` | 🇺🇸 US | Datacamp Limited | `105ms` | residential/business |
| `67.220.95.197` | 🇺🇸 US | GTHost | `107ms` | hosting |
| `176.116.34.18` | 🇺🇸 US | Datacamp Limited | `108ms` | residential/business |
| `185.122.130.9` | 🇬🇧 GB | Next Global Services L.P. | `108ms` | residential/business |
| `67.220.95.38` | 🇺🇸 US | GTHost | `109ms` | hosting |
| `38.110.1.250` | 🇺🇸 US | GTHost | `111ms` | residential/business |
| `172.111.38.60` | 🇺🇸 US | GTHost | `112ms` | hosting |
| `173.232.182.117` | 🇺🇸 US | GTHost | `112ms` | hosting |
| `23.154.136.233` | 🇺🇸 US | GTHost | `113ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `114ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `6 of 12` |
| Working configs with a known exit IP | `2017` |
| Residential exits | `125` |
| Datacenter exits | `874` |
| Flagged exits (proxy/DNSBL) | `1018` |
| Clean residential configs | `119 on 73 IPs` |
| AI checks this run | `5 (ok 4, blocked 0, unknown 1, tunnel failed 0, not reached 0)` |
| ai_ok configs | `905` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 21` |
| Duration | `27s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `95` | `76` | `80%` |
| `gang_connect` | yes | `103` | `74` | `72%` |
| `v2ray_alpha` | yes | `211` | `142` | `67%` |
| `cybrix_network` | yes | `36` | `24` | `67%` |
| `v2all` | yes | `245` | `160` | `65%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2ray313` | yes | `124` | `51` | `41%` |
| `configx2ray` | yes | `85` | `33` | `39%` |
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
