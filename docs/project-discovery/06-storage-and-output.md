# ۰۶ — State، فایل‌ها، Cache، خروجی‌ها و قرارداد داده با سایت

## ۱. State در مخزن خصوصی (`data/state/`)

همه با JSON **فشرده** (`json.Marshal`) و نوشتن اتمیک (`<file>.next` → `os.Rename`) ذخیره می‌شوند. زمان‌ها با `encoding/json` استاندارد Go (RFC 3339) سریال می‌شوند. اندازه‌ها از `git ls-tree -l origin/main`.

| فایل | اندازه | ساختار | نویسنده | خواننده | نگه‌داری |
|---|---|---|---|---|---|
| `configs.json` | 40,764,502 B | `{current_day, entries: {fingerprint: {value, protocol, fingerprint, first_seen_at, last_seen_at, observations: {"<kind>:<channel-or-srcid>": {kind, channel, last_seen_at}}}}}` | `state.Store` (`internal/state/store.go`) | `app.Collect`، `app.Quality`، `internal/web` | `Prune` با `retention.daily_days=30`؛ زمان‌ها به روز گرد می‌شوند |
| `quality.json` | 40,650,486 B | `{version, records: {IdentityKey: Record{value, protocol, server, channels, first_seen, last_seen, history[{t,ok,ms}], consecutive_failures, removed_at, engine, unsupported, unsupported_at, ip, exit_ip, exit_loc, exit_at, ai, ai_probes, ai_at}}, last_telegram_post}` | `quality.Store` (`internal/quality/store.go`) | `quality.Run` | `Prune` با `history.retention_days=7`؛ تاریخچه ۱۰ نتیجه |
| `candidates.json` | 6,295,192 B | `{candidates: {"channel:<name>"|"source:<url>": Candidate{status, first/last_seen, last_checked, successes, rare_yield, no_config_count, not_found_count, origins}}}` | `state.CandidateStore` | `app.validateCandidates`، `report.Write` | `Prune` (expired و dead پس از `2×candidate_expiry_days`)؛ صف فعلی: pending 2819، qualified 125، promoted 495، no_config 232، not_found 883، unknown 13، expired 1185 |
| `ipintel.json` | 7,380,465 B | `{ips: {ip: IPInfo{cc, isp, org, as, proxy, hosting, mobile, geo_v, geo_ok, geo_at, listed, dnsbl_complete, dnsbl_at, rk_type, rk, rk_vpn, rk_proxy, rk_attacks, rk_at}}, hosts: {host: {ip, at}}, risk_quota: {day, used}}` — فیلدهای `InDatacenterList`/`InVPNList` با `json:"-"` ذخیره نمی‌شوند و هر اجرا از فهرست‌های X4BNet دوباره محاسبه می‌شوند (`IPLists.Annotate`) | `quality.IntelStore` | `quality.Run` | `Prune(now, 30 روز)` |
| `health.json` | 152,871 B | `{channels: {name: Record}, sources: {url: Record}}` با `status` ∈ active / inactive_no_config / not_found / unknown_error / dormant | `health.Store` | `app.quarantineFilter`، `health.Check*`، `quality.Run` | بدون prune صریح |
| `.gitkeep` | 0 | — | — | — | — |

**نکته‌های تأییدشده:**
- `configs.json` و `quality.json` **خود share-linkها** را نگه می‌دارند (طراحی آگاهانه در `docs/PUBLIC-SPLIT.md`)، و کلیدهای `quality.json` (IdentityKey) شامل credential (UUID/password) هستند. این‌ها فقط در مخزن خصوصی‌اند.
- وضعیت observationها: ۶۵٬۵۵۹ observation با کلید `subscription:` (کانال خالی، پیش از PR #46) و ۴٬۰۲۰ observation تلگرام؛ توزیع پروتکل‌ها در state: shadowsocks 21084، vless 20338، vmess 19155، trojan 5683، hysteria2 363، mtproto 254، https 118، http 97، wireguard 11، tuic 9، socks 7، socks5 1 (مجموع 67,120).
- این فایل‌ها هر اجرا (~هر ۴۰ دقیقه) کامل بازنویسی و کامیت می‌شوند؛ چون تک‌خطی‌اند، diff/delta گیت روی آن‌ها کارآمد نیست. اندازه‌ی مخزن خصوصی طبق API حدود ۲۰۵ MiB است.

## ۲. Config (ورودی، ولی توسط اجرا تغییر می‌کند)

| فایل | تغییر خودکار توسط | کامیت |
|---|---|---|
| `config/channels.csv` | `repository.AddChannel` (promotion)، `repository.DisableChannels` (auto-disable کیفیت)، `ReenableAutoDisabled` (دستی) | گام «Commit collector state» |
| `config/sources.json` | `repository.AddSource` (promotion) — مرتب‌شده بر اساس URL، `MarshalIndent` | همان |
| بقیه‌ی `config/*` | فقط دستی | — |

## ۳. Cache‌ها

| Cache | محل | TTL |
|---|---|---|
| DNS resolve میزبان‌ها | `ipintel.json` → `hosts` | ۶ ساعت (`ResolveHosts(..., 6*time.Hour)`) |
| GeoIP | `ipintel.json` | ۱۶۸ ساعت (`geoip.cache_ttl_hours`)؛ ردیف‌های `geo_v<2` دوباره پرسیده می‌شوند |
| DNSBL | `ipintel.json` | ۲۴ ساعت |
| exit IP | `quality.json` (`exit_at`) | ۱۲ ساعت (برای rank: ۲×) |
| AI | `quality.json` (`ai_at`) | ۱۲ ساعت (برای rank: ۲×) |
| risk (proxycheck) | `ipintel.json` (`rk_at`) | ۷۲ ساعت (برای RiskPassed: ۲×) + سهمیه‌ی روزانه در `risk_quota` |
| خروجی‌های قبلی | مخزن عمومی (Restore در ابتدای اجرا) | تا اجرای بعد |
| Docker layer cache | GitHub Actions cache (`type=gha`) | — |

## ۴. خروجی‌ها (روی runner؛ سپس در مخزن عمومی)

`app.OutputDirs` مشخص می‌کند چه چیزهایی زیر `output/` بمانند: `temporary`، `mtproto`، و در صورت فعال بودن quality: `index.json`، `best`، `working`، `split`، `clean_ip`، `residential`، `ai`، `strict`، `cdn_clean`، `clash`، `singbox`. بقیه با `output.PruneStale` حذف می‌شوند.

| مسیر | محتوا | تولیدکننده | قالب |
|---|---|---|---|
| `output/temporary/{telegram,subscription}/protocols/<protocol>.txt` | خام، تست‌نشده، روز جاری UTC | `output.Publish` | یک لینک در هر خط، مرتب، `UniqueLinks` |
| `output/temporary/telegram/telegram-proxies/mtproto.txt` | پروکسی‌های تلگرام (خام) | همان | همان |
| `output/temporary/telegram/channels/<name>/<protocol>.txt` | به تفکیک کانال (`write_per_channel=true`) | همان | همان |
| `output/temporary/{telegram,subscription}_all.txt` | فقط پروتکل‌های VPN (`isVPNProtocol`) | همان | همان (subscription_all ≈ 12.6 MB) |
| `output/best/best_50|best_200|fast|iran|light|low_ping|secure{,_base64}.txt` | tierهای منتخب | `quality.WriteOutputs` | متن + base64 |
| `output/best/top.json` | `{generated_at, configs:[{link,country,protocol,latency_ms,score}]}` | همان | JSON |
| `output/working/all{,_base64}.txt`، `chunks/subN`، `protocols/<p>`، `countries/<CC>` | همه‌ی working (۵۰۰تایی در chunks) | همان | متن + base64 |
| `output/split/protocols/<p>`، `countries/<CC>` | **همه‌ی** کاندیدهای ۲۴ ساعت اخیر (تست‌شده یا نشده) | همان | متن + base64؛ ۲۴۴ فایل؛ در سایت/README لینک نمی‌شود |
| `output/clean_ip/clean_configs{,_base64}.txt`، `clean_ips.json|txt` | Clean (شامل دیتاسنتر) | همان | JSON: `{definition, dnsbl_zones, ips:[{ip,country,isp,org,as,hosting,latency_ms,protocols,configs,best_score,dnsbl_checked}]}` |
| `output/residential/configs*`، `countries/<CC>*`، `ips.json` | residential | `writeResidential` | JSON: `{definition, note, ips:[{exit_ip,country,isp,org,asn,mobile,latency_ms,protocols,configs,ai_ok}]}` |
| `output/strict/configs*`، `status.json` | strict | `writeStrict` | اکنون `configs.txt` خالی (۰ بایت) |
| `output/ai/configs*`، `status.json` | AIOK | `writeAI` | — |
| `output/cdn_clean/configs*`، `ips.txt`، `ips.json` | CDN variants + IPهای Cloudflare | `RunCDNClean` | — |
| `output/clash/{best,fast,iran,light,secure}.yaml` | پروفایل Clash Meta | `clientfmt.Clash` + `validatedProfile` | YAML |
| `output/singbox/{...}.json` | پروفایل sing-box | `clientfmt.SingBox` | JSON |
| `output/mtproto/proxies.txt|json` | MTProto تست‌شده | `mtproxy.WriteOutput` | JSON: `{generated_at,count,proxies:[{server,port,secret,source,link,latency_ms}]}` |
| `output/index.json` | خلاصه‌ی ماشینی | `WriteOutputs` | `{chunk_size, chunks, countries, generated_at, note, outputs{...}, tiers{...}, working_by_country{...}, working_by_protocol{...}, working_configs}` |
| `archive/daily/<YYYY-MM-DD>/{telegram,subscription}_all.txt` | snapshot روزانه | `output.PublishDaily` | ۲۸ روز در مخزن عمومی |
| `archive/all/{telegram,subscription}_all.txt` | rolling ۷ روز | `output.PublishRolling` | ~13 MB |
| `reports/quality.md`، `collector_stats.md`، `history.csv`، `README.md`، `channels-health.md`، `sources-health.md` | گزارش‌ها | `quality.WriteReport`، `report.Write`، `userreport.Write`، workflowهای health | Markdown/CSV |

اندازه‌ها در آخرین اجرا: `output` 81M، `archive` 33M، `reports` 136K؛ کل blobهای مخزن عمومی ~141.5 MB در ۱۱۶۶ فایل.

## ۵. قرارداد داده با سایت

سایت (`internal/site`) **فقط فایل‌سیستم** را می‌خواند (کامنت پکیج: «never touches the network»). قرارداد:

| فایل خوانده‌شده | کاربرد در صفحه | اگر نباشد/خالی باشد |
|---|---|---|
| `output/best/best_<N>_base64.txt` (کشف با regex `^best_(\d+)_base64\.txt$`) | بخش «بهترین کانفیگ‌ها» | کارت حذف |
| `output/working/all_base64.txt`، `working/chunks/sub<N>_base64.txt` | بهترین/اشتراک تکه‌تکه | حذف |
| `best/iran|fast|secure|light|low_ping_base64.txt` + `clash/*.yaml` + `singbox/*.json` | tierها | حذف |
| `mtproto/proxies.txt` و `mtproto/proxies.json` (۳۰ ردیف) | پروکسی تلگرام | حذف |
| `strict/configs_base64.txt`، `residential/configs_base64.txt`، `clean_ip/clean_configs_base64.txt` | بخش `#residential` | هر کارت جدا حذف |
| `ai/configs_base64.txt` | بخش AI | حذف |
| `cdn_clean/configs_base64.txt`، `cdn_clean/ips.txt`، `cdn_clean/ips.json` (۱۰) | Cloudflare clean IP | حذف |
| `working/countries/<CC>_base64.txt` + `residential/countries/<CC>_base64.txt` | بخش کشورها و نقشه (`mapCountries`) | حذف |
| `working/protocols/<p>_base64.txt` | بخش پروتکل‌ها | حذف |
| `temporary/telegram_all.txt`، `temporary/subscription_all.txt` | «همه‌ی جمع‌آوری‌شده‌ها (تست‌نشده)» | حذف |
| `best/top.json` (۲۰) | جدول Top | خالی |
| `output/index.json` | کپی در `sub/index.json`؛ `generated_at` برای زمان به‌روزرسانی (`latestGeneratedAt`) | زمان build |

- هر لینک: `Raw = raw.githubusercontent.com/<repo>/<branch>/output/<rel>`، `JSDelivr = cdn.jsdelivr.net/gh/<repo>@<branch>/output/<rel>`، `Pages = <pages>/sub/<rel>`؛ فایل در `sub/<rel>` کپی می‌شود و سه QR SVG ساخته می‌شود.
- شمارش کانفیگ هر کارت با `countConfigs` (دیکد base64 یا شمارش خط) در زمان build محاسبه می‌شود.
- **وابستگی شکننده:** نام فایل‌ها و مسیرها در `builder.sections` hard-code هستند؛ هر تغییر نام در `quality/outputs.go` بدون تغییر هم‌زمان در `site.go` کارت را بی‌صدا حذف می‌کند (چون فایل «ناموجود» تلقی می‌شود). تست‌های `internal/site` بخشی از این را پوشش می‌دهند.
- نام مخزن عمومی/شاخه/Pages از `PUBLIC_REPO`، `PUBLIC_BRANCH`، `PUBLIC_PAGES_URL`، `PUBLIC_SITE_URL` یا پیش‌فرض‌های `site.DefaultRepository` و `site.DefaultSiteURL` می‌آید؛ `GITHUB_REPOSITORY` عمداً استفاده نمی‌شود.

## ۶. چرخه‌ی عمر فایل‌ها در یک اجرا

1. Restore: `output/`، `reports/`، `archive/` از مخزن عمومی (در صورت نبود `archive/daily`، یک‌بار از تاریخچه‌ی مخزن خصوصی).
2. `rollover`: اگر روز UTC عوض شده باشد، `archive/daily/<روز قبل>` ساخته و `PruneDaily` اجرا می‌شود.
3. `publish`: `output/temporary` و `archive/all` بازسازی.
4. `mtproxy.WriteOutput`، `quality.WriteOutputs`، `RunCDNClean`.
5. `pruneGenerated`: حذف پوشه‌های قدیمی و آرشیو بیش از ۳۰ روز.
6. گزارش‌ها.
7. کامیت state خصوصی؛ force-push درخت عمومی؛ deploy Cloudflare.
