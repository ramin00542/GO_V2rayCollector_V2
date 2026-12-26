<div align="center">

# 🛰️ GO_V2rayCollector_V2

**جمع‌آوری، تست واقعی و دسته‌بندی خودکار کانفیگ‌های رایگان V2Ray از منابع عمومی — هر ۲۰ دقیقه**

[![Collect](https://github.com/ramin00542/GO_V2rayCollector_V2/actions/workflows/collect.yml/badge.svg)](https://github.com/ramin00542/GO_V2rayCollector_V2/actions/workflows/collect.yml)
[![Validate](https://github.com/ramin00542/GO_V2rayCollector_V2/actions/workflows/validate.yml/badge.svg)](https://github.com/ramin00542/GO_V2rayCollector_V2/actions/workflows/validate.yml)
[![Last commit](https://img.shields.io/github/last-commit/ramin00542/GO_V2rayCollector_V2?label=last%20update)](https://github.com/ramin00542/GO_V2rayCollector_V2/commits/main)
[![License](https://img.shields.io/github/license/ramin00542/GO_V2rayCollector_V2)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go)](go.mod)

[🇮🇷 فارسی](#-شروع-سریع) · [🇬🇧 English](#-english)

</div>

<div dir="rtl">

## 🚀 شروع سریع

> 🌐 **ساده‌ترین راه:** صفحه‌ی [ramin00542.github.io/GO_V2rayCollector_V2](https://ramin00542.github.io/GO_V2rayCollector_V2/) — همه‌ی لینک‌ها بر اساس نیاز، با دکمه‌ی کپی، کد QR و جستجو؛ بعد از هر جمع‌آوری خودکار به‌روز می‌شود.

فقط **یک لینک** را کپی کنید و در برنامه‌تان به‌عنوان «اشتراک / Subscription» اضافه کنید. پیشنهاد اول ما (۵۰ کانفیگ برتر، تست‌شده):

```
https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50_base64.txt
```

| برنامه | روش افزودن |
|---|---|
| **v2rayNG** (اندروید) | منوی ☰ ← گروه اشتراک ← ➕ ← لینک را بچسبانید ← ذخیره ← «به‌روزرسانی اشتراک» |
| **Hiddify / NekoBox / Streisand / v2rayN** | ➕ ← «افزودن از کلیپ‌بورد» |
| **Clash Meta / Mihomo / Clash Verge** | لینک `output/clash/best.yaml` را به‌عنوان پروفایل اضافه کنید |
| **sing-box** | لینک `output/singbox/best.json` را به‌عنوان پروفایل اضافه کنید |

> اگر `raw.githubusercontent.com` باز نشد، همان لینک را از **jsDelivr** (ستون دوم جدول زیر) یا از **GitHub Pages** بردارید: `https://ramin00542.github.io/GO_V2rayCollector_V2/sub/best/best_50_base64.txt` (مسیر بعد از `output/` را بعد از `sub/` بگذارید).
>
> 📋 **صفحه‌ی ساده‌ی به‌روز با همه‌ی لینک‌ها، تعداد هر کشور و وضعیت منابع:** [reports/README.md](reports/README.md)

## 📥 لینک‌های اشتراک اصلی

| نیاز شما | لینک اصلی (raw) | آینه (jsDelivr) |
|---|---|---|
| ⭐ بهترین‌ها — ۵۰ تا | [best_50](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50_base64.txt) | [best_50](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_50_base64.txt) |
| ⭐ بهترین‌ها — ۲۰۰ تا | [best_200](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_200_base64.txt) | [best_200](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_200_base64.txt) |
| ⚡ کم‌ترین پینگ | [low_ping](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/low_ping_base64.txt) | [low_ping](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/low_ping_base64.txt) |
| 🤖 مناسب هوش مصنوعی (ai_ok) | [ai](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/ai/configs_base64.txt) | [ai](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/ai/configs_base64.txt) |
| 🏠 آی‌پی خانگی تمیز (residential) | [residential](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/residential/configs_base64.txt) | [residential](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/residential/configs_base64.txt) |
| 🧼 آی‌پی تمیز (شامل دیتاسنتر) | [clean_ip](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clean_ip/clean_configs_base64.txt) | [clean_ip](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clean_ip/clean_configs_base64.txt) |
| ☁️ آی‌پی تمیز Cloudflare (کانفیگ‌های CDN) | [cdn_clean](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/cdn_clean/configs_base64.txt) | [cdn_clean](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/cdn_clean/configs_base64.txt) |
| ☁️ لیست آی‌پی‌های تمیز Cloudflare | [ips.txt](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/cdn_clean/ips.txt) | [ips.txt](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/cdn_clean/ips.txt) |
| ✅ همه‌ی کانفیگ‌های سالم | [working](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/all_base64.txt) | [working](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/all_base64.txt) |
| 📱 Clash Meta | [best.yaml](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clash/best.yaml) | [best.yaml](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clash/best.yaml) |
| 📱 sing-box | [best.json](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/singbox/best.json) | [best.json](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/singbox/best.json) |

**بر اساس کشور یا پروتکل** (کد دوحرفی کشور مثل `DE`، `NL`، `US` و پروتکل‌های `vless`، `vmess`، `trojan`، `ss`، `hysteria2`، `tuic`):

| دسته | الگوی مسیر | مثال |
|---|---|---|
| کشور (سالم) | `output/working/countries/<CC>_base64.txt` | [DE](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/countries/DE_base64.txt) |
| کشور (خانگی) | `output/residential/countries/<CC>_base64.txt` | فقط کشورهایی که آی‌پی خانگی دارند |
| پروتکل (سالم) | `output/working/protocols/<protocol>_base64.txt` | [vless](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/vless_base64.txt) |
| همه‌ی کانفیگ‌های ۲۴ ساعت اخیر (تست‌نشده) | `output/split/countries/…` و `output/split/protocols/…` | |

جدول کامل کشورها با تعداد و لینک‌ها هر ۲۰ دقیقه در [reports/README.md](reports/README.md) و [صفحه‌ی GitHub Pages](https://ramin00542.github.io/GO_V2rayCollector_V2/) ساخته می‌شود. هر فایل `X_base64.txt` یک نسخه‌ی متنی `X.txt` (هر خط یک لینک) هم دارد.

## ✨ ویژگی‌ها

- 📡 **جمع‌آوری از منابع عمومی:** پیش‌نمایش عمومی کانال‌های تلگرام (`t.me/s/…`) و لینک‌های اشتراک عمومی؛ کانفیگ‌ها از متن پست، بلوک‌های `<code>`/`<pre>`، رشته‌های base64 و بدنه‌ی اشتراک‌ها استخراج می‌شوند.
- 🔍 **کشف خودکار منابع جدید:** کانال‌های جدید از لینک‌های `t.me/…`، منشن‌های `@channel` و «Forwarded from»؛ اشتراک‌های جدید از لینک‌های raw گیت‌هاب، gist، jsDelivr، pastebin و پنل‌های `/sub/`؛ و (اختیاری) جست‌وجوی کد گیت‌هاب. هر نامزد فقط وقتی اضافه می‌شود که چند بار واقعاً کانفیگ معتبر بدهد.
- 🧪 **تست واقعی با Xray-core و sing-box:** هر کانفیگ واقعاً وصل می‌شود (Hysteria2 و TUIC با sing-box)؛ موفقیت و تأخیر ثبت و ۱۰ نتیجه‌ی آخر نگه داشته می‌شود. امتیاز = ۵۵٪ پایداری + ۲۵٪ سرعت + ۲۰٪ تازگی.
- ⚖️ **توازن پروتکل‌ها:** لیست‌های `best_N` و پروفایل‌های Clash / sing-box سهم حداقلی برای VLESS، VMess و Trojan دارند و Shadowsocks نمی‌تواند کل لیست را پر کند (`quality.best_balance`).
- ⏱️ **بودجه‌ی زمانی واحد:** همه‌ی مراحل شبکه‌ای فاز کیفیت با هم در `quality.total_budget_seconds` می‌گنجند تا اجرای اکشن همیشه سر وقت تمام شود؛ اگر بودجه تمام شود، خروجی‌ها باز هم نوشته می‌شوند.
- ☁️ **آی‌پی تمیز Cloudflare:** نمونه‌ای تصادفی از رنج‌های Cloudflare اسکن می‌شود (دست‌دادن TCP + TLS)، سریع‌ترین‌ها نگه داشته می‌شوند و کانفیگ‌های سالم پشت CDN روی همین آی‌پی‌ها بازنویسی و دوباره تست می‌شوند. **توجه:** بهترین آی‌پی تمیز به اپراتور اینترنت شما در ایران بستگی دارد و این اسکن از سرورهای خارج از ایران انجام می‌شود؛ چند آی‌پی را روی اینترنت خودتان امتحان کنید.
- 🌐 **آی‌پی خروجی واقعی:** از داخل همان تونل، آی‌پی خروجی (نه آی‌پی سرور یا CDN) خوانده می‌شود و کشور و اعتبار بر اساس همان تعیین می‌شود.
- 🏠 **تشخیص آی‌پی خانگی:** خانگی / موبایل، دیتاسنتر یا «پرچم‌خورده» (پروکسی شناخته‌شده یا در لیست سیاه DNSBL).
- 🤖 **سازگاری با هوش مصنوعی:** برای بهترین تونل‌های تمیز، با درخواست‌های ناشناس (بدون ورود و بدون ساخت حساب) بررسی می‌شود که ChatGPT، API اوپن‌ای‌آی، Claude و Gemini منطقه را مسدود نمی‌کنند.
- ♻️ **حذف تکراری سراسری:** یک کانفیگ با اسم‌های مختلف فقط یک بار در هر فایل و هر گزارش می‌آید.
- 📊 **گزارش ساده‌ی فارسی** برای انتخاب سریع لینک، به‌همراه گزارش فنی، امتیاز کانال‌ها و غیرفعال‌سازی خودکار کانال‌های بی‌کیفیت.
- 📱 خروجی **Clash Meta** و **sing-box**، داشبورد وب امن، Docker.
- 🌐 **صفحه‌ی GitHub Pages** فارسی با دکمه‌ی کپی، کد QR (ساخته‌شده در زمان build، بدون سرویس بیرونی)، جستجو و آینه‌ی سوم برای همه‌ی فایل‌ها.

## ⚙️ چطور کار می‌کند

```mermaid
flowchart LR
    A["Telegram t.me/s previews"] --> C["Extract configs<br/>text, code, base64"]
    B["Public subscriptions"] --> C
    C --> D["Discovery queue<br/>new channels and subs"]
    D -->|"validated 3x"| A
    D -->|"validated 3x"| B
    C --> E["State and smart dedup"]
    E --> F["Real test via Xray"]
    F --> G["Exit IP through tunnel"]
    G --> H["GeoIP + DNSBL<br/>residential class"]
    H --> I["AI readiness probes"]
    I --> J["Outputs: best, low ping,<br/>ai, residential, cdn_clean,<br/>countries, protocols,<br/>Clash, sing-box"]
    I --> L["Cloudflare clean IPs<br/>+ CDN variants"]
    L --> J
    J --> K["reports/README.md"]
    J --> M["GitHub Pages site"]
```

ورک‌فلو [`collect.yml`](.github/workflows/collect.yml) هر ۲۰ دقیقه روی سرورهای گیت‌هاب اجرا می‌شود و فقط مسیرهای `config/channels.csv`، `config/sources.json`، `data/state/`، `output/`، `archive/` و `reports/` را کامیت می‌کند. بعد از هر اجرای موفق، ورک‌فلو [`pages.yml`](.github/workflows/pages.yml) صفحه‌ی GitHub Pages را با `v2collector build-site` از همین خروجی‌ها می‌سازد و منتشر می‌کند.

## 🛠️ تنظیمات

| فایل | کاربرد |
|---|---|
| `config/channels.csv` | کانال‌های تلگرام (`url,enabled,note`) |
| `config/sources.json` | لینک‌های اشتراک |
| `config/collector.json` | نگهداری آرشیو، کشف خودکار و بخش `quality` |
| `config/github.json` | کشف از فورک‌های یک مخزن (پیش‌فرض خاموش) |
| `config/target_sites.json` | سایت‌های هدف برای `test-configs` |
| `config/updater.json`، `config/cdn.json` | آپدیت‌کننده‌ی اشتراک و آپلود CDN (اختیاری) |

مهم‌ترین گزینه‌های `config/collector.json` (همه پیش‌فرض امن دارند؛ نبودن یک بخش یعنی مقدار پیش‌فرض):

| گزینه | پیش‌فرض | توضیح |
|---|---|---|
| `discovery.channel_candidate_fetch_budget` / `source_candidate_fetch_budget` | `200` / `200` | حداکثر نامزد بررسی‌شده در هر اجرا |
| `discovery.promotion_success_count` / `promotion_min_interval_hours` | `3` / `6` | چند بار موفقیت با فاصله تا نامزد اضافه شود |
| `discovery.max_new_candidates_per_run` | `500` | سقف نامزد تازه در هر اجرا |
| `discovery.source_min_configs` | `3` | حداقل کانفیگ معتبر تا یک اشتراک «موفق» حساب شود |
| `discovery.mentions` | `true` | منشن‌های `@channel` داخل پست‌ها |
| `discovery.github_code_search.enabled` / `queries` / `max_results` | `true` / ۴ جست‌وجو / `30` | یک جست‌وجو در هر اجرا (چرخشی)؛ بدون `GITHUB_TOKEN` رد می‌شود |
| `quality.tester.mode` | `auto` | `auto` (Xray و در صورت نیاز تستر داخلی)، `xray` یا `native` |
| `quality.tester.budget_seconds` / `max_tests_per_run` / `concurrency` | `480` / `1000` / `16` | بودجه‌ی زمانی و سقف تست |
| `quality.tester.xray_path` / `sing_box_path` | خالی | مسیر Xray و sing-box (یا متغیرهای `XRAY_PATH` و `SING_BOX_PATH`)؛ بدون sing-box، Hysteria2 و TUIC تست نمی‌شوند |
| `quality.total_budget_seconds` | `720` | بودجه‌ی کل مراحل شبکه‌ای فاز کیفیت (حداکثر `960`، تا در ۲۲ دقیقه‌ی اکشن جا شود) |
| `quality.best_sizes` / `low_ping_size` | `[50, 200]` / `100` | اندازه‌ی لیست‌ها |
| `quality.best_balance.min_share` / `max_share` | `vless 0.25, vmess 0.15, trojan 0.15` / `ss 0.4` | سهم حداقل و حداکثر هر پروتکل در `best_N` و Clash / sing-box (کسری از اندازه‌ی لیست) |
| `quality.cdn_clean.enabled` | `true` | اسکن آی‌پی تمیز Cloudflare و ساخت `output/cdn_clean` |
| `quality.cdn_clean.sample_size` / `concurrency` / `timeout_ms` / `scan_seconds` | `800` / `64` / `1500` / `30` | اندازه‌ی نمونه (حداکثر ۲۰۰۰)، هم‌زمانی، مهلت هر آی‌پی و سقف کل اسکن (حداکثر ۶۰ ثانیه) |
| `quality.cdn_clean.sni` / `port` / `ranges_url` | `speed.cloudflare.com` / `443` / رنج‌های رسمی Cloudflare | دست‌دادن TLS با این SNI؛ اگر لیست رنج‌ها دریافت نشود، نسخه‌ی داخلی استفاده می‌شود |
| `quality.cdn_clean.keep_top` / `max_base_configs` / `variants_per_config` / `test_seconds` | `20` / `8` / `5` / `60` | تعداد آی‌پی نگه‌داشته‌شده، کانفیگ‌های پایه‌ی CDN، نسخه برای هر کانفیگ و بودجه‌ی تست نسخه‌ها؛ `scan_seconds + test_seconds + 10` باید حداکثر نصف `total_budget_seconds` باشد |
| `quality.exit_ip.urls` / `max_per_run` / `cache_ttl_hours` | Cloudflare trace + ipify / `400` / `12` | آی‌پی خروجی |
| `quality.residential.require_dnsbl` / `datacenter_keywords` | `true` / لیست داخلی | سخت‌گیری در خانگی بودن |
| `quality.ai_check.scope` | `clean` | `clean` (هر آی‌پی غیرپرچم‌خورده، خانگی‌ها اول)، `clean_residential` یا `working` |
| `quality.ai_check.max_per_run` / `budget_seconds` / `cache_ttl_hours` / `min_ok` | `100` / `90` / `12` / `2` | محدودیت‌های بررسی هوش مصنوعی |
| `quality.ai_check.probes` | ChatGPT، OpenAI API، Claude، Gemini | فقط GET/HEAD ناشناس؛ قابل تغییر |
| `quality.geoip.max_batches_per_run` | `10` | ip-api.com (حداکثر ۱۵ درخواست در دقیقه، با فاصله‌ی ۴ ثانیه) |
| `quality.clean_ip.dnsbl` | ۴ لیست | لیست‌های سیاه DNS |
| `quality.channel_scoring.auto_disable` | `true` | خاموش کردن کانال‌های بی‌کیفیت (`reenable-channels` برای برگرداندن) |
| `quality.telegram_post.enabled` | `false` | ارسال بهترین‌ها به کانال (`TELEGRAM_BOT_TOKEN` و `TELEGRAM_CHAT_ID`) |

## 💻 اجرای محلی

```bash
git clone https://github.com/ramin00542/GO_V2rayCollector_V2.git
cd GO_V2rayCollector_V2
go build -o v2collector ./cmd/v2collector

./v2collector check-config
./v2collector collect          # جمع‌آوری کامل + تست + خروجی‌ها (مثل اکشن)
./v2collector quality          # فقط تست و خروجی‌ها روی داده‌ی ذخیره‌شده
```

برای تست واقعی، [Xray-core](https://github.com/XTLS/Xray-core/releases) را نصب کنید یا مسیرش را بدهید: `XRAY_PATH=/path/to/xray ./v2collector quality`. فهرست کامل دستورات: [docs/COMMANDS.md](docs/COMMANDS.md) — تست‌ها: [docs/TESTING.md](docs/TESTING.md).

### صفحه‌ی GitHub Pages

```bash
./v2collector build-site                 # site/index.html از روی output/
./v2collector build-site -out /tmp/site  # مسیر دیگر
```

**یک‌بار تنظیم (فقط صاحب مخزن):** در گیت‌هاب به **Settings → Pages** بروید و **Source** را روی **GitHub Actions** بگذارید. از آن به بعد هر اجرای موفق Collect صفحه را در [ramin00542.github.io/GO_V2rayCollector_V2](https://ramin00542.github.io/GO_V2rayCollector_V2/) به‌روز می‌کند (یا از تب Actions ورک‌فلو **Pages** را دستی اجرا کنید).

### Docker

```bash
docker build -t v2collector .
docker run -p 8080:8080 -e V2C_WEB_TOKEN="یک-رمز-طولانی" v2collector          # داشبورد
docker run -v "$PWD:/app" v2collector collect                                  # یک بار جمع‌آوری
```

## 🔒 امنیت داشبورد وب

- `./v2collector web` به‌طور پیش‌فرض فقط روی `localhost:8080` گوش می‌دهد.
- برای باز کردن روی شبکه **حتماً** توکن بدهید: `-token "…"` یا متغیر `V2C_WEB_TOKEN`. با توکن، همه‌ی مسیرهای `/api/` (به‌جز `/api/health`) و همه‌ی درخواست‌های POST توکن می‌خواهند (`Authorization: Bearer …`، `X-API-Token` یا `?token=`).
- تست کانفیگ از داشبورد (`POST /api/test`) برای هر IP به ۱۰ درخواست در دقیقه محدود است.
- هیچ رمز یا توکنی را در `config/`، `output/` یا `reports/` نگذارید؛ این مسیرها عمومی کامیت می‌شوند.

## ⚠️ سلب مسئولیت

- همه‌ی کانفیگ‌ها از **منابع عمومی** (پیش‌نمایش عمومی کانال‌ها و لینک‌های اشتراک عمومی) جمع‌آوری می‌شوند. این پروژه سروری اجرا نمی‌کند و مالک هیچ کانفیگی نیست.
- همه‌ی تست‌ها روی **سرورهای گیت‌هاب خارج از ایران** اجرا می‌شوند؛ نتیجه داخل ایران (به‌خاطر فیلترینگ و مسیر شبکه) ممکن است فرق کند. «خانگی» و «مناسب هوش مصنوعی» از پایگاه‌داده‌های عمومی و درخواست‌های ناشناس به‌دست می‌آیند و تضمینی نیستند.
- بررسی هوش مصنوعی فقط درخواست ناشناس GET می‌فرستد؛ هیچ ورود، ساخت حساب یا استفاده از سرویس انجام نمی‌شود.
- مسئولیت استفاده با کاربر است؛ کانفیگ‌های رایگان ممکن است ترافیک شما را ببینند. برای کارهای حساس از HTTPS استفاده کنید.

</div>

---

## 🇬🇧 English

**GO_V2rayCollector_V2** collects free V2Ray/Xray configs from **public** Telegram channel previews (`t.me/s/…`) and public subscription links every 20 minutes in GitHub Actions, tests each one for real through Xray-core, and publishes ready-to-use subscription links.

**Easiest:** open [ramin00542.github.io/GO_V2rayCollector_V2](https://ramin00542.github.io/GO_V2rayCollector_V2/) — every link by need, with copy buttons, QR codes and search.

**Quick start:** add this as a subscription in v2rayNG / Hiddify / NekoBox / v2rayN:

```
https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50_base64.txt
```

| Need | Path (prefix with `https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/` or `https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/`) |
|---|---|
| Best 50 / 200 | `output/best/best_50_base64.txt`, `output/best/best_200_base64.txt` |
| Lowest ping | `output/best/low_ping_base64.txt` |
| AI services (ai_ok) | `output/ai/configs_base64.txt` |
| Clean residential exit IP | `output/residential/configs_base64.txt` (+ `ips.json`, `countries/<CC>_base64.txt`) |
| Clean IP (incl. datacenter) | `output/clean_ip/clean_configs_base64.txt` |
| Cloudflare clean IPs | `output/cdn_clean/configs_base64.txt` (CDN configs rewritten to fast Cloudflare IPs), `output/cdn_clean/ips.txt` |
| By country / protocol | `output/working/countries/<CC>_base64.txt`, `output/working/protocols/<proto>_base64.txt` |
| Clash Meta / sing-box | `output/clash/best.yaml`, `output/singbox/best.json` |

Every file is also mirrored on GitHub Pages: `https://ramin00542.github.io/GO_V2rayCollector_V2/sub/<path after output/>`.

**How it works:** collect → extract (post text, code blocks, base64, subscription bodies) → auto-discover new channels and subscriptions (validated before promotion) → global dedup → real test (Xray-core; sing-box for Hysteria2 and TUIC) → exit IP through the tunnel → GeoIP (ip-api.com batch) + DNSBL → residential / datacenter / flagged class → anonymous AI-region probes (ChatGPT, OpenAI API, Claude, Gemini; no login, no accounts) → protocol-balanced best lists (`quality.best_balance`) → Cloudflare clean-IP scan and CDN variants (`quality.cdn_clean`) → outputs, [reports/README.md](reports/README.md) and the Pages site. All network stages share one budget (`quality.total_budget_seconds`).

**Cloudflare clean IPs:** the scan runs on GitHub's servers outside Iran. The best clean IP depends on your ISP in Iran, so try a few from `ips.txt` on your own connection.

**Pages setup (once, repository owner):** Settings → Pages → Source: **GitHub Actions**. The `Pages` workflow then deploys after every successful Collect run (or run it manually from the Actions tab).

**Run locally:** `go build -o v2collector ./cmd/v2collector && ./v2collector collect` (see [docs/COMMANDS.md](docs/COMMANDS.md)). The web dashboard binds to localhost unless you pass `-host` and a token (`-token` or `V2C_WEB_TOKEN`).

**Disclaimer:** public sources only. Tests run on GitHub servers outside Iran, so results inside Iran may differ. Residential and AI tags come from public data and anonymous checks and are not guarantees. Licensed under the [LICENSE](LICENSE).
