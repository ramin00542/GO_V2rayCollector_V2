# ۰۰ — برنامه‌ی پیاده‌سازی فازهای ۲ تا ۶ (Implementation Plan)

> وضعیت: **فقط برنامه**. هیچ کدی نوشته یا workflowی تغییر داده نشده است.
> مبنا: یافته‌های [01-architecture-audit](01-architecture-audit.md) و [02-current-detection-analysis](02-current-detection-analysis.md) روی `origin/main` @ `d4cf95c`.
> اصل راهنما: **چیزی را که امروز کار می‌کند نشکنیم**. همه‌ی قابلیت‌های جدید در پکیج و فایل‌های state/خروجی جدا، پشت flag پیکربندی، ابتدا در حالت shadow (فقط ثبت، بدون اثر روی tierهای فعلی).
> محدودیت‌های provider که در این سند آمده‌اند در تاریخ ۲۹ دسامبر ۲۰۲۶ از صفحه‌ی مستندات خود provider خوانده شده‌اند (لینک کنار هر مورد). فقط استفاده‌ی ناشناس/بدون حساب؛ تنها secret اختیاری موجود `PROXYCHECK_API_KEY` است که از قبل در `collect.yml` تعریف شده. هیچ مرحله‌ای ساخت حساب جدید را لازم نمی‌کند.

---

## ۱. اهداف و غیرهدف‌ها

**اهداف**
1. موتور IP Intelligence مستقل با چند provider، نتیجه‌ی per-provider شامل `Provider`، `CheckedAt`، `Confidence`، `Evidence`، `Err`، `Freshness`.
2. سه امتیاز مستقل: Connection Quality، IP Reputation، Residential Confidence؛ با Unknown و Conflicting صریح.
3. برچسب‌های Verified Residential / Mobile / Datacenter / Suspicious / Unknown (و Conflicting زیر Unknown) فقط با شواهد کافی.
4. خروجی و بخش سایت جدید و مستقل؛ هیچ مسیر، نام فایل یا URL اشتراک موجود تغییر نکند.
5. ماندن در بودجه‌ی فعلی اجرا (`V2C_RUN_BUDGET_SECONDS=1080`، گام ۲۴ دقیقه‌ای).

**غیرهدف‌ها (در این مرحله)**
- تغییر عضویت tierهای فعلی (`residential`، `strict`، `clean_ip`). این کار یک PR اختیاری جدا با تأیید مالک است (§۱۰، PR-9)، چون خروجی موجود را تغییر می‌دهد.
- تست از داخل ایران، تست DNS leak سمت کاربر، تست IPv6 leak سمت کلاینت (غیرممکن؛ §۵).

---

## ۲. چیدمان پکیج‌ها (Package Layout)

```
internal/ipintel/                 # جدید؛ به internal/quality وابسته نیست (برعکسش در PR-6)
  result.go        Result, Signal, Status, Freshness, Confidence
  provider.go      Provider interface, Capability, Registry
  budget.go        per-provider limiter، سهمیه‌ی روزانه، cooldown، circuit breaker
  store.go         EvidenceStore → data/state/ip-evidence.json (نرمال‌شده)
  rawstore.go      پاسخ خام بریده‌شده (جدا از نرمال‌شده؛ §۳.۴)
  engine.go        Plan → Run(ctx, ips, deadline) → map[ip]Evidence
  classify.go      Label: verified_residential | mobile | datacenter | suspicious | conflicting | unknown
  score/
    connection.go  Connection Quality Score
    reputation.go  IP Reputation Score
    residential.go Residential Confidence Score
  providers/
    ipapi/         adapter روی داده‌ی موجود ipintel.json (بدون درخواست اضافه)
    cymru/         Team Cymru IP→ASN از طریق DNS (origin / origin6 / asn)
    x4bnet/        فهرست‌های datacenter/vpn برای IPv4 و IPv6
    torexit/       فهرست exit nodeهای Tor
    ipwhois/       ipwho.is (نوع AS: isp/hosting/business/…)
    sfs/           StopForumSpam (abuse/spam، IPv4+IPv6)
    proxycheck/    adapter روی RiskClient فعلی + parser اختیاری v3
    dnsbl/         adapter روی نتایج DNSBL موجود
  tunnel/
    dualstack.go   exit IPv4 و IPv6 جدا داخل تونل
    resolver.go    شناسایی resolver DNS سمت exit (edns.ip-api.com → fallback bash.ws)
```

### ۲.۱ Interface و نوع نتیجه (پیش‌نویس)

```go
type Capability string // "asn", "conn_type", "vpn_proxy", "hosting", "reputation", "abuse", "tor"

type Provider interface {
    Name() string
    Capabilities() []Capability
    TTL(status Status) time.Duration               // TTL جدا برای ok / no_data / error
    Lookup(ctx context.Context, ips []string) ([]Result, error) // batch-aware
}

type Status string // ok | no_data | error | rate_limited | skipped | not_applicable

type Result struct {
    Provider   string            `json:"p"`
    Check      Capability        `json:"c"`
    IP         string            `json:"ip"`
    CheckedAt  time.Time         `json:"at"`
    TTL        time.Duration     `json:"ttl"`
    Status     Status            `json:"st"`
    Err        string            `json:"err,omitempty"`   // redact‌شده (redactKey)
    Confidence float64           `json:"conf"`            // 0..1، از سند provider یا ثابت محافظه‌کارانه
    Evidence   []string          `json:"ev,omitempty"`    // "ipwhois connection.type=isp"
    Signals    Signals           `json:"sig"`             // فقط مقدار نرمال‌شده؛ فیلد ناموجود = nil
    RawRef     string            `json:"raw,omitempty"`   // کلید در rawstore؛ خام اینجا نیست
}

type Signals struct {
    ASN *int; ASName *string; Country *string
    IsHosting, IsVPN, IsProxy, IsTor, IsMobile, IsResidentialType *bool
    Risk *int; Attacks *int; DNSBLListed []string; AbuseConfidence *float64
    ConnType *string // isp | hosting | business | education | government | inactive
    Level    string  // "ip" یا "asn" یا "prefix": سطح شواهد (برای قانون «نه فقط ASN»)
}

func (r Result) Freshness(now time.Time) string // fresh | stale | expired (بر اساس TTL و راهنمای provider)
```

قواعد:
- هر فیلد بولی/عددی **pointer** است؛ `nil` یعنی «نمی‌دانیم» و هرگز معادل false یا صفر تلقی نمی‌شود («Never fabricate»).
- `Signals.Level` اجباری است تا امتیاز residential بتواند شواهد سطح ASN را از شواهد سطح IP جدا کند.
- خطای هر provider در `Result.Err` ثبت می‌شود (نه فقط در لاگ) و بعد از `redactKey` ذخیره می‌شود.

---

## ۳. Providerهای پیشنهادی (فقط ناشناس، با محدودیت‌های مستند)

### ۳.۱ جدول

| Provider | Capability | Endpoint | محدودیت مستند | Cache پیشنهادی | نقش |
|---|---|---|---|---|---|
| ip-api.com (موجود) | asn (رشته)، hosting، proxy، mobile، country | `POST http://ip-api.com/batch` | ۱۵ درخواست/دقیقه، ۱۰۰ IP/درخواست، بدون HTTPS، غیرتجاری، تخطی مداوم = ban یک‌ساعته ([docs](https://ip-api.com/docs/api:batch)) | همان cache فعلی (168h)؛ **درخواست اضافه نمی‌دهد** | سیگنال ضعیف (Level=ip، confidence پایین) |
| Team Cymru IP→ASN | asn، prefix، ASName | DNS TXT: `<rev>.origin.asn.cymru.com`، `<nibbles>.origin6.asn.cymru.com`، `AS<n>.asn.cymru.com` | رایگان؛ داده هر ۴ ساعت از ۵۰+ peer؛ DNS برای حجم بالا توصیه شده؛ whois پرتکرار null-route می‌شود؛ «This Is Not a GeoIP Service» ([docs](https://www.team-cymru.com/ip-asn-mapping)) | 7 روز | منبع مستقل ASN (Level=asn)؛ fallback ASN برای ip-api |
| X4BNet lists_vpn | hosting (datacenter)، vpn | `.../output/{datacenter,vpn}/ipv4.txt` **و** `ipv6.txt` | فایل استاتیک GitHub؛ بر پایه‌ی ASN (README: «primarily ASNs»؛ IPLocate ASN DB) | هر اجرا (مثل امروز) + کپی آخرین نسخه‌ی موفق در state برای وقتی دانلود شکست بخورد | سیگنال منفی Level=asn؛ **پوشش IPv6 جدید** |
| Tor bulk exit list | tor | `https://check.torproject.org/torbulkexitlist` | فایل متنی (~۱۹ KB امروز)؛ محدودیت عددی منتشرنشده | 6h | سیگنال Suspicious قطعی (Level=ip) |
| ipwho.is (free) | conn_type (نوع AS)، asn، country | `GET https://ipwho.is/{ip}?fields=...` | **۱٬۰۰۰ درخواست/روز به‌ازای IP کلاینت**، بدون کلید؛ 429 + `Retry-After`؛ شیء `security` فقط در پلن پولی؛ بدون bulk در free ([docs](https://ipwhois.io/documentation)) | 7 روز | `connection.type` (isp/hosting/business/…) = Level=asn؛ نظر مستقل دوم درباره‌ی hosting |
| StopForumSpam | abuse (spam)، tor | `GET http://api.stopforumspam.org/api?ip[]=…&json&confidence` (HTTPS هم پشتیبانی می‌شود) | ۱۰۰٬۰۰۰ query/روز؛ bulk تا ۱۵ مقدار در هر درخواست؛ IPv4+IPv6؛ غیرتجاری؛ «NOT to be used as a general software firewall» ([docs](https://www.stopforumspam.com/usage)) | 24h | abuse history با `confidence` و `lastseen` (Level=ip) |
| proxycheck.io (موجود) | vpn_proxy، conn type سطح IP، risk، attack history | v2 فعلی؛ v3 پایدار از ۲۴ ژوئن ۲۰۲۶ (v2 تا ۲۰۳۵ پشتیبانی می‌شود) | **۱۰۰ query/روز ثبت‌نام‌نکرده**، ۱۰۰ IP/درخواست؛ ۱٬۰۰۰ با کلید رایگان؛ راهنمای cache: نتیجه‌ی clean حداکثر ۱h، anonymous حداکثر ۱۵ دقیقه ([docs](https://proxycheck.io/api/)) | 24h با برچسب `stale` بعد از ۱h (کاهش confidence)؛ سقف روزانه‌ی فعلی ۹۰ حفظ شود | **تنها سیگنال مثبت سطح IP** برای Residential/Wireless؛ کمیاب، پس فقط برای کاندیدهای Likely Residential |
| DNSBL (موجود) | abuse | همان ۴ zone | همان | 24h | adapter روی `IPInfo.Listed` |
| ipify (داخل تونل) | exit v4 / v6 | `https://api.ipify.org` (فقط IPv4)، `https://api6.ipify.org` (فقط IPv6؛ «If you don't have an IPv6 address, the request will fail») | سایت: «without limit» ([ipify](https://www.ipify.org/)) | همراه exit (12h) | exit dual-stack |
| ip-api EDNS (داخل تونل) | exit-side resolver | `http://<32 حرف تصادفی>.edns.ip-api.com/json` | نتیجه ۶۰ ثانیه cache؛ غیرتجاری؛ پاسخ `dns.ip/geo` و در صورت ECS `edns.ip/geo` ([docs](https://ip-api.com/docs/dns)) | 7 روز | resolver سمت سرور خروجی |
| bash.ws (fallback) | exit-side resolver | `GET https://bash.ws/id` → درخواست به `<n>.<id>.bash.ws` → `GET https://bash.ws/dnsleak/test/<id>?json` | محدودیت عددی منتشرشده‌ای پیدا نشد → فقط fallback کم‌حجم (≤۱۰/اجرا) | 7 روز | fallback EDNS |

### ۳.۲ بررسی‌شده و کنار گذاشته‌شده

| Provider | دلیل |
|---|---|
| ipapi.is بدون کلید | ۳۰ lookup/روز به‌ازای IP و **بدون detection flags**؛ bulk بدون کلید رد می‌شود ([docs](https://ipapi.is/developers.html)) → ارزش ناشناس ندارد |
| iptoasn.com | API عمومی از ۳۱ دسامبر ۲۰۲۰ متوقف؛ فقط دیتابیس TSV ساعتی ([iptoasn](https://iptoasn.com/)) — جایگزین آفلاین قابل‌قبول برای Cymru اگر DNS از runner محدود شد؛ در اولویت دوم |
| RIPEstat Data API | بدون سقف عددی ولی ثبت برای >۱۰۰۰ درخواست/روز توصیه شده و ۸ درخواست همزمان به‌ازای IP ([docs](https://stat.ripe.net/docs/02.data-api/))؛ همپوشان با Cymru؛ فقط اگر prefix/abuse-contact لازم شد |
| AbuseIPDB، ipinfo، IPQS و مشابه | کلید/حساب لازم دارند؛ در این برنامه الزامی نمی‌شوند. اگر مالک بعداً secret اختیاری اضافه کند، provider اختیاری با همان interface قابل افزودن است (محدودیت‌هایشان در این ممیزی بررسی نشد) |

### ۳.۳ زنجیره‌ی fallback به‌ازای capability

| Capability | ترتیب |
|---|---|
| ASN | Cymru DNS → ip-api `as` (موجود) → ipwho.is `connection.asn` → Unknown |
| hosting | X4BNet datacenter (v4/v6) + ipwho.is `type=hosting` + ip-api `hosting` → همه جمع می‌شوند (رأی، نه جایگزینی) |
| vpn/proxy | proxycheck (کاندیدها) + X4BNet vpn + ip-api `proxy` + Tor list |
| نوع سطح IP (residential/wireless) | فقط proxycheck؛ در غیابش **Unknown** (هیچ fallback سطح ASN جای آن را نمی‌گیرد) |
| abuse | DNSBL + StopForumSpam + proxycheck attack history |
| exit-side resolver | edns.ip-api.com → bash.ws → Unknown |

### ۳.۴ خام در برابر نرمال‌شده

- `data/state/ip-evidence.json`: فقط `Result`های نرمال‌شده + `provider_state` (سهمیه، cooldown). فشرده (مثل بقیه‌ی state).
- پاسخ خام: بریده‌شده به ≤۱ KB، فقط برای exit IPهای کانفیگ‌های working، آخرین پاسخ هر provider؛ prune سه‌روزه. دو گزینه برای PR-6 (تصمیم مالک):
  - (الف) `data/state/ip-evidence-raw.json` در مخزن خصوصی (ساده، ولی به رشد مخزن — R-09 — اضافه می‌کند؛ برآورد: ~۱۰۰۰ IP × ۸ provider × ≤۱ KB ≈ ≤۸ MB بدون فشرده‌سازی).
  - (ب) آپلود به‌عنوان Actions artifact با retention کوتاه (به state مخزن اضافه نمی‌کند؛ نیاز به یک گام جدید در workflow).
- خام **هرگز** در `output/` عمومی منتشر نمی‌شود (هم به‌خاطر شرایط استفاده‌ی providerها، هم حجم).

---

## ۴. Cache، rate limit، retry و fallback در بودجه‌ی فعلی

### ۴.۱ بودجه‌ی زمانی واقعی

از اجرای 52518808583: fetch 7m0s؛ `network budget cut to 8m32s`؛ تست‌ها 5m42s؛ AI حدود ۲ دقیقه؛ کل job ~۱۸ دقیقه از سقف ۲۴ دقیقه‌ی گام و ۱۸ دقیقه‌ی `V2C_RUN_BUDGET_SECONDS`. یعنی حاشیه‌ی آزاد کم و متغیر است (fetch بودجه ندارد — R-05).

طراحی:
1. **مرحله‌ی out-of-tunnel** (`ipintel.Engine.Run`) بعد از `WriteOutputs` و `RunCDNClean` اجرا می‌شود (پس هیچ مرحله‌ی فعلی را گرسنه نمی‌کند) با context مستقل از `ctx` والد (الگوی `riskCtx` فعلی) و سقف `ip_intelligence.budget_seconds=60`؛ فقط اگر `time.Until(deadline) > writeMargin + budget` باشد، وگرنه کل مرحله `skipped` ثبت و از cache استفاده می‌شود.
2. **پروب‌های داخل تونل** (dual-stack، resolver) فقط داخل همان `TunnelFunc` فعلی و فقط برای exitهای رزروشده اجرا می‌شوند؛ timeout هر پروب ۴s، مجموع ≤۸s؛ با flag جدا (`ip_intelligence.tunnel_probes`)، چون از بودجه‌ی ۴۸۰ ثانیه‌ای تست برمی‌دارند.
3. ورودی موتور فقط **exit IPهای تازه‌ی کانفیگ‌های working** است (امروز ۹۴۹ IP متمایز، ~۹۰ جدید در هر اجرا)؛ IP سرور هرگز جای exit را در امتیاز residential نمی‌گیرد.

### ۴.۲ سقف‌ها به‌ازای provider (پیشنهاد اولیه، قابل تنظیم در config)

| Provider | سقف در هر اجرا | سقف روزانه‌ی محلی | دلیل |
|---|---|---|---|
| Cymru DNS | ۳۰۰ IP، ۱۶ همزمان | — | DNS، کم‌هزینه |
| ipwho.is | ۶۰ | ۶۰۰ (زیر ۱٬۰۰۰ مستند) | با ~۳۶ اجرا/روز و cache ۷ روزه |
| StopForumSpam | ۱۰ درخواست × ۱۵ IP | ۵٬۰۰۰ | بسیار زیر ۱۰۰٬۰۰۰ |
| proxycheck | ۲۵ IP در یک درخواست (فقط Likely Residential/Conflicting) | ۹۰ (همان `daily_limit` فعلی؛ ۹۰۰ با کلید) | ۱۰۰/روز ثبت‌نام‌نکرده |
| Tor list، X4BNet | یک دانلود | — | فایل استاتیک |
| edns.ip-api / bash.ws | ۹۰ / ۱۰ | — | فقط داخل تونل |

### ۴.۳ قواعد retry، rate limit و circuit breaker

- **retry:** فقط برای timeout شبکه و 5xx، حداکثر ۱ بار با backoff ۵۰۰ms–۱s + jitter؛ هرگز برای 4xx.
- **429 / سهمیه:** هرگز retry نکن؛ `cooldown_until` را از `Retry-After` یا `X-Ttl` (ip-api) یا «نیمه‌شب UTC» در `provider_state` ذخیره کن تا اجراهای بعدی هم احترام بگذارند. برای ip-api رفتار فعلی `X-Rl` حفظ می‌شود.
- **circuit breaker:** ۳ شکست پیاپی یک provider در یک اجرا → بقیه‌ی اجرا `skipped`.
- **یک شمارنده‌ی مشترک** برای proxycheck بین `RiskClient` فعلی و adapter جدید (همان `risk_quota` در `ipintel.json`) تا سهمیه دوبار خرج نشود.
- **cache منفی:** `no_data` و `error` هم TTL کوتاه (۱–۶ ساعت) می‌گیرند تا هر اجرا همان IP خراب دوباره پرسیده نشود.
- **freshness:** `fresh` تا TTL راهنمای provider (proxycheck: ۱h)، `stale` تا TTL cache ما (proxycheck: ۲۴h) با کاهش confidence، بعد `expired` = عدم استفاده.

### ۴.۴ اصلاح پوشش exit IP (پیش‌نیاز کیفیت)

`exitPriority` امروز بودجه را روی کانفیگ‌های بدون exit (اغلب خراب) رزرو می‌کند (۹۱ تلاش از ۸۰۰). پیشنهاد (PR-4، پشت flag `exit_ip.prefer_working`، پیش‌فرض خاموش تا اندازه‌گیری): اولویت به رکوردهایی که آخرین نتیجه‌شان موفق بوده و exit ندارند/کهنه‌اند. اثر روی زمان تست باید در اجرای shadow اندازه‌گیری شود قبل از روشن‌کردن.

---

## ۵. DNS leak و IPv6 leak: چه چیزی از GitHub Actions واقعاً قابل تست است

### ۵.۱ آنچه **غیرممکن** است (صادقانه)

| تست | چرا غیرممکن |
|---|---|
| DNS leak سمت کاربر (دستگاه کاربر DNS را خارج از تونل resolve کند) | به تنظیمات کلاینت کاربر (v2rayNG، Hiddify، …) و سیستم‌عامل او بستگی دارد، نه به کانفیگ سرور؛ runner نماینده‌ی دستگاه کاربر نیست |
| IPv6 leak سمت کلاینت | runnerهای GitHub اتصال IPv6 ندارند ([runner-images#668](https://github.com/actions/runner-images/issues/668))؛ تست‌ها از پروکسی SOCKS سطح برنامه عبور می‌کنند و مسیر سیستم‌عاملی برای «نشت» وجود ندارد |
| DNS-over-UDP داخل تونل | inbound ‏Xray `udp:false` است و `net/http` کلاینت UDP-associate ندارد؛ افزودنش خارج از دامنه و پرریسک است |
| هر چیزی «از دید کاربر ایرانی» | vantage point ‏Azure است (R-25) |

### ۵.۲ آنچه **قابل اجرا** است (با نام درست)

1. **Exit-side DNS resolver (به‌جای «DNS leak»):** داخل تونل یک GET به `http://<random32>.edns.ip-api.com/json`. چون DNS مقصد در سرور خروجی resolve می‌شود (01 §۳)، پاسخ نشان می‌دهد resolver سرور خروجی چیست (`dns.ip`، `dns.geo`) و آیا ECS زیرشبکه‌ی exit را لو می‌دهد (`edns`). سیگنال خروجی: `resolver_country == exit_country` و `resolver_asn == exit_asn` (ASN از Cymru). ناسازگاری → Evidence «resolver در کشور/شبکه‌ی دیگر» (برای سایت‌هایی که geo را از DNS می‌گیرند مهم است) — **نه برچسب leak**. fallback: bash.ws.
2. **Exit dual-stack (به‌جای «IPv6 leak»):** داخل تونل `https://api.ipify.org` (IPv4) و `https://api6.ipify.org` (IPv6). نتایج: `exit_v4`، `exit_v6` یا `no_ipv6` (شکست اتصال v6 = وضعیت، نه خطا). هر دو IP جداگانه امتیاز می‌گیرند؛ اگر ASN/کشور v4 و v6 فرق کند → **Conflicting** با Evidence «سایت‌های IPv6-دار IP دیگری می‌بینند». داده نشان می‌دهد این مهم است: ۸۴ exit تازه امروز IPv6 هستند (01 §۴).
3. هر دو پروب فقط روی تونل‌های سالم و فقط برای exitهای رزروشده؛ پشت flag؛ پیش‌فرض خاموش تا اندازه‌گیری هزینه‌ی زمانی.

---

## ۶. فرمول امتیازها (با پشتیبانی Unknown)

اصل مشترک: سیگنال `nil` یا `expired` **حذف** می‌شود و وزن‌ها روی سیگنال‌های موجود نرمال می‌شوند؛ اگر «پوشش» (مجموع وزن سیگنال‌های موجود ÷ مجموع کل) از آستانه کمتر باشد، خروجی `Unknown` است، نه عدد. هر امتیاز با `coverage`، `confidence` (low/medium/high) و فهرست `evidence` منتشر می‌شود.

### ۶.۱ Connection Quality Score (CQ، ۰..۱۰۰) — از `quality.json`، بدون درخواست جدید

```
n  = len(history)                        // ≤ 10
if n == 0 → Unknown
SR = WilsonLowerBound(successes, n, z=1.28)              // جریمه‌ی نمونه‌ی کم
L  = median(ms of successes); Ls = 1 − clamp((L − 150) / 2850, 0, 1)
J  = (n_success ≥ 3) ? 1 − clamp(IQR(ms)/median(ms), 0, 1) : nil   // jitter
F  = 1 − clamp(hours_since_last_success / 6, 0, 1)
CQ = 100 × weighted_mean({SR:0.50, Ls:0.25, J:0.10, F:0.15}, skipping nil)
confidence = high if n ≥ 6, medium if 3..5, low if 1..2
evidence: "n=…, success=…/…, median=…ms, vantage=GitHub Actions (Azure)"
```

`Record.Score` فعلی دست نمی‌خورد (برای `best`/`fast` استفاده می‌شود).

### ۶.۲ IP Reputation Score (IR، ۰..۱۰۰، بالاتر = تمیزتر)

| سیگنال | وزن پوشش | جریمه |
|---|---|---|
| DNSBL (zoneهای کارکننده) | 0.25 | هر zone listed: ۲۵ (سقف ۵۰) |
| proxycheck | 0.30 | `0.5 × risk`؛ vpn/proxy: ۳۰؛ attacks>0: ۲۰ |
| StopForumSpam | 0.15 | `0.4 × confidence` اگر appears |
| Tor exit list | 0.10 | ۶۰ |
| X4BNet vpn | 0.10 | ۳۰ |
| ip-api proxy | 0.10 | ۲۰ |

```
IR       = clamp(100 − Σ penalties(available signals), 0, 100)
coverage = Σ weight(available & not expired) / Σ weight(all)
if coverage < 0.40 → IR = Unknown (عدد جزئی فقط با برچسب "partial" در JSON)
```

### ۶.۳ Residential Confidence Score (RC، ۰..۱۰۰)

جمع امتیاز شواهد، شروع از **صفر** (هیچ پیش‌فرض residential):

| شاهد | سطح | امتیاز |
|---|---|---|
| proxycheck `type ∈ {Residential, Wireless}` و بدون vpn/proxy | ip | +45 |
| ipwho.is `connection.type = isp` | asn | +15 |
| ip-api `!hosting && !proxy` | ip (اعتماد پایین) | +10 |
| ip-api `mobile` | ip (اعتماد پایین) | +10 |
| X4BNet datacenter (v4/v6) | asn | −60 |
| ipwho.is `type = hosting` | asn | −40 |
| ip-api `hosting` | ip | −30 |
| proxycheck `type ∈ {Hosting, Business}` | ip | −50 / −30 |
| کلیدواژه‌ی hosting در نام | asn | −20 |
| proxycheck vpn/proxy، X4BNet vpn، Tor | ip/asn | −40 / −40 / −100 |

```
RC = clamp(Σ, 0, 100)
قانون سخت ۱: کشور هیچ امتیازی ندارد.
قانون سخت ۲: اگر همه‌ی شواهد مثبت Level=asn باشند → RC ≤ 40 (هرگز Verified).
قانون سخت ۳: سیگنال کهنه (stale) نصف امتیاز؛ expired صفر.
```

### ۶.۴ برچسب‌ها (فیلترهای UI)

| برچسب | شرط |
|---|---|
| **Verified Residential** | RC ≥ 70 **و** حداقل یک شاهد مثبت سطح IP از provider غیر از ip-api (عملاً proxycheck Residential/Wireless تازه) **و** حداقل دو provider مستقل غیرمنفی **و** هیچ شاهد منفی **و** IR ≠ Unknown و ≥ 60 |
| **Mobile** | proxycheck `Wireless` **و** ip-api `mobile`، بدون شاهد datacenter (ip-api mobile به‌تنهایی کافی نیست) |
| **Datacenter** | حداقل دو شاهد منفی hosting از providerهای متفاوت، یا X4BNet datacenter + یکی دیگر؛ و هیچ شاهد مثبت سطح IP |
| **Suspicious** | Tor، یا vpn/proxy از proxycheck، یا DNSBL listed، یا SFS confidence ≥ 50، یا proxycheck risk ≥ 66 (مستقل از سایر برچسب‌ها؛ می‌تواند هم‌زمان با Datacenter باشد) |
| **Conflicting** (زیر فیلتر Unknown نمایش داده می‌شود) | هم شاهد مثبت قوی (≥ +45) و هم منفی قوی (≤ −40)؛ یا v4/v6 با ASN/کشور متفاوت؛ یا `mobile && hosting` در ip-api |
| **Unknown** | هیچ‌کدام از بالا، یا exit IP نامعلوم/کهنه، یا پوشش ناکافی |

انتظار صادقانه: چون proxycheck ناشناس ~۹۰ verdict/روز می‌دهد، تعداد Verified Residential کم خواهد بود (ده‌ها، نه صدها). این عمدی است.

---

## ۷. تغییرات خروجی و سایت (بدون تغییر مسیرهای موجود)

### ۷.۱ خروجی جدید `output/ipintel/`

| فایل | محتوا |
|---|---|
| `ips.json` | `{generated_at, definitions, providers:[{name, status, checked, errors}], ips:[{exit_ip, family, label, labels[], rc, ir, cq_best, country, asn, as_name, conn_type, vpn, proxy, tor, hosting, abuse:{dnsbl[], sfs_confidence, attacks}, fraud_risk, resolver:{ip, country, asn}, dual_stack:{v4, v6}, configs, protocols, last_verified, freshness, coverage, confidence, evidence[]}]}` — بدون پاسخ خام |
| `summary.json` | شمارش هر برچسب، پوشش هر provider، زمان‌ها |
| `verified_residential/configs{,_base64}.txt`، `mobile/…`، `datacenter/…`، `suspicious/…`، `unknown/…` | اشتراک به تفکیک برچسب (`linkinfo.UniqueLinks`) |

- `"ipintel"` به `app.OutputDirs` افزوده می‌شود (وگرنه `PruneStale` حذفش می‌کند). کلید جدید `ip_intelligence` در `output/index.json` فقط **اضافه** می‌شود.
- remark کانفیگ‌ها در خروجی‌های موجود تغییر نمی‌کند (🏠/💎 دست‌نخورده).
- خروجی باید از `deploy/check-subscription-tokens.sh` و safety-netهای `publish-public.sh` عبور کند (بدون `/sub/<token>`).

### ۷.۲ سایت (`internal/site`)

- `Section{ID: "ip-intelligence"}` جدید بعد از `#residential` (بخش residential فعلی دست نمی‌خورد). عنوان پیشنهادی: «هوش آی‌پی (آزمایشی)».
- جدول استاتیک (build-time) از `output/ipintel/ips.json`، حداکثر ۱۵۰ ردیف مرتب بر اساس برچسب و CQ، ستون‌ها: نوع IP، ISP/ASN، کشور، VPN، Proxy، Fraud score، سابقه‌ی abuse، Residential confidence، آخرین تأیید (به وقت نسبی). مقدار ناموجود «—» نمایش داده می‌شود، نه صفر.
- چیپ‌های جدید با همان مکانیزم `data-query`: `ipi-verified-residential`، `ipi-mobile`، `ipi-datacenter`، `ipi-suspicious`، `ipi-unknown`؛ هر ردیف `data-search` با توکن برچسب.
- کارت‌های اشتراک per-label از طریق `builder.add` معمولی (سه آینه + QR مثل بقیه).
- متن توضیح صریح: منبع داده، نقطه‌ی دید خارج از ایران، معنای Unknown/Conflicting، و اینکه «خانگی تأییدشده» یعنی تأیید یک provider سطح IP + نبود شواهد خلاف، نه تضمین.

---

## ۸. پیکربندی پیشنهادی (`config/collector.json` → `quality.ip_intelligence`)

```json
"ip_intelligence": {
  "enabled": false,
  "mode": "shadow",
  "budget_seconds": 60,
  "tunnel_probes": false,
  "providers": {
    "cymru":      {"enabled": true,  "max_per_run": 300, "cache_ttl_hours": 168},
    "x4bnet_v6":  {"enabled": true},
    "torexit":    {"enabled": true,  "cache_ttl_hours": 6},
    "ipwhois":    {"enabled": true,  "max_per_run": 60, "daily_limit": 600, "cache_ttl_hours": 168},
    "sfs":        {"enabled": true,  "max_requests_per_run": 10, "cache_ttl_hours": 24},
    "proxycheck": {"enabled": true,  "max_per_run": 25, "fresh_minutes": 60, "cache_ttl_hours": 24},
    "edns":       {"enabled": true,  "max_per_run": 90},
    "bashws":     {"enabled": true,  "max_per_run": 10}
  },
  "site": {"enabled": false, "max_rows": 150}
}
```

`mode`: `off` | `shadow` (state + `reports/` فقط) | `publish` (به‌علاوه‌ی `output/ipintel` و سایت). `WithDefaults` و `repository.ValidateSettings` باید گسترش یابند؛ تنظیم ناموجود = خاموش.

---

## ۹. برنامه‌ی تست (فاز ۶)

| حوزه | روش | مکان |
|---|---|---|
| providerها | `httptest.Server` با fixtureهای واقعی پاک‌سازی‌شده (بدون IP واقعی کاربر): پاسخ موفق، `no_data`، JSON خراب، 429 + `Retry-After`، `X-Rl=0`، proxycheck `denied`، timeout، پاسخ ناقص batch | `internal/ipintel/providers/*/…_test.go` |
| Cymru DNS | `LookupTXT` تزریقی (مثل `LookupHostFunc` فعلی)؛ IPv4 reverse و IPv6 nibble | همان |
| IPv4/IPv6 | `RangeSet` v6، parse ‏`origin6`، dual-stack با v6 ناموجود → `no_ipv6` | `x4bnet`، `tunnel` |
| freshness / stale | ساعت تزریقی؛ fresh→stale→expired؛ کاهش confidence | `result_test.go` |
| conflict | fixtureهای متعارض (proxycheck Residential + X4BNet datacenter؛ v4/v6 ASN متفاوت؛ mobile+hosting) → `conflicting` | `classify_test.go` |
| Unknown | نبود exit، پوشش ناکافی، همه‌ی providerها خطا → `unknown` و هیچ عدد جعلی | همان |
| duplicate | یک exit برای چند کانفیگ؛ یک کانفیگ با v4 و v6 | `engine_test.go` |
| budget/quota | سقف روزانه، cooldown پایدار بین اجراها، circuit breaker، اشتراک شمارنده با `RiskClient` | `budget_test.go` |
| امتیازها | golden tests برای CQ/IR/RC با جدول ورودی→خروجی | `score/*_test.go` |
| رگرسیون tierهای فعلی | اجرای `quality.Run` روی state نمونه با `ip_intelligence.enabled=false` و `true` → خروجی‌های `best/working/residential/strict/clean_ip/ai/clash/singbox` **بایت‌به‌بایت یکسان** | `internal/quality/ipintel_regression_test.go` |
| سایت | بخش جدید فقط وقتی `ips.json` هست؛ بخش‌های موجود و چیپ‌ها بدون تغییر؛ ستون «—» برای nil | `internal/site/*_test.go` |
| پروتکل‌ها و تونل واقعی | workflow دستی جدا `ipintel-shadow.yml` (بدون publish، بدون deploy، بدون commit state) که روی کپی state، ۵۰–۱۰۰ کانفیگ working را با Xray (vless/vmess/trojan/ss)، sing-box (hysteria2/tuic) و dialer داخلی تست می‌کند و گزارش per-protocol را artifact می‌کند | `.github/workflows/ipintel-shadow.yml` (PR-8) |
| سازگاری اشتراک | مقایسه‌ی فهرست فایل‌ها و تعداد خطوط `output/` قبل/بعد در اجرای shadow؛ اجرای `check-subscription-tokens.sh` | PR-8 |
| کل پروژه | `gofmt`، `go vet`، `staticcheck`، `go test ./...` (همان گام Validate در `collect.yml`) | CI |

قاعده‌ی گزارش: `04-test-results.md` فقط نتایج اجراشده با شناسه‌ی run/commit را ثبت می‌کند؛ ادعای موفقیت بدون شاهد اجرا ممنوع.

---

## ۱۰. تقسیم به PRهای مرحله‌ای

| PR | محتوا | فایل‌های موجود که لمس می‌شوند | برآورد | ریسک‌ها و کاهش |
|---|---|---|---|---|
| PR-1 | هسته‌ی `internal/ipintel`: `Result`، `Provider`، `Freshness`، `EvidenceStore`، budget/cooldown/circuit breaker؛ تست واحد | هیچ | ۱.۵–۲ روز | ریسک کم؛ کد بی‌استفاده تا PR-6 |
| PR-2 | providerهای بدون سهمیه: Cymru DNS، X4BNet v4+v6، Tor list، adapter ip-api (فقط خواندن `IPInfo`) | هیچ | ۲ روز | DNS از runner (Azure) ممکن است rate-limit شود → TTL ۷ روزه + iptoasn به‌عنوان fallback آفلاین (اختیاری) |
| PR-3 | providerهای سهمیه‌دار: ipwho.is، StopForumSpam، adapter proxycheck (+ parser v3 اختیاری)، adapter DNSBL؛ شمارنده‌ی مشترک proxycheck | `internal/quality/riskcheck.go` فقط اگر شمارنده مشترک شود (افزایشی) | ۲–۲.۵ روز | سهمیه‌ی به‌ازای IP runner؛ شرایط غیرتجاری ip-api/SFS → تصمیم مالک |
| PR-4 | پروب‌های داخل تونل: dual-stack، resolver (edns → bash.ws)، ثبت خطای `Detect`؛ `exit_ip.prefer_working` پشت flag | `internal/quality/tester.go`، `exitip.go` (افزایشی، پشت flag) | ۲–۳ روز | کاهش تعداد تست در بودجه‌ی ۴۸۰s → پیش‌فرض خاموش، اندازه‌گیری در shadow |
| PR-5 | امتیازها و برچسب‌ها (CQ/IR/RC، Unknown/Conflicting) + golden tests | هیچ | ۲ روز | تنظیم وزن‌ها → وزن‌ها در config، نه hard-code |
| PR-6 | یکپارچه‌سازی در `quality.Run` (حالت `shadow`)، `ip-evidence.json`، بخش گزارش در `reports/quality.md`، `output/ipintel` (فقط در `publish`)، `OutputDirs`، تست رگرسیون بایت‌به‌بایت | `pipeline.go`، `app/collect.go` (`OutputDirs`)، `domain/quality.go`، `repository/settings.go`، `report.go` | ۲ روز | رشد state (R-09) → prune ۱۴ روزه، فقط exitهای working؛ اجرای مرحله فقط با زمان کافی تا deadline |
| PR-7 | بخش سایت + فیلترها + تست‌ها | `internal/site/site.go`، `template.go` (افزایشی) | ۱.۵–۲ روز | حجم HTML (~۵۵۹ KB امروز) → سقف ۱۵۰ ردیف |
| PR-8 | workflow دستی `ipintel-shadow.yml` (بدون publish)، اجرای واقعی، سپس روشن‌کردن `mode=shadow` در collect، و بعد از بازبینی `publish`؛ نوشتن `03-implementation-report.md`، `04-test-results.md`، `05-known-limitations.md` | `config/collector.json`؛ workflow جدید | ۱.۵–۲ روز | workflow جدید نباید secretهای publish/deploy را بگیرد؛ اجرای collect روی شاخه منتشر می‌کند، پس validation فقط با workflow جدا |
| PR-9 (اختیاری، تأیید مالک) | اثر دادن شواهد روی tierهای موجود (مثلاً حذف IPهایی که proxycheck آن‌ها را Hosting/Business می‌داند از `residential`؛ استفاده از exit IP برای Clean) | `pipeline.go` (`rank`) | ۱–۱.۵ روز | تغییر عضویت خروجی‌های موجود؛ فقط با تصمیم صریح |

**مجموع برآورد PR-1 تا PR-8: حدود ۱۵ تا ۱۸ روز کاری توسعه** (بدون PR-9).

ترتیب وابستگی: PR-1 → (PR-2، PR-3، PR-5 موازی) → PR-4 → PR-6 → PR-7 → PR-8.

---

## ۱۱. ریسک‌های کلان برنامه

| ریسک | اثر | کاهش |
|---|---|---|
| بودجه‌ی زمانی اجرا (fetch بی‌بودجه، 7m0s در 52518808583) | مرحله‌ی جدید skip یا تست‌ها کم شوند | مرحله‌ی deadline-aware بعد از خروجی‌ها؛ پروب‌های تونلی پشت flag |
| سهمیه‌ی ناشناس providerها و IP مشترک runner | نتایج ناقص | cache طولانی، cooldown پایدار، Unknown صریح |
| شرایط استفاده (ip-api و StopForumSpam غیرتجاری) | ریسک حقوقی/قطع دسترسی | تصمیم مالک درباره‌ی ماهیت پروژه؛ عدم انتشار پاسخ خام |
| رشد state (R-09) | کندی clone | فایل جدا، prune، فقط exitهای working، گزینه‌ی artifact برای خام |
| تعداد کم Verified Residential | انتظار کاربر | توضیح صریح در UI؛ این نتیجه‌ی سخت‌گیری عمدی است |
| ناسازگاری با UI فعلی residential (که ممکن است IPهایی را خانگی بداند که موتور جدید Datacenter/Conflicting می‌داند) | سردرگمی کاربر | PR-9 یا دست‌کم یک خط توضیح در بخش residential (تغییر متن = تصمیم مالک) |
| provider تغییر API دهد (proxycheck v3، bash.ws) | parser بشکند | fixture test + status `error` per-result + fallback |
