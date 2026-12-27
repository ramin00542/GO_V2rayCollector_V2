# Quality Report

Updated: `2026-12-27T17:23:11Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `native (xray not found) + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3414` |
| Tested this run | `643` |
| Working this run | `14` |
| Unsupported (skipped) | `357` |
| Not reached (time budget) | `0` |
| Test duration | `4m40s` |
| Working configs (recent) | `1460` |
| Removed after consecutive failures | `2055` |
| Countries | `71` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 88, ss 76, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (489), 🇳🇱 NL (181), 🇩🇪 DE (141), 🇬🇧 GB (75), 🇮🇹 IT (44), 🇯🇵 JP (44), 🇫🇷 FR (43), 🇸🇬 SG (43)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `607` on `557` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `67.220.95.197` | 🇺🇸 US | GTHost | `107ms` | hosting |
| `67.220.95.38` | 🇺🇸 US | GTHost | `109ms` | hosting |
| `38.110.1.250` | 🇺🇸 US | GTHost | `111ms` | residential/business |
| `172.111.38.60` | 🇺🇸 US | GTHost | `112ms` | hosting |
| `23.154.136.233` | 🇺🇸 US | GTHost | `113ms` | hosting |
| `167.88.61.6` | 🇺🇸 US | GlobalTeleHost Corp. | `119ms` | hosting |
| `172.252.128.18` | 🇺🇸 US | GTHost | `119ms` | hosting |
| `216.106.176.180` | 🇺🇸 US | GTHost | `124ms` | residential/business |
| `169.197.142.83` | 🇺🇸 US | GTHost | `125ms` | hosting |
| `172.252.128.45` | 🇺🇸 US | GTHost | `128ms` | hosting |
| `176.116.34.7` | 🇺🇸 US | Datacamp Limited | `130ms` | residential/business |
| `176.116.34.16` | 🇺🇸 US | Datacamp Limited | `132ms` | residential/business |
| `185.215.132.7` | 🇺🇸 US | GTHost | `140ms` | hosting |
| `23.108.41.82` | 🇺🇸 US | Leaseweb USA, Inc. | `140ms` | hosting |
| `68.67.199.223` | 🇺🇸 US | GTHost | `140ms` | hosting |
| `68.67.199.7` | 🇺🇸 US | GTHost | `141ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `0 of 0` |
| Working configs with a known exit IP | `1443` |
| Residential exits | `120` |
| Datacenter exits | `605` |
| Flagged exits (proxy/DNSBL) | `718` |
| Clean residential configs | `114 on 69 IPs` |
| AI checks this run | `0 (ok 0, blocked 0, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `638` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 5` |
| Duration | `27s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `95` | `72` | `76%` |
| `cybrix_network` | yes | `36` | `24` | `67%` |
| `gang_connect` | yes | `103` | `66` | `64%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2ray_alpha` | yes | `215` | `114` | `53%` |
| `v2all` | yes | `251` | `120` | `48%` |
| `v2ray313` | yes | `124` | `43` | `35%` |
| `configx2ray` | yes | `85` | `21` | `25%` |
| `vpn_ete` | yes | `107` | `17` | `16%` |
| `prrofile_purple` | yes | `144` | `9` | `6%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
