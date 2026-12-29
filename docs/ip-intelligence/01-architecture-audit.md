# ۰۱ — ممیزی معماری برای IP Intelligence (Architecture Audit)

> فاز ۱ — فقط مستندسازی، بدون تغییر کد یا workflow.
> تاریخ: ۲۹ دسامبر ۲۰۲۶ (Asia/Tehran)
> مبنا: شاخه‌ی محلی `hark/ip-intel-audit` روی `origin/main` @ `d4cf95c` (شامل PR #48، `eeb6824`).
> برچسب‌ها: **[تأییدشده]** = با خواندن سورس یا اجرای واقعی؛ **[مشاهده‌شده]** = از لاگ Actions یا داده‌ی state/خروجی عمومی؛ **[استنباط]** = نتیجه‌گیری از شواهد، بدون اثبات مستقیم؛ **[نامشخص]** = قابل اثبات نبود.
> این سند مستندات `docs/project-discovery/*.md` را تکرار نمی‌کند و فقط به بخش‌های مرتبط با IP Intelligence می‌پردازد. برای تصویر کلی: [01-system-overview](../project-discovery/01-system-overview.md)، [03-data-flow](../project-discovery/03-data-flow.md)، [05-external-integrations](../project-discovery/05-external-integrations.md)، [06-storage-and-output](../project-discovery/06-storage-and-output.md)، [07-risks](../project-discovery/07-risks-and-known-issues.md).

---

## ۰. تفاوت با مبنای Project Discovery

مستندات discovery روی کامیت `0d68c14` نوشته شده‌اند. از آن زمان PR #48 (`eeb6824`، «stop treating web/subscription URLs as configs») ادغام شده است:

- `parser` دیگر URLهای `http/https` بدون user:pass را کانفیگ نمی‌داند؛ `Store.DropNonConfigs` (`internal/quality/store.go`) رکوردهای غیرکانفیگ را از `quality.json` حذف می‌کند؛ گام جدید «Purge web and subscription links that are not configs» (`v2collector purge-nonconfigs`) در `collect.yml` بعد از Restore اجرا می‌شود؛ `deploy/check-subscription-tokens.sh` جلوی انتشار `/sub/<token>` را می‌گیرد. **[تأییدشده]**
- این تغییرات مستقیماً روی منطق IP Intelligence اثر ندارند، ولی هر خروجی جدید (فاز ۴) باید از safety-net انتشار عبور کند.

---

## ۱. ساختار مخزن — بخش‌های مرتبط با IP Intelligence

| مسیر | نقش در IP Intelligence | وضعیت تست (اجرای محلی امروز) |
|---|---|---|
| `internal/quality/tester.go` | `AutoProber` (Xray → fallback dialer Go؛ sing-box برای Hysteria2/TUIC)، `RunTestsWithExit`، `exitPriority`، `SelectForTestingWith` | پکیج `quality` پوشش 86.5٪ |
| `internal/quality/exitip.go` | `ExitDetector.Detect`، `ParseExitBody`، `ParseTrace` (خواندن exit IP از داخل تونل) | همان |
| `internal/quality/ipintel.go` | `IPInfo`، `IntelStore` (`data/state/ipintel.json`)، `ResolveHosts`، `GeoClient` (ip-api.com batch)، `DNSBLChecker` | همان |
| `internal/quality/residential.go` | `Classify` (کلاس‌های unknown/residential/datacenter/flagged)، `HostingName` | همان |
| `internal/quality/iplists.go` | `RangeSet`، `FetchRanges`، `IPLists.Annotate` (فهرست‌های X4BNet) | همان |
| `internal/quality/riskcheck.go` | `RiskClient` (proxycheck.io v2)، `RiskPassed`، `riskBudget` | همان |
| `internal/quality/aicheck.go` | `selectForAI`، `RunAIChecks`، `EvaluateAIProbe` | همان |
| `internal/quality/pipeline.go` | `Run` (ترتیب مراحل)، `rank` (تصمیم Working/Clean/Residential/AIOK/StrictBase/Strict)، `NetBudget` | همان |
| `internal/quality/store.go` | `Record` (history، exit_ip، ai)، `Score`، `Stable`، `ReputationIP` | همان |
| `internal/quality/outputs.go` | `WriteOutputs`، `writeResidential`، `writeStrict`، `writeAI`، `ResidentialEntry` | همان |
| `internal/xray/` | `ClientConfig` (inbound SOCKS روی 127.0.0.1، `udp:false`)، `Process.ProbeTunnel`، `HTTPProbe`، `TunnelClient` | 81.5٪ |
| `internal/singbox/` | `ClientConfig` (inbound `mixed`)، `Runner.ProbeTunnel` | 79.2٪ |
| `internal/proxy/` | dialerهای داخلی Go (vless، vmess، trojan، shadowsocks، socks، http، ws) برای fallback | — |
| `internal/domain/quality.go` | تنظیمات (`QualitySettings`، `RiskCheckSettings`، `DefaultDatacenterKeywords`) و پیش‌فرض‌ها (`WithDefaults`) | — |
| `config/collector.json` → `quality.*` | مقادیر واقعی تنظیمات (بخش ۸ همین سند) | — |
| `internal/site/` | ساخت سایت استاتیک؛ بخش `#residential` | 91.0٪ |
| `internal/app/collect.go` | `RunDeadline`، `qualityReserve`، `discoveryBudget`، `OutputDirs` (فهرست پوشه‌هایی که prune نمی‌شوند) | — |
| `internal/tester/` | **خارج از مسیر Collect**: ابزار دستی `test-sites` (دسترسی سایت‌های هدف)؛ فقط از `cmd/v2collector/main.go`، `internal/compare` و `internal/web/api.go` صدا زده می‌شود | 14.2٪ |

نتیجه‌ی baseline تست (Go محلی `go1.26.4 linux/arm64`؛ CI از `1.27.x` استفاده می‌کند، پس این baseline هم‌نسخه‌ی CI نیست): **[تأییدشده]**

```
go test -count=1 ./internal/quality/... ./internal/tester/...
ok  internal/quality  1.344s
ok  internal/tester   0.004s
```

> mihomo در مسیر تست اتصال **استفاده نمی‌شود**؛ فقط برای اعتبارسنجی پروفایل‌های Clash (`internal/quality/validate.go`، `validatedProfile`). **[تأییدشده]**

---

## ۲. خط لوله‌ی جمع‌آوری (خلاصه، فقط آنچه به IP Intelligence مربوط است)

جزئیات کامل در [03-data-flow](../project-discovery/03-data-flow.md). ترتیب داخل `quality.Run` (`internal/quality/pipeline.go`):

```
Dedup(IdentityKey, 24h)                       → candidates
SelectForTestingWith (≤ max_tests_per_run=3000) → order
RunTestsWithExit (budget_seconds=480, concurrency=24)
   └─ برای کلیدهای exitPriority: ProbeTunnel → ExitDetector.Detect (داخل تونل)
ResolveHosts (DNS میزبان سرورها، TTL 6h، سقف 90s)       → Record.IP
GeoClient.Lookup (ip-api batch، ≤10×100 IP، سقف 2m)     → IPInfo.{cc,isp,org,as,proxy,hosting,mobile}
FetchRanges X4BNet (datacenter + vpn، IPv4)              → IPInfo.InDatacenterList / InVPNList (ذخیره نمی‌شود)
DNSBLChecker (4 zone، ≤500 IP، سقف 2m)                   → IPInfo.{listed,dnsbl_complete}
RunAIChecks (≤100، بودجه 90s)                            → Record.{ai,ai_probes}
rank()                                                   → Working/Clean/Class/Residential/AIOK/StrictBase/Strict
RiskClient (proxycheck، فقط StrictBase، ≤10/اجرا)        → IPInfo.rk_*  → rank() دوباره
WriteOutputs → RunCDNClean → ChannelScoring → PostTop → Save state → WriteReport
```

همه‌ی مراحل شبکه‌ای زیر یک `netCtx` با بودجه‌ی `NetBudget(total_budget_seconds=720s, deadline)` اجرا می‌شوند؛ فقط proxycheck context مستقل (`riskCtx`، 20s) دارد. **[تأییدشده]**

---

## ۳. پیاده‌سازی تست اتصال (Xray / sing-box / Go dialer)

| موتور | چه پروتکل‌هایی | نحوه‌ی اجرا | منبع |
|---|---|---|---|
| Xray-core v26.11.9 | vless، vmess، trojan، shadowsocks (بدون plugin و فقط methodهای پشتیبانی‌شده) | برای هر کانفیگ یک پروسه‌ی جدا با `xray run -c <tmp.json>`؛ inbound `socks` روی `127.0.0.1:<FreePort>` با `udp:false`؛ یک outbound | `xray.ClientConfig`، `xray.Runner.ProbeTunnel`، `xray.Process.ProbeTunnel` |
| sing-box 1.14.11 | فقط hysteria2 و tuic (`singbox.Supported`) | پروسه‌ی جدا؛ inbound `mixed`؛ `route.final=proxy`؛ بدون بخش `dns` | `singbox.ClientConfig`، `singbox.Runner.ProbeTunnel` |
| dialer داخلی Go | همان چهار پروتکل Xray، وقتی Xray نصب نیست یا `UnsupportedError` می‌دهد (`mode=auto`) | `proxy.NewDialer(link)` + `http.Transport{DialContext}` | `AutoProber.ProbeTunnel` |

- تست = `HTTPProbe` روی `probe_urls` (`https://www.gstatic.com/generate_204`، سپس `https://cp.cloudflare.com/generate_204`)، timeout کلی ۸s برای همه‌ی URLها؛ موفقیت = پاسخ 2xx/3xx. latency = زمان اولین پاسخ موفق. **[تأییدشده]**
- `fn` (TunnelFunc) **فقط بعد از probe موفق** با یک `http.Client` که هنوز از همان پروسه عبور می‌کند صدا زده می‌شود (`xray.TunnelClient`، بدون دنبال‌کردن redirect). exit IP و AI از همین مسیر استفاده می‌کنند. **[تأییدشده]**
- پروتکل‌های تست‌پذیر: `Probeable` = vless/vmess/trojan/shadowsocks؛ به‌علاوه‌ی hysteria2/tuic اگر sing-box موجود باشد (`AutoProber.Testable`). **[تأییدشده]**
- آمار موتورها روی working فعلی (`data/state/quality.json` @ `d4cf95c`): xray=3992، native=32، sing-box=21 از 4045 working. **[مشاهده‌شده]**
- اجرای **52518808583** (آخرین اجرای موفق در زمان بررسی): `tested=3000 working=1558 unsupported=0 skipped=0 exit_ip=87/91 in 5m42s`. **[مشاهده‌شده]**

### مسیر DNS در تست‌ها (مهم برای «DNS leak»)

- Go `net/http` با پروکسی `socks5://` نام میزبان مقصد را به‌صورت FQDN به پروکسی می‌دهد (resolve محلی انجام نمی‌شود). inbound SOCKS ‏Xray / mixed ‏sing-box همان دامنه را به outbound می‌دهد و پروتکل‌های vless/vmess/trojan/ss دامنه را به سرور ریموت می‌برند؛ پس **DNS مقصدها (مثلاً `www.cloudflare.com`) در سمت سرور خروجی resolve می‌شود، نه روی runner**. **[تأییدشده برای Xray/sing-box از روی config؛ برای dialer داخلی Go: استنباط، سطربه‌سطر بررسی نشد]**
- در کانفیگ Xray، `udp:false` است و هیچ بخش `dns`/`routing` وجود ندارد؛ پس هیچ ترافیک DNS-over-UDP از داخل تونل تست نمی‌شود. **[تأییدشده]**
- برعکس، تمام lookupهای «هوش IP» (ip-api، DNSBL، X4BNet، proxycheck) **خارج از تونل و از خود runner** انجام می‌شوند (طبیعی است، چون موضوع آن‌ها خود IP است). **[تأییدشده]**

---

## ۴. exit IP چطور به دست می‌آید

1. `RunTestsWithExit` در ابتدای اجرا با `exitPriority(store, order, budget=max_per_run=800, ttl=12h)` تا ۸۰۰ کلید را «رزرو» می‌کند: اول رکوردهای بدون exit IP (قدیمی‌ترین تست اول)، بعد exit IPهای قدیمی‌تر از TTL. **[تأییدشده]**
2. برای این کلیدها `ProbeTunnel` با `fn` صدا زده می‌شود؛ `fn` فقط روی تونل سالم اجرا می‌شود و `ExitDetector.Detect` را با URLهای `exit_ip.urls` به ترتیب امتحان می‌کند: `https://www.cloudflare.com/cdn-cgi/trace` (بدنه‌ی `ip=…\nloc=…`) و بعد `https://api.ipify.org` (IP خام)؛ timeout کلی ۶s. **[تأییدشده]**
3. `ParseExitBody` فقط IP عمومی (`isPublic`) را می‌پذیرد؛ `loc` تریس Cloudflare به `ExitLoc` می‌رود. **[تأییدشده]**
4. نتیجه در `Record.ExitIP / ExitLoc / ExitAt` ذخیره می‌شود. **خطای `Detect` هیچ‌جا ذخیره یا گزارش نمی‌شود**؛ فقط شمارنده‌ی `ExitChecked` بالا می‌رود. اگر probe موفق ولی Detect ناموفق باشد، `ExitIP` قبلی دست‌نخورده می‌ماند. **[تأییدشده]**
5. در `rank` exit IP فقط وقتی «معلوم» است که رکورد Working باشد و `now − ExitAt ≤ 2×12h = 24h`. **[تأییدشده]**

نکات کمّی (`data/state/quality.json` @ `d4cf95c`، محاسبه‌ی محلی؛ «اکنون» = زمان آخرین تست ثبت‌شده): **[مشاهده‌شده]**

| شاخص | مقدار |
|---|---|
| رکوردهای working (آخرین تست موفق ≤ 6h) | 4045 |
| working با `exit_ip` (هر سنی) | 2888 |
| working با exit IP تازه (≤ 24h، معیار `rank`) | **1163 (28.8٪)** |
| exit تازه‌ای که با IP resolve‌شده‌ی سرور **فرق دارد** (CDN/relay/NAT) | **479 از 1162** |
| exit IPهای متمایز تازه | 949؛ 139 IP بین ≥۲ کانفیگ مشترک‌اند؛ بیشینه ۹ کانفیگ روی یک IP |
| exit تازه‌ی IPv6 | **84** |
| `exit_loc` (Cloudflare) ≠ کشور ip-api | 33 از 1161 |
| پروتکل‌های exit تازه | shadowsocks 667، vless 252، vmess 240، trojan 3، tuic 1، hysteria2 0 |

چرا فقط ۹۱ تلاش در اجرای 52518808583 با وجود بودجه‌ی ۸۰۰؟ `exitPriority` کلیدها را از کل `order` (شامل کانفیگ‌های تست‌نشده و خراب) انتخاب می‌کند و رکوردهای «بدون exit IP» را اول می‌گذارد؛ این‌ها اغلب کانفیگ‌های هرگز-سالم‌اند و `fn` برایشان اجرا نمی‌شود. پس بودجه روی کانفیگ‌هایی خرج می‌شود که probe آن‌ها شکست می‌خورد. **[تأییدشده از روی کد + لاگ؛ R-19 در discovery]**

درباره‌ی IPv6: runnerهای GitHub اتصال IPv6 ندارند (issue [actions/runner-images#668](https://github.com/actions/runner-images/issues/668))، ولی چون DNS مقصد در سرور ریموت resolve می‌شود، اگر سرور خروجی dual-stack باشد درخواست trace از طریق IPv6 خود سرور خارج می‌شود. این توضیح می‌دهد چرا ۸۴ exit IPv6 داریم با اینکه runner IPv6 ندارد. **[استنباط، سازگار با داده]**

---

## ۵. محل ذخیره‌ی کشور / ISP / ASN / ping / نتیجه‌ی اتصال

### `data/state/quality.json` — `quality.Store` (`internal/quality/store.go`)

کلید: `linkinfo.Info.IdentityKey()`. ساختار `Record`:

| فیلد JSON | نوع | معنا |
|---|---|---|
| `value`، `protocol`، `server`، `channels`، `first_seen`، `last_seen` | — | خود کانفیگ و منشأ |
| `history[] {t, ok, ms}` | `[]Result` (حداکثر `history.size=10`) | **نتیجه‌ی اتصال و ping** (ms = latency تا `generate_204` از runner) |
| `consecutive_failures`، `removed_at` | — | سیاست حذف (۳ شکست پیاپی) |
| `engine`، `unsupported`، `unsupported_at` | — | موتور تست |
| `ip` | string | IP resolve‌شده‌ی **سرور** (نه exit) |
| `exit_ip`، `exit_loc`، `exit_at` | — | exit IP داخل تونل و کشور تریس Cloudflare |
| `ai`، `ai_probes`، `ai_at` | — | نتیجه‌ی AI |

روش‌های مشتق: `Working(now, 6h)`، `LatencyMillis()` (میانه‌ی موفق‌ها)، `Score(now)` = `0.55×rate + 0.25×(1−clamp((latency−100)/2900)) + 0.20×freshness(24h)`، `Stable(r, 3, 0.9)`، `ReputationIP()` = exit IP اگر هست وگرنه IP سرور. **[تأییدشده]**

### `data/state/ipintel.json` — `quality.IntelStore` (`internal/quality/ipintel.go`)

`IntelData{ ips: map[ip]*IPInfo, hosts: map[host]*HostEntry{ip, at}, risk_quota: {day, used} }`

| فیلد `IPInfo` (JSON) | منبع | TTL / نگه‌داری |
|---|---|---|
| `cc`، `isp`، `org`، `as`، `proxy`، `hosting`، `mobile`، `geo_v`، `geo_ok`، `geo_at` | ip-api.com | 168h (`geoip.cache_ttl_hours`)؛ ردیف‌های `geo_v<2` دوباره پرسیده می‌شوند |
| `listed[]`، `dnsbl_complete`، `dnsbl_at` | DNSBL | 24h |
| `rk_type`، `rk`، `rk_vpn`، `rk_proxy`، `rk_attacks`، `rk_at` | proxycheck.io | 72h (برای `RiskPassed`: ۲× = 144h) |
| `InDatacenterList`، `InVPNList` | X4BNet | **`json:"-"`**: ذخیره نمی‌شوند؛ هر اجرا از نو محاسبه |

- `IntelStore.Prune(now, 30d)` ردیفی را حذف می‌کند که هم geo و هم DNSBL آن بیش از ۳۰ روز کهنه باشد. **[تأییدشده]**
- `rk_at` به‌خاطر `time.Time` با `omitempty` حتی وقتی صفر است سریال می‌شود؛ پس «وجود فیلد» نشانه‌ی چک‌شدن نیست و باید `rk_type` را دید. **[تأییدشده]**

آمار `ipintel.json` @ `d4cf95c` (محاسبه‌ی محلی، بدون چاپ IP): **[مشاهده‌شده]**

| شاخص | مقدار |
|---|---|
| IPهای کش‌شده | 26,120 (320 IPv6) |
| `geo_ok` | 26,093 |
| `hosting=true` / `proxy=true` / `mobile=true` | 19,267 / 9,008 / 384 |
| `mobile && hosting` / `mobile && proxy` | 74 / 61 |
| `listed` غیرخالی / `dnsbl_complete` | 617 / 4,365 |
| verdict proxycheck (`rk_type` غیرخالی) | **7** (Business=4، Hosting=3) |
| `risk_quota` امروز | `used=13` |
| `hosts` | 8,314 |

### خروجی‌ها (منتشرشده)

- `output/residential/ips.json` (`writeResidential`): `{generated_at, definition, note, ips:[{exit_ip, country, isp, org, asn, mobile, latency_ms, protocols, configs, ai_ok}]}` — یک ردیف به‌ازای هر exit IP. نسخه‌ی عمومی در زمان بررسی: ۱۶ IP، `mobile=0`، IPv6=0. **[مشاهده‌شده]**
- `output/clean_ip/clean_ips.json`، `output/strict/status.json`، `output/ai/status.json`، `output/best/top.json` (`{link,country,protocol,latency_ms,score}`)، `output/index.json`. جزئیات در [06-storage-and-output](../project-discovery/06-storage-and-output.md).
- `reports/quality.md` (`WriteReport`)، شامل جدول IPهای تمیز.

---

## ۶. زمان‌بندی: GitHub Actions و Cloudflare

| جزء | تنظیم | منبع |
|---|---|---|
| Worker زمان‌بند `v2collector-scheduler` | Cron `*/20 * * * *` (UTC)؛ `MIN_INTERVAL_MINUTES="10"`؛ اگر اجرای فعالی باشد یا آخرین موفقیت کمتر از ۱۰ دقیقه پیش باشد dispatch نمی‌کند (`skipReason`) | `deploy/cloudflare-worker/wrangler.toml`، `worker.js` |
| `collect.yml` | `workflow_dispatch` + cron پشتیبان `'7,27,47 * * * *'`؛ job timeout 33m؛ گام Collect timeout 24m با `V2C_RUN_BUDGET_SECONDS: "1080"`؛ `PROXYCHECK_API_KEY` از secrets (اختیاری) | `.github/workflows/collect.yml` |
| `freshness-watchdog.yml` | cron `'13,43 * * * *'`؛ اگر آخرین Collect موفق > `MAX_AGE_MINUTES=50` دقیقه باشد dispatch | `.github/workflows/freshness-watchdog.yml` |
| بودجه‌ها داخل اجرا | `qualityReserve = 9m` (`internal/app/collect.go`)؛ `discoveryBudget` ≤ 150s؛ `quality.total_budget_seconds=720`؛ `tester.budget_seconds=480`؛ `writeMargin=90s` (`NetBudget`) | سورس |

**فاصله‌ی واقعی اجراها ≈ ۴۰ دقیقه، نه ۲۰ دقیقه** ([R-04](../project-discovery/07-risks-and-known-issues.md)). تأیید مجدد با GitHub API امروز — شروع اجراهای `workflow_dispatch` (تهران): 11:10 (52474820821)، 11:50 (52480668305)، 12:30 (52486813485)، 13:10 (52493314149)، 13:50 (52499874980)، 14:30 (52506333340)، 15:10 (52512889191)، 15:47 (52518808583). مدت هر اجرا ۱۷–۱۹ دقیقه. **[مشاهده‌شده]**

زمان‌بندی فازها در اجرای 52518808583 (لاگ job 162482710479): fetch **7m0s**؛ discovery 32s (پیام «stopped at its 2m0s budget»)؛ mtproto 24s؛ `network budget cut to 8m32s`؛ تست‌ها 5m42s؛ AI `planned=100 checked=96 ok=75 blocked=19`؛ risk `candidates=1 looked_up=1 quota_used_today=13 key=false`؛ cdn clean 19s. **[مشاهده‌شده]**
پیامد برای طراحی: هر مرحله‌ی جدید IP Intelligence باید داخل همین `netCtx` و با سقف زمانی خودش جا شود؛ عملاً حاشیه‌ی آزاد بودجه کم است (fetch بودجه ندارد — R-05).

### Deploy سایت روی Cloudflare

گام «Deploy the site to Cloudflare» در `collect.yml`: یک `wrangler.toml` موقت (`[assets] directory = "."`) در `$RUNNER_TEMP/site` می‌سازد و `npx --yes wrangler@4 deploy` را اجرا می‌کند (نسخه pin نیست — R-11). خروجی روی `https://v2collector.ramin0057.workers.dev/` سرو می‌شود. جزئیات در [05-external-integrations](../project-discovery/05-external-integrations.md). **[تأییدشده]**

---

## ۷. مسیر داده‌ی سایت و بخش Residential

- `site.Build` (`internal/site/site.go`) **فقط فایل‌سیستم** `output/` را می‌خواند و HTML را در زمان build پر می‌کند؛ هیچ fetch زمان اجرا در صفحه نیست ([01-system-overview §۲](../project-discovery/01-system-overview.md)). **[تأییدشده]**
- بخش `Section{ID: "residential"}` (حدود خط 495 `site.go`) فقط سه کارت اشتراک می‌سازد: `strict/configs_base64.txt`، `residential/configs_base64.txt`، `clean_ip/clean_configs_base64.txt`. کارت‌های کشوری «فقط خانگی» از `residential/countries/<CC>_base64.txt` (حدود خط 519). **[تأییدشده]**
- `residential/ips.json` در صفحه **نمایش داده نمی‌شود**؛ فقط `generated_at` آن در `latestGeneratedAt` خوانده می‌شود. یعنی ISP/ASN/نوع IP/زمان آخرین تأیید هیچ‌جای UI نیست. **[تأییدشده]**
- فیلترها: چیپ‌های `data-query` در `template.go` (همه، «آی‌پی خانگی» = `residential`، AI، کشورها، پروتکل‌ها) که فقط متن جستجو روی `data-search` بخش‌ها/کارت‌ها را پر می‌کنند. **[تأییدشده]**
- متن بخش کشورها می‌گوید «کشور بر اساس آی‌پی خروجی هر کانفیگ»، ولی در `rank` کشور از `ReputationIP` می‌آید که برای ~71٪ working (کسانی که exit تازه ندارند) **IP سرور** است. **[تأییدشده — ناهمخوانی UI با کد]**
- قرارداد شکننده: نام فایل‌ها در `builder.sections` hard-code است و `app.OutputDirs` تعیین می‌کند چه پوشه‌ای زیر `output/` بماند؛ پوشه‌ی جدیدی که در `OutputDirs` نباشد توسط `output.PruneStale` حذف می‌شود. **[تأییدشده]**

---

## ۸. تنظیمات فعلی مرتبط (`config/collector.json` → `quality`)

| کلید | مقدار |
|---|---|
| `tester` | `mode=auto`، `concurrency=24`، `timeout_seconds=8`، `budget_seconds=480`، `max_tests_per_run=3000`، `working_max_age_hours=6` |
| `exit_ip` | `urls=[cloudflare trace, api.ipify.org]`، `timeout_seconds=6`، `max_per_run=800`، `cache_ttl_hours=12` |
| `geoip` | `endpoint=http://ip-api.com/batch`، `cache_ttl_hours=168`، `max_batches_per_run=10` |
| `clean_ip` | DNSBL: `bl.spamcop.net`، `psbl.surriel.com`، `dnsbl.dronebl.org`، `b.barracudacentral.org`؛ `timeout_ms=1500`؛ `cache_ttl_hours=24`؛ `max_checks_per_run=500` |
| `ip_lists` | X4BNet `output/datacenter/ipv4.txt` و `output/vpn/ipv4.txt`؛ `timeout_seconds=20` |
| `residential` | `enabled=true`، `require_dnsbl=true`؛ `datacenter_keywords` تنظیم نشده → `domain.DefaultDatacenterKeywords` (۷۲ کلیدواژه) |
| `strict` | `min_tests=3`، `min_success_rate=0.9` |
| `risk_check` | `endpoint=https://proxycheck.io/v2/`، `max_per_run=10`، `daily_limit=90`، `daily_limit_with_key=900`، `max_risk=33`، `cache_ttl_hours=72`، `allowed_types=[Residential, Wireless]` |
| `ai_check` | `scope=clean`، `max_per_run=100`، `budget_seconds=90`، `cache_ttl_hours=12`، `min_ok=2`، ۴ probe |
| `total_budget_seconds` | 720 |

---

## ۹. خلاصه‌ی معماری برای فاز ۲ به بعد

1. نقطه‌ی اتصال طبیعی برای پروب‌های جدید داخل تونل (exit IPv4/IPv6 جدا، resolver DNS سمت سرور) همان `TunnelFunc` در `RunTestsWithExit` است؛ این مسیر فقط برای تونل سالم اجرا می‌شود و بخشی از بودجه‌ی ۴۸۰ ثانیه‌ای تست است.
2. نقطه‌ی اتصال برای lookupهای خارج از تونل (ASN، نوع اتصال، شهرت) بین مرحله‌ی DNSBL و `rank` است، با سقف زمانی جدا زیر `netCtx`.
3. state جدید باید در فایل جدا نوشته شود تا `ipintel.json` و `quality.json` فعلی و منطق tierهای موجود دست نخورند (جزئیات در [00-implementation-plan](00-implementation-plan.md)).
4. خروجی و بخش سایت جدید باید مستقل باشند و به `OutputDirs` و `builder.sections` اضافه شوند، بدون تغییر مسیرهای فعلی.
