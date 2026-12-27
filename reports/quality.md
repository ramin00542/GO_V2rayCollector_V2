# Quality Report

Updated: `2026-12-27T11:22:09Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4047` |
| Tested this run | `998` |
| Working this run | `795` |
| Unsupported (skipped) | `2` |
| Not reached (time budget) | `0` |
| Test duration | `2m3s` |
| Working configs (recent) | `953` |
| Removed after consecutive failures | `0` |
| Countries | `68` |
| best_50 entries | `50` (ss 20, vless 13, vmess 10, trojan 7) |
| best_200 entries | `200` (ss 80, vless 78, vmess 30, trojan 7, hysteria2 5) |

Top countries among working configs: 🇺🇸 US (421), 🇳🇱 NL (75), 🇬🇧 GB (59), 🇩🇪 DE (58), 🇫🇷 FR (53), 🇨🇦 CA (38), 🇮🇹 IT (32), 🇨🇭 CH (29)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `b.barracudacentral.org`

Clean configs: `364` on `349` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `172.111.38.114` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `38.107.226.37` | 🇺🇸 US | GTHost | `33ms` | residential/business |
| `23.154.136.130` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `23.154.136.42` | 🇺🇸 US | GTHost | `34ms` | hosting |
| `172.111.38.112` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `23.154.136.113` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `142.202.49.108` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `172.111.38.143` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `172.111.38.161` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `23.154.136.117` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `36ms` | residential/business |
| `172.111.38.129` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `23.154.136.231` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `172.111.38.206` | 🇺🇸 US | GTHost | `38ms` | hosting |
| `172.111.38.69` | 🇺🇸 US | GTHost | `38ms` | hosting |
| `142.202.49.80` | 🇺🇸 US | GTHost | `39ms` | hosting |
| `23.154.136.22` | 🇺🇸 US | GTHost | `39ms` | hosting |
| `38.107.226.124` | 🇺🇸 US | GTHost | `39ms` | residential/business |
| `172.111.38.241` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `45ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `253 of 259` |
| Working configs with a known exit IP | `721` |
| Residential exits | `33` |
| Datacenter exits | `296` |
| Flagged exits (proxy/DNSBL) | `392` |
| Clean residential configs | `30 on 18 IPs` |
| AI checks this run | `99 (ok 96, blocked 2, unknown 1, tunnel failed 1, not reached 0)` |
| ai_ok configs | `231` |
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
| `cybrix_network` | yes | `15` | `13` | `87%` |
| `v2raysaman` | yes | `28` | `23` | `82%` |
| `gang_connect` | yes | `59` | `47` | `80%` |
| `v2ray_alpha` | yes | `122` | `88` | `72%` |
| `v2all` | yes | `61` | `37` | `61%` |
| `makbitvpn` | yes | `5` | `3` | `60%` |
| `configx2ray` | yes | `38` | `21` | `55%` |
| `v2ray313` | yes | `63` | `31` | `49%` |
| `vpn_ete` | yes | `57` | `11` | `19%` |
| `prrofile_purple` | yes | `92` | `13` | `14%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |

## Notes

- GeoIP: 670 IPs left for the next runs (per-run cap).
- DNSBL: 3 of 4 zones answered their test entry and were used.
