# Quality Report

Updated: `2026-12-27T16:02:30Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4159` |
| Tested this run | `1000` |
| Working this run | `508` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `3m1s` |
| Working configs (recent) | `2029` |
| Removed after consecutive failures | `1676` |
| Countries | `74` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (773), 🇳🇱 NL (187), 🇩🇪 DE (186), 🇬🇧 GB (103), 🇯🇵 JP (87), 🇫🇷 FR (77), 🇨🇭 CH (61), 🇸🇬 SG (55)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `833` on `774` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.50.9` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `45.86.50.18` | 🇺🇸 US | GTHost | `46ms` | hosting |
| `67.220.73.115` | 🇺🇸 US | GTHost | `61ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `67ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `68ms` | hosting |
| `173.232.182.72` | 🇺🇸 US | GTHost | `72ms` | hosting |
| `173.232.182.162` | 🇺🇸 US | GTHost | `73ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `73ms` | hosting |
| `173.232.182.153` | 🇺🇸 US | GTHost | `74ms` | hosting |
| `173.232.182.90` | 🇺🇸 US | GTHost | `74ms` | hosting |
| `173.232.182.45` | 🇺🇸 US | GTHost | `75ms` | hosting |
| `38.91.106.186` | 🇺🇸 US | GTHost | `82ms` | hosting |
| `173.232.182.99` | 🇺🇸 US | GTHost | `91ms` | hosting |
| `38.121.43.112` | 🇺🇸 US | GTHost | `92ms` | residential/business |
| `173.232.182.36` | 🇺🇸 US | GTHost | `95ms` | hosting |
| `38.83.114.39` | 🇺🇸 US | GTHost | `96ms` | residential/business |
| `38.91.100.228` | 🇺🇸 US | GTHost | `99ms` | hosting |
| `38.68.134.139` | 🇺🇸 US | GTHost | `100ms` | residential/business |
| `38.83.114.104` | 🇺🇸 US | GTHost | `101ms` | residential/business |
| `38.68.134.94` | 🇺🇸 US | GTHost | `102ms` | residential/business |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `12 of 20` |
| Working configs with a known exit IP | `1992` |
| Residential exits | `119` |
| Datacenter exits | `868` |
| Flagged exits (proxy/DNSBL) | `1005` |
| Clean residential configs | `112 on 70 IPs` |
| AI checks this run | `8 (ok 7, blocked 1, unknown 0, tunnel failed 3, not reached 0)` |
| ai_ok configs | `890` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 18` |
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
