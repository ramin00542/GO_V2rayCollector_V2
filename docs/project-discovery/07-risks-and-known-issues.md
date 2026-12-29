# ۰۷ — ریسک‌ها و مشکلات شناخته‌شده (Risks & Known Issues)

> قاعده: فقط مواردی که با سورس، اجرای واقعی یا داده‌ی منتشرشده **تأیید** شدند در بخش «Findings» آمده‌اند. موارد تأییدنشده در بخش «نیازمند بررسی» (Needs Investigation) هستند و Finding قطعی محسوب نمی‌شوند.
> سطح‌ها: Critical / High / Medium / Low / Informational. هیچ Secret، توکن، لینک کانفیگ یا URL اشتراک دارای توکن در این سند نیامده است.

## خلاصه

| ID | شدت | عنوان کوتاه | اطمینان |
|---|---|---|---|
| R-01 | High | انتشار عمومی URLهای اشتراک پنل‌های شخص ثالث (دارای توکن) به‌عنوان کانفیگ `https` | بالا |
| R-02 | Medium | پذیرش هر URL `http/https` دارای پورت به‌عنوان «کانفیگ» در parser (علت ریشه‌ای R-01) | بالا |
| R-03 | High | رشد بی‌سقف `config/sources.json` با promotion خودکار و تمرکز روی یک میزبان | بالا |
| R-04 | Medium | فاصله‌ی واقعی اجراها حدود ۴۰ دقیقه، نه ۲۰ دقیقه | بالا |
| R-05 | Medium | فاز fetch خارج از بودجه‌ی زمانی اجرا | بالا |
| R-06 | Medium | تاریخچه‌ی قدیمی مخزن خصوصی و state فعلی حاوی کانفیگ‌ها | بالا |
| R-07 | Medium | امکان چاپ URL منابع (گاهی دارای توکن) در گزارش‌های عمومی | بالا (مکانیزم) / فعلاً رخ نداده |
| R-08 | Medium | Restore best-effort + force-push یتیم → احتمال از دست رفتن تاریخچه‌ی عمومی | بالا (مکانیزم) |
| R-09 | Medium | رشد حجم مخزن خصوصی با بازنویسی JSONهای ۴۰ MB تک‌خطی در هر اجرا | بالا |
| R-10 | Low | GitHub code search عملاً با 429 رد می‌شود | بالا |
| R-11 | Low | `wrangler@4` بدون pin نسخه در مسیر deploy | بالا |
| R-12 | Low | ip-api.com روی HTTP ساده | بالا |
| R-13 | Low | providerهای شبیه‌سازی‌شده‌ی CDN (cloudflare/s3) موفقیت جعلی گزارش می‌دهند | بالا |
| R-14 | Low | تنظیمات و کد مرده | بالا |
| R-15 | Low | پوشش تست پایین در پکیج‌های هسته‌ی مسیر تولید | بالا |
| R-16 | Low | نادیده گرفتن برخی خطاهای نوشتن/ذخیره | بالا |
| R-17 | Low | اجرای `go test ./...` در هر Collect؛ تست flaky کل جمع‌آوری را متوقف می‌کند | متوسط |
| R-18 | Low | موارد باقی‌مانده‌ی گزارش bugfix (logger سراسری بدون قفل، slice مشترک outputs) | بالا |
| R-19 | Informational | پوشش پایین exit IP → کم‌شماری residential/strict | بالا |
| R-20 | Informational | هدرهای profile کلودفلر به importهای یک‌لمسی نمی‌رسد | بالا |
| R-21 | Informational | ناهمخوانی مستندات با رفتار فعلی | بالا |
| R-22 | Informational | شاخه‌های قدیمی و Dependabot باقی‌مانده | بالا |
| R-23 | Informational | زنجیره‌ی تأمین CI: نبود اسکن ایمیج، govulncheck غیرمسدودکننده، هم‌سان‌سازی دستی Go | بالا |
| R-24 | Informational | `CLOUDFLARE_ACCOUNT_ID` تنظیم نشده | متوسط |
| R-25 | Informational | هیچ تستی از داخل ایران انجام نمی‌شود | بالا |

---

## Findings (تأییدشده)

### R-01 — انتشار عمومی URLهای اشتراک پنل شخص ثالث به‌عنوان کانفیگ — **High**
1. **شرح:** فایل عمومی `output/temporary/subscription/protocols/https.txt` در مخزن `ramin00542/v2ray-configs` شامل ۲۱ URL از نوع «پنل اشتراک» است (یک میزبان، با پورت صریح، مسیر `/sub/<توکن ۷۰ کاراکتری>`) به‌علاوه ۱۹ پروکسی HTTPS دارای user:pass. این‌ها کانفیگ VPN نیستند ولی به‌عنوان پروتکل `https` ذخیره و منتشر می‌شوند. فایل `http.txt` (۷۲ خط) هم وجود دارد.
2. **محل:** `internal/parser/parser.go` (`uriCandidate`، `detect`، `canonicalize`)، `internal/output/snapshot.go` (`writeSnapshot` → `protocols/<file>`)، `deploy/publish-public.sh`.
3. **شواهد:** شمارش ساختاری روی فایل عمومی (بدون چاپ مقادیر): `(port=True, '/sub/' in path, no userinfo)=21`، `(port=True, userinfo)=19`. در state خصوصی: `https`=118 و `http`=97 entry، که ۹۸ مورد `https` به یک میزبان پنل تعلق دارد.
4. **تأثیر:** انتشار توکن‌های اشتراک پنل‌های (احتمالاً پولی) شخص ثالث در یک مخزن عمومی و سایت؛ ریسک سوءاستفاده، شکایت/abuse report، و آلودگی خروجی «همه‌ی جمع‌آوری‌شده‌ها». (این فایل‌ها وارد `*_all.txt` نمی‌شوند چون `isVPNProtocol` آن‌ها را رد می‌کند، ولی خود فایل‌های protocol منتشر می‌شوند.)
5. **بازتولید:** با `go test -overlay` (بدون تغییر دیسک) یک تست موقت روی `parser.Extract` با متن «`http://1.2.3.4:8080` و `https://example.com/sub/...`» → اولی با `protocol=http` پذیرفته شد؛ URLهای بدون پورت با «missing port» رد شدند.
6. **راهکار پیشنهادی:** در مرحله‌ی بعد (نه اکنون): `http/https` را فقط وقتی کانفیگ بدانیم که userinfo یا قالب صریح پروکسی دارد؛ URLهای اشتراک را به‌جای کانفیگ به صف کشف (`SubscriptionCandidate`) بفرستیم؛ یا انتشار `http.txt/https.txt` را متوقف کنیم؛ و یک safety net در `publish-public.sh` برای الگوی `/sub/<token>` اضافه شود.
7. **اطمینان:** بالا.

### R-02 — parser هر URL وب دارای پورت را «کانفیگ» می‌داند — **Medium**
1. **شرح:** regex `uriCandidate` شامل `https?` است و `detect` هر رشته‌ی شروع‌شونده با `https://`/`http://` را `ProtocolHTTPS/HTTP` می‌کند؛ تنها مانع، `validatePort` است. پیامد جانبی: URLهای عادی بدون پورت (لینک‌های t.me، github و…) در `rejected` شمرده می‌شوند و آمار `Rejected candidates` (۳۶٬۵۹۰ در آخرین اجرا) عمدتاً نویز است.
2. **محل:** `internal/parser/parser.go`.
3. **شواهد:** کد + تست overlay بالا + آمار state.
4. **تأثیر:** R-01؛ آمار گمراه‌کننده در `reports/collector_stats.md` و `history.csv`.
5. **بازتولید:** مثل R-01.
6. **راهکار:** جدا کردن مسیر «لینک وب» از «share-link»؛ شمارش جدا برای رد نحوی.
7. **اطمینان:** بالا.

### R-03 — رشد بی‌سقف منابع اشتراک با promotion خودکار — **High**
1. **شرح:** `app.validateCandidates` منابع کاندید را پس از ۳ موفقیت با `repository.AddSource` به `config/sources.json` اضافه می‌کند. سقف کل منابع، سقف per-host و سقف promotion در هر اجرا وجود ندارد.
2. **محل:** `internal/app/collect.go` (`validateCandidates`)، `internal/repository/sources.go` (`AddSource`)، `internal/state/candidates.go` (`Result`).
3. **شواهد:** تعداد منابع در کامیت‌های «chore: refresh collector state»: ۲۸۰ (۲۸ دسامبر ۲۱:۱۳ UTC) → ۴۷۸ (۲۹ دسامبر ۰۹:۱۷ UTC)؛ آخرین اجرا به‌تنهایی ۵۰ منبع افزود (`reports/README.md` عمومی: «۱ کانال و ۵۰ لینک جدید اضافه شد»)؛ ۴۶۶ از ۴۷۸ منبع `auto-discovered` و ۳۲۸ منبع روی **یک** میزبان پنل؛ صف کاندید هنوز ۲۸۱۹ pending و ۱۲۵ qualified دارد.
4. **تأثیر:** افزایش خطی زمان فاز fetch (که بودجه ندارد، R-05) و حجم state؛ ارسال صدها درخواست هم‌زمان به یک میزبان شخص ثالث هر ~۴۰ دقیقه (Limiter سراسری ۱۰ req/s است، نه per-host) با ریسک مسدود شدن یا abuse؛ کانفیگ‌های تقریباً تکراری از endpointهای مختلف یک پنل.
5. **بازتولید:** `for c in $(git log --format=%h -12 -- config/sources.json); do git show $c:config/sources.json | jq '.sources|length'; done`.
6. **راهکار:** سقف کل و per-host، سقف promotion در هر اجرا، و ادغام منابعی که بیش از X٪ کانفیگ مشترک دارند.
7. **اطمینان:** بالا.

### R-04 — فاصله‌ی مؤثر اجراها ~۴۰ دقیقه — **Medium**
1. **شرح:** Worker هر ۲۰ دقیقه تیک می‌زند ولی اگر اجرای فعال باشد یا آخرین اجرای موفق کمتر از `MIN_INTERVAL_MINUTES=10` قبل تمام شده باشد dispatch نمی‌کند. چون هر اجرا ۱۶–۱۹ دقیقه است، تیک‌ها یکی‌درمیان رد می‌شوند.
2. **محل:** `deploy/cloudflare-worker/worker.js` (`skipReason`)، `wrangler.toml`، `.github/workflows/collect.yml`.
3. **شواهد:** شروع اجراهای Collect امروز: ۱۱:۱۰، ۱۱:۵۰، ۱۲:۳۰ (تهران)؛ `history.csv`: ۱۱:۲۸، ۱۲:۰۸، ۱۲:۴۷؛ مدت jobها ۱۵٫۹ تا ۱۸٫۷ دقیقه.
4. **تأثیر:** تازگی داده نصف مقدار اعلام‌شده در README («هر ۲۰ دقیقه») و `docs/SCHEDULING.md`؛ `history.csv` و تحلیل‌ها بر این فرض اشتباه‌اند.
5. **بازتولید:** `apicall github workflow_runs_list` برای `collect.yml` و مقایسه‌ی `run_started_at`.
6. **راهکار:** یا کاهش مدت اجرا به زیر ~۹ دقیقه، یا تغییر قاعده‌ی MIN_INTERVAL، یا اصلاح مستندات به «~۴۰ دقیقه».
7. **اطمینان:** بالا.

### R-05 — فاز fetch بودجه‌ی زمانی ندارد — **Medium**
1. **شرح:** `RunDeadline` فقط در `discoveryBudget` و `quality.NetBudget` استفاده می‌شود. fetch کانال‌ها/منابع و code search با `ctx` ریشه اجرا می‌شوند. بدترین حالت هر درخواست: ۳ تلاش × ۲۵s + ۳s backoff. `NetBudget` هرگز کمتر از ۱ دقیقه نیست، حتی اگر deadline گذشته باشد.
2. **محل:** `internal/app/collect.go` (`Collect`)، `internal/quality/pipeline.go` (`NetBudget`).
3. **شواهد:** کد؛ لاگ: fetch 4m53s (و 6m7s در اجرای 52480668305)؛ ۱۷ اجرای ناموفق (و ۱ لغوشده) بین ۰۲:۵۰ و ۰۹:۳۰ امروز (تهران)، هرکدام ~۱۸ دقیقه، پیش از افزایش timeout در PR #42.
4. **تأثیر:** همراه R-03، بودجه‌ی discovery صفر و quality به حداقل می‌رسد؛ در بدترین حالت گام Collect به timeout ۲۴ دقیقه می‌خورد (state قبل از quality ذخیره شده ولی خروجی‌های کیفی تازه نمی‌شوند).
5. **بازتولید:** خواندن کد؛ شبیه‌سازی با منابع کند (نیازمند محیط تست).
6. **راهکار:** context با deadline برای فاز fetch، یا اولویت‌بندی/نمونه‌گیری منابع.
7. **اطمینان:** بالا.

### R-06 — کانفیگ‌ها در تاریخچه‌ی قدیمی و state مخزن خصوصی — **Medium**
1. **شرح:** کامیت‌های مخزن خصوصی تا `19be8e29` («Stop storing generated configs, reports and archive…»، ۲۸ دسامبر) شامل `output/` و `archive/` هستند (GitHub API `commits?path=output`). state فعلی (`configs.json`، `quality.json`) هم آگاهانه share-linkها و credentialها را نگه می‌دارد و هر اجرا کامیت می‌شود.
2. **محل:** تاریخچه‌ی Git؛ `data/state/`؛ `docs/MAINTENANCE.md` (خود پروژه آن را ذکر کرده).
3. **شواهد:** خروجی API برای `path=output` و `path=archive`؛ `git ls-tree -l origin/main data/state`.
4. **تأثیر:** اگر مخزن عمومی شود، fork شود یا توکنی با دسترسی read نشت کند، همه‌ی کانفیگ‌ها و تاریخچه افشا می‌شوند؛ حجم مخزن.
5. **بازتولید:** `apicall github commits_list owner=ramin00542 repo=GO_V2rayCollector_V2 path=output`.
6. **راهکار:** تصمیم مالک: بازنویسی تاریخچه (filter-repo) یا پذیرش ریسک؛ جدا کردن state از مخزن کد (مثلاً شاخه‌ی جدا یا artifact).
7. **اطمینان:** بالا.

### R-07 — امکان چاپ URL منابع در گزارش‌های عمومی — **Medium**
1. **شرح:** `userreport.writeSourceHealth` تا ۱۰ URL منبعِ دارای خطا را در `reports/README.md` (عمومی) می‌نویسد؛ `health.FormatReport` منابع quarantined را با URL کامل در `sources-health.md` می‌نویسد که از طریق `data/reports/` منتشر می‌شود. بسیاری از منابع URL پنل با توکن هستند.
2. **محل:** `internal/userreport/userreport.go` (`writeSourceHealth`)، `internal/health/check.go` (`FormatReport`، `CheckSources`)، `deploy/publish-public.sh`.
3. **شواهد:** کد. در فایل‌های عمومی فعلی هنوز URL منبعی دیده نشد (README آخرین اجرا: ۰ شکست؛ `sources-health.md` از اجرای قدیمی با ۱۵ منبع و بدون بخش quarantined).
4. **تأثیر:** با اجرای هفتگی بعدی `source-health.yml` روی ۴۷۸ منبع یا یک شکست در Collect، URL‌های دارای توکن می‌توانند عمومی شوند.
5. **بازتولید:** تست واحد با `ProviderResult{Error:"x", SourceURL:"https://host/sub/TOKEN"}` → خروجی `Render` شامل URL.
6. **راهکار:** نمایش `domain.SourceID` به‌جای URL در گزارش‌های عمومی.
7. **اطمینان:** بالا برای مکانیزم.

### R-08 — Restore best-effort و force-push یتیم — **Medium**
1. **شرح:** گام Restore با `continue-on-error: true` است. اگر clone مخزن عمومی شکست بخورد، `reports/history.csv` و `archive/daily` از صفر ساخته و سپس با force-push کل نسخه‌ی عمومی جایگزین می‌شوند (مخزن عمومی تاریخچه ندارد که بازیابی شود). bootstrap از تاریخچه‌ی خصوصی فقط برای `archive/daily` و فقط از ۲۰ کامیت آخر است.
2. **محل:** `.github/workflows/collect.yml` (Restore)، `deploy/publish-public.sh`.
3. **شواهد:** کد workflow و اسکریپت؛ مخزن عمومی فقط ۱ کامیت دارد.
4. **تأثیر:** از دست رفتن بی‌صدای تاریخچه‌ی ۱۰۰۰ ردیفی و آرشیو ۳۰ روزه.
5. **بازتولید:** اجرای workflow با `PUBLIC_REPO` نامعتبر برای Restore (در محیط آزمایشی).
6. **راهکار:** شکست Restore را برای publish «مسدودکننده» کردن یا ادغام به‌جای جایگزینی.
7. **اطمینان:** بالا (مکانیزم)؛ رخداد واقعی دیده نشد.

### R-09 — رشد حجم مخزن خصوصی — **Medium**
1. **شرح:** `configs.json` (~۴۱ MB) و `quality.json` (~۴۱ MB) و `candidates.json` (~۶ MB) و `ipintel.json` (~۷ MB) هر اجرا بازنویسی و کامیت می‌شوند؛ JSON تک‌خطی است (`state.Store.Save` با `json.Marshal`).
2. **محل:** `internal/state/store.go`، `internal/quality/store.go`، `collect.yml`.
3. **شواهد:** `size=210070` KB در GitHub API؛ ۶۵ کامیت در کلون shallow که اکثرشان «chore: refresh collector state» هستند.
4. **تأثیر:** کندی clone (`fetch-depth: 0` در همه‌ی workflowها)، نزدیک شدن به سقف‌های GitHub، هزینه‌ی زمان setup.
5. **بازتولید:** `git count-objects -vH` روی کلون کامل.
6. **راهکار:** ذخیره‌ی state در جای دیگر (Actions cache/artifact/شاخه‌ی جدا با squash)، یا JSON خط‌به‌خط برای delta بهتر.
7. **اطمینان:** بالا.

### R-10 — GitHub code search با 429 رد می‌شود — **Low**
1. **شرح:** کشف از code search با `GITHUB_TOKEN` اکشن انجام می‌شود و در آخرین اجرا «skipped: GitHub code search HTTP 429» گزارش شد.
2. **محل:** `internal/provider/codesearch.go`، `app.Collect`.
3. **شواهد:** `reports/README.md` عمومی (بخش کشف خودکار).
4. **تأثیر:** این منبع کشف عملاً بی‌اثر است (کم‌اهمیت با توجه به R-03).
5. **بازتولید:** مشاهده‌ی چند اجرای پیاپی.
6. **راهکار:** کاهش فرکانس یا استفاده از PAT کاربر؛ یا غیرفعال کردن.
7. **اطمینان:** بالا برای اجرای مشاهده‌شده؛ تداوم آن **[نامشخص]**.

### R-11 — `wrangler@4` بدون pin — **Low**
1. **شرح:** `npx --yes wrangler@4 deploy` هر بار آخرین 4.x را از npm می‌گیرد، در حالی که بقیه‌ی ابزارها (actions با SHA، Xray/sing-box/mihomo با SHA-256، staticcheck/govulncheck با نسخه) pin هستند.
2. **محل:** `.github/workflows/collect.yml`، گام «Deploy the site to Cloudflare».
3. **شواهد:** لاگ: `wrangler 4.177.0`.
4. **تأثیر:** ریسک زنجیره‌ی تأمین با دسترسی به `CLOUDFLARE_API_TOKEN`؛ شکست ناگهانی deploy.
5. **بازتولید:** —
6. **راهکار:** pin نسخه‌ی دقیق (و ترجیحاً lockfile).
7. **اطمینان:** بالا.

### R-12 — ip-api.com روی HTTP — **Low**
1. **شرح:** endpoint پیش‌فرض `http://ip-api.com/batch` (free tier فقط HTTP دارد).
2. **محل:** `config/collector.json` (`quality.geoip.endpoint`)، `quality.GeoClient.query`.
3. **شواهد:** تنظیمات و کد.
4. **تأثیر:** دستکاری در مسیر می‌تواند کشور/کلاس residential را تغییر دهد (احتمال پایین روی شبکه‌ی Azure).
5. **بازتولید:** —
6. **راهکار:** پذیرش آگاهانه یا استفاده از سرویس HTTPS.
7. **اطمینان:** بالا.

### R-13 — providerهای CDN شبیه‌سازی‌شده — **Low**
1. **شرح:** `CloudflareProvider.Upload` و `S3Provider.Upload` هیچ درخواست شبکه‌ای نمی‌فرستند و موفق برمی‌گردند؛ `upload-cdn` «Uploaded N files» چاپ می‌کند.
2. **محل:** `internal/cdn/cdn.go`.
3. **شواهد:** کامنت‌های «In a real implementation…».
4. **تأثیر:** گمراه‌کننده برای کاربر CLI؛ در workflowها استفاده نمی‌شود.
5. **بازتولید:** `cdn.json` با `provider=cloudflare` و اجرای `upload-cdn`.
6. **راهکار:** خطای صریح «not implemented» یا حذف.
7. **اطمینان:** بالا.

### R-14 — تنظیمات و کد مرده — **Low**
- بلوک `"testing"` در `config/collector.json` به هیچ فیلدی نگاشت نمی‌شود (`domain.CollectorSettings` فیلد `Testing` ندارد).
- `discovery.qualified_target` فقط اعتبارسنجی می‌شود (`repository/settings.go`).
- `CandidateStore.EligibleAll`، `concurrency.BatchProcessor`، `WorkerPool.SubmitWithContext` در مسیر تولید استفاده نمی‌شوند.
- `fetch.Client.getOnce`: شاخه‌ی «redirect limit» با `opErr.Op == "http"` عملاً غیرقابل‌دسترس است.
- کامنت `Client.Get` «per-host politeness» با `Limiter` سراسری مطابقت ندارد.
- **اطمینان:** بالا.

### R-15 — پوشش تست پایین در هسته — **Low**
پوشش (`go test -cover`، امروز): `app` 14.1٪، `domain` 9.3٪، `health` 28.6٪، `notification` 16.2٪، `tester` 14.2٪، `cdn` 2.1٪، `repository` 46.7٪، `web` 32.5٪؛ `cmd/v2collector` و `internal/config` بدون تست. تابع `Collect` تست یکپارچه ندارد (فقط `budget`، `discovery`، `prune`). جزئیات در `08-test-and-ci-map.md`.

### R-16 — نادیده گرفتن خطاها — **Low**
- `WriteOutputs`: `_ = os.WriteFile(.../index.json)`.
- `Collect`: خطای `healthStore.Save` و `mtproxy.WriteOutput` فقط چاپ می‌شود.
- `quality.Run`: خطای `health.Open` در امتیازدهی کانال بی‌صدا رد می‌شود.

### R-17 — تست در هر Collect — **Low**
گام «Validate project» در `collect.yml` کل `go test ./...` را قبل از جمع‌آوری اجرا می‌کند. گزارش `docker-ci-dependabot-audit.md` یک تست flaky (`TestScanKeepsHandshakesFastestFirst`) را ثبت کرده بود؛ هر flaky مشابه کل اجرای Collect را fail می‌کند. **اطمینان:** متوسط (رخداد امروز دیده نشد).

### R-18 — موارد باقی‌مانده‌ی گزارش bugfix-part3 — **Low**
- `logging.SetGlobalLogger`/`globalLogger` بدون قفل (`internal/logging/logger.go` حدود خط ۳۵۲) — هنوز وجود دارد.
- `WithFields` slice `outputs` را با والد share می‌کند؛ `AddOutput` بعدی روی والد ممکن است در فرزند دیده نشود — هنوز وجود دارد.
- state قدیمی updater تا اولین fetch موفق hash قدیمی دارد — طراحی‌شده.

### R-19 — پوشش پایین exit IP — **Informational**
از ۳۸۰۰ working فقط ۷۵۳ exit IP معلوم دارند؛ در هر اجرا فقط کانفیگ‌های تست‌شده‌ی همان اجرا کاندید exit lookup هستند (۱۱۸ در آخرین اجرا با سقف ۸۰۰). residential (۱۹) و strict (۰) احتمالاً کم‌شماری‌اند. محل: `quality.exitPriority`، `RunTestsWithExit`.

### R-20 — هدرهای profile و importهای یک‌لمسی — **Informational**
`site.ImportLinks` از URL GitHub Pages استفاده می‌کند؛ هدرهای `profile-title`/`profile-update-interval` فقط روی Cloudflare (`/sub/*`) ارسال می‌شوند (تأیید با `curl -I` روی هر دو). در HTML زنده هیچ لینکی به `workers.dev/sub/` نیست.

### R-21 — ناهمخوانی مستندات — **Informational**
- README و `docs/SCHEDULING.md`: «هر ۲۰ دقیقه» (واقعی ~۴۰، R-04).
- `docs/MAINTENANCE.md`: «Dependabot … Go modules and GitHub Actions» (اکنون docker هم دارد) و «go directive tracks the CI toolchain family» (در حالی که `go.mod` = `go 1.24.0` و CI = 1.27.x).
- کامنت `collect.yml`: «Typical total: 10-12» در حالی که jobها ۱۶–۱۹ دقیقه‌اند.

### R-22 — شاخه‌های قدیمی — **Informational**
۳۶ شاخه روی remote؛ حدود ۲۱ شاخه با پیشوند یک ابزار خودکار قبلی، چند شاخه‌ی `hark/*` ادغام‌شده، شاخه‌های `arena/*`، و `dependabot/github_actions/actions/setup-go-7.1.0` که نسخه‌اش در workflowها اعمال شده است. محلی: `hark/disable-dead-sources` و `hark/go-1.27` هر کدام ۱ کامیت جلوتر از `origin/main` (احتمالاً squash-merge شده).

### R-23 — زنجیره‌ی تأمین CI — **Informational**
نبود اسکن آسیب‌پذیری ایمیج (Trivy یا مشابه)؛ `govulncheck` با `continue-on-error: true`؛ هم‌سان‌سازی دستی `go-version: '1.27.x'` با `golang:1.27-alpine`؛ مسیر شبکه‌ی TLS داخل ایمیج تست نمی‌شود (همه از گزارش `docker-ci-dependabot-audit.md`، با سورس فعلی تأیید شد).

### R-24 — `CLOUDFLARE_ACCOUNT_ID` — **Informational**
طبق اطلاع مالک تنظیم نشده؛ deploy امروز موفق بود. اگر توکن به بیش از یک حساب دسترسی پیدا کند، wrangler ممکن است در CI غیرتعاملی شکست بخورد. **اطمینان:** متوسط.

### R-25 — نبود تست از داخل ایران — **Informational**
همه‌ی تست‌ها از runnerهای GitHub (لاگ: Azure، centralus) انجام می‌شوند؛ tier «iran» برآورد از شکل کانفیگ است (`quality/iran.go`، `IranScore`). خود پروژه این را در خروجی‌ها اعلام می‌کند.

---

## نیازمند بررسی (Needs Investigation) — Finding قطعی نیستند

| ID | موضوع | آنچه دیده شد | آنچه باید بررسی شود |
|---|---|---|---|
| N-01 | چاپ توکن در لاگ‌های Actions (گزارش مالک) | در لاگ فعلی، URL منابع (که برخی توکن شخص ثالث دارند) در خطوط «quarantine: skipping source …» چاپ می‌شوند (۱۲ خط)؛ push عمومی از URL با `x-access-token` استفاده می‌کند (Actions آن را mask می‌کند). | بازبینی لاگ‌های قدیمی، حذف runهای حاوی توکن، چرخش (rotate) توکن‌ها؛ تأیید اینکه هیچ Secret مخزن در لاگ‌ها نیست. |
| N-02 | `rebase -X theirs` در `commit-and-push.sh` | در تعارض، نسخه‌ی اجرای فعلی برنده است. | آیا ویرایش دستی هم‌زمان `config/sources.json`/`channels.csv` (مثل PR #40) در حین یک Collect بازنویسی می‌شود؟ |
| N-03 | `/api/test` در داشبورد وب | با توکن و rate limit محافظت می‌شود ولی dialerهای `internal/proxy`/`tester` محدودیت `PublicOnly` ندارند. | آیا توکن‌دار می‌تواند به شبکه‌ی داخلی میزبان دسترسی بگیرد (SSRF)؟ |
| N-04 | backlog GeoIP (سقف ۱۰ batch) | در آخرین `quality.md` یادداشت «IPs left» نبود. | مشاهده‌ی چند اجرا و `ipintel.json` برای اندازه‌ی واقعی backlog. |
| N-05 | تکرار در `output/split` | `split` همه‌ی کاندیدهای ۲۴ ساعت (۲۴۴ فایل) را منتشر می‌کند و با `working`/`temporary` هم‌پوشانی دارد؛ در سایت لینک نمی‌شود. | تعریف رفتار مطلوب و اینکه آیا «duplicates» گزارش‌شده به تکرار داخل فایل یا بین پوشه‌ها اشاره دارد. |
| N-06 | نسخه‌ی Worker زمان‌بند و انقضای PAT | endpoint زنده جواب می‌دهد. | تطبیق کد دیپلوی‌شده با `worker.js`، تاریخ انقضای PAT، فعال بودن cron. |
| N-07 | کارایی `internal/web` | `loadEntries` احتمالاً کل `configs.json` (۴۱ MB) را در هر درخواست می‌خواند. | پروفایل حافظه/زمان پاسخ. |
| N-08 | شکنندگی parse HTML تلگرام | وابسته به `data-post`، `<time datetime>`، `tgme_widget_message_text`. | تست قرارداد با نمونه‌ی زنده‌ی فعلی. |
| N-09 | رفتار واقعی داخل ایران | — | نیازمند probe از داخل ایران. |

---

## تطبیق گزارش‌های قبلی (`docs/reports/`) با سورس فعلی

| گزارش | مورد | وضعیت فعلی | شاهد |
|---|---|---|---|
| go-1.27-upgrade-audit | Docker در CI ساخته نمی‌شود | **حل شد** | job `docker` در `validate.yml` (PR #37) |
| go-1.27-upgrade-audit | Dependabot برای Docker نیست | **حل شد** | `package-ecosystem: docker` در `.github/dependabot.yml` |
| go-1.27-upgrade-audit | runtime روی `alpine:3.22` | **حل شد** | `FROM alpine:3.25` |
| go-1.27-upgrade-audit | race فقط در CI | **باقی** | محلی: «-race requires cgo» |
| go-1.27-upgrade-audit | ۷ پکیج بدون تست | **عمدتاً حل شد**؛ `cmd/v2collector` و `internal/config` (+`testutil`، `proxy/internal/alias`) هنوز بدون تست | `go test` امروز |
| docker-ci-dependabot-audit | ۵ باگ (hashContent، extractTimeFromFilename، WithFields، race SetLevel، RotatingFileWriter) | **حل شد** (PR #38) | `updater.hashContent` → `sha256:`؛ `compare.extractTimeFromFilename` جفت‌تکه؛ `Logger.shared`؛ `O_EXCL` در `RotatingFileWriter` |
| docker-ci-dependabot-audit | اسکن آسیب‌پذیری ایمیج | **باقی** | grep `trivy` در `.github` خالی |
| docker-ci-dependabot-audit | هم‌سان‌سازی golang/go-version | **باقی** (دستی) | `dependabot.yml` |
| docker-ci-dependabot-audit | govulncheck غیرمسدودکننده | **باقی** (تصمیم آگاهانه) | `validate.yml` |
| docker-ci-dependabot-audit | مسیر شبکه‌ی TLS در ایمیج | **باقی** | job داکر فقط فایل bundle را چک می‌کند |
| bugfix-audit-part3 | `SetGlobalLogger` بدون قفل | **باقی** | `logger.go` |
| bugfix-audit-part3 | `AddOutput` و slice مشترک | **باقی** | `logger.go` (`WithFields`) |
| bugfix-audit-part3 | hash قدیمی تا اولین fetch | **باقی** (طراحی) | `updater.go` (`isLegacyHash`) |
