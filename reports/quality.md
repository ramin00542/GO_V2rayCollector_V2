# Quality Report

Updated: `2026-12-27T13:22:14Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4097` |
| Tested this run | `993` |
| Working this run | `813` |
| Unsupported (skipped) | `7` |
| Not reached (time budget) | `0` |
| Test duration | `1m52s` |
| Working configs (recent) | `1932` |
| Removed after consecutive failures | `0` |
| Countries | `74` |
| best_50 entries | `50` (vless 21, ss 16, vmess 7, trojan 6) |
| best_200 entries | `200` (vless 84, ss 80, vmess 30, trojan 6) |

Top countries among working configs: 🇺🇸 US (771), 🇳🇱 NL (181), 🇩🇪 DE (167), 🇬🇧 GB (105), 🇫🇷 FR (82), 🇯🇵 JP (69), 🇨🇭 CH (56), 🇮🇹 IT (51)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `772` on `719` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.49.9` | 🇺🇸 US | Santa Clara | `29ms` | hosting |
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
| `45.43.206.144` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `45.43.206.99` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `45.43.206.117` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `45.43.206.90` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `67.220.95.127` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `216.106.176.180` | 🇺🇸 US | GTHost | `46ms` | residential/business |
| `45.43.206.9` | 🇺🇸 US | GTHost | `48ms` | hosting |
| `67.220.95.197` | 🇺🇸 US | GTHost | `48ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `301 of 306` |
| Working configs with a known exit IP | `1659` |
| Residential exits | `103` |
| Datacenter exits | `710` |
| Flagged exits (proxy/DNSBL) | `846` |
| Clean residential configs | `97 on 65 IPs` |
| AI checks this run | `99 (ok 92, blocked 5, unknown 2, tunnel failed 1, not reached 0)` |
| ai_ok configs | `597` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 18` |
| Duration | `26s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `92` | `73` | `79%` |
| `gang_connect` | yes | `103` | `74` | `72%` |
| `cybrix_network` | yes | `35` | `24` | `69%` |
| `v2ray_alpha` | yes | `206` | `134` | `65%` |
| `v2all` | yes | `147` | `93` | `63%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `configx2ray` | yes | `88` | `42` | `48%` |
| `v2ray313` | yes | `124` | `49` | `40%` |
| `vpn_ete` | yes | `107` | `19` | `18%` |
| `prrofile_purple` | yes | `137` | `19` | `14%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
