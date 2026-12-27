# Quality Report

Updated: `2026-12-27T16:22:41Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4174` |
| Tested this run | `999` |
| Working this run | `595` |
| Unsupported (skipped) | `1` |
| Not reached (time budget) | `0` |
| Test duration | `2m38s` |
| Working configs (recent) | `2054` |
| Removed after consecutive failures | `1999` |
| Countries | `74` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (780), 🇩🇪 DE (190), 🇳🇱 NL (188), 🇬🇧 GB (107), 🇯🇵 JP (102), 🇫🇷 FR (79), 🇨🇭 CH (61), 🇸🇬 SG (59)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `832` on `772` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.51.18` | 🇺🇸 US | GTHost | `18ms` | hosting |
| `216.106.176.197` | 🇺🇸 US | GTHost | `19ms` | residential/business |
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `22ms` | residential/business |
| `142.202.49.108` | 🇺🇸 US | GTHost | `23ms` | hosting |
| `142.202.48.23` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `193.151.163.9` | 🇺🇸 US | New Jersey | `46ms` | hosting |
| `193.151.161.9` | 🇺🇸 US | New York | `47ms` | hosting |
| `66.163.123.72` | 🇺🇸 US | GTHost | `58ms` | residential/business |
| `67.220.73.115` | 🇺🇸 US | GTHost | `61ms` | hosting |
| `216.106.183.96` | 🇺🇸 US | GTHost | `66ms` | residential/business |
| `173.232.182.9` | 🇺🇸 US | GTHost | `67ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `68ms` | hosting |
| `173.232.182.72` | 🇺🇸 US | GTHost | `72ms` | hosting |
| `173.232.182.162` | 🇺🇸 US | GTHost | `73ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `73ms` | hosting |
| `173.232.182.153` | 🇺🇸 US | GTHost | `74ms` | hosting |
| `173.232.182.90` | 🇺🇸 US | GTHost | `74ms` | hosting |
| `173.232.182.45` | 🇺🇸 US | GTHost | `75ms` | hosting |
| `38.91.106.186` | 🇺🇸 US | GTHost | `82ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `30 of 35` |
| Working configs with a known exit IP | `2024` |
| Residential exits | `124` |
| Datacenter exits | `871` |
| Flagged exits (proxy/DNSBL) | `1029` |
| Clean residential configs | `118 on 73 IPs` |
| AI checks this run | `12 (ok 10, blocked 2, unknown 0, tunnel failed 5, not reached 0)` |
| ai_ok configs | `893` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 21` |
| Duration | `25s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `96` | `77` | `80%` |
| `gang_connect` | yes | `103` | `73` | `71%` |
| `cybrix_network` | yes | `36` | `25` | `69%` |
| `v2all` | yes | `232` | `156` | `67%` |
| `v2ray_alpha` | yes | `213` | `142` | `67%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2ray313` | yes | `124` | `52` | `42%` |
| `configx2ray` | yes | `88` | `36` | `41%` |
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
