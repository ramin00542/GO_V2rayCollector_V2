# ۰۵ — یکپارچگی‌های خارجی (External Integrations)

> هیچ مقدار Secret در این سند نیامده است؛ فقط نام متغیرها.

## ۱. Telegram

| مورد | جزئیات | محل |
|---|---|---|
| روش جمع‌آوری | GET روی HTML عمومی `https://t.me/s/<channel>` (بدون احراز هویت، بدون Bot API، بدون MTProto client) | `provider.TelegramProvider.Fetch`، `publicBaseURL="https://t.me/s"` |
| User-Agent | `V2rayCollector/2.0 (public-source collector)` | `fetch.DefaultConfig` |
| نرخ | Limiter سراسری ۵ درخواست/ثانیه + ۵ worker | `app.Collect` |
| استخراج از HTML | regexهای `data-post`، `<time datetime>`، `tgme_widget_message_text`، لینک‌های `t.me` | `provider/telegram.go`، `provider/discovery.go` |
| شکنندگی | هر تغییر در markup صفحه‌ی `t.me/s` استخراج mention و paging را می‌شکند؛ استخراج share-link مستقل از markup است | — |
| Bot API (ارسال) | `https://api.telegram.org/bot<token>/sendMessage`؛ توکن در خطاها redact می‌شود | `notification.TelegramNotifier`، `quality.PostTop` — **خاموش** |
| Secrets | `TELEGRAM_BOT_TOKEN`، `TELEGRAM_CHAT_ID` (در `collect.yml` به env داده می‌شوند) | — |

## ۲. GitHub

| کاربرد | API/روش | اعتبار | محل |
|---|---|---|---|
| Checkout و commit state | `actions/checkout` (pinned SHA، v7.0.1) + `git push` | `GITHUB_TOKEN` (contents: write) | `collect.yml`، `.github/scripts/commit-and-push.sh` |
| Restore خروجی‌های قبلی | `git clone --depth 1` از مخزن عمومی | بدون اعتبار (public) | گام Restore در `collect.yml` |
| انتشار عمومی | `git push --force` به `https://x-access-token:<PUBLIC_REPO_TOKEN>@github.com/<PUBLIC_REPO>.git` | `PUBLIC_REPO_TOKEN` (fine-grained، Contents RW فقط روی مخزن عمومی، طبق `docs/PUBLIC-SPLIT.md`) | `deploy/publish-public.sh` |
| Code search | `GET https://api.github.com/search/code` یک query چرخشی در هر اجرا (`PickQuery`، بازه‌ی ۱۲۰۰ ثانیه) | `GITHUB_TOKEN` اکشن (`token_env`) | `provider/codesearch.go` — در آخرین اجرا **HTTP 429** |
| کشف forkها | `api.github.com/repos/<repo>/forks` + raw | اختیاری | `provider/github.go` — **خاموش** |
| raw/jsDelivr | دانلود فهرست‌های X4BNet و یکی از فهرست‌های MTProto از `raw.githubusercontent.com` | بدون اعتبار | `quality/iplists.go`، `mtproxy.PublicLists` |
| تزریق خودکار توکن | `fetch.Client.getOnce` و `Do` هدر `Authorization: Bearer $GITHUB_TOKEN` را **فقط** برای URLهای با پیشوند `https://api.github.com/` می‌گذارد | — | `internal/fetch/client.go` |
| Watchdog | `gh api .../actions/workflows/collect.yml/runs` و `gh workflow run` | `GITHUB_TOKEN` (actions: write) | `freshness-watchdog.yml` |
| Worker زمان‌بند | `GET .../runs?per_page=10` و `POST .../dispatches` | PAT fine-grained در Secret Worker با نام `GITHUB_TOKEN` (Actions RW) | `deploy/cloudflare-worker/worker.js` |
| GitHub Pages | build خودکار مخزن عمومی (`main`، `/`) | — | مخزن عمومی |
| Dependabot | gomod، github-actions، docker | — | `.github/dependabot.yml` |

یادداشت‌ها:
- workflow `pages.yml` در مخزن خصوصی دیگر وجود ندارد ولی دو اجرای شکست‌خورده‌ی آن (۲۸ دسامبر) در تاریخچه‌ی Actions هست.
- در تاریخچه‌ی Actions مخزن خصوصی ۱۷۱۴ اجرا ثبت شده است.

## ۳. Cloudflare

| مورد | جزئیات | وضعیت |
|---|---|---|
| Worker سایت `v2collector` | `npx --yes wrangler@4 deploy` با `wrangler.toml` ساخته‌شده در لحظه (`compatibility_date = "2026-12-01"`، `[assets] directory = "."`)؛ `.assetsignore` فایل `wrangler.toml` را کنار می‌گذارد | **[مشاهده‌شده]** در لاگ: wrangler 4.177.0، «Uploaded 121 files (363 already uploaded)» |
| Secrets | `CLOUDFLARE_API_TOKEN` (Workers Scripts edit)، `CLOUDFLARE_ACCOUNT_ID` | طبق اطلاع کاربر `CLOUDFLARE_ACCOUNT_ID` تنظیم نشده؛ deploy با این حال موفق بود (wrangler حساب را از توکن یافت) |
| Worker زمان‌بند `v2collector-scheduler` | سورس در مخزن؛ cron `*/20 * * * *`؛ `fetch` فقط health؛ `MIN_INTERVAL_MINUTES=10` | endpoint زنده پاسخ «ok» داد؛ نسخه‌ی دیپلوی‌شده، وضعیت cron و انقضای PAT **[نامشخص]** |
| `_headers` | `/sub/*`: `Access-Control-Allow-Origin: *`، `Cache-Control: public, max-age=300`، `X-Content-Type-Options: nosniff`، `profile-update-interval: 1`، `profile-title: base64:...`، `profile-web-page-url` | **[مشاهده‌شده]** با `curl -I` |
| Web Analytics | beacon `static.cloudflareinsights.com` در قالب سایت (`internal/site/template.go`، خط آخر) | توکن beacon عمومی است؛ در این سند تکرار نشده |
| Cloudflare IP ranges | `https://www.cloudflare.com/ips-v4` برای اسکن CDN clean؛ fallback داخلی | `cdnscan.FetchRanges`، `cdnscan.Fallback` |
| trace | `https://www.cloudflare.com/cdn-cgi/trace` برای exit IP؛ `chatgpt.com`/`claude.ai` `/cdn-cgi/trace` برای AI | `quality/exitip.go`، `config/collector.json` |

## ۴. سرویس‌های داده‌ی IP و کیفیت

| سرویس | Endpoint | روش/سقف | اعتبار | محل |
|---|---|---|---|---|
| ip-api.com | `http://ip-api.com/batch?fields=...` (**HTTP ساده**) | POST، ۱۰۰ IP/batch، ۱۰ batch/اجرا، فاصله‌ی ۴s، احترام به `X-Rl`/`X-Ttl` | بدون کلید (free tier) | `quality.GeoClient` |
| DNSBL | `bl.spamcop.net`، `psbl.surriel.com`، `bl.blocklist.de`، `bl.0spam.org`، `dnsbl.spfbl.net` (سوءاستفاده)، `dnsbl.dronebl.org`، `tor.dan.me.uk` (پروکسی)، `ips.backscatterer.org` (اطلاعی)؛ SpamRATS/Barracuda/Abusix/Spamhaus به‌علت نیاز به کلید/ثبت‌نام و منع منبع اشتراکی مثل runner پیش‌فرض نیستند | DNS، ۱۵۰۰ms، ≤۵۰۰ IP، cache ۲۴ ساعت؛ zone فقط اگر به entry آزمایشی جواب دهد | — | `quality.DNSBLChecker` |
| X4BNet lists_vpn | `.../X4BNet/lists_vpn/main/output/datacenter/ipv4.txt` و `.../vpn/ipv4.txt` | هر اجرا دانلود، timeout ۲۰s | — | `quality.FetchRanges` |
| proxycheck.io | `https://proxycheck.io/v2/?vpn=3&asn=1&risk=2[&key=...]` | POST فرم `ips`، ≤۱۰/اجرا، ۹۰/روز (۹۰۰ با کلید)، cache ۷۲ ساعت، timeout ۲۰s مستقل | `PROXYCHECK_API_KEY` اختیاری؛ در یادداشت‌ها با `redactKey` حذف می‌شود | `quality/riskcheck.go` |
| exit IP | `cloudflare.com/cdn-cgi/trace`، `api.ipify.org` | از داخل تونل، ≤۸۰۰/اجرا، TTL ۱۲ ساعت | — | `quality.ExitDetector` |
| AI probes | `chatgpt.com/cdn-cgi/trace`، `api.openai.com/v1/models` (۴۰۱ = ok)، `claude.ai/cdn-cgi/trace`، `gemini.google.com` (الگوی کشور) | ≤۱۰۰/اجرا، ۸ همزمان، بودجه ۹۰s | ناشناس | `quality/aicheck.go` |
| probe اتصال | `https://www.gstatic.com/generate_204`، `https://cp.cloudflare.com/generate_204` | timeout ۸s | — | `quality.tester.probe_urls` |

## ۵. منابع MTProto عمومی

`mtproxy.PublicLists` (`internal/mtproxy/mtproxy.go`): یک فایل از `raw.githubusercontent.com` (مخزن Free-Telegram-Proxy) و یک فایل از یک سایت `github.io`؛ با همان client عمومی و limiter منابع.

## ۶. باینری‌های خارجی (در runner)

| باینری | نسخه | راستی‌آزمایی | اختیاری؟ |
|---|---|---|---|
| Xray-core | v26.11.9 (Linux 64) | SHA-256 ثابت در `collect.yml` | بله (`continue-on-error`) → fallback dialer Go |
| sing-box | 1.14.11 (linux-amd64) | SHA-256 | بله → Hysteria2/TUIC تست نمی‌شوند |
| mihomo | v1.19.36 | SHA-256 | بله → پروفایل Clash بدون اعتبارسنجی |
| wrangler | `wrangler@4` (شناور؛ در لاگ 4.177.0) | **بدون pin** | خیر (برای deploy سایت) |
| staticcheck | `honnef.co/go/tools/cmd/staticcheck@2026.2.2` | pinned | CI |
| govulncheck | `golang.org/x/vuln/cmd/govulncheck@v1.11.0` | pinned، `continue-on-error` | CI |

## ۷. منابع اشتراک شخص ثالث

- ۴۷۳ منبع فعال در `config/sources.json`؛ ۴۶۶ عدد `auto-discovered`. توزیع میزبان: یک میزبان پنل اشتراک به‌تنهایی ۳۲۸ منبع، `raw.githubusercontent.com` ۱۴۱ منبع، بقیه پراکنده. (URLها در این سند آورده نشده‌اند چون برخی شامل توکن اشتراک‌اند.)
- ۲۳ کانال تلگرام در `config/channels.csv` (۲۱ فعال).

## ۸. محدودیت دسترسی در این بخش

- داشبورد Cloudflare، Secrets و لاگ Worker زمان‌بند: در دسترس نبود.
- اعتبار و تاریخ انقضای PATها (`PUBLIC_REPO_TOKEN`، PAT Worker): **[نامشخص]**.
- محدودیت‌های فعلی ip-api/proxycheck برای IP runnerهای GitHub: فقط از رفتار لاگ قابل استنباط است.
