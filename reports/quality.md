# Quality Report

Updated: `2026-12-27T13:02:20Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4095` |
| Tested this run | `980` |
| Working this run | `687` |
| Unsupported (skipped) | `20` |
| Not reached (time budget) | `0` |
| Test duration | `2m5s` |
| Working configs (recent) | `1619` |
| Removed after consecutive failures | `0` |
| Countries | `74` |
| best_50 entries | `50` (ss 20, vless 16, trojan 7, vmess 7) |
| best_200 entries | `200` (vless 83, ss 80, vmess 30, trojan 7) |

Top countries among working configs: 🇺🇸 US (606), 🇳🇱 NL (171), 🇩🇪 DE (140), 🇬🇧 GB (94), 🇯🇵 JP (75), 🇫🇷 FR (68), 🇨🇭 CH (54), 🇮🇹 IT (47)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `641` on `603` IPs.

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
| `45.43.192.90` | 🇺🇸 US | Datacamp Limited | `52ms` | hosting |
| `67.220.73.184` | 🇺🇸 US | GTHost | `53ms` | hosting |
| `45.43.206.162` | 🇺🇸 US | GTHost | `55ms` | hosting |
| `176.116.34.18` | 🇺🇸 US | Datacamp Limited | `60ms` | residential/business |
| `176.116.34.9` | 🇺🇸 US | Datacamp Limited | `60ms` | residential/business |
| `45.43.192.34` | 🇺🇸 US | Datacamp Limited | `62ms` | hosting |
| `140.174.60.5` | 🇺🇸 US | NTT DATA | `65ms` | residential/business |
| `185.204.92.9` | 🇮🇪 IE | Datacamp Limited | `65ms` | residential/business |
| `31.59.70.18` | 🇺🇸 US | Datacamp Limited | `65ms` | residential/business |
| `185.122.130.9` | 🇬🇧 GB | Next Global Services L.P. | `66ms` | residential/business |
| `38.244.31.207` | 🇺🇸 US | Cogent Communications | `68ms` | residential/business |
| `107.174.218.92` | 🇺🇸 US | HostPapa | `70ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `137 of 148` |
| Working configs with a known exit IP | `1365` |
| Residential exits | `85` |
| Datacenter exits | `580` |
| Flagged exits (proxy/DNSBL) | `700` |
| Clean residential configs | `79 on 52 IPs` |
| AI checks this run | `97 (ok 81, blocked 14, unknown 2, tunnel failed 3, not reached 0)` |
| ai_ok configs | `507` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `7` |
| Variants tested / working | `35 / 17` |
| Duration | `23s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `92` | `73` | `79%` |
| `gang_connect` | yes | `103` | `74` | `72%` |
| `cybrix_network` | yes | `35` | `25` | `71%` |
| `v2ray_alpha` | yes | `202` | `134` | `66%` |
| `v2all` | yes | `146` | `94` | `64%` |
| `makbitvpn` | yes | `13` | `8` | `62%` |
| `configx2ray` | yes | `88` | `42` | `48%` |
| `v2ray313` | yes | `124` | `50` | `40%` |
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
