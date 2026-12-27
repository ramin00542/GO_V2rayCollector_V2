# Quality Report

Updated: `2026-12-27T21:03:41Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3729` |
| Tested this run | `1709` |
| Working this run | `1662` |
| Unsupported (skipped) | `0` |
| Not reached (time budget) | `0` |
| Test duration | `1m1s` |
| Working configs (recent) | `2349` |
| Removed after consecutive failures | `2209` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 13, vmess 8, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 71, vmess 30, hysteria2 10, trojan 9) |
| Working protocol mix | `2349` (ss 1331, vless 934, vmess 47, hysteria2 28, trojan 9) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 9 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (948), 🇳🇱 NL (210), 🇩🇪 DE (204), 🇬🇧 GB (132), 🇫🇷 FR (104), 🇨🇭 CH (76), 🇯🇵 JP (72), 🇮🇹 IT (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `980` on `905` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `172.111.38.151` | 🇺🇸 US | GTHost | `16ms` | hosting |
| `23.154.136.42` | 🇺🇸 US | GTHost | `16ms` | hosting |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `18ms` | hosting |
| `216.106.176.109` | 🇺🇸 US | GTHost | `18ms` | residential/business |
| `67.220.95.27` | 🇺🇸 US | GTHost | `18ms` | hosting |
| `172.111.38.112` | 🇺🇸 US | GTHost | `19ms` | hosting |
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `172.111.38.130` | 🇺🇸 US | GTHost | `22ms` | hosting |
| `23.154.136.113` | 🇺🇸 US | GTHost | `22ms` | hosting |
| `38.107.226.107` | 🇺🇸 US | GTHost | `23ms` | residential/business |
| `142.202.49.74` | 🇺🇸 US | GTHost | `24ms` | hosting |
| `172.111.38.157` | 🇺🇸 US | GTHost | `24ms` | hosting |
| `216.106.176.197` | 🇺🇸 US | GTHost | `24ms` | residential/business |
| `45.86.51.9` | 🇺🇸 US | GTHost | `25ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `26ms` | hosting |
| `142.202.49.108` | 🇺🇸 US | GTHost | `27ms` | hosting |
| `172.111.38.170` | 🇺🇸 US | GTHost | `27ms` | hosting |
| `23.154.136.130` | 🇺🇸 US | GTHost | `27ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `28ms` | hosting |
| `23.154.136.231` | 🇺🇸 US | GTHost | `28ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `6 of 9` |
| Working configs with a known exit IP | `2338` |
| Residential exits | `144` |
| Datacenter exits | `1005` |
| Flagged exits (proxy/DNSBL) | `1189` |
| Clean residential configs | `136 on 80 IPs` |
| AI checks this run | `4 (ok 4, blocked 0, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `1045` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 908 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 804 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 982 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `124 working of 300 tested (779 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 21` |
| Duration | `23s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `79` | `81%` |
| `gang_connect` | yes | `103` | `71` | `69%` |
| `v2ray_alpha` | yes | `223` | `145` | `65%` |
| `cybrix_network` | yes | `42` | `27` | `64%` |
| `v2all` | yes | `342` | `216` | `63%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `v2ray313` | yes | `130` | `50` | `38%` |
| `configx2ray` | yes | `82` | `27` | `33%` |
| `vpn_ete` | yes | `115` | `26` | `23%` |
| `prrofile_purple` | yes | `154` | `18` | `12%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `tuunnel_net` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |
