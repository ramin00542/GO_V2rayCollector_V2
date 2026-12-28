# Quality Report

Updated: `2026-12-28T00:24:51Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10237` |
| Tested this run | `3000` |
| Working this run | `1559` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `5m16s` |
| Working configs (recent) | `1904` |
| Removed after consecutive failures | `2889` |
| Countries (working, by exit IP) | `65` |
| best_50 entries | `50` (ss 20, vless 14, trojan 7, vmess 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 72, vmess 30, hysteria2 10, trojan 8) |
| Working protocol mix | `1904` (ss 1291, vless 522, vmess 48, hysteria2 35, trojan 8) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 8 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (812), 🇳🇱 NL (173), 🇩🇪 DE (148), 🇬🇧 GB (105), 🇫🇷 FR (84), 🇨🇭 CH (67), 🇯🇵 JP (49), 🇮🇹 IT (46)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `865` on `783` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `173.232.201.27` | 🇺🇸 US | GTHost | `27ms` | hosting |
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `173.232.201.54` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `173.232.201.9` | 🇺🇸 US | GTHost | `36ms` | hosting |
| `173.232.201.36` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `173.232.201.63` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `45.86.50.9` | 🇺🇸 US | GTHost | `45ms` | hosting |
| `38.143.66.204` | 🇺🇸 US | GTHost | `53ms` | residential/business |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `173.232.201.7` | 🇺🇸 US | GTHost | `62ms` | hosting |
| `45.86.50.18` | 🇺🇸 US | GTHost | `62ms` | hosting |
| `172.252.128.27` | 🇺🇸 US | GTHost | `95ms` | hosting |
| `178.93.212.90` | 🇨🇦 CA | GTHost | `99ms` | hosting |
| `38.91.100.30` | 🇺🇸 US | GTHost | `101ms` | hosting |
| `173.232.182.72` | 🇺🇸 US | GTHost | `107ms` | hosting |
| `167.88.61.6` | 🇺🇸 US | GlobalTeleHost Corp. | `109ms` | hosting |
| `45.43.206.99` | 🇺🇸 US | GTHost | `109ms` | hosting |
| `185.122.130.18` | 🇬🇧 GB | Next Global Services L.P. | `110ms` | residential/business |
| `45.43.206.18` | 🇺🇸 US | GTHost | `112ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `3 of 5` |
| Working configs with a known exit IP | `1652` |
| Residential exits | `73` |
| Datacenter exits | `699` |
| Flagged exits (proxy/DNSBL) | `880` |
| Clean residential configs | `69 on 48 IPs` |
| AI checks this run | `1 (ok 1, blocked 0, unknown 0, tunnel failed 1, not reached 0)` |
| ai_ok configs | `698` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 488 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 594 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 571 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `119 working of 300 tested (775 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 28` |
| Duration | `19s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `73` | `74%` |
| `cybrix_network` | yes | `42` | `26` | `62%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `105` | `64` | `61%` |
| `v2ray_alpha` | yes | `226` | `135` | `60%` |
| `v2all` | yes | `383` | `208` | `54%` |
| `tuunnel_net` | yes | `18` | `7` | `39%` |
| `configx2ray` | yes | `85` | `29` | `34%` |
| `v2ray313` | yes | `129` | `43` | `33%` |
| `vpn_ete` | yes | `113` | `21` | `19%` |
| `prrofile_purple` | yes | `163` | `25` | `15%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
