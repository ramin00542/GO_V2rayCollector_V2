# Quality Report

Updated: `2026-12-27T16:42:51Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3355` |
| Tested this run | `1000` |
| Working this run | `908` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m39s` |
| Working configs (recent) | `2034` |
| Removed after consecutive failures | `2018` |
| Countries | `71` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (779), 🇳🇱 NL (187), 🇩🇪 DE (185), 🇬🇧 GB (105), 🇯🇵 JP (104), 🇫🇷 FR (80), 🇨🇭 CH (61), 🇸🇬 SG (55)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `822` on `764` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.51.18` | 🇺🇸 US | GTHost | `18ms` | hosting |
| `216.106.176.197` | 🇺🇸 US | GTHost | `19ms` | residential/business |
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `22ms` | residential/business |
| `142.202.49.108` | 🇺🇸 US | GTHost | `23ms` | hosting |
| `67.220.70.102` | 🇺🇸 US | GTHost | `41ms` | hosting |
| `142.202.48.23` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `193.151.163.9` | 🇺🇸 US | New Jersey | `46ms` | hosting |
| `193.151.161.9` | 🇺🇸 US | New York | `47ms` | hosting |
| `66.163.123.72` | 🇺🇸 US | GTHost | `58ms` | residential/business |
| `45.43.192.25` | 🇺🇸 US | Datacamp Limited | `63ms` | hosting |
| `216.106.183.96` | 🇺🇸 US | GTHost | `66ms` | residential/business |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `70ms` | residential/business |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `77ms` | hosting |
| `38.91.106.186` | 🇺🇸 US | GTHost | `82ms` | hosting |
| `216.106.178.234` | 🇺🇸 US | GTHost | `95ms` | residential/business |
| `216.152.155.210` | 🇺🇸 US | GTHost | `95ms` | hosting |
| `172.252.128.18` | 🇺🇸 US | GTHost | `96ms` | hosting |
| `172.252.128.45` | 🇺🇸 US | GTHost | `96ms` | hosting |
| `38.83.114.39` | 🇺🇸 US | GTHost | `96ms` | residential/business |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `7 of 13` |
| Working configs with a known exit IP | `2013` |
| Residential exits | `122` |
| Datacenter exits | `872` |
| Flagged exits (proxy/DNSBL) | `1019` |
| Clean residential configs | `116 on 73 IPs` |
| AI checks this run | `5 (ok 4, blocked 0, unknown 1, tunnel failed 3, not reached 0)` |
| ai_ok configs | `895` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 20` |
| Duration | `26s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `95` | `76` | `80%` |
| `gang_connect` | yes | `103` | `73` | `71%` |
| `v2ray_alpha` | yes | `210` | `141` | `67%` |
| `cybrix_network` | yes | `36` | `24` | `67%` |
| `v2all` | yes | `232` | `153` | `66%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2ray313` | yes | `124` | `53` | `43%` |
| `configx2ray` | yes | `85` | `33` | `39%` |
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
