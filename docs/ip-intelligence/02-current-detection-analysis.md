# ۰۲ — تحلیل تشخیص فعلی (Current Detection Analysis)

> فاز ۱ — فقط مستندسازی. مبنا: `origin/main` @ `d4cf95c`. برچسب‌ها مثل [01-architecture-audit](01-architecture-audit.md).
> اعداد «state» با پردازش محلی `git show origin/main:data/state/{quality,ipintel}.json` به دست آمده‌اند؛ هیچ IP، لینک کانفیگ یا URL اشتراکی در این سند چاپ نشده است. فهرست‌های X4BNet برای بازتولید محاسبات امروز دوباره دانلود شدند (ممکن است با نسخه‌ی زمان اجرا کمی فرق کنند).

---

## ۱. هر tier امروز دقیقاً چطور تصمیم‌گیری می‌شود

همه‌ی تصمیم‌ها در `rank` (`internal/quality/pipeline.go`) به‌ازای هر `Record` گرفته می‌شوند.

### ۱.۱ ورودی‌های مشترک

- `Working` = آخرین نتیجه‌ی `history` موفق، `removed_at` صفر، و سن آن ≤ `working_max_age_hours=6`. (`Record.Working`)
- `exitKnown` = `Working` و `exit_ip` غیرخالی و `now − exit_at ≤ 24h` (۲× `exit_ip.cache_ttl_hours`).
- `reputationIP` = exit IP اگر `exitKnown`، وگرنه **IP resolve‌شده‌ی سرور** (`record.IP`).
- `IPInfo` = ردیف `ipintel.json` برای `reputationIP`.
- `Country` = `IPInfo.Country` (ip-api) اگر `geo_ok`، وگرنه `exit_loc` (تریس Cloudflare) اگر `exitKnown`.

### ۱.۲ Clean (`output/clean_ip/`)

```
Clean = Working && dnsblAvailable && IPInfo != nil && IPInfo.GeoOK && !IPInfo.Proxy
        && !IPInfo.InVPNList && IPInfo.DNSBLComplete && len(IPInfo.Listed) == 0
```

- روی `reputationIP` حساب می‌شود، پس **exit IP لازم نیست**. hosting/datacenter مانع نیست (تعریف خودِ خروجی: «شامل دیتاسنتر»). **[تأییدشده]**
- بازتولید محلی: از 836 کانفیگ clean، **257 بر اساس exit IP و 579 (۶۹٪) بر اساس IP سرور** تصمیم گرفته شده‌اند (۲۳ مورد از این ۵۷۹ IP سرورشان در رنج‌های Cloudflare است). لاگ اجرای 52518808583 هم `clean=837` گزارش کرده است. **[مشاهده‌شده]**

### ۱.۳ Residential (`output/residential/`)

```
Class       = Classify(IPInfo, DatacenterKeywords...)     // فقط وقتی exitKnown
Residential = residential.enabled && Class == "residential"
              && (!requireDNSBL || IPInfo.DNSBLComplete)   // requireDNSBL = dnsbl در دسترس && require_dnsbl=true
```

`Classify` (`internal/quality/residential.go`) به ترتیب:

| ترتیب | شرط | نتیجه |
|---|---|---|
| 1 | `info == nil` یا `!GeoOK` | `unknown` |
| 2 | `Proxy` (ip-api) یا `Listed` غیرخالی (DNSBL) یا `InVPNList` (X4BNet) | `flagged` |
| 3 | `InDatacenterList` (X4BNet) | `datacenter` |
| 4 | `Mobile` (ip-api) | **`residential`** |
| 5 | `Hosting` (ip-api) یا `HostingName` (کلیدواژه در `isp|org|as`) | `datacenter` |
| 6 | هیچ‌کدام | **`residential`** (پیش‌فرض) |

- مرحله‌ی ۶ یعنی «residential» = **نبودِ شواهد خلاف**، نه وجود شواهد مثبت. **[تأییدشده]**
- مرحله‌ی ۴ قبل از ۵ است، پس `mobile && hosting` ← residential (مگر X4BNet آن را datacenter بداند). در کش فعلی ۴۶ IP با `mobile && hosting` کلاس residential می‌گیرند. **[مشاهده‌شده]**
- برچسب remark: `| 🏠` به نام کانفیگ اضافه می‌شود (`linkinfo.Rename`). **[تأییدشده]**
- تعریف منتشرشده در `residential/ips.json`: «working (real test) + exit IP seen through the tunnel is residential (ip-api: mobile, or neither hosting nor proxy) + not flagged (ip-api proxy or DNSBL listing)». **[تأییدشده]**

### ۱.۴ AI (`output/ai/`)

- انتخاب (`selectForAI`): Working، `Probeable` (یعنی **hysteria2/tuic هرگز**)، AI کهنه‌تر از 12h؛ با `scope=clean` فقط کلاس‌هایی که `flagged`/`unknown` نیستند؛ residentialها اول، بعد بر اساس `Score`؛ حداکثر ۱۰۰. **[تأییدشده]**
- اجرا: ۴ probe ناشناس (chatgpt trace، `api.openai.com/v1/models` با 401=ok، claude trace، gemini با الگوی کشور) داخل تونل؛ `min_ok=2`. `AIOK` = `ai == ok` و سن ≤ 24h. **[تأییدشده]**

### ۱.۵ Strict (`output/strict/`)

```
StrictBase = strict.enabled && listsLoaded && Residential && Clean && AIOK
             && DNSBLComplete && !InDatacenterList && !InVPNList
             && AllProbesOK(ai_probes) && Stable(record, min_tests=3, min_success_rate=0.9)
Strict     = StrictBase && (!risk_check.enabled || RiskPassed(IPInfo))
RiskPassed = verdict تازه (≤ 2×72h) && !rk_vpn && !rk_proxy && rk_attacks==0
             && rk ≤ max_risk(33) && rk_type ∈ {Residential, Wireless}
```

- proxycheck فقط برای exit IP کاندیدهای `StrictBase` پرسیده می‌شود (`riskBudget`: حداقلِ `max_per_run=10` و باقی‌مانده‌ی `daily_limit=90` یا `900` با کلید)، در یک POST، با context مستقل ۲۰ ثانیه‌ای. اگر verdict جدید آمد، `rank` دوباره اجرا می‌شود. **[تأییدشده]**
- **نکته‌ی کلیدی:** verdict proxycheck فقط Strict را تغییر می‌دهد؛ **Residential را پایین نمی‌آورد**. **[تأییدشده]**

### ۱.۶ امتیاز اتصال موجود

`Record.Score` = `0.55×نرخ موفقیت(10 نتیجه‌ی اخیر) + 0.25×(1 − clamp((median_latency−100)/2900, 0, 1)) + 0.20×(1 − clamp(سن آخرین موفقیت/24h, 0, 1))` در بازه‌ی 0..1. latency از runner GitHub (Azure، طبق لاگ «Cloud: Azure») تا `generate_204` است. **[تأییدشده]**

---

## ۲. Providerهای فعلی

| Provider | Endpoint / روش | سقف و rate limit | Cache | رفتار هنگام شکست | محل |
|---|---|---|---|---|---|
| Cloudflare trace (exit IP) | `GET https://www.cloudflare.com/cdn-cgi/trace` داخل تونل | ≤ `max_per_run=800` رزرو؛ عملاً فقط تونل‌های سالم (۹۱ تلاش در 52518808583) | `exit_at`، TTL 12h (۲× در rank) | URL بعدی؛ خطا دور ریخته می‌شود؛ `ExitIP` قبلی می‌ماند | `ExitDetector` |
| ipify (exit IP، fallback) | `GET https://api.ipify.org` داخل تونل | همان | همان | همان | همان |
| سیستم DNS runner | `net.DefaultResolver.LookupIPAddr` برای میزبان سرورها | ۳۲ همزمان، ۳s هرکدام، سقف کل 90s | `hosts` در `ipintel.json`، 6h | میزبان بدون IP ثبت می‌شود | `ResolveHosts`، `pickIP` (IPv4 ترجیح) |
| ip-api.com | `POST http://ip-api.com/batch?fields=status,message,countryCode,isp,org,as,proxy,hosting,mobile,query` | مستندات رسمی: ۱۵ درخواست/دقیقه برای batch، ۱۰۰ IP در هر درخواست، بدون HTTPS در نسخه‌ی رایگان، تجاری ممنوع، تخطی مداوم = ban یک‌ساعته ([ip-api docs](https://ip-api.com/docs/api:batch))؛ کد: ≤10 batch/اجرا، فاصله‌ی 4s، احترام به `X-Rl`/`X-Ttl`، سقف ۲ دقیقه | 168h + `geo_v` | 429 یا `X-Rl=0` با `X-Ttl>60` → `ErrRateLimited` و یادداشت «continue next run» | `GeoClient` |
| X4BNet lists_vpn | `raw.githubusercontent.com/X4BNet/lists_vpn/main/output/{datacenter,vpn}/ipv4.txt` | هر اجرا دانلود؛ timeout 20s؛ سقف 32 MB | ذخیره نمی‌شود | هر شکست → هر دو فهرست کنار، Strict خالی، یادداشت | `FetchRanges`، `IPLists` |
| DNSBL | `bl.spamcop.net`، `psbl.surriel.com`، `dnsbl.dronebl.org`، `b.barracudacentral.org` با resolver سیستم | ۱۶ همزمان، 1500ms، ≤500 IP/اجرا، سقف 2m؛ zone فقط اگر به `127.0.0.2` جواب دهد (`WorkingZones`) | 24h | پاسخ نامعلوم → `dnsbl_complete=false`؛ `127.255.255.x` = refusal | `DNSBLChecker` |
| proxycheck.io v2 | `POST https://proxycheck.io/v2/?vpn=3&asn=1&risk=2[&key]` با فرم `ips` | مستندات: ۱۰۰ query/روز برای کاربر ثبت‌نام‌نکرده، ۱٬۰۰۰ برای ثبت‌نام رایگان ([proxycheck docs](https://proxycheck.io/api/))؛ کد: ≤10/اجرا، 90/روز (900 با کلید)، شمارنده‌ی UTC در `risk_quota` | 72h (پذیرش تا 144h) | `denied`/`error` → خطا، Strict با verdict کش‌شده؛ کلید با `redactKey` حذف | `RiskClient` |
| AI probes | chatgpt/claude trace، OpenAI models، gemini | ≤100/اجرا، ۸ همزمان، 90s | 12h | `unknown`/`failed` | `aicheck.go` |

نکته‌ی proxycheck: راهنمای cache خود proxycheck برای «Clean IP Result» حداقل ۱۰ دقیقه و **حداکثر ۱ ساعت** است تا false positive ناشی از داده‌ی کهنه رخ ندهد ([Caching Guidance](https://proxycheck.io/api/))؛ کد فعلی تا ۱۴۴ ساعت به verdict اعتماد می‌کند. **[تأییدشده]**

---

## ۳. نگاشت الزامات brief به وضعیت فعلی

راهنما: **Exists** = به‌طور کامل و قابل‌اتکا موجود؛ **Partial** = بخشی یا با محدودیت مهم؛ **Missing** = وجود ندارد.

| # | الزام | وضعیت | شواهد (فایل / داده) |
|---|---|---|---|
| 1 | تشخیص exit IP واقعی از داخل تونل | Partial | `ExitDetector` (`exitip.go`) + `RunTestsWithExit` (`tester.go`)؛ پوشش فقط 1163/4045 working؛ ۹۱ تلاش در هر اجرا؛ خطای Detect ثبت نمی‌شود؛ IPv4/IPv6 جدا نمی‌شوند |
| 2 | شناسایی ISP و ASN | Partial | فقط ip-api (`isp`, `org`, `as` رشته‌ای)؛ provider مستقل دوم ندارد؛ IPهای بدون `geo_ok` بدون ASN |
| 3 | طبقه‌بندی Residential / Mobile / Datacenter | Partial | `Classify`؛ «mobile» کلاس جدا نیست (داخل residential)؛ residential پیش‌فرض است |
| 4 | تشخیص VPN و Proxy | Partial | ip-api `proxy`، X4BNet `vpn/ipv4.txt`؛ proxycheck فقط برای StrictBase (۷ verdict کل) |
| 5 | تشخیص Hosting provider | Partial | ip-api `hosting`، X4BNet datacenter (فقط IPv4)، `DefaultDatacenterKeywords` (۷۲ کلیدواژه روی نام) |
| 6 | ارزیابی fraud / reputation | Partial | `rk` proxycheck فقط برای StrictBase، ≤10/اجرا |
| 7 | بررسی پایگاه‌های abuse | Partial | ۴ DNSBL؛ `rk_attacks` proxycheck؛ پایگاهی مثل StopForumSpam/AbuseIPDB ندارد؛ DNSBL کامل فقط برای 4365/26120 IP |
| 8 | DNS leak detection | Missing | هیچ پروب DNS داخل تونل؛ Xray `udp:false`، بدون بخش `dns` |
| 9 | IPv6 leak detection | Missing | هیچ پروب IPv6؛ runner بدون IPv6؛ ۸۴ exit IPv6 بدون رسیدگی خاص |
| 10 | چند provider مستقل | Partial | طبقه‌بندی عملاً به ip-api وابسته است؛ X4BNet و DNSBL فقط سیگنال منفی‌اند |
| 11 | هرگز Residential فقط بر اساس کشور/ASN | Partial | کشور استفاده نمی‌شود؛ ولی residential = نبود flag ip-api (سیگنال positive مستقل لازم نیست) |
| 12 | پشتیبانی Unknown | Partial | `ClassUnknown` وجود دارد ولی خروجی/UI ندارد؛ کانفیگ بدون exit IP بی‌صدا از residential کنار می‌رود |
| 13 | پشتیبانی نتایج متعارض (Conflicting) | Missing | verdict proxycheck مخالف، residential را تغییر نمی‌دهد؛ هیچ وضعیت conflict ثبت نمی‌شود |
| 14 | Connection Quality Score | Partial | `Record.Score` (0..1) هست؛ jitter/confidence/Unknown ندارد |
| 15 | IP Reputation Score | Missing | فقط بولی `Clean` |
| 16 | Residential Confidence Score | Missing | فقط بولی `Residential` |
| 17 | جدا بودن پاسخ خام provider از امتیاز نرمال‌شده | Missing | پاسخ خام ذخیره نمی‌شود؛ فقط فیلدهای نرمال‌شده‌ی `IPInfo` |
| 18 | نام provider در هر نتیجه | Missing | فیلدها provider را ضمنی نشان می‌دهند (`geo_*`، `rk_*`)؛ ساختار نتیجه‌ی per-provider نیست |
| 19 | زمان بررسی در هر نتیجه | Partial | `geo_at`، `dnsbl_at`، `rk_at`، `exit_at`، `ai_at`؛ برای X4BNet و کلیدواژه‌ها نیست |
| 20 | سطح اطمینان (confidence) | Missing | — |
| 21 | شواهد (evidence) | Missing | فقط رشته‌ی ثابت `definition` در JSON خروجی |
| 22 | وضعیت خطا در هر نتیجه | Missing | خطاها فقط در `Summary.Notes` / لاگ؛ خطای exit Detect دور ریخته می‌شود |
| 23 | تازگی داده (freshness) | Partial | TTLها در کد بررسی می‌شوند؛ در خروجی/UI منتشر نمی‌شوند |
| 24 | ساختن نتیجه‌ی جعلی برای داده‌ی ناموجود ممنوع | Partial | مقدار ناموجود خالی می‌ماند؛ اما residential پیش‌فرض، نبودِ داده را مثبت تفسیر می‌کند؛ `ExitIP` کهنه پس از Detect ناموفق می‌ماند |
| 25 | Cache | Exists | `ipintel.json` (geo/DNSBL/risk/hosts)، `quality.json` (exit/AI) |
| 26 | Rate limit | Exists | `X-Rl`/`X-Ttl` در `GeoClient`؛ `risk_quota` و `riskBudget` |
| 27 | Retry | Partial | retry درون‌اجرایی برای ip-api/proxycheck/X4BNet نیست؛ «اجرای بعد ادامه می‌دهد» |
| 28 | Fallback بین providerها | Partial | فقط بین دو URL exit؛ برای geo/ASN/نوع IP fallback نیست |
| 29 | پرهیز از API گران در هر چرخه | Exists | proxycheck فقط StrictBase؛ cache 72h؛ سقف روزانه |
| 30 | تشخیص IP تکراری | Exists | `perIP` در `writeResidential`، `uniqueServers`، `IdentityKey`، `cleanTable` |
| 31 | بخش مستقل IP Intelligence در سایت | Missing | `builder.sections` چنین بخشی ندارد |
| 32 | نمایش IP type، ISP، ASN، Country، VPN، Proxy، Fraud score، Abuse history، Residential confidence، Last verification | Missing | `residential/ips.json` در سایت رندر نمی‌شود؛ فقط شمارش و لینک اشتراک |
| 33 | فیلترهای Verified Residential / Mobile / Datacenter / Suspicious / Unknown | Partial | فقط چیپ متنی «آی‌پی خانگی» (`data-query="residential"`) |
| 34 | حفظ فیلترهای کشور و پروتکل موجود | Exists | بخش‌های `countries` و `protocols` در `site.go` |
| 35 | برچسب clean/residential فقط با شواهد کافی | Missing | §۱.۳ و §۴.۱: ۷ از ۷ verdict proxycheck روی residentialهای منتشرشده مخالف است |
| 36 | تست IPv4 و IPv6 | Partial | تست‌های واحد فقط IPv4 (`ParseRanges` IPv6 را رد می‌کند)؛ exit IPv6 در داده دیده می‌شود |
| 37 | مدیریت نتایج کهنه (stale) | Partial | TTL برای exit/AI/geo/risk؛ ولی risk تا 144h در برابر توصیه‌ی ≤1h؛ کهنگی منتشر نمی‌شود |
| 38 | مدیریت شکست provider | Exists | هر مرحله نرم شکست می‌خورد و یادداشت می‌گذارد (`Run`: «Every network stage degrades gracefully») |
| 39 | تست طبقه‌بندی‌های متعارض providerها | Missing | تستی برای conflict در `internal/quality/*_test.go` نیست |

**جمع: Exists = 6، Partial = 19، Missing = 14 (از ۳۹ ردیف).**

---

## ۴. محدودیت‌ها و ریسک‌های false positive / false negative

### ۴.۱ False positive: «residential» به‌عنوان پیش‌فرض — **High**

- **مکانیزم:** `Classify` مرحله‌ی ۶ (§۱.۳). هر exit IP که ip-api آن را hosting/proxy نداند و در X4BNet datacenter نباشد و نامش کلیدواژه نداشته باشد residential است. **[تأییدشده]**
- **شاهد ۱ (قوی‌ترین):** در کل `ipintel.json` فقط ۷ IP verdict proxycheck دارند و **هر ۷ تا** امروز توسط `Classify` residential هستند و **هر ۷ تا در `output/residential/ips.json` عمومی منتشر شده‌اند**؛ proxycheck همه را `Business` (۴) یا `Hosting` (۳) تشخیص داده است. چون verdict فقط Strict را می‌بُرد (§۱.۵)، این IPها همچنان در خروجی residential و با 🏠 می‌مانند. نمونه کوچک است ولی نرخ مخالفت ۱۰۰٪ است. **[مشاهده‌شده]**
- **شاهد ۲:** ۱۶ IP residential منتشرشده: کشورها DE=4، VN=3، US=2، NL=2، LV=2، JP/PL/TW=1؛ `mobile=0`. پرتکرارترین ASNها (نام از Team Cymru DNS `asn.cymru.com`): AS215540 «GCS-AS - GLOBAL CONNECTIVITY SOLUTIONS LLP» (۳ IP)، AS219284 «payload-network» (ثبت ۲۰۲۶-۰۷-۰۳، ۲ IP)، AS38731 «VTDC-AS-VN» (۲ IP)، AS199058 «SERVA ONE LTD» (۲ IP). این نام‌ها شبیه شبکه‌ی خانگی نیستند و هیچ‌کدام در `DefaultDatacenterKeywords` نیستند. **[مشاهده‌شده؛ نوع شبکه: استنباط]**
- **شاهد ۳:** در کل کش، 2227 IP کلاس residential می‌گیرند (1914 پیش‌فرض + 313 موبایل) ولی فقط 138 تای آن‌ها `dnsbl_complete` دارند. **[مشاهده‌شده]**

### ۴.۲ False positive: اولویت «mobile» بر «hosting» — Medium

`Mobile` قبل از `Hosting` بررسی می‌شود؛ ۴۶ IP کش‌شده با `mobile=true && hosting=true` residential حساب می‌شوند. مستندات ip-api فقط می‌گوید `mobile` = «Mobile (cellular) connection» و درباره‌ی روش یا دقت آن چیزی نمی‌گوید ([ip-api docs](https://ip-api.com/docs/api:batch))؛ ترکیب هم‌زمان دو flag متضاد خودش نشانه‌ی عدم قطعیت است و باید Conflicting باشد، نه residential. **[تأییدشده + مشاهده‌شده]**

### ۴.۳ heuristic مبتنی بر نام ASN/ISP — Medium

`HostingName` با زیررشته‌هایی مثل `"cloud"`، `"server"`، `"host "`، `"cdn"`، `"colo "` روی `isp|org|as` کار می‌کند. (الف) false negative برای residential: ISP خانگی که نامش این زیررشته‌ها را دارد datacenter می‌شود؛ (ب) false positive برای residential: میزبان‌های تازه/کوچک (مثل نمونه‌های §۴.۱) در فهرست نیستند. هر دو جهت فقط بر اساس **نام ASN** است. **[تأییدشده؛ نرخ واقعی: نامشخص]**

### ۴.۴ Clean و کشور بر اساس IP سرور، نه exit — High

- برای ۵۷۹ از ۸۳۶ کانفیگ clean (۶۹٪) و برای کشور ~۲۸۸۲ از ۴۰۴۵ working، `reputationIP` همان IP سرور است (§۱.۲). **[مشاهده‌شده]**
- در کانفیگ‌هایی که exit با سرور فرق دارد (۴۷۹ از ۱۱۶۲ exit تازه = ۴۱٪؛ CDN-fronted، relay، NAT)، شهرت/کشور IP سرور چیزی درباره‌ی IPی که سایت مقصد می‌بیند نمی‌گوید. متن UI «کشور بر اساس آی‌پی خروجی» با این رفتار ناسازگار است. **[تأییدشده]**

### ۴.۵ پوشش پایین exit IP — Medium (false negative)

1163/4045 (۲۸.۸٪) working exit تازه دارند؛ در هر اجرا فقط ~۹۰ lookup واقعی انجام می‌شود چون `exitPriority` بودجه را روی کانفیگ‌های ناسالم رزرو می‌کند (§۴ در 01). نتیجه: residential (۱۸ کانفیگ / ۱۶ IP در 52518808583) و strict (۰) احتمالاً کم‌شماری‌اند. **[تأییدشده]**

### ۴.۶ نقاط کور IPv6 — Medium (false negative + عدم قطعیت)

- `ParseRanges` ردیف‌های IPv6 را رد می‌کند و فقط `ipv4.txt` دانلود می‌شود، در حالی که X4BNet فایل‌های `output/datacenter/ipv6.txt` و `output/vpn/ipv6.txt` را هم منتشر می‌کند (README مخزن X4BNet؛ فایل datacenter/ipv6 امروز HTTP 200، 154,285 بایت). **[تأییدشده]**
- `DNSBLChecker.Check` برای IPv6 همیشه `complete=false` برمی‌گرداند → با `require_dnsbl=true` هیچ exit IPv6 residential یا clean نمی‌شود. ۸۴ exit تازه IPv6 هستند؛ ۳۳ IPv6 کش‌شده کلاس residential دارند. **[مشاهده‌شده]**
- exit dual-stack: سایت مقصد بسته به پشتیبانی IPv6 خودش ممکن است IPv4 یا IPv6 سرور را ببیند؛ امروز فقط یکی (هر کدام که trace برگرداند) ثبت می‌شود. **[استنباط]**

### ۴.۷ کهنگی cache — Medium

- verdict proxycheck تا ۱۴۴ ساعت پذیرفته می‌شود؛ توصیه‌ی proxycheck برای نتیجه‌ی clean حداکثر ۱ ساعت است (§۲). **[تأییدشده]**
- GeoIP تا ۱۶۸ ساعت؛ سن داده‌ی geo برای exitهای تازه: میانه ≈۱۷ ساعت، بیشینه ≈۵۳ ساعت (محاسبه‌ی محلی). **[مشاهده‌شده]**
- exit IP تا ۲۴ ساعت معتبر است در حالی که در relay/CDN ممکن است IP خروجی بین اتصال‌ها عوض شود. **[استنباط]**
- `InDatacenterList/InVPNList` ذخیره نمی‌شوند؛ اگر دانلود فهرست‌ها شکست بخورد، همان اجرا بدون این دو سیگنال طبقه‌بندی می‌کند (فقط Strict خالی می‌شود، residential نه). **[تأییدشده]**

### ۴.۸ سهمیه‌ها و rate limit — Medium

- ip-api: ۱۵ درخواست/دقیقه برای batch؛ تخطی مداوم = ban یک‌ساعته برای IP (مستندات). runnerهای GitHub IP مشترک/چرخشی دارند؛ ممکن است سهمیه با کاربران دیگر همان IP شریک باشد. **[سقف: تأییدشده؛ اشتراک IP: استنباط]**
- proxycheck: ۱۰۰/روز برای کاربر ثبت‌نام‌نکرده؛ شمارش سمت proxycheck به‌ازای IP منبع است ولی شمارنده‌ی محلی `risk_quota` به‌ازای state است؛ با چرخش IP runner ممکن است سقف محلی محافظه‌کارانه‌تر یا خوش‌بینانه‌تر از واقعیت باشد. **[استنباط]**
- در عمل فقط ~۱ کاندید strict در هر اجرا به proxycheck می‌رسد (`candidates=1` در 52518808583)، پس proxycheck عملاً ابزار اعتبارسنجی residential نیست. **[مشاهده‌شده]**

### ۴.۹ دامنه‌ی AI و Strict — Low

`selectForAI` از `Probeable` استفاده می‌کند → hysteria2/tuic هرگز AIOK و در نتیجه هرگز Strict نمی‌شوند. **[تأییدشده]**

### ۴.۱۰ IP مشترک بین کانفیگ‌ها — Low

۱۳۹ exit IP بین ≥۲ کانفیگ مشترک‌اند (بیشینه ۹). خروجی‌ها per-IP گروه‌بندی می‌شوند (`perIP`)، پس شمارش IP درست است؛ ولی شهرت یک IP از رفتار همه‌ی کاربران آن متأثر است (سرور VPN عمومی). **[مشاهده‌شده]**

### ۴.۱۱ نقطه‌ی دید (vantage point) — Informational

همه‌ی تست‌ها از runnerهای Azure (لاگ: «Cloud: Azure») انجام می‌شوند؛ latency، exit IP کانفیگ‌های anycast/CDN و نتایج AI ممکن است برای کاربر داخل ایران فرق کند ([R-25](../project-discovery/07-risks-and-known-issues.md)). ip-api روی HTTP ساده است ([R-12](../project-discovery/07-risks-and-known-issues.md)). **[تأییدشده]**

### ۴.۱۲ خلاصه‌ی ریسک‌ها

| ID | ریسک | جهت | شدت |
|---|---|---|---|
| D-01 | residential پیش‌فرض (نبود flag = خانگی)؛ ۷/۷ verdict مخالف | FP | High |
| D-02 | clean/کشور بر اساس IP سرور برای ۶۹٪ clean و ~۷۱٪ working | FP | High |
| D-03 | پوشش exit IP ۲۸.۸٪؛ بودجه‌ی exit روی کانفیگ‌های ناسالم خرج می‌شود | FN | Medium |
| D-04 | IPv6: فهرست‌های v6 استفاده نمی‌شوند، DNSBL v6 ندارد | FN | Medium |
| D-05 | mobile بر hosting مقدم است (۴۶ IP متعارض) | FP | Medium |
| D-06 | heuristic نام ASN در هر دو جهت | FP/FN | Medium |
| D-07 | cache proxycheck ۱۴۴h در برابر توصیه‌ی ≤۱h | FP | Medium |
| D-08 | proxycheck فقط برای strict؛ residential را اصلاح نمی‌کند | FP | High (جزء D-01) |
| D-09 | سهمیه‌ی ip-api/proxycheck و IP مشترک runner | عدم قطعیت | Medium |
| D-10 | خطاهای exit Detect و providerها per-result ثبت نمی‌شوند | قابلیت ممیزی | Medium |
