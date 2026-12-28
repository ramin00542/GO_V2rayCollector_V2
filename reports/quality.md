# Quality Report

Updated: `2026-12-28T02:45:37Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10316` |
| Tested this run | `3000` |
| Working this run | `1536` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `5m21s` |
| Working configs (recent) | `1915` |
| Removed after consecutive failures | `4944` |
| Countries (working, by exit IP) | `62` |
| best_50 entries | `50` (ss 20, vless 14, trojan 7, vmess 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |
| Working protocol mix | `1915` (ss 1307, vless 517, vmess 49, hysteria2 35, trojan 7) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 7 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (779), 🇳🇱 NL (179), 🇩🇪 DE (158), 🇬🇧 GB (108), 🇫🇷 FR (81), 🇯🇵 JP (71), 🇨🇭 CH (68), 🇮🇹 IT (44)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `807` on `738` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `45.86.50.18` | 🇺🇸 US | GTHost | `31ms` | hosting |
| `157.254.25.9` | 🇭🇰 HK | Ipxo LLC | `33ms` | residential/business |
| `157.254.25.18` | 🇭🇰 HK | Ipxo LLC | `36ms` | residential/business |
| `173.232.201.54` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `173.232.201.27` | 🇺🇸 US | GTHost | `39ms` | hosting |
| `173.232.201.36` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `38.143.66.204` | 🇺🇸 US | GTHost | `41ms` | residential/business |
| `173.232.201.63` | 🇺🇸 US | GTHost | `43ms` | hosting |
| `45.86.50.9` | 🇺🇸 US | GTHost | `44ms` | hosting |
| `173.232.201.9` | 🇺🇸 US | GTHost | `50ms` | hosting |
| `67.220.95.27` | 🇺🇸 US | GTHost | `60ms` | hosting |
| `173.232.201.52` | 🇺🇸 US | GTHost | `63ms` | hosting |
| `172.67.75.194` | 🇺🇸 US | HostPapa | `78ms` | hosting |
| `173.232.182.80` | 🇺🇸 US | GTHost | `78ms` | hosting |
| `45.86.49.9` | 🇺🇸 US | Santa Clara | `100ms` | hosting |
| `38.91.100.30` | 🇺🇸 US | GTHost | `101ms` | hosting |
| `172.252.128.18` | 🇺🇸 US | GTHost | `102ms` | hosting |
| `68.67.199.234` | 🇺🇸 US | GTHost | `102ms` | hosting |
| `68.67.199.198` | 🇺🇸 US | GTHost | `103ms` | hosting |
| `169.197.142.83` | 🇺🇸 US | GTHost | `107ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `1 of 3` |
| Working configs with a known exit IP | `1855` |
| Residential exits | `101` |
| Datacenter exits | `808` |
| Flagged exits (proxy/DNSBL) | `946` |
| Clean residential configs | `96 on 55 IPs` |
| AI checks this run | `78 (ok 72, blocked 5, unknown 1, tunnel failed 2, not reached 0)` |
| ai_ok configs | `828` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 483 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 587 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 570 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `113 working of 300 tested (772 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 34` |
| Duration | `21s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `75` | `77%` |
| `cybrix_network` | yes | `42` | `26` | `62%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `105` | `64` | `61%` |
| `v2ray_alpha` | yes | `226` | `137` | `61%` |
| `v2all` | yes | `447` | `250` | `56%` |
| `tuunnel_net` | yes | `18` | `8` | `44%` |
| `configx2ray` | yes | `85` | `29` | `34%` |
| `v2ray313` | yes | `129` | `43` | `33%` |
| `vpn_ete` | yes | `113` | `24` | `21%` |
| `prrofile_purple` | yes | `163` | `26` | `16%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
