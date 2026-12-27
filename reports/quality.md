# Quality Report

Updated: `2026-12-27T12:42:20Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4082` |
| Tested this run | `997` |
| Working this run | `731` |
| Unsupported (skipped) | `3` |
| Not reached (time budget) | `0` |
| Test duration | `2m36s` |
| Working configs (recent) | `1432` |
| Removed after consecutive failures | `0` |
| Countries | `74` |
| best_50 entries | `50` (ss 20, vless 16, trojan 7, vmess 7) |
| best_200 entries | `200` (vless 82, ss 80, vmess 30, trojan 7, hysteria2 1) |

Top countries among working configs: 🇺🇸 US (538), 🇳🇱 NL (161), 🇩🇪 DE (123), 🇬🇧 GB (78), 🇯🇵 JP (73), 🇫🇷 FR (67), 🇨🇭 CH (48), 🇮🇹 IT (44)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `549` on `526` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.49.9` | 🇺🇸 US | Santa Clara | `29ms` | hosting |
| `45.43.206.144` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `45.43.206.99` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `45.43.206.117` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `45.43.206.90` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `45.43.206.9` | 🇺🇸 US | GTHost | `48ms` | hosting |
| `67.220.73.211` | 🇺🇸 US | GTHost | `49ms` | hosting |
| `45.43.206.135` | 🇺🇸 US | GTHost | `51ms` | hosting |
| `216.152.155.240` | 🇺🇸 US | GTHost | `52ms` | hosting |
| `45.43.192.90` | 🇺🇸 US | Datacamp Limited | `52ms` | hosting |
| `67.220.73.184` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `45.43.206.162` | 🇺🇸 US | GTHost | `55ms` | hosting |
| `176.116.34.18` | 🇺🇸 US | Datacamp Limited | `60ms` | residential/business |
| `176.116.34.9` | 🇺🇸 US | Datacamp Limited | `60ms` | residential/business |
| `216.106.178.224` | 🇺🇸 US | GTHost | `60ms` | residential/business |
| `216.152.155.200` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `216.106.178.238` | 🇺🇸 US | GTHost | `61ms` | residential/business |
| `216.106.178.230` | 🇺🇸 US | GTHost | `62ms` | residential/business |
| `216.106.178.235` | 🇺🇸 US | GTHost | `64ms` | residential/business |
| `167.88.62.7` | 🇺🇸 US | GTHost | `65ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `261 of 271` |
| Working configs with a known exit IP | `1234` |
| Residential exits | `58` |
| Datacenter exits | `521` |
| Flagged exits (proxy/DNSBL) | `655` |
| Clean residential configs | `54 on 37 IPs` |
| AI checks this run | `99 (ok 98, blocked 0, unknown 1, tunnel failed 1, not reached 0)` |
| ai_ok configs | `426` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `7` |
| Variants tested / working | `35 / 10` |
| Duration | `23s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `83` | `72` | `87%` |
| `cybrix_network` | yes | `33` | `25` | `76%` |
| `gang_connect` | yes | `98` | `74` | `76%` |
| `v2all` | yes | `108` | `75` | `69%` |
| `v2ray_alpha` | yes | `192` | `132` | `69%` |
| `makbitvpn` | yes | `11` | `6` | `55%` |
| `configx2ray` | yes | `80` | `41` | `51%` |
| `v2ray313` | yes | `100` | `48` | `48%` |
| `vpn_ete` | yes | `92` | `19` | `21%` |
| `prrofile_purple` | yes | `118` | `19` | `16%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
