# ۰۹ — واژه‌نامه‌ی پروژه (Project Glossary)

> برای هر اصطلاح، محل تعریف در کد آمده است. نام پروتکل‌ها بدون نوشتن هیچ لینک کانفیگ آورده شده‌اند.

## ۱. اجزا و سرویس‌ها

| اصطلاح | تعریف | محل |
|---|---|---|
| **Collector / `v2collector`** | باینری CLI پروژه | `cmd/v2collector/main.go` |
| **Collect** | یک اجرای کامل: fetch → discovery → state → snapshot → MTProto → quality → گزارش‌ها | `app.Collect` |
| **Quality phase / فاز ۲** | تست واقعی، امتیازدهی، GeoIP، طبقه‌بندی و خروجی‌های کیفی | `quality.Run` |
| **Phase 3** | در لاگ/کد: exit IP، residential، AI check، strict (خط `phase3:` در خروجی CLI) | `main.printQuality` |
| **مخزن خصوصی / Source repo** | `ramin00542/GO_V2rayCollector_V2` | — |
| **مخزن عمومی / Public repo** | `ramin00542/v2ray-configs`؛ قابل تغییر با `PUBLIC_REPO` | `site.DefaultRepository` |
| **Public split** | جداسازی سورس/state (خصوصی) از خروجی‌ها (عمومی) | `docs/PUBLIC-SPLIT.md` |
| **Orphan publish** | انتشار هر بار به‌صورت یک کامیت بدون parent با force-push | `deploy/publish-public.sh` |
| **Restore** | کپی `output/`، `reports/`، `archive/` از مخزن عمومی در ابتدای اجرا | گام workflow در `collect.yml` |
| **Scheduler Worker** | Worker کلودفلر `v2collector-scheduler` که Collect را dispatch می‌کند | `deploy/cloudflare-worker/worker.js` |
| **Site Worker** | Worker کلودفلر `v2collector` با Static Assets که سایت را سرو می‌کند | گام Deploy در `collect.yml` |
| **Freshness watchdog** | workflow پشتیبان که در صورت کهنگی بیش از ۵۰ دقیقه Collect را اجرا می‌کند | `.github/workflows/freshness-watchdog.yml` |
| **Dashboard (web)** | سرور HTTP محلی با توکن (`V2C_WEB_TOKEN`) — نه سایت عمومی | `internal/web` |

## ۲. منبع‌ها و کشف

| اصطلاح | تعریف | محل |
|---|---|---|
| **Channel** | کانال عمومی تلگرام؛ در `channels.csv`؛ نام نرمال‌شده (حروف کوچک، `[a-z0-9_]`، ≤۶۴) | `domain.Channel`، `domain.NormalizeChannelName` |
| **Source** | لینک اشتراک HTTPS؛ `kind` = `subscription` یا `github_fork` | `domain.Source`، `repository.LoadSources` |
| **SourceKind** | `telegram`، `subscription`، `github_fork` | `domain/model.go` |
| **Source ID** | `src-` + ۱۰ رقم hex اول SHA-256 URL؛ در observationها به‌جای URL | `domain.SourceID` (PR #46) |
| **Observation** | دیده شدن یک کانفیگ در یک منبع؛ کلید `<kind>:<channel-or-srcid>` | `state.Observation` |
| **Candidate** | کانال یا منبع کشف‌شده که هنوز اضافه نشده؛ شناسه `channel:<name>` یا `source:<url>` | `state.Candidate` |
| **Candidate status** | `pending`، `qualified`، `promoted`، `no_config`، `not_found`، `unknown_error`، `expired` | `state/candidates.go` |
| **Promotion** | افزودن خودکار کاندید به `channels.csv`/`sources.json` پس از `promotion_success_count` موفقیت با فاصله‌ی `promotion_min_interval_hours` | `CandidateStore.Result`، `repository.AddChannel/AddSource` |
| **Rare yield** | تعداد کانفیگ‌های Trojan/Hysteria2/TUIC یک کاندید؛ اولویت صف را بالا می‌برد | `app.rareYield`، `state.score` |
| **Mentions** | کشف کانال از `@username` داخل متن پست | `provider.DiscoverMentions` |
| **Code search** | کشف منبع از GitHub code search با یک query چرخشی | `provider.CodeSearcher`، `PickQuery` |
| **Health status** | `active`، `inactive_no_config`، `not_found`، `unknown_error`، `dormant` | `health.Status` |
| **Quarantine** | رد شدن یک منبع/کانال از اسکن هر اجرا (۵ شکست پیاپی، یا «مرده» بیش از ۷ روز، یا ≥۱۵ تست بدون working) و probe روزانه | `health.Record.QuarantineReason`، `SkipScan` |
| **Dormant** | بدون موفقیت در `dormant_after_days=365` روز | `health.ShouldDormant` |
| **Auto-disable** | غیرفعال کردن کانال کم‌کیفیت با یادداشت `auto-disabled:low-quality` | `repository.DisableChannels`، `quality.ChannelsToDisable` |

## ۳. کانفیگ و پروتکل

| اصطلاح | تعریف | محل |
|---|---|---|
| **Config / share-link** | یک لینک پروکسی تک‌خطی (یا بلوک چندخطی برای OpenVPN/WireGuard/Argo) | `domain.ParsedConfig` |
| **پروتکل‌های رجیستری** | vmess، vless، trojan، shadowsocks، shadowsocksr، hysteria، hysteria2، tuic، wireguard، warp، socks، socks5، http، https، mtproto، telegram_socks، ssh، openvpn، naiveproxy، brook، argo، slipnet، invizible، unknown | `domain/protocol.go` |
| **Tracked protocols** | پروتکل‌هایی که quality دنبال می‌کند: vless، vmess، trojan، shadowsocks، hysteria2، tuic | `quality.tracked` |
| **Probeable** | قابل تست با Xray/dialer Go: vless، vmess، trojan، shadowsocks (hysteria2/tuic فقط با sing-box) | `quality.Probeable`، `AutoProber.Testable` |
| **VPN protocol** | پروتکل‌هایی که وارد `*_all.txt` می‌شوند (نه http/socks/mtproto) | `output.isVPNProtocol` |
| **Telegram proxy** | MTProto و Telegram SOCKS؛ در `telegram-proxies/` | `ProtocolInfo.TelegramProxy` |
| **Canonical** | شکل نرمال‌شده‌ی لینک (حذف remark، lowercase، query مرتب) | `parser.canonicalize` |
| **Fingerprint** | SHA-256 شکل canonical؛ کلید `configs.json` | `parser.Parse` |
| **Identity key** | protocol، server، port، credential، network، path/serviceName، sni، security — بدون remark | `linkinfo.Info.IdentityKey` |
| **Server key** | host + port + credential (+ Host/SNI برای CDN)؛ برای یکتا کردن tierها | `linkinfo.Info.ServerKey` |
| **keep_unknown** | نگه داشتن پروتکل ناشناخته/بلوک‌های چندخطی (اکنون false) | `OutputPolicy.KeepUnknown` |
| **Rejected** | کاندید رد شده در parse (شامل لینک‌های عادی وب بدون پورت) | `parser.Rejection` |
| **MTProxy / MTProto proxy** | پروکسی تلگرام (server، port، secret)؛ تست با handshake واقعی | `domain.MTProxy`، `mtproxy.Check` |

## ۴. تست و کیفیت

| اصطلاح | تعریف | محل |
|---|---|---|
| **Prober / AutoProber** | موتور تست: Xray → fallback dialer Go؛ sing-box برای QUIC | `quality.AutoProber`، `NewProber` |
| **Tester mode** | `auto`، `xray`، `native` | `quality.tester.mode` |
| **Probe URL** | آدرس‌های `generate_204` برای تست اتصال | `quality.tester.probe_urls` |
| **Working** | آخرین تست موفق، ≤ `working_max_age_hours` (۶) و حذف‌نشده | `quality.Record.Working` |
| **Removed** | پس از `remove_after_failures` (۳) شکست پیاپی؛ تست مجدد پس از ۲۴ ساعت | `Record.AddResult` |
| **Score** | 0.55×نرخ موفقیت + 0.25×امتیاز تأخیر + 0.20×تازگی (۰ تا ۱) | `Record.Score` |
| **Stable** | حداقل `min_tests` نتیجه، همه‌ی `min_tests` آخر موفق، و نرخ کل ≥ `min_success_rate` | `quality.Stable` |
| **Exit IP** | IP خروجی دیده‌شده از داخل تونل (trace/ipify) | `quality.ExitDetector` |
| **Reputation IP** | exit IP (اگر معلوم و تازه) وگرنه IP سرور | `Record.ReputationIP`، `rank` |
| **GeoIP** | کشور/ISP/AS/proxy/hosting/mobile از ip-api.com | `quality.GeoClient` |
| **DNSBL** | فهرست‌های سیاه DNS؛ «complete» یعنی همه‌ی zoneهای کارا جواب دادند | `quality.DNSBLChecker` |
| **IP lists** | فهرست‌های عمومی X4BNet دیتاسنتر و VPN | `quality.IPLists` |
| **Class** | `residential`، `datacenter`، `flagged`، `unknown` | `quality.Classify` |
| **Clean** | working + GeoOK + بدون proxy flag + نه در VPN list + DNSBL کامل بدون listing (دیتاسنتر مجاز) | `rank` |
| **Residential** | Clean-ish با exit IP از کلاس residential (و DNSBL کامل در صورت `require_dnsbl`) | `rank` |
| **AI OK** | هیچ probe «region blocked» نگفت و حداقل `min_ok` probe ok بود | `quality/aicheck.go` |
| **Strict (💎)** | residential + clean + AI همه‌ی probeها ok + نه در فهرست datacenter/VPN + stable + risk check قبول | `rank`، `writeStrict` |
| **Risk check** | proxycheck.io: نوع Residential/Wireless، بدون VPN/proxy/attack، risk ≤ ۳۳ | `quality/riskcheck.go` |
| **Run budget / Run deadline** | `V2C_RUN_BUDGET_SECONDS` (۱۰۸۰)؛ زمان پایان مجاز کل اجرا | `app.RunDeadline` |
| **Discovery budget** | ≤۱۵۰ ثانیه و فقط اگر بیش از `qualityReserve` (۹ دقیقه) تا deadline مانده باشد | `app.discoveryBudget` |
| **Net budget** | بودجه‌ی شبکه‌ی quality = min(`total_budget_seconds`=720، deadline − 90s)، حداقل ۶۰s | `quality.NetBudget` |
| **Write margin** | ۹۰ ثانیه‌ی ذخیره برای نوشتن خروجی‌ها | `quality.writeMargin` |

## ۵. خروجی‌ها و tierها

| اصطلاح | تعریف | محل |
|---|---|---|
| **temporary** | خروجی خام روز جاری UTC (تست‌نشده) | `output.Publish` |
| **archive/daily** | snapshot روزانه، نگه‌داری ۳۰ روز | `output.PublishDaily`، `PruneDaily` |
| **archive/all** | rolling هفت‌روزه | `output.PublishRolling` |
| **best_N** | N کانفیگ برتر با سهم متوازن پروتکل‌ها (`best_sizes` = ۵۰، ۲۰۰) | `quality.BalancedTop` |
| **Balance / min_share / max_share** | سهم حداقل/حداکثر هر پروتکل در best | `quality.best_balance` |
| **fast** | تأخیر ≤ ۲۵۰ms و Score ≥ ۰٫۵۵ | `quality.FastTop` |
| **secure** | فقط Reality یا TLS قابل‌بررسی، بدون allowInsecure | `quality.SecureEligible`، `SecureTop` |
| **iran** | برآورد احتمال دسترسی از داخل ایران از روی شکل کانفیگ (`IranScore` ≥ ۶۰) | `quality/iran.go` |
| **light** | ۲۰ کانفیگ برتر متوازن | `WriteOutputs` |
| **low_ping** | ۱۰۰ کانفیگ با کمترین تأخیر | `low_ping_size` |
| **working** | همه‌ی working + `chunks/subN` (۵۰۰تایی) + protocols + countries | `WriteOutputs` |
| **split** | همه‌ی کاندیدهای ۲۴ ساعت اخیر (تست‌شده یا نشده) به تفکیک پروتکل/کشور | `WriteOutputs` |
| **clean_ip** | کانفیگ‌های Clean و جدول IPها | `WriteOutputs` |
| **cdn_clean** | آی‌پی‌های سریع Cloudflare و variantهای کانفیگ‌های CDN روی آن‌ها | `cdnscan`، `quality.RunCDNClean` |
| **clash / singbox** | پروفایل‌های کلاینت معتبرسازی‌شده با mihomo/sing-box | `clientfmt`، `quality/validate.go` |
| **index.json** | خلاصه‌ی ماشینی هر اجرا | `WriteOutputs` |
| **top.json** | ۲۰ کانفیگ working با بالاترین امتیاز (link، country، protocol، latency_ms، score) برای جدول سایت | `WriteOutputs` |
| **`_base64.txt`** | نسخه‌ی اشتراک base64 همان فهرست | `dirWriter.subscription` |
| **Mirror** | سه نشانی هر فایل: raw، jsDelivr، Pages | `site.builder.link` |
| **One-tap import** | لینک‌های `hiddify`/`v2rayng`/`streisand`/`clash`/`sing-box` برای افزودن اشتراک | `site.ImportLinks` |
| **`_headers`** | هدرهای Cloudflare برای `/sub/*` (profile-title، update interval، CORS) | `site.HeadersFile` |

## ۶. CI و عملیات

| اصطلاح | تعریف |
|---|---|
| **Repository writer group** | گروه concurrency مشترک `v2collector-repository-writer` بین Collect و دو workflow health |
| **commit-and-push.sh** | کامیت مسیرهای داده‌شده و push با ۵ تلاش و `rebase -X theirs` |
| **Validate project** | گام اعتبارسنجی داخل `collect.yml` (gofmt، vet، test، build، check-config) |
| **Safety nets** | دو چک در `publish-public.sh`: نبود فایل Go/state/config و نبود لینک به مخزن خصوصی |
