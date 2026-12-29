# ۰۴ — فهرست قابلیت‌های واقعی (Feature Inventory)

## معیار وضعیت

- **Implemented & Verified:** کد خوانده شد، تست واحد مرتبط در `go test ./...` (اجرای محلی امروز) سبز است، **و** اثر آن در اجرای واقعی (لاگ Actions، مخزن عمومی یا سایت زنده) دیده شد.
- **Implemented but Not Verified:** کد کامل است (و گاهی تست دارد) ولی در این بررسی اثر واقعی آن در production دیده نشد (خاموش است یا در workflow اجرا نمی‌شود).
- **Partially Implemented:** بخشی از قابلیت کار می‌کند یا رفتار با نام/مستندات کاملاً منطبق نیست.
- **Not Implemented:** نام/تنظیم/مستند وجود دارد ولی کد واقعی ندارد.
- **Unknown:** قابل اثبات نبود.

«تست موجود» = نام فایل تست؛ «—» یعنی تست مستقیم یافت نشد.

## جدول

| قابلیت | وضعیت پیاده‌سازی | فایل‌های مرتبط | تست موجود | محدودیت |
|---|---|---|---|---|
| جمع‌آوری از پیش‌نمایش عمومی تلگرام (`t.me/s/`) | Implemented & Verified | `internal/provider/telegram.go` (`TelegramProvider.Fetch`)، `internal/app/collect.go` | `provider/telegram_history_test.go` | فقط صفحه‌ی اول (~۲۰ پست آخر) چون `extra_pages=0`؛ بدون API تلگرام؛ کانال خصوصی/بدون preview قابل خواندن نیست |
| خواندن صفحات قدیمی‌تر کانال (`?before=`) | Implemented but Not Verified | `telegram.go` (`SetHistory`، `olderPages`) | `telegram_history_test.go` | در تنظیمات فعلی خاموش (`quality.telegram.extra_pages=0`)؛ سقف ۳ صفحه |
| جمع‌آوری از لینک‌های اشتراک (متن/base64/deep) | Implemented & Verified | `internal/provider/subscription.go`، `internal/parser/*` | `provider/subscription_test.go`، `parser/*_test.go`، fuzz | فقط `https`؛ سقف بدنه ۸ MB |
| استخراج share-link و canonicalization با fingerprint SHA-256 | Implemented & Verified | `internal/parser/parser.go` (`Extract`، `Parse`، `canonicalize`) | `parser_test.go`، `deep_test.go`، `FuzzExtractDeep` | URLهای http/https دارای پورت به‌عنوان «کانفیگ» پذیرفته می‌شوند (R-02)؛ `rejected` شامل لینک‌های عادی وب است |
| رد کانفیگ‌های `allowInsecure` | Implemented & Verified | `parser.canonicalize`، `canonicalVMess` | `parser_test.go` | — |
| OpenVPN / WireGuard چندخطی / Argo | Partially Implemented | `parser.Extract` (بلوک‌ها) | — (مستقیم یافت نشد) | فقط با `keep_unknown=true` نگه داشته می‌شوند (اکنون false)؛ «parse» واقعی ندارد؛ regex‌های بلوک بسیار کلی‌اند |
| Dedupe در state (fingerprint) | Implemented & Verified | `internal/state/store.go` (`Upsert`) | `state/store_test.go`، `growth_test.go` | — |
| Dedupe هویتی (نادیده گرفتن remark) | Implemented & Verified | `internal/linkinfo/linkinfo.go` (`IdentityKey`، `UniqueLinks`)، `quality.Dedup` | `linkinfo_test.go`، `FuzzParse`، `quality/serverdedup_test.go` | فقط برای vless/vmess/trojan/ss/hysteria2/tuic (`tracked`) |
| Dedupe سرور (`ServerKey`) در tierها | Implemented & Verified | `linkinfo.ServerKey`، `quality/outputs.go` | `quality/serverdedup_test.go` | — |
| ردیابی منبع اشتراک با `src-<sha256[:10]>` (PR #46) | Implemented & Verified | `internal/domain/sourceid.go`، `app.Collect` | `domain/sourceid_test.go` | entryهای قدیمی هنوز کلید `subscription:` خالی دارند (در state: ۶۵٬۵۵۹ observation با کانال خالی) تا دوباره دیده شوند |
| کشف خودکار کانال/منبع + promotion | Implemented & Verified | `app.validateCandidates`، `state/candidates.go`، `provider/discovery.go` | `app/discovery_test.go`، `state/candidates*_test.go`، `provider/discovery_phase3_test.go` | **بدون سقف کل**: `sources.json` از ۲۸۰ به ۴۷۸ در ~۱۲ ساعت رسید (R-03)؛ سقف زمانی 150s |
| GitHub code search برای کشف منبع | Partially Implemented | `provider/codesearch.go`، `app.Collect` | — (مستقیم یافت نشد) | در آخرین اجرا «skipped: GitHub code search HTTP 429» (`reports/README.md` عمومی) |
| کشف fork‌های GitHub | Implemented but Not Verified | `provider/github.go` | — | `config/github.json` → `enabled=false` |
| Quarantine و probe روزانه‌ی منابع/کانال‌ها | Implemented & Verified | `internal/health/store.go` (`QuarantineReason`، `SkipScan`)، `app.quarantineFilter` | `health/quarantine_test.go` | در لاگ آخرین اجرا ۱۲ مورد «quarantine: skipping» |
| Health check کانال‌ها / منابع (workflowهای جدا) | Implemented & Verified | `health/check.go`، `channel-health.yml`، `source-health.yml` | `health/store_test.go` | `sources-health.md` عمومی هنوز از اجرای قدیمی (۱۵ منبع) است |
| Auto-disable کانال کم‌کیفیت + `reenable-channels` | Implemented & Verified | `quality/channels.go`، `repository.DisableChannels`، `ReenableAutoDisabled` | `repository/quality_channels_test.go`، `health/quality_test.go` | — |
| تست واقعی با Xray-core | Implemented & Verified | `internal/xray/*`، `quality.AutoProber` | `xray/*_test.go`، `quality/tester_test.go` | در CI؛ تست‌ها از سرور خارج ایران |
| تست Hysteria2/TUIC با sing-box | Implemented & Verified | `internal/singbox/singbox.go` | `singbox_test.go` | تعداد کم (working: hysteria2 20، tuic 1) |
| fallback با dialerهای Go خالص | Implemented & Verified | `internal/proxy/*` | `proxy/*_test.go`، `FuzzNewDialer` | پوشش ۶۸٪ |
| انتخاب ترتیب تست (working اول، نیمی از slotها، rare protocols) | Implemented & Verified | `quality.SelectForTestingWith` | `quality/tester_test.go` | فقط ~۳۰۰۰ از ~۵۳٬۶۰۰ کاندید در هر اجرا تست می‌شود |
| exit IP از داخل تونل | Implemented & Verified | `quality/exitip.go`، `exitPriority` | `quality/phase3_test.go`، `geoip_priority_test.go` | فقط 112/118 در اجرا؛ ۷۵۳ از ۳۸۰۰ working exit IP معلوم دارند |
| GeoIP (ip-api.com batch) | Implemented & Verified | `quality/ipintel.go` (`GeoClient`) | `quality/ipintel_test.go` | HTTP بدون TLS؛ سقف ۱۰ batch (۱۰۰۰ IP) در هر اجرا؛ backlog گزارش‌شده توسط کاربر (در آخرین `quality.md` یادداشت backlog نبود) |
| DNSBL (clean IP) | Implemented & Verified | `ipintel.go` (`DNSBLChecker`) | `ipintel_test.go` | ۴ zone؛ از runner آمریکا |
| فهرست‌های عمومی X4BNet دیتاسنتر/VPN (PR #41) | Implemented & Verified | `quality/iplists.go` | `quality/iplists_test.go` | لاگ: datacenter=34280 ranges، vpn=7212 ranges |
| طبقه‌بندی residential | Implemented & Verified | `quality/residential.go` (`Classify`)، `writeResidential` | `quality/phase3_test.go` | پایه‌ی ip-api (طبقه‌بندی «نه hosting و نه proxy» = خانگی) تقریبی است؛ ۱۹ کانفیگ |
| AI readiness (ChatGPT/OpenAI/Claude/Gemini) | Implemented & Verified | `quality/aicheck.go` | `quality/phase3_test.go` | فقط درخواست ناشناس؛ ۱۰۰ در اجرا |
| سطح strict | Implemented & Verified (خروجی خالی) | `rank` در `pipeline.go`، `writeStrict` | `quality/phase3_test.go`، `riskcheck_test.go` | خروجی واقعی **۰** کانفیگ؛ `StrictBase` هیچ کاندیدی نداشت، پس risk lookup هم ۰ بود |
| proxycheck.io risk verdict (PR #44/#45) | Implemented & Verified | `quality/riskcheck.go`، `pipeline.go` | `quality/riskcheck_test.go` | در اجرای 52480668305 لاگ `risk check: candidates=5 looked_up=5` (هر ۵ رد شدند)؛ در اجراهای بعدی candidates=0؛ بدون `PROXYCHECK_API_KEY` ۹۰/روز |
| بودجه‌ی زمانی اجرا (PR #43/#45) | Implemented & Verified | `app.RunDeadline`، `discoveryBudget`، `quality.NetBudget` | `app/budget_test.go` | فاز fetch بدون بودجه (R-05)؛ `NetBudget` حداقل ۱ دقیقه حتی پس از deadline |
| best_50 / best_200 متوازن | Implemented & Verified | `quality/balance.go`، `outputs.go` | `quality/balance_test.go` | سهم trojan/tuic به‌دلیل کمبود پر نمی‌شود (یادداشت در `quality.md`) |
| tierهای iran / fast / secure / light / low_ping | Implemented & Verified | `quality/iran.go`، `tiers.go`، `outputs.go` | `quality/iran_test.go`، `tiers_test.go` | «iran» برآورد از شکل کانفیگ است، نه اندازه‌گیری داخل ایران |
| working + chunks + protocols + countries | Implemented & Verified | `outputs.go` | `quality/pipeline_test.go`، `site/chunksize_test.go` | — |
| `output/split/` (همه‌ی کاندیدهای ۲۴ساعت، تست‌شده یا نه) | Implemented & Verified | `outputs.go` | `quality/pipeline_test.go` | در سایت/README لینک نمی‌شود؛ با `working/` و `temporary/` هم‌پوشانی دارد (مورد شناخته‌شده‌ی «split duplicates») |
| clean_ip | Implemented & Verified | `outputs.go` | `pipeline_test.go` | شامل IPهای دیتاسنتر |
| CDN clean IP (Cloudflare) | Implemented & Verified | `internal/cdnscan`، `quality/cdnclean.go` | `cdnscan_test.go`، `quality/cdnclean_test.go` | اسکن از خارج ایران؛ ۲۰ IP |
| پروفایل Clash/sing-box + اعتبارسنجی با باینری واقعی | Implemented & Verified | `internal/clientfmt`، `quality/validate.go` | `clientfmt_test.go` | بدون mihomo/sing-box، بدون اعتبارسنجی منتشر می‌شود |
| MTProto: استخراج، handshake واقعی، خروجی | Implemented & Verified | `internal/mtproxy/*` | `mtproxy_test.go`، `site/mtproto_test.go` | حداکثر ۳۰۰ تست در اجرا (۷۷۴ یافت‌شده) |
| آرشیو روزانه و rolling | Implemented & Verified | `internal/output/archive.go`، `app.rollover` | `output/snapshot_test.go`، `app/prune_test.go` | به Restore از مخزن عمومی وابسته است؛ ۲۸ روز در مخزن عمومی |
| انتشار orphan به مخزن عمومی | Implemented & Verified | `deploy/publish-public.sh` | `bash -n` در CI | force-push؛ تاریخچه‌ی عمومی وجود ندارد |
| safety net انتشار (عدم نشت سورس/لینک خصوصی) | Implemented & Verified | `publish-public.sh` | `userreport`/`site` tests (لینک مخزن خصوصی) | URL منابع/کانفیگ‌های http(s) را بررسی نمی‌کند |
| سایت استاتیک فارسی (جستجو، فیلتر، QR، نقشه، import یک‌لمسی) | Implemented & Verified | `internal/site/*`، `internal/qr` | `site/*_test.go`، `qr_test.go` | import یک‌لمسی از URL Pages است (هدرهای profile اعمال نمی‌شود) |
| دیپلوی Cloudflare (Static Assets) | Implemented & Verified | گام آخر `collect.yml` | — | `wrangler@4` با نسخه‌ی شناور؛ `CLOUDFLARE_ACCOUNT_ID` تنظیم نشده ولی deploy موفق بود |
| `_headers` برای `/sub/*` | Implemented & Verified | `site.HeadersFile` | `site_test.go` | فقط روی Cloudflare؛ Pages نادیده می‌گیرد |
| README عمومی و `reports/README.md` | Implemented & Verified | `internal/userreport` | `userreport_test.go` | تا ۱۰ URL منبع شکست‌خورده را در گزارش عمومی چاپ می‌کند (R-07) |
| `index.json` خلاصه‌ی ماشینی | Implemented & Verified | `outputs.go` | `pipeline_test.go` | خطای نوشتن نادیده گرفته می‌شود |
| زمان‌بند خارجی Cloudflare Worker | Implemented & Verified (رفتار) / Unknown (نسخه) | `deploy/cloudflare-worker/*` | — | endpoint زنده پاسخ می‌دهد؛ نسخه‌ی دیپلوی‌شده و انقضای PAT نامعلوم |
| Freshness watchdog | Implemented & Verified | `.github/workflows/freshness-watchdog.yml` | — | اجراهای موفق در فهرست runs؛ آستانه ۵۰ دقیقه |
| پست Top configs در تلگرام | Implemented but Not Verified | `quality/post.go`، `notification` | `notification/notifier_test.go` | خاموش (`telegram_post.enabled=false`) |
| داشبورد وب محلی با توکن و rate limit | Implemented & Verified (در CI داکر) | `internal/web/*`، `web/` | `web/security_test.go`، `reports_test.go`، job داکر | در production استفاده نمی‌شود؛ `/api/test` اتصال به مقصد دلخواه را مجاز می‌کند (نیازمند بررسی) |
| دستورهای `test-configs`/`test-subscription`/`test-file`/`test-manual` | Implemented but Not Verified | `internal/tester/*`، `main.go` | `tester/config_test.go` (پوشش ۱۴٪) | در هیچ workflowی اجرا نمی‌شوند |
| `compare` گزارش‌ها | Implemented but Not Verified | `internal/compare` | `compare_test.go`، `time_test.go` | فقط ابزار دستی |
| `update` (پایش اشتراک‌ها) | Implemented but Not Verified | `internal/updater` | `updater_test.go`، `hash_test.go` | فایل `config/notifiers.json` وجود ندارد → Nop notifier |
| `upload-cdn` — provider `local` / `github` | Implemented but Not Verified | `internal/cdn/cdn.go` | `cdn_test.go` (پوشش ۲٪) | استفاده نمی‌شود |
| `upload-cdn` — provider `cloudflare` / `s3` | Not Implemented | `cdn.go` (`CloudflareProvider.Upload`، `S3Provider.Upload`) | — | فقط شبیه‌سازی: لاگ می‌کند و موفق برمی‌گرداند بدون آپلود |
| بلوک تنظیمات `"testing"` در `collector.json` | Not Implemented | `config/collector.json` | — | هیچ فیلد Go به آن نگاشت نمی‌شود |
| `discovery.qualified_target` | Not Implemented | `domain.DiscoveryPolicy` | — | فقط اعتبارسنجی `>=1`؛ هیچ استفاده |
| Docker image (web) | Implemented & Verified (CI) | `Dockerfile`، job `docker` در `validate.yml` | job CI | push نمی‌شود؛ اسکن آسیب‌پذیری ایمیج ندارد |
| تست از داخل ایران | Not Implemented | — | — | همه‌ی تست‌ها از runnerهای GitHub (centralus/Azure در لاگ) |
