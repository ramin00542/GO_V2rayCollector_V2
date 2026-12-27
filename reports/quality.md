# Quality Report

Updated: `2026-12-27T19:03:28Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3887` |
| Tested this run | `1770` |
| Working this run | `1658` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m29s` |
| Working configs (recent) | `2343` |
| Removed after consecutive failures | `2144` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 14, vmess 9, trojan 7) |
| best_200 entries | `200` (ss 80, vless 80, vmess 30, trojan 7, hysteria2 3) |

Top countries among working configs: 🇺🇸 US (951), 🇳🇱 NL (204), 🇩🇪 DE (200), 🇬🇧 GB (131), 🇫🇷 FR (105), 🇨🇭 CH (76), 🇯🇵 JP (69), 🇮🇹 IT (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `980` on `906` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.51.18` | 🇺🇸 US | GTHost | `13ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `17ms` | residential/business |
| `38.107.226.37` | 🇺🇸 US | GTHost | `17ms` | residential/business |
| `142.202.49.74` | 🇺🇸 US | GTHost | `18ms` | hosting |
| `172.111.38.151` | 🇺🇸 US | GTHost | `18ms` | hosting |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `18ms` | hosting |
| `23.154.136.130` | 🇺🇸 US | GTHost | `18ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `19ms` | hosting |
| `216.106.176.197` | 🇺🇸 US | GTHost | `19ms` | residential/business |
| `23.154.136.113` | 🇺🇸 US | GTHost | `19ms` | hosting |
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `23.154.136.42` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.86.51.9` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `172.111.38.157` | 🇺🇸 US | GTHost | `24ms` | hosting |
| `172.111.38.206` | 🇺🇸 US | GTHost | `25ms` | hosting |
| `172.111.38.112` | 🇺🇸 US | GTHost | `26ms` | hosting |
| `23.154.136.231` | 🇺🇸 US | GTHost | `26ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `26ms` | residential/business |
| `172.111.38.143` | 🇺🇸 US | GTHost | `29ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `29ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `12 of 17` |
| Working configs with a known exit IP | `2329` |
| Residential exits | `145` |
| Datacenter exits | `999` |
| Flagged exits (proxy/DNSBL) | `1185` |
| Clean residential configs | `137 on 79 IPs` |
| AI checks this run | `2 (ok 2, blocked 0, unknown 0, tunnel failed 3, not reached 0)` |
| ai_ok configs | `1035` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 17` |
| Duration | `24s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `99` | `79` | `80%` |
| `gang_connect` | yes | `103` | `69` | `67%` |
| `v2all` | yes | `303` | `195` | `64%` |
| `cybrix_network` | yes | `42` | `27` | `64%` |
| `v2ray_alpha` | yes | `223` | `140` | `63%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `configx2ray` | yes | `85` | `32` | `38%` |
| `v2ray313` | yes | `130` | `48` | `37%` |
| `vpn_ete` | yes | `114` | `24` | `21%` |
| `prrofile_purple` | yes | `144` | `15` | `10%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
