# ۰۱ — نمای کلی سیستم (System Overview)

> مرحله: Project Discovery — فقط مستندسازی، بدون تغییر کد.
> تاریخ بررسی: ۲۹ دسامبر ۲۰۲۶ (سه‌شنبه، Asia/Tehran)
> مبنای بررسی: شاخه‌ی محلی `hark/project-discovery` روی `origin/main` (کامیت `0d68c14`، Merge PR #46)
> قرارداد برچسب‌ها: **[تأییدشده]** = با خواندن سورس یا اجرای واقعی تأیید شد؛ **[مشاهده‌شده]** = از رفتار بیرونی (سایت، Actions، مخزن عمومی) دیده شد؛ **[نامشخص]** = قابل اثبات نبود.

---

## ۱. هدف پروژه

`GO_V2rayCollector_V2` یک برنامه‌ی Go (یک باینری به نام `v2collector`) است که:

1. پیش‌نمایش عمومی کانال‌های تلگرام (`https://t.me/s/<name>`) و لینک‌های اشتراک عمومی (subscription) را می‌خواند؛
2. کانفیگ‌های پروکسی (VLESS، VMess، Trojan، Shadowsocks، Hysteria2، TUIC و چند پروتکل دیگر) و پروکسی‌های MTProto را استخراج، نرمال‌سازی و با هش SHA-256 یکتا می‌کند؛
3. کانفیگ‌ها را با Xray-core / sing-box / dialerهای داخلی Go **واقعاً** تست می‌کند؛
4. آی‌پی خروجی، GeoIP، DNSBL، فهرست‌های عمومی دیتاسنتر/VPN، چک دسترسی سرویس‌های AI و (برای سطح strict) proxycheck.io را بررسی می‌کند؛
5. خروجی‌های دسته‌بندی‌شده (best، working، residential، strict، ai، clean_ip، cdn_clean، clash، singbox، mtproto، …) می‌سازد؛
6. خروجی‌ها، گزارش‌ها، آرشیو، سایت استاتیک و README را به مخزن عمومی `ramin00542/v2ray-configs` منتشر و همان سایت را روی Cloudflare Workers (Static Assets) دیپلوی می‌کند.

نکته‌ی مهم: هیچ API رسمی تلگرام (Bot API یا MTProto client) برای **جمع‌آوری** استفاده نمی‌شود؛ جمع‌آوری فقط از صفحه‌ی HTML عمومی `t.me/s/` است (`internal/provider/telegram.go`، `TelegramProvider.Fetch`). Bot API فقط برای ارسال اختیاری «Top configs» به یک چت است که در تنظیمات فعلی خاموش است (`quality.telegram_post.enabled=false` در `config/collector.json`؛ کد: `internal/quality/post.go`، `PostTop`). **[تأییدشده]**

---

## ۲. سه جزء اصلی و ارتباطشان

| جزء | محل | نقش واقعی (از روی کد/رفتار) |
|---|---|---|
| **A. مخزن خصوصی** | `ramin00542/GO_V2rayCollector_V2` (private، حدود ۲۰۵ MiB طبق GitHub API، فیلد `size=210070` KB) | سورس Go، `config/`، وضعیت بین اجراها در `data/state/` (شامل خود مقادیر کانفیگ‌ها)، workflowها، اسکریپت انتشار، سورس Worker زمان‌بند |
| **B. مخزن عمومی** | `ramin00542/v2ray-configs` (public) | فقط خروجی تولیدشده: `output/`، `reports/`، `archive/`، سایت ساخته‌شده (`index.html`، `sub/`، `qr/`، `_headers`، `.nojekyll`) و `README.md`. هر انتشار **یک کامیت یتیم (orphan) با force-push** است؛ در زمان بررسی مخزن فقط ۱ کامیت داشت (`88d9dc87`، بدون parent). GitHub Pages روی شاخه‌ی `main` فعال است (`has_pages=true`). |
| **C. وب‌سایت** | `https://v2collector.ramin0057.workers.dev/` و `https://ramin00542.github.io/v2ray-configs/` | یک صفحه‌ی HTML استاتیک فارسی (RTL) که `internal/site` در هر اجرای Collect می‌سازد. نسخه‌ی Cloudflare با `npx wrangler@4 deploy` به‌صورت Worker با Static Assets (نام `v2collector`) و نسخه‌ی Pages از همان فایل‌های مخزن عمومی سرو می‌شود. هر دو در زمان بررسی **بایت‌به‌بایت هم‌اندازه** (۵۵۸٬۸۶۵ بایت) و جز ارقام یکسان بودند. |
| **D. Worker زمان‌بند** (جزء چهارم که در شرح اولیه نبود) | سورس: `deploy/cloudflare-worker/worker.js`، `wrangler.toml` (نام `v2collector-scheduler`) | با Cron Trigger هر ۲۰ دقیقه API `workflow_dispatch` گیت‌هاب را برای `collect.yml` صدا می‌زند. آدرس `https://v2collector-scheduler.ramin0057.workers.dev/` در زمان بررسی پاسخ `v2collector scheduler: ok` داد **[مشاهده‌شده]**؛ اینکه نسخه‌ی دیپلوی‌شده دقیقاً همین سورس است **[نامشخص]** (دسترسی به داشبورد Cloudflare نبود). |

### سایت دقیقاً از کجا داده می‌گیرد؟

- **هیچ درخواست زمان اجرا (fetch/XHR/API) در صفحه وجود ندارد.** در HTML زنده هیچ `fetch(` یافت نشد؛ تمام داده‌ها (فهرست لینک‌ها، شمارش‌ها، جدول Top، پروکسی‌های MTProto، آی‌پی‌های تمیز Cloudflare، نقشه) در زمان build از فایل‌های `output/` خوانده و داخل HTML قرار می‌گیرد (`internal/site/site.go`، `Build` و `builder.sections`؛ قالب در `internal/site/template.go`). **[تأییدشده + مشاهده‌شده]**
- تنها منابع بیرونی که صفحه بارگذاری می‌کند: فونت Vazirmatn از jsDelivr و اسکریپت Cloudflare Web Analytics (`static.cloudflareinsights.com`). **[مشاهده‌شده]**
- لینک‌های اشتراک داخل صفحه سه آینه دارند: raw.githubusercontent.com، cdn.jsdelivr.net و GitHub Pages (`.../sub/<path>`)؛ همه به **مخزن عمومی** اشاره می‌کنند (`builder.link`). در HTML زنده هیچ لینکی به `workers.dev/sub/...` نبود؛ یعنی حتی نسخه‌ی Cloudflare سایت هم برای اشتراک‌ها به GitHub Pages لینک می‌دهد. **[مشاهده‌شده]**
- به‌روزرسانی سایت: فقط با هر اجرای موفق یا نیمه‌موفق Collect (گام‌های «Publish configs to the public repository» و «Deploy the site to Cloudflare» در `.github/workflows/collect.yml`، هر دو با `if: ${{ !cancelled() }}`).
- دسته‌ی Residential (`#residential`): یک `Section` با `ID: "residential"` در `builder.sections` که سه فایل را (در صورت غیرخالی بودن) لینک می‌کند: `strict/configs_base64.txt`، `residential/configs_base64.txt`، `clean_ip/clean_configs_base64.txt`. چون در زمان بررسی `output/strict/configs.txt` خالی بود، کارت strict در صفحه نمایش داده نمی‌شد. **[تأییدشده]**
- جستجو و فیلتر: کاملاً سمت کاربر (JavaScript داخل `template.go`) روی ویژگی `data-search` هر بخش/کارت؛ چیپ‌های فیلتر مقدار جستجو را پر می‌کنند؛ `window.location.hash` بخش مقصد را باز می‌کند. **[تأییدشده]**

---

## ۳. چرخه‌ی اجرای اصلی (خلاصه)

```
Cloudflare Cron (*/20) ──workflow_dispatch──▶ collect.yml (private repo, ubuntu-latest)
   ├─ checkout + setup-go 1.27.x + git pull --rebase
   ├─ Validate: gofmt, go vet, go test, go build, check-config
   ├─ Restore output/ reports/ archive/ از مخزن عمومی (shallow clone)
   ├─ نصب Xray-core v26.11.9 / sing-box 1.14.11 / mihomo v1.19.36 (با SHA256)
   ├─ v2collector collect  (V2C_RUN_BUDGET_SECONDS=1080، step timeout 24 دقیقه)
   ├─ commit: config/channels.csv, config/sources.json, data/state/  → private main
   ├─ deploy/publish-public.sh  → force-push یک کامیت یتیم به v2ray-configs
   └─ build-site + wrangler@4 deploy  → v2collector.ramin0057.workers.dev
```

پشتیبان‌ها: cron خود `collect.yml` (`'7,27,47 * * * *'`) و `freshness-watchdog.yml` (cron `'13,43 * * * *'`، اگر آخرین Collect موفق بیش از ۵۰ دقیقه قبل بود dispatch می‌کند).

---

## ۴. آمار واقعی آخرین اجرا (برای درک مقیاس)

اجرای **52486813485** (workflow_dispatch، شروع ۱۲:۳۰ تهران، موفق، کل job حدود ۱۷ دقیقه؛ گام collect حدود ۱۵٫۳ دقیقه) — از لاگ job و `reports/collector_stats.md` / `reports/quality.md` مخزن عمومی: **[مشاهده‌شده]**

| شاخص | مقدار |
|---|---|
| فاز fetch | 4m53s |
| فاز discovery | 2m33s (در سقف 2m30s متوقف شد) |
| فاز mtproto | 24s |
| بودجه‌ی شبکه‌ی quality | به 8m39s کاهش یافت (به‌خاطر deadline اجرا) |
| درخواست‌ها | 438 (همه موفق) |
| کانفیگ پذیرفته / ردشده در این اجرا | 90,586 / 36,590 |
| بایت خوانده‌شده | حدود 342 MB |
| کاندید یکتا (۲۴ ساعت اخیر) | 53,599 |
| تست‌شده در این اجرا / سالم | 2,970 / 1,905 |
| working_total (اخیر) | 3,800 در 70 کشور |
| clean | 779 روی 666 IP |
| residential / strict | 19 (17 IP) / 0 |
| AI ok (کل) | 888 |
| MTProto | 120 سالم از 300 تست‌شده (774 یافت‌شده) |
| حجم پوشه‌ها روی runner | output 81M، archive 33M، reports 136K |

اجرای اشاره‌شده در brief (52480668305): fetch 6m7s، discovery 2m38s، tested=2857، working_total=3422، clean=701، residential=20، strict=0 (ارائه‌شده توسط کاربر؛ با لاگ این اجرا دوباره تطبیق داده نشد).

---

## ۵. تغییرات اخیر (۲۹ دسامبر ۲۰۲۶) که در این مستند لحاظ شده‌اند

| PR | موضوع | تأیید در سورس |
|---|---|---|
| #41 | سطح strict + فهرست‌های X4BNet دیتاسنتر/VPN | `internal/quality/iplists.go`، `rank` در `pipeline.go`، `quality.ip_lists` و `quality.strict` در `config/collector.json` |
| #42 | timeout گام Collect = ۲۴ دقیقه، job = ۳۳ دقیقه | `.github/workflows/collect.yml` |
| #43 | بودجه‌ی زمانی اجرا `V2C_RUN_BUDGET_SECONDS=1080`، بودجه‌ی discovery، `NetBudget` | `RunDeadline`/`discoveryBudget` در `internal/app/collect.go`، `NetBudget` در `internal/quality/pipeline.go` |
| #44 | proxycheck.io برای strict (ناشناس ۹۰ در روز، کلید اختیاری `PROXYCHECK_API_KEY`) | `internal/quality/riskcheck.go`، `quality.risk_check` |
| #45 | رزرو ۹ دقیقه‌ای quality (`qualityReserve`) + timeout مستقل risk lookup | `internal/app/collect.go`، `riskCtx` در `pipeline.go` |
| #46 | شناسه‌ی منبع اشتراک `src-<sha256[:10]>` در observationها | `internal/domain/sourceid.go` (`SourceID`)، فراخوانی در `Collect` |

---

## ۶. محدودیت‌های دسترسی این بررسی

- داشبورد Cloudflare (Workers، Secrets، Cron، لاگ Worker) در دسترس نبود → نسخه‌ی واقعی Worker زمان‌بند و تنظیمات آن **[نامشخص]**.
- Secrets مخزن خصوصی قابل مشاهده نیستند (فقط نام‌ها در workflowها).
- کلون محلی **shallow** است (`git rev-parse --is-shallow-repository` = true، فقط ۶۵ کامیت)؛ تاریخچه‌ی قدیمی‌تر فقط از طریق GitHub API دیده شد.
- `data/` در checkout محلی sparse حذف شده است؛ محتوای state فقط با `git show origin/main:data/...` (بدون کپی مقادیر کانفیگ در این مستند) بررسی شد.
- تست از داخل ایران انجام نشده و ممکن نبود.
- `go test -race` محلی اجرا نشد (cgo/کامپایلر C در محیط نیست)؛ فقط نتیجه‌ی CI موجود است.
