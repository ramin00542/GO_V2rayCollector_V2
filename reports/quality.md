# Quality Report

Updated: `2026-12-27T07:46:20Z`

> Tests run from GitHub Actions servers outside Iran. Results inside Iran may differ.

## Connectivity Tests

| Metric | Value |
|---|---:|
| Test engine | `xray (/home/runner/work/_temp/xray/xray) + native fallback + sing-box for hysteria2/tuic` |
| De-duplicated configs (24h) | `4019` |
| Tested this run | `998` |
| Working this run | `434` |
| Unsupported (skipped) | `2` |
| Not reached (time budget) | `0` |
| Test duration | `2m42s` |
| Working configs (recent) | `434` |
| Removed after consecutive failures | `0` |
| Countries | `51` |
| best_50 entries | `50` (ss 20, vless 12, vmess 11, trojan 6, hysteria2 1) |
| best_200 entries | `200` (ss 80, vless 68, vmess 31, hysteria2 15, trojan 6) |

Top countries among working configs: 🇺🇸 US (194), 🇳🇱 NL (33), 🇩🇪 DE (29), 🇬🇧 GB (27), 🇫🇷 FR (23), 🇸🇬 SG (21), 🇸🇪 SE (11), 🇯🇵 JP (10)

## 🧼 Clean IP

Clean = working + not listed on any checked DNSBL + not flagged as proxy/VPN by ip-api.com. Hosting/datacenter IPs are allowed and marked.

DNSBL zones checked: `bl.spamcop.net`, `psbl.surriel.com`, `dnsbl.dronebl.org`, `b.barracudacentral.org`

Clean configs: `148` on `143` IPs.

| IP | Country | ISP | Latency | Type |
|---|---|---|---:|---|
| `173.232.201.27` | 🇺🇸 US | GTHost | `37ms` | hosting |
| `15.204.109.149` | 🇺🇸 US | OVH SAS | `69ms` | hosting |
| `15.204.108.116` | 🇺🇸 US | OVH SAS | `70ms` | hosting |
| `167.88.61.6` | 🇺🇸 US | GlobalTeleHost Corp. | `119ms` | hosting |
| `169.197.142.83` | 🇺🇸 US | GTHost | `129ms` | hosting |
| `173.232.182.153` | 🇺🇸 US | GTHost | `184ms` | hosting |
| `173.232.182.36` | 🇺🇸 US | GTHost | `184ms` | hosting |
| `173.232.182.45` | 🇺🇸 US | GTHost | `184ms` | hosting |
| `173.232.182.72` | 🇺🇸 US | GTHost | `184ms` | hosting |
| `173.232.182.9` | 🇺🇸 US | GTHost | `184ms` | hosting |
| `173.232.182.90` | 🇺🇸 US | GTHost | `184ms` | hosting |
| `185.122.130.15` | 🇬🇧 GB | Next Global Services L.P. | `184ms` | residential/business |
| `167.88.62.7` | 🇺🇸 US | GTHost | `185ms` | hosting |
| `173.232.182.99` | 🇺🇸 US | GTHost | `185ms` | hosting |
| `173.232.182.54` | 🇺🇸 US | GTHost | `187ms` | hosting |
| `173.232.182.81` | 🇺🇸 US | GTHost | `187ms` | hosting |
| `173.232.182.108` | 🇺🇸 US | GTHost | `188ms` | hosting |
| `167.88.62.39` | 🇺🇸 US | GTHost | `189ms` | hosting |
| `173.232.182.162` | 🇺🇸 US | GTHost | `191ms` | hosting |
| `173.232.182.180` | 🇺🇸 US | GTHost | `191ms` | hosting |

## 🏠 Exit IP, Residential and AI

Country and reputation use the exit IP seen through each tunnel (not the server or CDN address).

| Metric | Value |
|---|---:|
| Exit IP lookups this run | `167 of 171` |
| Working configs with a known exit IP | `167` |
| Residential exits | `7` |
| Datacenter exits | `57` |
| Flagged exits (proxy/DNSBL) | `103` |
| Clean residential configs | `6 on 5 IPs` |
| AI checks this run | `45 (ok 43, blocked 0, unknown 2, tunnel failed 7, not reached 0)` |
| ai_ok configs | `43` |
| Low ping list | `100` |

## ☁️ Cloudflare Clean IPs

Scanned from GitHub's servers outside Iran: the best clean IP depends on your ISP, so test a few on your own connection.

| Metric | Value |
|---|---:|
| IPs sampled | `800` |
| Clean IPs kept | `20` |
| CDN-fronted base configs | `8` |
| Variants tested / working | `40 / 24` |
| Duration | `24s` |

## 📡 Telegram Channel Quality

| Channel | Enabled | Tested | Working | Ratio |
|---|---|---:|---:|---:|
| `v2raysaman` | yes | `15` | `13` | `87%` |
| `gang_connect` | yes | `31` | `25` | `81%` |
| `v2ray_alpha` | yes | `64` | `47` | `73%` |
| `configx2ray` | yes | `7` | `5` | `71%` |
| `cybrix_network` | yes | `6` | `4` | `67%` |
| `v2all` | yes | `16` | `10` | `62%` |
| `v2ray313` | yes | `32` | `12` | `38%` |
| `vpn_ete` | yes | `21` | `5` | `24%` |
| `prrofile_purple` | yes | `37` | `6` | `16%` |
| `cybrix_official` | yes | `0` | `0` | `0%` |
| `cybrixdev` | yes | `0` | `0` | `0%` |
| `freev2rays` | yes | `19` | `0` | `0%` |
| `makbitvpn` | yes | `0` | `0` | `0%` |
| `napsternetvirani` | yes | `0` | `0` | `0%` |
| `proxydotnet` | yes | `0` | `0` | `0%` |
| `v2rayconfigamir` | yes | `0` | `0` | `0%` |
| `vynx_vpn` | yes | `0` | `0` | `0%` |
| `webproxy` | yes | `0` | `0` | `0%` |

## Notes

- GeoIP: 2404 IPs left for the next runs (per-run cap).
