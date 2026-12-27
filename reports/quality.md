# Quality Report

Updated: `2026-12-27T21:24:26Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `10066` |
| Tested this run | `2992` |
| Working this run | `1495` |
| Unsupported (skipped) | `8` |
| Not reached (time budget) | `0` |
| Test duration | `4m54s` |
| Working configs (recent) | `2308` |
| Removed after consecutive failures | `2209` |
| Countries (working, by exit IP) | `67` |
| best_50 entries | `50` (ss 20, vless 12, vmess 9, trojan 7, hysteria2 2) |
| best_200 entries | `200` (ss 80, vless 72, vmess 30, hysteria2 10, trojan 8) |
| Working protocol mix | `2308` (ss 1323, vless 906, vmess 45, hysteria2 26, trojan 8) |
| Protocol balance | best_50: tuic reserved 1 slots but only 0 working configs pass the quality floor |
| Protocol balance | best_200: trojan reserved 30 slots but only 8 working configs pass the quality floor |
| Protocol balance | best_200: tuic reserved 6 slots but only 0 working configs pass the quality floor |

Top countries among working configs: 🇺🇸 US (938), 🇳🇱 NL (210), 🇩🇪 DE (203), 🇬🇧 GB (129), 🇫🇷 FR (104), 🇨🇭 CH (76), 🇯🇵 JP (66), 🇮🇹 IT (54)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `978` on `904` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `142.202.49.74` | 🇺🇸 US | GTHost | `16ms` | hosting |
| `23.154.136.113` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `23.154.136.236` | 🇺🇸 US | GTHost | `21ms` | hosting |
| `142.202.49.108` | 🇺🇸 US | GTHost | `22ms` | hosting |
| `172.111.38.151` | 🇺🇸 US | GTHost | `22ms` | hosting |
| `45.86.51.16` | 🇺🇸 US | GTHost | `22ms` | hosting |
| `45.86.51.18` | 🇺🇸 US | GTHost | `23ms` | hosting |
| `172.111.38.133` | 🇺🇸 US | GTHost | `25ms` | hosting |
| `23.154.136.42` | 🇺🇸 US | GTHost | `25ms` | hosting |
| `172.111.38.170` | 🇺🇸 US | GTHost | `26ms` | hosting |
| `45.86.51.9` | 🇺🇸 US | GTHost | `26ms` | hosting |
| `172.111.38.129` | 🇺🇸 US | GTHost | `27ms` | hosting |
| `172.111.38.157` | 🇺🇸 US | GTHost | `27ms` | hosting |
| `185.230.230.9` | 🇺🇸 US | Washington DC | `27ms` | hosting |
| `216.106.176.197` | 🇺🇸 US | GTHost | `29ms` | residential/business |
| `23.154.136.130` | 🇺🇸 US | GTHost | `31ms` | hosting |
| `38.107.226.37` | 🇺🇸 US | GTHost | `31ms` | residential/business |
| `216.106.176.109` | 🇺🇸 US | GTHost | `32ms` | residential/business |
| `23.154.136.231` | 🇺🇸 US | GTHost | `33ms` | hosting |
| `172.111.38.103` | 🇺🇸 US | GTHost | `35ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `0 of 1` |
| Working configs with a known exit IP | `2297` |
| Residential exits | `143` |
| Datacenter exits | `975` |
| Flagged exits (proxy/DNSBL) | `1179` |
| Clean residential configs | `135 on 80 IPs` |
| AI checks this run | `0 (ok 0, blocked 0, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `1019` |
| Low ping list | `100` |
| Iran tier (estimated reachability) | `200 published of 880 eligible` |
| Fast tier (latency <= 250ms, stable) | `200 published of 789 eligible` |
| Secure tier (verified TLS/Reality, no allowInsecure) | `200 published of 952 eligible` |
| Clash profile validation | `not run (client binary not available)` |
| sing-box profile validation | `validated with the real client binary, 0 config(s) dropped` |
| Telegram MTProto proxies | `123 working of 300 tested (776 found)` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 23` |
| Duration | `22s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `98` | `79` | `81%` |
| `cybrix_network` | yes | `42` | `27` | `64%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `gang_connect` | yes | `103` | `62` | `60%` |
| `v2ray_alpha` | yes | `223` | `133` | `60%` |
| `v2all` | yes | `342` | `201` | `59%` |
| `tuunnel_net` | yes | `10` | `5` | `50%` |
| `v2ray313` | yes | `130` | `46` | `35%` |
| `configx2ray` | yes | `82` | `27` | `33%` |
| `vpn_ete` | yes | `115` | `26` | `23%` |
| `prrofile_purple` | yes | `154` | `18` | `12%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `napsternetvirani` | yes | `2` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |

## Notes

- GeoIP: 1857 IPs left for the next runs (per-run cap).
