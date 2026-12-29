# ۰۳ — جریان داده (Data Flow): از Telegram تا GitHub و Website

> همه‌ی مراحل با سورس `origin/main` @ `0d68c14` تطبیق داده شده‌اند. مسیرها نسبت به ریشه‌ی مخزن‌اند.

## ۱. نمودار معماری

```mermaid
flowchart TD
  subgraph CF["Cloudflare"]
    SCH["Worker v2collector-scheduler<br/>deploy/cloudflare-worker/worker.js<br/>Cron */20 (UTC)"]
    SITECF["Worker v2collector (Static Assets)<br/>v2collector.ramin0057.workers.dev"]
  end

  subgraph GH["GitHub (private) ramin00542/GO_V2rayCollector_V2"]
    WF["collect.yml<br/>workflow_dispatch + cron 7,27,47"]
    WD["freshness-watchdog.yml<br/>cron 13,43"]
    STATE[("data/state/*.json<br/>config/channels.csv<br/>config/sources.json")]
  end

  subgraph RUN["Runner: v2collector collect (app.Collect)"]
    LOAD["repository.Load* + state.Open<br/>health.Open + quarantineFilter"]
    TG["provider.TelegramProvider.Fetch<br/>GET https://t.me/s/NAME"]
    SUB["provider.SubscriptionProvider.Fetch<br/>GET source URL"]
    PARSE["parser.Extract / ExtractDeep / DecodeBase64Text<br/>canonicalize + SHA-256 fingerprint"]
    UPS["state.Store.Upsert (dedupe by fingerprint)"]
    DISC["observer -> CandidateStore.Observe<br/>validateCandidates -> AddChannel/AddSource"]
    CS["CodeSearcher.Search (GitHub API)"]
    SNAP["output.Publish / PublishRolling / PublishDaily<br/>output/temporary, archive/"]
    MTP["mtproxy.CheckAll + WriteOutput<br/>output/mtproto"]
    Q["quality.Run<br/>Dedup(IdentityKey) -> tests -> exit IP -> DNS -> GeoIP -> IP lists -> DNSBL -> AI -> rank -> risk -> WriteOutputs -> CDN clean -> channel scoring"]
    REP["report.Write + userreport.Write<br/>reports/"]
  end

  subgraph EXT["External services"]
    XR["Xray-core / sing-box / mihomo (binaries)"]
    IPAPI["ip-api.com/batch (HTTP)"]
    DNSBL["DNSBL zones (DNS)"]
    X4B["X4BNet lists (raw.githubusercontent)"]
    PC["proxycheck.io v2"]
    CFR["cloudflare.com/ips-v4"]
    AI["chatgpt/openai/claude/gemini probes"]
    MTL["2 public MTProto lists"]
  end

  subgraph PUB["GitHub (public) ramin00542/v2ray-configs"]
    PUBREPO[("output/ reports/ archive/<br/>index.html sub/ qr/ _headers README.md<br/>single orphan commit")]
    PAGES["GitHub Pages<br/>ramin00542.github.io/v2ray-configs"]
  end

  USER(("User / VPN client"))

  SCH -- "POST workflow_dispatch (PAT)" --> WF
  WD -- "gh workflow run" --> WF
  WF -- "Restore: git clone --depth 1" --> PUBREPO
  WF --> LOAD
  STATE --> LOAD
  LOAD --> TG
  LOAD --> SUB
  TG --> PARSE
  SUB --> PARSE
  PARSE --> UPS
  TG --> DISC
  SUB --> DISC
  CS --> DISC
  UPS --> SNAP
  TG --> MTP
  SUB --> MTP
  MTL --> MTP
  UPS --> Q
  XR --> Q
  IPAPI --> Q
  DNSBL --> Q
  X4B --> Q
  PC --> Q
  CFR --> Q
  AI --> Q
  Q --> REP
  SNAP --> REP
  UPS -- "commit-and-push.sh" --> STATE
  DISC -- "commit-and-push.sh" --> STATE
  REP -- "deploy/publish-public.sh (force-push)" --> PUBREPO
  PUBREPO --> PAGES
  REP -- "build-site + wrangler@4 deploy" --> SITECF
  USER --> SITECF
  USER --> PAGES
  USER -- "raw / jsDelivr" --> PUBREPO
```

## ۲. توالی زمانی یک اجرای Collect (از لاگ اجرای 52486813485)

| ترتیب | فاز | مدت مشاهده‌شده | کنترل زمان |
|---|---|---|---|
| 1 | setup + Validate + Restore + نصب باینری‌ها | ~۱ دقیقه | timeout هر گام |
| 2 | fetch (کانال‌ها + منابع + code search) | 4m53s | **بدون بودجه‌ی کلی**؛ فقط timeout درخواست |
| 3 | discovery | 2m33s | `discoveryBudget` (≤150s، و فقط اگر بیش از `qualityReserve=9m` تا deadline مانده باشد) |
| 4 | ذخیره state + snapshot + MTProto | 24s برای MTProto | MTProto: ۳۰۰ پروکسی، ۶s هرکدام، ۱۶ worker |
| 5 | quality | ~۸–۹ دقیقه | `NetBudget(720s, deadline)` → در این اجرا 8m39s؛ تست‌ها `budget_seconds=480` |
| 6 | گزارش‌ها، commit state، publish، deploy | ~۰٫۶ دقیقه | timeout گام‌ها |

## ۳. جزئیات هر مرحله

### مرحله ۱ — شناسایی و خواندن منابع تلگرامی
- **مسئول:** `repository.LoadChannels` (`internal/repository/channels.go`) → `app.quarantineFilter` (`internal/app/collect.go`) → `provider.TelegramProvider.Fetch` (`internal/provider/telegram.go`).
- **ورودی:** `config/channels.csv` (ستون‌های `url,enabled,note`)، `data/state/health.json`.
- **خروجی:** `[]domain.ProviderResult` با `Configs`، `Discovered`، `MTProxies`، `HTTPStatus`، `BytesRead`.
- **روش:** GET روی `https://t.me/s/<name>` (فقط صفحه‌ی اول؛ چون `quality.telegram.extra_pages=0`، صفحه‌های قدیمی‌تر با `?before=` خوانده نمی‌شوند؛ حداکثر ۳). همزمانی ۵ (`WorkerPool(5)`)، Limiter سراسری ۵ درخواست/ثانیه.
- **منابع جدید:** از لینک‌های `t.me/...` و (با `discovery.mentions=true`) از `@mention`های داخل متن پست (`DiscoverPublicLinks`، `DiscoverMentions` در `internal/provider/discovery.go`).
- **خطاها:** HTTP غیر 2xx، timeout، 429، بدنه > ۸ MB، آدرس غیرعمومی (`ErrNonPublicAddress`).
- **رفتار هنگام شکست:** `recordError` خطا را در نتیجه ثبت می‌کند؛ اجرا ادامه می‌یابد؛ `health.Classify` وضعیت را `not_found`/`unknown_error` می‌کند.
- **بازیابی:** retry نمایی (۲ بار) در `fetch.Client.Get`؛ quarantine پس از ۵ شکست پیاپی یا «مرده»؛ probe روزانه (`health.Record.SkipScan`)؛ workflow روزانه‌ی `channel-health.yml` و دستور `revive-channels`.

### مرحله ۲ — دریافت پیام‌ها/محتوای اشتراک
- **مسئول:** `provider.SubscriptionProvider.Fetch` (`internal/provider/subscription.go`)؛ اختیاری `provider.GitHubDiscoverer.Discover` (غیرفعال: `config/github.json` → `enabled=false`).
- **ورودی:** `config/sources.json` (فقط `https`، fragment حذف، `kind` = `subscription` یا `github_fork`).
- **خروجی:** `ProviderResult` مثل بالا.
- **روش:** همزمانی ۱۰، Limiter سراسری ۱۰/ثانیه. اول `parser.Extract` روی متن خام؛ اگر صفر بود، دیکد base64 کل بدنه (`parser.DecodeBase64Text`)؛ سپس `parser.ExtractDeep` فقط کانفیگ‌های اضافه را می‌افزاید.
- **خطا/بازیابی:** مثل مرحله ۱؛ health و quarantine برای منابع با کلید URL؛ workflow هفتگی `source-health.yml`.

### مرحله ۳ — استخراج لینک‌ها و کانفیگ‌ها
- **مسئول:** `parser.Extract`، `parser.ExtractDeep` (`internal/parser/parser.go`، `deep.go`)؛ `mtproxy.Extract` (`internal/mtproxy/mtproxy.go`).
- **روش:** `html.UnescapeString` → بلوک‌های Argo/OpenVPN/WireGuard (فقط با `keep_unknown=true` نگه داشته می‌شوند؛ اکنون `false`) → regex `uriCandidate` برای schemeهای vmess، vless، trojan، ssr، ss، hysteria2، hysteria، hy2، tuic، wireguard، warp، slipnet، brook، naive، ssh، socks5، socks، http، https، tg، mtproto، openvpn، naiveproxy، argo. `ExtractDeep` به‌علاوه: محتوای `<code>/<pre>`، blobهای base64 با طول ≥۶۰ (حداکثر ۲۰۰ blob و ۲ MB).
- **خروجی:** `[]domain.ParsedConfig` + `[]parser.Rejection`.
- **نکته‌ی تأییدشده:** هر URL `http`/`https` که **پورت صریح** داشته باشد به‌عنوان کانفیگ پروتکل `http`/`https` پذیرفته می‌شود (`detect` → `canonicalize` → `validatePort`). URLهای بدون پورت با خطای «missing port» رد می‌شوند و در شمارنده‌ی `rejected` می‌آیند (توضیح بخش بزرگی از ۳۶٬۵۹۰ رد در هر اجرا). رجوع به `07-risks` (R-02).

### مرحله ۴ — Parse و نرمال‌سازی
- **مسئول:** `parser.Parse`، `detect`، `canonicalize`، `canonicalVMess`، `canonicalTelegramProxy`.
- **روش:** حداکثر طول ۶۴ KB؛ برای URLها: حذف `remarks/remark/ps/name`، lowercase کردن scheme و host، حذف fragment، مرتب‌سازی query؛ برای VMess: دیکد base64 JSON و ساخت رشته‌ی کلیدهای `add,port,id,aid,net,type,host,path,tls,sni,alpn,fp`. Fingerprint = `sha256(canonical)`.
- **رد:** نبود host، پورت نامعتبر، `allowInsecure/insecure` truthy، VMess بدون `add/port/id`، MTProto بدون secret.
- **شکست:** فقط به `rejected` اضافه می‌شود.

### مرحله ۵ — اعتبارسنجی
سه لایه:
1. **نحوی** (مرحله ۴).
2. **کاندیدهای کشف‌شده** (`app.validateCandidates`): کانال/منبع جدید با fetch واقعی بررسی می‌شود؛ `candidateStatus` حداقل ۱ کانفیگ برای کانال و `source_min_configs=3` برای منبع؛ پس از `promotion_success_count=3` موفقیت با فاصله‌ی حداقل ۶ ساعت → `AddChannel`/`AddSource` (فایل‌های `config/` تغییر می‌کنند). بودجه: ۲۰۰ کاندید از هر نوع، و زمان `discoveryBudget`.
3. **اتصال واقعی** (فاز quality، مرحله‌ی ۸ پایین): `quality.RunTestsWithExit` با `AutoProber.ProbeTunnel` (Xray → fallback dialer Go؛ sing-box برای Hysteria2/TUIC)، درخواست به `generate_204` (`quality.tester.probe_urls`).
- **شکست:** نتیجه‌ی ناموفق در تاریخچه‌ی رکورد؛ پس از ۳ شکست پیاپی `RemovedAt` و تست مجدد پس از ۲۴ ساعت (`history.remove_after_failures`، `retest_removed_after_hours`). اگر بودجه تمام شود، شمارش `Skipped` و نه شکست.

### مرحله ۶ — تشخیص تکراری‌ها
چهار سطح، با کلیدهای متفاوت:
| سطح | کلید | محل |
|---|---|---|
| state | `Fingerprint` = SHA-256 شکل canonical | `state.Store.Upsert` (`internal/state/store.go`) |
| داخل یک fetch | Fingerprint | `TelegramProvider.Fetch` (map `seen`)، `parser.Extract` |
| quality | `linkinfo.Info.IdentityKey()` = protocol,server,port,credential,network,path/serviceName,sni,security (remark نادیده) | `quality.Dedup` (`internal/quality/tester.go`)، `linkinfo.UniqueLinks` در همه‌ی فایل‌های خروجی |
| tierهای منتخب | `linkinfo.Info.ServerKey()` (host+port+credential و برای CDN host) | `WriteOutputs` در `internal/quality/outputs.go` |
- `output/temporary` نیز `linkinfo.UniqueLinks` را روی هر فایل اعمال می‌کند (`output.writeSnapshot`).
- MTProto: `domain.MTProxy.Key()` = server:port:secret (`mtproxy.Dedupe`).

### مرحله ۷ — کشور و اطلاعات IP
- **مسئول:** `quality.IntelStore.ResolveHosts` (DNS، ۹۰s)، `quality.GeoClient.Lookup` (ip-api.com batch، **HTTP بدون TLS**، ۱۰۰ IP در هر batch، حداکثر `max_batches_per_run=10`، فاصله ۴s، سقف ۲ دقیقه)، `ExitDetector.Detect` (از داخل تونل: `cloudflare.com/cdn-cgi/trace` و `api.ipify.org`؛ حداکثر ۸۰۰ در اجرا، TTL ۱۲ ساعت)، `FetchRanges` (X4BNet datacenter/VPN)، `DNSBLChecker` (۴ zone، ۱۵۰۰ms، حداکثر ۵۰۰ IP)، `RiskClient.Lookup` (proxycheck.io).
- **ورودی:** server هر رکورد، exit IP، cache در `data/state/ipintel.json` (TTL GeoIP ۱۶۸ ساعت؛ prune پس از ۳۰ روز).
- **خروجی:** `IPInfo` (Country، ISP، Org، AS، Proxy، Hosting، Mobile، Listed، InDatacenterList، InVPNList، Risk*).
- **ترتیب اولویت:** exit IP کانفیگ‌های سالم اول، سپس IP سرورها.
- **شکست:** 429 یا تمام شدن `X-Rl` → `ErrRateLimited` و یادداشت «continue next run»؛ فهرست‌های IP در دسترس نباشد → strict خالی می‌ماند؛ DNSBL zoneی که به entry آزمایشی جواب ندهد کنار گذاشته می‌شود (`WorkingZones`).
- **کشور نمایش‌داده‌شده:** از IP «اعتبار» (exit IP اگر معلوم و تازه باشد، وگرنه IP سرور)؛ در غیاب GeoIP از `ExitLoc` (trace).

### مرحله ۸ — دسته‌بندی
- **مسئول:** `quality.rank` (`pipeline.go`)، `quality.Classify` (`residential.go`)، `WriteOutputs`/`writeResidential`/`writeStrict`/`writeAI` (`outputs.go`)، `IranTop` (`iran.go`)، `FastTop`/`SecureTop` (`tiers.go`)، `BalancedTop` (`balance.go`)، `RunCDNClean` (`cdnclean.go`).
- **قواعد کلیدی:**
  - `Working`: آخرین تست موفق، کمتر از `working_max_age_hours=6` ساعت، و حذف‌نشده.
  - `Clean`: working + DNSBL در دسترس + GeoOK + `!Proxy` + `!InVPNList` + DNSBL کامل + بدون listing.
  - `Residential`: exit IP معلوم و `Classify == residential` (موبایل، یا نه hosting و نه proxy، و نه در فهرست datacenter/VPN، و نه نام ISP دارای کلیدواژه‌ی دیتاسنتر) و (در صورت `require_dnsbl`) DNSBL کامل.
  - `AIOK`: نتیجه‌ی `RunAIChecks` = ok و تازه.
  - `StrictBase`: strict فعال + فهرست‌ها بارگذاری‌شده + Residential + Clean + AIOK + همه‌ی probeهای AI ok + `Stable(min_tests=3, min_success_rate=0.9)`؛ `Strict` = StrictBase + `RiskPassed` (نوع Residential/Wireless، بدون VPN/proxy/attack، risk ≤ 33).
  - امتیاز: `Record.Score` = 0.55×نرخ موفقیت + 0.25×امتیاز تأخیر + 0.20×تازگی.
- **خروجی:** فایل‌های `output/best|working|split|clean_ip|residential|strict|ai|cdn_clean|clash|singbox|index.json` (جزئیات در `06-storage-and-output.md`).
- **شکست:** نوشتن خروجی‌ها خطای سخت است (`write quality outputs`)؛ بقیه‌ی مراحل نرم.

### مرحله ۹ — ذخیره داده
- `data/state/configs.json` (`state.Store.Save`)، `candidates.json`، `health.json`، `quality.json` (`quality.Store.Save`)، `ipintel.json`؛ `config/channels.csv` و `config/sources.json` (promotion/auto-disable).
- پایداری بین اجراها: گام «Commit collector state» در `collect.yml` با `.github/scripts/commit-and-push.sh` (۵ تلاش، `git rebase -X theirs`).
- **شکست:** اگر push پس از ۵ تلاش شکست بخورد یا rebase تعارض بدهد، گام fail می‌شود؛ state آن اجرا از دست می‌رود و اجرای بعدی از state قبلی ادامه می‌دهد.

### مرحله ۱۰ — تولید فایل‌های خروجی
- **خام (تست‌نشده):** `app.publish` → `output.Publish` (`output/temporary/`، پنجره‌ی روز جاری UTC)، `output.PublishRolling` (`archive/all/`، ۷ روز)، `app.rollover` → `output.PublishDaily` (`archive/daily/<YYYY-MM-DD>/`) و `PruneDaily` (۳۰ روز).
- **کیفی:** `quality.WriteOutputs`.
- **MTProto:** `mtproxy.WriteOutput` → `output/mtproto/proxies.txt|json`.
- **گزارش‌ها:** `report.Write` (`reports/collector_stats.md`، `reports/history.csv`)، `quality.WriteReport` (`reports/quality.md`)، `userreport.Write` (`reports/README.md`).
- **پاکسازی:** `app.pruneGenerated` → `output.PruneStale` با فهرست `app.OutputDirs`.
- همه‌ی پوشه‌ها با الگوی `.next` + rename جایگزین می‌شوند.

### مرحله ۱۱ — انتشار در GitHub
- **مسئول:** `deploy/publish-public.sh` (گام «Publish configs to the public repository»).
- **روش:** کپی `output/`، `reports/`، `archive/`، `data/reports/*.md` → `v2collector build-site` → `v2collector public-readme` → دو safety net (فایل Go/state/config در درخت؛ لینک به مخزن خصوصی) → `git init` تازه و **force-push یک کامیت یتیم** به `main` مخزن عمومی با `PUBLIC_REPO_TOKEN`.
- **پیش‌نیاز تداوم:** گام Restore در ابتدای اجرا `output/`، `reports/`، `archive/` را از همین مخزن عمومی برمی‌گرداند (best-effort با `continue-on-error`). اگر Restore شکست بخورد، `history.csv` و آرشیو روزانه از صفر شروع و سپس با force-push جایگزین نسخه‌ی عمومی می‌شوند.
- GitHub Pages پس از هر push به‌طور خودکار build می‌شود (در مخزن عمومی ۸۱ اجرای «pages build and deployment» دیده شد).

### مرحله ۱۲ — دریافت و نمایش در سایت
- **مسئول:** `site.Build` (`internal/site/site.go`) + `pageTemplate` (`internal/site/template.go`).
- **ورودی:** فایل‌های `output/` (فقط فایل‌های غیرخالی لینک می‌شوند)، `output/mtproto/proxies.json` (۳۰ ردیف)، `output/best/top.json` (۲۰)، `output/cdn_clean/ips.json` (۱۰)، `output/index.json`.
- **خروجی:** `index.html` (~۵۵۹ KB)، `sub/<rel>` (کپی فایل‌های لینک‌شده)، `qr/*.svg` (برای هر لینک سه QR: pages/raw/jsdelivr)، `_headers`، `.nojekyll`، `sub/index.json`.
- **دو مقصد:** (۱) درخت مخزن عمومی (و از آنجا GitHub Pages)؛ (۲) `wrangler@4 deploy` روی Worker با Static Assets (`v2collector`). `_headers` فقط روی Cloudflare اعمال می‌شود (`/sub/*`: CORS، `max-age=300`، `profile-update-interval: 1`، `profile-title`، `profile-web-page-url`) — تأیید با `curl -I` روی `workers.dev/sub/...`؛ روی GitHub Pages این هدرها وجود ندارند.
- **لینک‌های import یک‌لمسی** (Hiddify، v2rayNG، Streisand، Clash، sing-box) از URL **GitHub Pages** ساخته می‌شوند (`site.ImportLinks` با `l.Pages`)، پس هدرهای profile کلودفلر به کلاینت‌هایی که از این دکمه‌ها import می‌کنند نمی‌رسد. **[تأییدشده]**
- **شکست:** اگر `wrangler deploy` شکست بخورد (مثلاً توکن منقضی)، سایت Cloudflare کهنه می‌ماند ولی Pages به‌روز است؛ در اجرای بررسی‌شده deploy بدون `CLOUDFLARE_ACCOUNT_ID` موفق بود («Uploaded 121 files… Deployed v2collector»).

## ۴. جریان‌های فرعی

| جریان | تریگر | فایل/تابع | نوشتن روی |
|---|---|---|---|
| سلامت کانال‌ها | `channel-health.yml` روزانه 02:25 UTC | `health.CheckChannels` (`scan-channels`) | `data/state/health.json`، `data/reports/channels-health.md` |
| سلامت منابع | `source-health.yml` یکشنبه 03:40 UTC | `health.CheckSources` (`check-sources`) | همان، `sources-health.md` |
| watchdog | `freshness-watchdog.yml` دقیقه‌ی 13 و 43 | `gh api` + `gh workflow run` | — |
| داشبورد محلی | دستی `v2collector web` | `internal/web` | فقط خواندنی (به‌جز تست) |
| updater | دستی `v2collector update` | `internal/updater` | `updater_state.json` و `subscriptions/` (طبق گزارش bugfix) |

## ۵. فاصله‌ی واقعی اجراها

Worker هر ۲۰ دقیقه (`*/20` در UTC → دقایق ۱۰، ۳۰، ۵۰ به وقت تهران) تیک می‌زند، ولی اگر اجرای فعالی باشد یا آخرین اجرای موفق کمتر از `MIN_INTERVAL_MINUTES=10` دقیقه پیش تمام شده باشد، dispatch نمی‌کند (`skipReason`). چون هر اجرا ~۱۶–۱۹ دقیقه طول می‌کشد، تیک بعدی معمولاً یا در حین اجرا است یا کمتر از ۱۰ دقیقه پس از پایان آن. نتیجه‌ی مشاهده‌شده امروز: شروع اجراها در ۱۱:۱۰، ۱۱:۵۰، ۱۲:۳۰ (تهران) و ردیف‌های `history.csv` در ۱۱:۲۸، ۱۲:۰۸، ۱۲:۴۷ → **فاصله‌ی مؤثر حدود ۴۰ دقیقه، نه ۲۰ دقیقه**. **[مشاهده‌شده؛ R-04]**
