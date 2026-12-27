# Quality Report

Updated: `2026-12-27T10:42:12Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `3987` |
| Tested this run | `999` |
| Working this run | `651` |
| Unsupported (skipped) | `1` |
| Not reached (time budget) | `0` |
| Test duration | `2m42s` |
| Working configs (recent) | `658` |
| Removed after consecutive failures | `0` |
| Countries | `65` |
| best_50 entries | `50` (ss 20, vless 12, vmess 11, trojan 7) |
| best_200 entries | `200` (ss 80, vless 73, vmess 30, hysteria2 10, trojan 7) |

Top countries among working configs: 🇺🇸 US (264), 🇳🇱 NL (54), 🇬🇧 GB (47), 🇨🇦 CA (34), 🇩🇪 DE (33), 🇮🇹 IT (30), 🇫🇷 FR (28), 🇸🇬 SG (22)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `256` on `245` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `173.232.201.63` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `173.232.201.9` | 🇺🇸 US | GTHost | `40ms` | hosting |
| `173.232.201.27` | 🇺🇸 US | GTHost | `41ms` | hosting |
| `172.252.128.45` | 🇺🇸 US | GTHost | `114ms` | hosting |
| `167.88.61.6` | 🇺🇸 US | GlobalTeleHost Corp. | `123ms` | hosting |
| `172.252.128.18` | 🇺🇸 US | GTHost | `123ms` | hosting |
| `169.197.142.83` | 🇺🇸 US | GTHost | `128ms` | hosting |
| `185.122.130.9` | 🇬🇧 GB | Next Global Services L.P. | `148ms` | residential/business |
| `185.204.92.9` | 🇮🇪 IE | Datacamp Limited | `156ms` | residential/business |
| `176.116.34.9` | 🇺🇸 US | Datacamp Limited | `172ms` | residential/business |
| `176.116.34.18` | 🇺🇸 US | Datacamp Limited | `181ms` | residential/business |
| `173.232.182.72` | 🇺🇸 US | GTHost | `184ms` | hosting |
| `173.232.182.81` | 🇺🇸 US | GTHost | `184ms` | hosting |
| `173.232.182.45` | 🇺🇸 US | GTHost | `185ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `186ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `186ms` | hosting |
| `167.88.62.39` | 🇺🇸 US | GTHost | `187ms` | hosting |
| `173.232.182.117` | 🇺🇸 US | GTHost | `187ms` | hosting |
| `173.232.182.36` | 🇺🇸 US | GTHost | `187ms` | hosting |
| `173.232.182.99` | 🇺🇸 US | GTHost | `187ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `318 of 320` |
| Working configs with a known exit IP | `482` |
| Residential exits | `22` |
| Datacenter exits | `211` |
| Flagged exits (proxy/DNSBL) | `249` |
| Clean residential configs | `21 on 13 IPs` |
| AI checks this run | `100 (ok 97, blocked 3, unknown 0, tunnel failed 0, not reached 0)` |
| ai_ok configs | `140` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 13` |
| Duration | `28s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `23` | `21` | `91%` |
| `cybrix_network` | yes | `12` | `10` | `83%` |
| `gang_connect` | yes | `44` | `36` | `82%` |
| `v2ray_alpha` | yes | `95` | `69` | `73%` |
| `v2all` | yes | `32` | `20` | `62%` |
| `v2ray313` | yes | `47` | `23` | `49%` |
| `configx2ray` | yes | `19` | `8` | `42%` |
| `vpn_ete` | yes | `40` | `10` | `25%` |
| `prrofile_purple` | yes | `65` | `9` | `14%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `makbitvpn` | yes | `1` | `0` | `0%` |
| `napsternetvirani` | yes | `0` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |

## Notes

- GeoIP: 1566 IPs left for the next runs (per-run cap).
