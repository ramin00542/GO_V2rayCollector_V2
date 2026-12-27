# Quality Report

Updated: `2026-12-27T14:22:27Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4129` |
| Tested this run | `1000` |
| Working this run | `535` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `3m54s` |
| Working configs (recent) | `1995` |
| Removed after consecutive failures | `0` |
| Countries | `74` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (773), 🇳🇱 NL (182), 🇩🇪 DE (180), 🇬🇧 GB (106), 🇯🇵 JP (91), 🇫🇷 FR (81), 🇨🇭 CH (60), 🇸🇬 SG (52)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `800` on `743` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `216.106.176.197` | 🇺🇸 US | GTHost | `17ms` | residential/business |
| `216.106.176.109` | 🇺🇸 US | GTHost | `18ms` | residential/business |
| `45.86.51.18` | 🇺🇸 US | GTHost | `20ms` | hosting |
| `23.154.136.236` | 🇺🇸 US | GTHost | `23ms` | hosting |
| `5.161.29.23` | 🇺🇸 US | Hetzner Online GmbH | `41ms` | hosting |
| `193.151.163.9` | 🇺🇸 US | New Jersey | `42ms` | hosting |
| `216.106.176.180` | 🇺🇸 US | GTHost | `46ms` | residential/business |
| `66.163.123.72` | 🇺🇸 US | GTHost | `46ms` | residential/business |
| `38.91.101.90` | 🇺🇸 US | GTHost | `47ms` | hosting |
| `38.99.82.160` | 🇺🇸 US | GTHost | `47ms` | residential/business |
| `67.220.95.197` | 🇺🇸 US | GTHost | `48ms` | hosting |
| `172.111.38.60` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `38.91.100.67` | 🇺🇸 US | GTHost | `50ms` | hosting |
| `23.154.136.233` | 🇺🇸 US | GTHost | `51ms` | hosting |
| `38.99.82.231` | 🇺🇸 US | GTHost | `51ms` | residential/business |
| `38.91.101.65` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `216.106.176.123` | 🇺🇸 US | GTHost | `54ms` | residential/business |
| `216.106.176.28` | 🇺🇸 US | GTHost | `56ms` | residential/business |
| `67.220.95.38` | 🇺🇸 US | GTHost | `56ms` | hosting |
| `172.111.38.129` | 🇺🇸 US | GTHost | `57ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `65 of 75` |
| Working configs with a known exit IP | `1798` |
| Residential exits | `112` |
| Datacenter exits | `778` |
| Flagged exits (proxy/DNSBL) | `908` |
| Clean residential configs | `108 on 72 IPs` |
| AI checks this run | `67 (ok 58, blocked 6, unknown 3, tunnel failed 1, not reached 19)` |
| ai_ok configs | `788` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 17` |
| Duration | `27s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `92` | `74` | `80%` |
| `gang_connect` | yes | `103` | `72` | `70%` |
| `cybrix_network` | yes | `35` | `24` | `69%` |
| `v2ray_alpha` | yes | `207` | `134` | `65%` |
| `v2all` | yes | `178` | `112` | `63%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `configx2ray` | yes | `88` | `37` | `42%` |
| `v2ray313` | yes | `124` | `49` | `40%` |
| `vpn_ete` | yes | `107` | `19` | `18%` |
| `prrofile_purple` | yes | `137` | `16` | `12%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
