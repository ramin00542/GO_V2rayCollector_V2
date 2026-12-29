# ۰۲ — معماری مخزن (Repository Architecture)

> مبنا: `origin/main` @ `0d68c14`. ماژول: `github.com/ramin00542/GO_V2rayCollector_V2`، `go 1.24.0` (بدون خط `toolchain`)، تنها وابستگی خارجی: `gopkg.in/yaml.v3 v3.0.1`. حدود ۳۴ هزار خط Go (با تست‌ها).

## ۱. ساختار پوشه‌ها

| مسیر | وظیفه‌ی واقعی (از روی کد) |
|---|---|
| `cmd/v2collector/main.go` | نقطه‌ی ورود CLI؛ زیر‌دستورها: `check-config`، `collect`، `quality`، `reenable-channels`، `scan-channels`، `revive-channels`، `check-sources`، `test-configs`، `test-subscription`، `test-file`، `test-manual`، `web`، `update`، `compare`، `upload-cdn`، `build-site`، `public-readme`. فلگ سراسری `-root`. |
| `internal/` | ۳۲ پکیج (جدول بخش ۲). |
| `config/` | `collector.json` (سیاست‌ها و quality)، `channels.csv` (۲۳ کانال: ۲۱ فعال، ۲ غیرفعال)، `sources.json` (۴۷۸ منبع: ۴۷۳ فعال، ۴۶۶ با نام `auto-discovered`، ۱۲ `manual`)، `github.json` (کشف fork، `enabled=false`)، `cdn.json` (`provider=local`)، `updater.json`، `target_sites.json` (۲۰ سایت هدف برای دستورهای `test-*`). |
| `data/state/` (فقط روی `origin/main`؛ در checkout محلی sparse حذف شده) | `configs.json` (~۴۰٫۸ MB، ۶۷٬۱۲۰ entry)، `quality.json` (~۴۰٫۷ MB)، `candidates.json` (~۶٫۳ MB)، `ipintel.json` (~۷٫۴ MB)، `health.json` (~۱۵۳ KB)، `.gitkeep`. |
| `data/reports/` | `channels-health.md` (کپی گزارش health برای انتشار بعدی). |
| `deploy/publish-public.sh` | تنها پل انتشار به مخزن عمومی (orphan commit + force-push). |
| `deploy/cloudflare-worker/` | `worker.js` و `wrangler.toml` برای Worker زمان‌بند (`v2collector-scheduler`). **ربطی به Worker سایت ندارد**؛ Worker سایت (`v2collector`) در گام آخر `collect.yml` با یک `wrangler.toml` موقت ساخته می‌شود. |
| `web/` | قالب‌ها و استاتیک‌های **داشبورد محلی** (`v2collector web`)؛ نه سایت عمومی. سایت عمومی در `internal/site` تولید می‌شود. |
| `.github/workflows/` | `collect.yml`، `validate.yml`، `channel-health.yml`، `source-health.yml`، `freshness-watchdog.yml`. |
| `.github/scripts/commit-and-push.sh` | کامیت مسیرهای مشخص و push با ۵ بار تلاش و `rebase -X theirs`. |
| `.github/dependabot.yml` | gomod، github-actions، docker (هفتگی). |
| `Dockerfile` | build روی `golang:1.27-alpine`، runtime روی `alpine:3.25`، کاربر 10001، پیش‌فرض `web -host 0.0.0.0`. |
| `docs/` | README‌های فنی (`COMMANDS.md`، `CLIENTS.md`، `MAINTENANCE.md`، `PUBLIC-SPLIT.md`، `SCHEDULING.md`، `TESTING.md`) و `docs/reports/` (سه گزارش ممیزی قبلی). |
| `staticcheck.conf` | همه‌ی چک‌ها به‌جز چند ST (از جمله ST1018 به‌خاطر ZWNJ فارسی). |

## ۲. پکیج‌ها، مسئولیت و وابستگی داخلی

(وابستگی‌ها با `go list -f '{{.Imports}}'` استخراج شده‌اند.)

| پکیج | مسئولیت | وابستگی داخلی | در مسیر `collect`؟ |
|---|---|---|---|
| `internal/app` | ارکستراسیون `Collect` و `Quality`؛ کشف کاندید، quarantine، rollover آرشیو، بودجه‌ی زمانی | concurrency, config, domain, fetch, health, mtproxy, output, provider, quality, report, repository, state, userreport | بله (هسته) |
| `internal/config` | `Paths` (root/config/data/output/archive/reports) | — | بله |
| `internal/domain` | مدل‌ها: `Channel`، `Source`، `ParsedConfig`، `ProviderResult`، رجیستری پروتکل‌ها، `QualitySettings` + `WithDefaults`، `NormalizeChannelName`، `SourceID`، `MTProxy` | — | بله |
| `internal/repository` | بارگذاری/اعتبارسنجی `collector.json`، `channels.csv`، `sources.json`، `github.json`؛ `AddChannel`، `AddSource`، `DisableChannels`، `ReenableAutoDisabled` | domain | بله |
| `internal/fetch` | HTTP client با timeout، retry نمایی، سقف بدنه ۸ MB، `PublicOnly` (ضد SSRF با `Dialer.Control`)، `Limiter` نرخ ثابت سراسری | — | بله |
| `internal/provider` | `TelegramProvider` (HTML عمومی `t.me/s`)، `SubscriptionProvider`، `DiscoverPublicLinks`/`DiscoverMentions`/`SubscriptionCandidate`، `CodeSearcher` (GitHub code search)، `GitHubDiscoverer` (forkها)، `Summarize` | domain, fetch, mtproxy, parser, repository | بله |
| `internal/parser` | `Extract`/`ExtractDeep`/`Parse`: یافتن share-linkها با regex، تشخیص پروتکل، canonicalization، fingerprint SHA-256؛ دیکد base64 | domain | بله |
| `internal/state` | `Store` (`configs.json`)، `CandidateStore` (`candidates.json`، دارای mutex) | domain | بله |
| `internal/output` | snapshotهای `output/temporary`، `archive/daily/<day>`، `archive/all`، `PruneDaily`، `PruneStale` | domain, linkinfo, state | بله |
| `internal/health` | `health.json`؛ طبقه‌بندی وضعیت منبع/کانال، quarantine، dormant؛ دستورهای `scan-channels`/`check-sources` | config, domain, fetch, provider, repository | بله |
| `internal/mtproxy` | استخراج/اعتبارسنجی/dedupe پروکسی MTProto، handshake واقعی، خروجی `output/mtproto` | domain | بله |
| `internal/quality` | فاز ۲: dedupe هویتی، انتخاب و اجرای تست، exit IP، DNS resolve، GeoIP، IP lists، DNSBL، AI check، rank، risk check، نوشتن همه‌ی خروجی‌های کیفی، CDN clean، امتیاز کانال، پست تلگرام، `reports/quality.md` | cdnscan, clientfmt, config, domain, health, linkinfo, mtproxy, notification, proxy, repository, singbox, state, xray | بله |
| `internal/linkinfo` | پارس share-link به `Info`؛ `IdentityKey`، `ServerKey`، `Rename`، `UniqueLinks`، `WithAddress` | domain | بله |
| `internal/xray` | ساخت کانفیگ Xray، اجرای پروسس کوتاه‌عمر و `HTTPProbe` | domain, linkinfo | بله |
| `internal/singbox` | همان برای Hysteria2/TUIC | clientfmt, domain, linkinfo, xray | بله |
| `internal/proxy` (+ `chacha20`، `chacha20poly1305`، `poly1305`، `internal/alias`) | dialerهای Go خالص برای vmess/vless/trojan/ss/http/socks (fallback)؛ کپی کد x/crypto (`LICENSE.xcrypto`) | — | بله (fallback) |
| `internal/clientfmt` | رندر پروفایل Clash Meta (YAML) و sing-box (JSON) | domain, linkinfo | بله |
| `internal/cdnscan` | اسکن handshake آی‌پی‌های Cloudflare | — | بله |
| `internal/notification` | Notifierها (stdout، file، webhook، telegram) | — | بله (فقط `PostTop`) |
| `internal/report` | `reports/collector_stats.md` و `reports/history.csv` (حداکثر ۱۰۰۰ ردیف) | config, state | بله |
| `internal/userreport` | `reports/README.md` و README مخزن عمومی | domain, quality, site | بله |
| `internal/site` | ساخت سایت استاتیک (`index.html`، `sub/`، `qr/`، `_headers`)؛ ثابت‌های مخزن عمومی | qr | بله (`build-site`) |
| `internal/qr` | QR encoder بدون وابستگی | — | بله |
| `internal/concurrency` | `WorkerPool`، `BatchProcessor` | — | بله (فقط WorkerPool) |
| `internal/web` | داشبورد محلی HTTP با توکن، rate limit تست | config, logging, state, tester | خیر |
| `internal/tester` | تست کانفیگ‌ها روی `target_sites.json` (دستورهای `test-*`) | domain, parser, proxy | خیر |
| `internal/updater` | پایش دوره‌ای اشتراک‌ها (`update`) | config, domain, fetch, logging, notification, parser, repository | خیر |
| `internal/compare` | مقایسه‌ی گزارش‌های تست | tester | خیر |
| `internal/cdn` | `upload-cdn` (local/github/cloudflare/s3) | fetch, logging | خیر |
| `internal/logging` | logger ساخت‌یافته و `RotatingFileWriter` | — | خیر (فقط cdn/updater/web/main) |
| `internal/testutil` | کمکی تست (SOCKS5) | — | فقط تست |

**نتیجه:** مسیر تولید (Collect) عملاً از `app` + زیرمجموعه‌ی بالا استفاده می‌کند. پکیج‌های `web`، `tester`، `updater`، `compare`، `cdn` و بخش عمده‌ی `logging` ابزار جانبی CLI هستند و در هیچ workflowی اجرا نمی‌شوند (جز ساخت/اجرای `web` در job داکر `validate.yml`).

## ۳. نمودار وابستگی (ساده‌شده)

```mermaid
graph TD
  main[cmd/v2collector] --> app
  main --> site
  main --> userreport
  main --> web
  main --> tester
  main --> updater
  main --> cdn
  main --> compare
  app --> provider
  app --> state
  app --> output
  app --> health
  app --> mtproxy
  app --> quality
  app --> report
  app --> repository
  app --> fetch
  provider --> parser
  provider --> fetch
  provider --> mtproxy
  quality --> xray
  quality --> singbox
  quality --> proxy
  quality --> linkinfo
  quality --> clientfmt
  quality --> cdnscan
  quality --> notification
  quality --> health
  userreport --> site
  userreport --> quality
  site --> qr
  web --> tester
  web --> state
  tester --> proxy
  updater --> fetch
  cdn --> fetch
```

## ۴. ارزیابی کیفیت معماری (مشاهدات، بدون تغییر کد)

### نقاط قوت
- **تقریباً بدون وابستگی خارجی** (فقط yaml.v3)؛ رمزنگاری لازم از x/crypto به‌صورت داخلی کپی شده است.
- **نوشتن اتمیک** فایل‌ها: `.next` + `os.Rename` در `state.Store.Save`، `CandidateStore.Save`، `quality.writeJSONAtomic`، `output.Publish`، `quality.dirWriter.commit`، `site.builder.commit`، `repository.AddSource`.
- **تخریب تدریجی (graceful degradation)**: هر مرحله‌ی شبکه‌ای quality شکست را در `summary.Notes` ثبت و ادامه می‌دهد (`quality.Run`).
- **بودجه‌ی زمانی صریح** برای discovery و quality (`discoveryBudget`، `NetBudget`، `writeMargin=90s`).
- **ضد SSRF** در fetch عمومی (`fetch.publicOnlyControl` پس از resolve DNS).
- قفل `concurrency group` مشترک بین workflowهای نویسنده (`v2collector-repository-writer`).

### نقاط ضعف و پیچیدگی
- **توابع بسیار بزرگ:** `quality.Run` (~۴۰۰ خط، `pipeline.go`)، `quality.WriteOutputs` (~۳۲۰ خط، `outputs.go`)، `app.Collect` (~۲۵۰ خط)، `site.builder.sections` (~۱۰۰ خط)، `cmd/v2collector/main.go` (۷۹۱ خط با منطق تکراری در `test*`).
- **کد تکراری:** `publicFetchConfig` در `app/collect.go` و `health/check.go`؛ منطق credential در `linkinfo.IdentityKey` و `ServerKey`؛ `loadConfigsFromDirectory`+`removeDuplicateConfigs` در `main.go` برای `test-configs` و `upload-cdn`؛ `Eligible`/`EligibleAll` در `state/candidates.go`.
- **کد مرده/بی‌استفاده:** `CandidateStore.EligibleAll`، `concurrency.BatchProcessor` و `SubmitWithContext` در مسیر تولید استفاده نمی‌شوند؛ `DiscoveryPolicy.QualifiedTarget` فقط اعتبارسنجی می‌شود؛ بلوک `"testing"` در `config/collector.json` به هیچ فیلدی نگاشت نمی‌شود (در `domain.CollectorSettings` وجود ندارد).
- **providerهای شبیه‌سازی‌شده:** در `internal/cdn/cdn.go`، `CloudflareProvider.Upload` و `S3Provider.Upload` هیچ آپلود واقعی انجام نمی‌دهند و فقط شناسه برمی‌گردانند (کامنت «In a real implementation…»).
- **مدیریت خطا:** در `Collect`، خطای `healthStore.Save` فقط چاپ می‌شود؛ خطای `mtproxy.WriteOutput` فقط چاپ می‌شود؛ `_ = os.WriteFile(index.json)` در `WriteOutputs` خطا را نادیده می‌گیرد.
- **Logging:** مسیر تولید از `fmt.Fprintln(os.Stderr, ...)` و `log.New(os.Stderr, "quality: ", 0)` استفاده می‌کند؛ پکیج `internal/logging` فقط در ابزارهای جانبی. ساختار یکسان لاگ وجود ندارد.
- **Configuration:** تنظیمات در JSON با `WithDefaults` در `domain/quality.go`؛ اعتبارسنجی نسبتاً کامل در `repository/settings.go`. بعضی ثابت‌ها hard-code هستند (همزمانی ۵/۱۰ در `Collect`، نرخ limiter ۵ و ۱۰، `maxDiscoveryBudget=150s`، `qualityReserve=9m`، MTProto `300` و `16`، `ChunkSize=500`).

### همزمانی (Goroutine/Channel)
- `Collect`: `WorkerPool(5)` برای کانال‌ها و `WorkerPool(10)` برای منابع؛ نتایج با `sync.Mutex` جمع و سپس **مرتب** می‌شوند (`sortResults`) تا خروجی قطعی باشد؛ `state.Store` بدون mutex است ولی فقط پس از اتمام pool و به‌صورت ترتیبی نوشته می‌شود.
- `validateCandidates`: دو pool (۵ و ۱۰)؛ `CandidateStore` mutex دارد؛ نوشتن فایل‌های `channels.csv`/`sources.json` زیر mutex.
- `quality.RunTestsWithExit`: N worker (`tester.concurrency=24`) روی یک channel بدون بافر؛ تغییر `store.Data.Records` زیر mutex.
- `mtproxy.CheckAll`: ۱۶ worker، حداکثر ۳۰۰ پروکسی، timeout ۶ ثانیه برای هر کدام.
- تست race در CI (`go test -race -count=1 ./...` در `validate.yml`) سبز است.

### HTTP Client، Timeout و Retry
- `fetch.DefaultConfig`: timeout کل ۲۵s، header ۱۰s، ۲ retry با تأخیر ۱s و ۲s، فقط برای 429/5xx/خطای شبکه، سقف بدنه ۸ MB، حداکثر ۳ redirect، redirect به غیر HTTPS رد می‌شود.
- `Limiter` یک ticker سراسری است (نه per-host)، با وجود کامنت «per-host politeness» در `Client.Get`.
- کلاینت‌های جداگانه با timeout خودشان: GeoIP (`15s`)، proxycheck (`20s`)، code search (`20s`)، IP lists، Cloudflare ranges.
- **فاز fetch (کانال‌ها + منابع) هیچ بودجه‌ی کلی ندارد**؛ فقط timeout تک‌درخواست. با رشد `sources.json` زمان این فاز رشد می‌کند (رجوع به `07-risks`).

### حافظه و فایل
- `configs.json` (~۴۱ MB) و `quality.json` (~۴۱ MB) کامل در حافظه بارگذاری و هر اجرا کامل بازنویسی می‌شوند (JSON فشرده، تک‌خطی).
- `Store.Upsert` زمان‌ها را به روز گرد می‌کند تا churn کاهش یابد.
- `ExtractDeep` محدودیت `maxDeepBlobs=200` و `maxDeepBlobBytes=2 MB` دارد.

### State
- چهار فایل state + health؛ همگی در مخزن خصوصی کامیت می‌شوند (`collect.yml` گام «Commit collector state»).
- `configs.json` و `quality.json` **خود مقادیر کانفیگ** را نگه می‌دارند (طراحی آگاهانه؛ `docs/PUBLIC-SPLIT.md`).

### بخش‌های با بیشترین ریسک خرابی
1. `quality.Run` + `WriteOutputs` (بزرگ، چندمرحله‌ای، وابسته به ۸+ سرویس بیرونی).
2. زمان‌بندی اجرا (`collect.yml` + `RunDeadline` + رشد منابع) — اجراهای ۰۴:۳۰ تا ۰۹:۳۰ امروز (تهران) به‌دلیل سقف قبلی ۱۶ دقیقه شکست خوردند.
3. `parser.detect/canonicalize` (پذیرش URLهای http/https دارای پورت به‌عنوان کانفیگ).
4. `deploy/publish-public.sh` + `commit-and-push.sh` (force-push و `rebase -X theirs`).
5. رشد بدون سقف `config/sources.json` از طریق promotion خودکار.
