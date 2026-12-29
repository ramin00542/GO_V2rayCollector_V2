# ۱۰ — خلاصه‌ی مدیریتی Discovery

> تاریخ: ۲۹ دسامبر ۲۰۲۶ (Asia/Tehran). مبنا: `origin/main` @ `0d68c14` (پس از Merge PR #46). این مرحله فقط مستندسازی بود؛ هیچ فایل موجودی تغییر نکرد و فقط ۱۰ فایل زیر `docs/project-discovery/` ساخته شد.

## ۱. پروژه دقیقاً چگونه کار می‌کند؟

1. یک Worker کلودفلر (`v2collector-scheduler`) هر ۲۰ دقیقه workflow `collect.yml` را در مخزن خصوصی dispatch می‌کند؛ cron خود workflow و `freshness-watchdog.yml` پشتیبان‌اند. به‌دلیل مدت اجرا (۱۶–۱۹ دقیقه) و قاعده‌ی «۱۰ دقیقه پس از آخرین موفقیت»، فاصله‌ی مؤثر اجراها امروز **~۴۰ دقیقه** بود.
2. اجرا خروجی‌های قبلی را از مخزن عمومی برمی‌گرداند، سپس `v2collector collect`:
   - HTML عمومی `t.me/s/<channel>` (۲۱ کانال فعال، فقط صفحه‌ی اول) و ۴۷۳ لینک اشتراک فعال را می‌خواند (`provider`)؛
   - share-linkها را با regex استخراج، canonical و با SHA-256 یکتا می‌کند (`parser`) و در `data/state/configs.json` نگه می‌دارد (`state`)؛
   - کانال/منبع جدید را از لینک‌ها، mentionها و GitHub code search کشف و پس از ۳ موفقیت به `config/` اضافه می‌کند (`app.validateCandidates`)؛
   - خروجی خام (`output/temporary`، `archive/`) و MTProto تست‌شده (`output/mtproto`) را می‌نویسد؛
   - در فاز quality حدود ۳۰۰۰ کاندید از ~۵۴ هزار را با Xray/sing-box/dialer Go واقعاً تست می‌کند، exit IP، GeoIP (ip-api)، فهرست‌های X4BNet، DNSBL، چک AI و (برای strict) proxycheck.io را اعمال می‌کند و tierها را می‌سازد (`quality`).
3. فقط `config/channels.csv`، `config/sources.json` و `data/state/` در مخزن خصوصی کامیت می‌شوند.
4. `deploy/publish-public.sh` خروجی‌ها، گزارش‌ها، آرشیو، سایت و README را به‌صورت **یک کامیت یتیم** به `ramin00542/v2ray-configs` force-push می‌کند؛ GitHub Pages از آن build می‌شود.
5. همان سایت استاتیک با `wrangler@4` روی Worker `v2collector` (`v2collector.ramin0057.workers.dev`) دیپلوی می‌شود. سایت هیچ API/fetch زمان اجرا ندارد؛ همه‌چیز در زمان build از `output/` در HTML جاسازی شده و لینک‌های اشتراک به raw / jsDelivr / GitHub Pages مخزن عمومی اشاره می‌کنند.

## ۲. چه قابلیت‌هایی واقعاً وجود دارند؟ (جزئیات: `04-feature-inventory.md`)

**تأییدشده در production:** جمع‌آوری تلگرام (preview) و اشتراک‌ها؛ parse/dedupe چهارلایه؛ کشف و promotion خودکار؛ quarantine؛ تست واقعی Xray + sing-box + fallback؛ exit IP؛ GeoIP؛ DNSBL؛ IP lists؛ AI check؛ tierهای best/fast/secure/iran/light/low_ping؛ working/chunks/countries/protocols؛ clean_ip؛ residential (۱۹)؛ CDN clean؛ پروفایل Clash/sing-box معتبرسازی‌شده؛ MTProto با handshake؛ آرشیو روزانه/rolling؛ انتشار یتیم؛ سایت فارسی با جستجو/فیلتر/QR/نقشه؛ deploy Cloudflare؛ زمان‌بند خارجی (رفتار)؛ watchdog؛ بودجه‌ی زمانی discovery/quality؛ شناسه‌ی منبع `src-…`.

**پیاده‌شده ولی در production دیده نشد:** paging تاریخچه‌ی تلگرام، کشف fork، پست تلگرام، دستورهای `test-*`/`compare`/`update`/`upload-cdn` (local/github).

**نیمه‌کاره:** OpenVPN/WireGuard/Argo (فقط با `keep_unknown`)، GitHub code search (429).

**پیاده‌نشده با وجود نام/تنظیم:** providerهای cloudflare/s3 در `upload-cdn` (شبیه‌سازی)، بلوک `"testing"` و `qualified_target` در `collector.json`، تست از داخل ایران.

**strict:** پیاده‌سازی و تست شده، ولی خروجی واقعی **۰** است (هیچ کانفیگی همه‌ی شرط‌ها را ندارد).

## ۳. نقاط قوت معماری

- تقریباً بدون وابستگی خارجی؛ رمزنگاری و QR داخلی؛ build استاتیک.
- نوشتن اتمیک در همه‌جا؛ خروجی قطعی (مرتب‌سازی نتایج همزمان).
- تخریب تدریجی: شکست هر سرویس بیرونی فقط یک یادداشت است.
- بودجه‌ی زمانی صریح برای discovery و quality (PR #43/#45).
- ضد SSRF در fetch (`PublicOnly` پس از DNS).
- جداسازی خصوصی/عمومی با safety net در اسکریپت انتشار و تست‌هایی که لینک به مخزن خصوصی را رد می‌کنند.
- pin کامل actionها با SHA و باینری‌ها با SHA-256؛ CI شامل race، fuzz، staticcheck، govulncheck، docker دو معماری.
- پوشش تست خوب در `quality` (۸۶٫۶٪)، `site` (۹۱٪)، `linkinfo` (۸۵٫۸٪)، `userreport` (۹۳٪).

## ۴. نقاط ضعف و ریسک‌ها (جزئیات: `07-risks-and-known-issues.md`)

۱۰ ریسک مهم:
1. **R-01 (High):** URLهای اشتراک پنل شخص ثالث (با توکن) به‌عنوان «کانفیگ https» در مخزن عمومی منتشر می‌شوند (`output/temporary/subscription/protocols/https.txt`).
2. **R-03 (High):** رشد بی‌سقف `sources.json` با promotion خودکار (۲۸۰ → ۴۷۸ در ~۱۲ ساعت؛ ۳۲۸ منبع روی یک میزبان).
3. **R-05 (Medium):** فاز fetch خارج از بودجه‌ی زمانی اجرا؛ همراه R-03 خطر timeout برمی‌گردد.
4. **R-04 (Medium):** فاصله‌ی مؤثر اجراها ~۴۰ دقیقه به‌جای ۲۰.
5. **R-02 (Medium):** parser هر URL وب دارای پورت را کانفیگ می‌داند و آمار rejected را نویزی می‌کند.
6. **R-06 (Medium):** کانفیگ‌ها در تاریخچه‌ی قدیمی و state مخزن خصوصی.
7. **R-07 (Medium):** گزارش‌های عمومی می‌توانند URL منابع (گاهی با توکن) را چاپ کنند.
8. **R-08 (Medium):** شکست Restore + force-push یتیم = از دست رفتن بی‌صدای تاریخچه/آرشیو عمومی.
9. **R-09 (Medium):** رشد حجم مخزن خصوصی (~۲۰۵ MiB) با بازنویسی JSONهای ۴۰ MB در هر اجرا.
10. **R-11 (Low):** `wrangler@4` بدون pin در مسیری که به `CLOUDFLARE_API_TOKEN` دسترسی دارد.

موارد شناخته‌شده‌ی اعلام‌شده توسط مالک و وضعیتشان: تکرار در `output/split` (N-05، نیازمند تعریف)، backlog GeoIP (N-04؛ در آخرین گزارش یادداشت backlog نبود)، چاپ توکن در لاگ‌های قدیمی Actions (N-01؛ بازتولید نشد، ولی URL منابع در لاگ‌های فعلی چاپ می‌شود)، کانفیگ در تاریخچه‌ی قدیمی (R-06، تأیید شد)، نبود تست از داخل ایران (R-25)، تنظیم نبودن `CLOUDFLARE_ACCOUNT_ID` (R-24؛ deploy امروز موفق بود)، شاخه‌های قدیمی (R-22، ۳۶ شاخه روی remote).

## ۵. فایل‌های بررسی‌شده (دقیق)

**خوانده‌شده به‌طور کامل یا تقریباً کامل:**
`cmd/v2collector/main.go`؛ `internal/app/collect.go`؛ `internal/config/paths.go`؛ `internal/fetch/client.go`، `limiter.go`؛ `internal/domain/model.go`، `protocol.go`، `channel.go`، `sourceid.go`، `mtproxy.go`؛ `internal/state/store.go`، `candidates.go`؛ `internal/repository/settings.go` (بخش اول)، `channels.go` (بخش اول)، `sources.go`؛ `internal/provider/telegram.go`، `subscription.go`، `discovery.go`، `codesearch.go`، `errors.go`؛ `internal/parser/parser.go` (تا `fieldString`)، `deep.go`؛ `internal/output/snapshot.go`، `archive.go`؛ `internal/quality/pipeline.go`، `residential.go`، `riskcheck.go`، `post.go`؛ `internal/site/site.go` (بخش‌های `Build`، `HeadersFile`، `normalize`، `link`، `ImportLinks`، `sections`، `commit`)؛ `internal/health/store.go` (بخش‌ها)، `check.go` (بخش‌ها)؛ `internal/report/report.go` (بخش‌ها)؛ `internal/concurrency/worker_pool.go` (بخش‌ها)؛ `internal/web/security.go` (بخش‌ها)، `api.go` (`ServeReport`)؛ `internal/cdn/cdn.go` (providerها)؛ `internal/logging/logger.go` (بخش‌های مرتبط با گزارش bugfix)؛ `internal/updater/updater.go` و `internal/compare/compare.go` (بخش‌های اصلاح‌شده)؛ `deploy/publish-public.sh`؛ `deploy/cloudflare-worker/worker.js`، `wrangler.toml`؛ همه‌ی `.github/workflows/*.yml`؛ `.github/dependabot.yml`؛ `.github/scripts/commit-and-push.sh`؛ `Dockerfile`؛ `.dockerignore`؛ `.gitignore`؛ `staticcheck.conf`؛ `go.mod`؛ `config/collector.json`، `github.json`، `cdn.json`، `updater.json`، `target_sites.json`، `channels.csv` (سر و شمارش)، `sources.json` (شمارش/ساختار)؛ `README.md`؛ `docs/PUBLIC-SPLIT.md`، `SCHEDULING.md`، `MAINTENANCE.md`، `TESTING.md` (بخش اول)؛ `docs/reports/go-1.27-upgrade-audit.md`، `docker-ci-dependabot-audit.md`، `bugfix-audit-part3.md`.

**مرور‌شده در سطح امضا/کامنت/grep (نه خط‌به‌خط):**
`internal/quality/{tester,store,outputs,ipintel,aicheck,iran,tiers,balance,cdnclean,channels,exitip,iplists,validate,report}.go`؛ `internal/domain/quality.go`؛ `internal/linkinfo/linkinfo.go`؛ `internal/mtproxy/{mtproxy,probe,publish}.go`؛ `internal/userreport/userreport.go`؛ `internal/site/{template,map,persian,worldmap}.go`؛ `internal/web/{server,api}.go`؛ `internal/tester/*.go`؛ `internal/updater/updater.go`؛ `internal/notification/notifier.go`؛ `internal/xray/*.go`؛ `internal/singbox/singbox.go`؛ `internal/proxy/*.go` (و زیرپکیج‌های رمزنگاری)؛ `internal/clientfmt/clientfmt.go`؛ `internal/cdnscan/cdnscan.go`؛ `internal/qr/qr.go`؛ `internal/compare/compare.go`؛ `internal/logging/logger.go`؛ `internal/testutil/socks.go`؛ همه‌ی فایل‌های `*_test.go` (فقط شمارش و نام توابع)؛ `web/static/js/app.js` و `web/templates/*.html` (فقط endpointها)؛ `docs/COMMANDS.md`، `docs/CLIENTS.md` (فقط سرفصل‌ها).

**داده و منابع بیرونی بررسی‌شده:**
`git ls-tree -l origin/main data/`؛ ساختار و آمار (بدون کپی مقادیر) `data/state/configs.json`، `quality.json`، `candidates.json`، `ipintel.json`، `health.json` با `git show`؛ تاریخچه‌ی `config/sources.json` در ۱۲ کامیت آخر؛ درخت کامل مخزن عمومی (`git/trees/main?recursive=1`، ۱۱۶۶ فایل)؛ کامیت‌های مخزن عمومی؛ فایل‌های عمومی `reports/quality.md`، `collector_stats.md`، `history.csv` (سر و ته)، `README.md` (grep)، `sources-health.md`، `output/strict/status.json`، `output/index.json` و ساختار JSONهای `top.json`، `mtproto/proxies.json`، `cdn_clean/ips.json`، `residential/ips.json`، `clean_ip/clean_ips.json`، `ai/status.json`؛ تحلیل ساختاری (بدون چاپ مقادیر) `output/temporary/subscription/protocols/https.txt`؛ HTML زنده‌ی هر دو سایت و هدرهای `/sub/*`؛ endpoint Worker زمان‌بند؛ فهرست ۱۰۰ اجرای اخیر Actions مخزن خصوصی، jobهای run 52486813485 و 52453097920 و لاگ job 162374813531 (فقط خطوط فاز/خلاصه، با حذف لینک‌ها)؛ اجراهای Actions مخزن عمومی؛ فهرست شاخه‌های remote (`git ls-remote`)؛ تاریخچه‌ی مسیرهای `output` و `archive` در مخزن خصوصی (API).

## ۶. تست‌ها و بررسی‌های اجراشده

| بررسی | نتیجه |
|---|---|
| `go version` | go1.26.4 linux/arm64 (CI: 1.27.x) |
| `go vet ./...` | موفق |
| `go test ./...` | همه موفق |
| `go test -count=1 ./...` | همه موفق |
| `go test -count=1 -cover ./...` | موفق؛ جدول در `08` |
| `staticcheck ./...` | بدون هشدار |
| `gofmt -l` | خالی |
| `go mod verify` | all modules verified |
| `go run ./cmd/v2collector check-config` | `channels=23 sources=478 daily_retention=30 rolling_retention=7 github_enabled=false` |
| `go test -race` | **اجرا نشد** (نیاز به cgo) |
| تست موقت overlay برای parser | تأیید R-02 (بدون نوشتن در مخزن) |
| `git status` نهایی | فقط فایل‌های جدید `docs/project-discovery/*` |

## ۷. بخش‌های غیرقابل‌دسترس

- داشبورد/لاگ/Secrets Cloudflare (هر دو Worker) و Secrets مخزن.
- تاریخچه‌ی کامل Git به‌صورت محلی (کلون shallow؛ فقط از API).
- لاگ‌های قدیمی Actions (فقط یک لاگ امروز خوانده شد).
- Docker و race detector محلی.
- شبکه‌ی داخل ایران.

## ۸. موارد نامشخص (Unknown)

- نسخه‌ی دقیق کد دیپلوی‌شده‌ی Worker زمان‌بند، cron فعال آن و تاریخ انقضای PATها.
- اینکه توکنی در لاگ‌های قدیمی Actions چاپ شده یا نه (اظهار مالک؛ بازبینی نشد).
- اندازه‌ی واقعی backlog GeoIP در طول چند اجرا.
- تداوم 429 در code search.
- اینکه `rebase -X theirs` تاکنون ویرایش دستی `config/` را بازنویسی کرده یا نه.
- رفتار `/api/test` داشبورد نسبت به مقاصد شبکه‌ی داخلی.
- رفتار کانفیگ‌ها و tier «iran» از داخل ایران.
- معنای دقیق «تکرار در split» از دید مالک.

## ۹. اولویت‌های مرحله‌ی بعد ممیزی (پیشنهاد؛ هیچ‌کدام شروع نشده)

1. **انتشار داده‌ی حساس:** R-01، R-02، R-07، N-01 — جلوگیری از انتشار URLهای اشتراک/منبع دارای توکن؛ بازبینی و چرخش توکن‌ها.
2. **پایداری زمان اجرا و منابع:** R-03، R-05، R-04 — سقف منابع و per-host، بودجه برای fetch، هدف‌گذاری cadence واقعی.
3. **یکپارچگی داده‌ی عمومی:** R-08، N-02 — شکست Restore و رفتار rebase.
4. **حجم و تاریخچه‌ی مخزن خصوصی:** R-06، R-09 — تصمیم مالک درباره‌ی تاریخچه و محل state.
5. **کیفیت طبقه‌بندی:** R-19، N-04، strict=0 — پوشش exit IP و backlog GeoIP.
6. **پوشش تست مسیر تولید:** R-15 — تست یکپارچه‌ی `app.Collect` و قرارداد parser.
7. **زنجیره‌ی تأمین و CI:** R-11، R-23، R-17.
8. **پاکسازی:** R-13، R-14، R-21، R-22.

> طبق brief، کار در همین نقطه متوقف شد و هیچ مرحله‌ی بعدی (Audit/Bug Fix) به‌صورت خودکار شروع نشد.
