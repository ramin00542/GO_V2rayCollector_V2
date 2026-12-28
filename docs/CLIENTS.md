# Client apps: profiles, one-tap import, chunks

Everything here is generated from `output/` by `collect` and `build-site`
and published only to the public repository and the sites.

## Chunked subscriptions

`output/working/chunks/sub1_base64.txt`, `sub2_base64.txt`, … hold
`working/all` in files of 500 configs (`quality.ChunkSize`, mirrored by
`site.ChunkSize`), in score order, so `sub1` is the best part. Some clients
refuse, time out on, or slow down with one subscription of several
thousand lines; adding one or two chunks works everywhere. The site lists
them in the «اشتراک تکه‌تکه» section, the public README in its table, and
`output/index.json` under `chunks`.

## One-tap import links (site only)

Every subscription card on the site has buttons that open the client app
and ask it to add the link (the Pages mirror). The schemes are the apps'
documented URL schemes:

| File | App | Link |
|---|---|---|
| `*_base64.txt` | Hiddify | `hiddify://import/<url>#<name>` |
| | v2rayNG | `v2rayng://install-sub?url=<encoded url>&name=<name>` |
| | Streisand | `streisand://import/<url>#<name>` |
| `clash/*.yaml` | Clash Verge / Clash Meta / FlClash | `clash://install-config?url=<encoded url>&name=<name>` |
| `singbox/*.json` | sing-box (SFA/SFI/SFM) | `sing-box://import-remote-profile?url=<encoded url>#<name>` |

Per-country and per-protocol cards have no buttons (they would add about
70 KB to a page often opened on slow mobile connections); copy their link.
GitHub strips non-http links from Markdown, so the README shows only the
plain links. Plain-text lists that are not v2ray subscriptions
(`cdn_clean/ips.txt`, `mtproto/proxies.txt`, the untested `temporary/`
dumps) get no buttons.

## Clash (mihomo) and sing-box profiles

`clash/*.yaml`:

- groups: `🚀 Select` (manual) → `⚡ Auto` (url-test, lowest delay),
  `🛟 Fallback` (first that answers; fewer switches), `⚖️ Balance`
  (load-balance, consistent hashing per destination); all lazy, tested
  against `generate_204` every 5 minutes;
- rules: private ranges and `.ir` domains `DIRECT`, everything else
  through `🚀 Select`. No `GEOIP`/`GEOSITE`/rule-set rules: they make
  mihomo download a database on first start, which can fail inside Iran
  and then the whole profile is refused.

`singbox/*.json`: `select` → `auto` (urltest), a local mixed inbound on
127.0.0.1:2080, and route rules `sniff` → private IPs direct → `.ir`
direct → `select`. Both formats are checked with the real binaries in
the Collect workflow (sing-box and mihomo) and configs they reject are
dropped.

## Site headers (Cloudflare)

`build-site` writes `_headers`. The Cloudflare site applies it to
`/sub/*`: `profile-title` (base64 `V2Collector`),
`profile-update-interval: 1` (hours), `profile-web-page-url`, CORS
and a 5-minute cache. No `subscription-userinfo` is sent: these free
configs have no quota or expiry, and invented numbers would mislead.
GitHub Pages ignores the file. The run summary is mirrored as
`sub/index.json` so the Cloudflare site serves it too.

## Not added (and why)

- **Download speed test**: needs a large download through every tunnel;
  the quality phase already uses most of its 12-minute budget, and a speed
  measured from GitHub's network says little about Iran.
- **Fragment variants**: TLS fragmentation is a client setting (v2rayNG,
  Hiddify); there is no portable share-link parameter for it.
- **WireGuard/WARP**: WARP configs need a Cloudflare account
  registration per config, and WireGuard links cannot be tested by the
  current engines.
- **xhttp in Clash/sing-box**: sing-box has no xhttp transport; those
  configs stay in the v2ray subscriptions (tested with Xray).
- **Outline `ssconf://`**: needs one hosted key file per server; `ss://`
  links already import into Outline.
