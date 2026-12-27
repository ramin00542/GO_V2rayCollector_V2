# Quality Report

Updated: `2026-12-27T18:23:25Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3875` |
| Tested this run | `1781` |
| Working this run | `1674` |
| Unsupported (skipped) | `1` |
| Not reached (time budget) | `0` |
| Test duration | `1m36s` |
| Working configs (recent) | `2359` |
| Removed after consecutive failures | `2105` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 15, vmess 8, trojan 7) |
| best_200 entries | `200` (vless 81, ss 80, vmess 30, trojan 9) |

Top countries among working configs: 🇺🇸 US (947), 🇳🇱 NL (202), 🇩🇪 DE (199), 🇬🇧 GB (135), 🇫🇷 FR (106), 🇨🇭 CH (76), 🇯🇵 JP (76), 🇮🇹 IT (53)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `974` on `900` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `45.86.51.18` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `34ms` | residential/business |
| `38.107.226.37` | 🇺🇸 US | GTHost | `35ms` | residential/business |
| `45.86.51.9` | 🇺🇸 US | GTHost | `35ms` | hosting |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `36ms` | hosting |
| `23.154.136.231` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `23.154.136.113` | 🇺🇸 US | GTHost | `38ms` | hosting |
| `142.202.49.108` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `23.154.136.42` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `23.154.136.130` | 🇺🇸 US | GTHost | `41ms` | hosting |
| `172.111.38.130` | 🇺🇸 US | GTHost | `42ms` | hosting |
| `172.111.38.157` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `172.111.38.69` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `172.111.38.112` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `142.202.49.80` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `142.202.49.74` | 🇺🇸 US | GTHost | `46ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `378 of 385` |
| Working configs with a known exit IP | `2343` |
| Residential exits | `151` |
| Datacenter exits | `1014` |
| Flagged exits (proxy/DNSBL) | `1178` |
| Clean residential configs | `143 on 80 IPs` |
| AI checks this run | `100 (ok 100, blocked 0, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `983` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 25` |
| Duration | `23s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `99` | `75` | `76%` |
| `gang_connect` | yes | `103` | `73` | `71%` |
| `v2all` | yes | `281` | `186` | `66%` |
| `v2ray_alpha` | yes | `215` | `142` | `66%` |
| `cybrix_network` | yes | `42` | `27` | `64%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2ray313` | yes | `124` | `49` | `40%` |
| `configx2ray` | yes | `85` | `31` | `36%` |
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
