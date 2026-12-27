# Quality Report

Updated: `2026-12-27T13:42:25Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4123` |
| Tested this run | `998` |
| Working this run | `524` |
| Unsupported (skipped) | `2` |
| Not reached (time budget) | `0` |
| Test duration | `2m14s` |
| Working configs (recent) | `1956` |
| Removed after consecutive failures | `0` |
| Countries | `74` |
| best_50 entries | `50` (ss 20, vless 17, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (778), 🇳🇱 NL (187), 🇩🇪 DE (172), 🇬🇧 GB (104), 🇫🇷 FR (81), 🇯🇵 JP (69), 🇨🇭 CH (59), 🇮🇹 IT (50)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `784` on `732` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `216.106.176.197` | 🇺🇸 US | GTHost | `17ms` | residential/business |
| `216.106.176.109` | 🇺🇸 US | GTHost | `18ms` | residential/business |
| `45.86.51.18` | 🇺🇸 US | GTHost | `20ms` | hosting |
| `23.154.136.236` | 🇺🇸 US | GTHost | `23ms` | hosting |
| `23.154.136.231` | 🇺🇸 US | GTHost | `31ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `23.154.136.113` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `23.154.136.117` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `23.154.136.130` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `23.154.136.42` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `35ms` | residential/business |
| `38.107.226.37` | 🇺🇸 US | GTHost | `35ms` | residential/business |
| `23.154.136.22` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `38.107.226.124` | 🇺🇸 US | GTHost | `40ms` | residential/business |
| `5.161.29.23` | 🇺🇸 US | Hetzner Online GmbH | `41ms` | hosting |
| `193.151.163.9` | 🇺🇸 US | New Jersey | `42ms` | hosting |
| `67.220.95.127` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `216.106.176.180` | 🇺🇸 US | GTHost | `46ms` | residential/business |
| `66.163.123.72` | 🇺🇸 US | GTHost | `46ms` | residential/business |
| `38.91.101.90` | 🇺🇸 US | GTHost | `47ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `77 of 87` |
| Working configs with a known exit IP | `1731` |
| Residential exits | `105` |
| Datacenter exits | `745` |
| Flagged exits (proxy/DNSBL) | `881` |
| Clean residential configs | `100 on 67 IPs` |
| AI checks this run | `98 (ok 85, blocked 12, unknown 1, tunnel failed 2, not reached 0)` |
| ai_ok configs | `681` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 22` |
| Duration | `27s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `92` | `73` | `79%` |
| `gang_connect` | yes | `103` | `73` | `71%` |
| `cybrix_network` | yes | `35` | `24` | `69%` |
| `v2ray_alpha` | yes | `207` | `133` | `64%` |
| `v2all` | yes | `159` | `98` | `62%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `configx2ray` | yes | `88` | `37` | `42%` |
| `v2ray313` | yes | `124` | `49` | `40%` |
| `vpn_ete` | yes | `107` | `19` | `18%` |
| `prrofile_purple` | yes | `137` | `18` | `13%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
