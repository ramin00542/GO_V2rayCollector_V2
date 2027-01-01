<div align="center">

# 🛰️ GO_V2rayCollector_V2 (source)

**کد منبع جمع‌آوری، تست واقعی و دسته‌بندی خودکار کانفیگ‌های رایگان V2Ray از منابع عمومی**

[🇮🇷 فارسی](#-این-مخزن-چیست) · [🇬🇧 English](#-english)

</div>

<div dir="rtl">

## 📦 این مخزن چیست؟

این مخزن **عمومی** است و شامل کد منبع، تنظیمات (`config/`) و وضعیت لازم برای جمع‌آوری (`data/state/`) است؛ وضعیت بین اجراها مقدار کانفیگ‌های کشف‌شده از منابع عمومی را نگه می‌دارد، پس آن‌ها این‌جا هم دیده می‌شوند. هیچ رمز یا توکنی در مخزن نیست؛ همه فقط به‌صورت Secret در Actions نگه‌داری می‌شوند.

کانفیگ‌های تست‌شده، لینک‌های اشتراک، گزارش‌ها و آرشیو در مخزن عمومی خروجی منتشر می‌شوند:

- 📥 **مخزن عمومی کانفیگ‌ها:** [github.com/ramin00542/v2ray-configs](https://github.com/ramin00542/v2ray-configs) — README آن فهرست کامل لینک‌های raw / jsDelivr / Pages را دارد.
- 🌐 **سایت:** [v2collector.ramin0057.workers.dev](https://v2collector.ramin0057.workers.dev/) و [ramin00542.github.io/v2ray-configs](https://ramin00542.github.io/v2ray-configs/)

## ⚙️ روند کار

ورک‌فلوی **Collect** (هر ۸ ساعت، با تست عمیق‌تر در هر اجرا و تریگر Cloudflare؛ ببینید [docs/SCHEDULING.md](docs/SCHEDULING.md)):

1. خروجی‌ها، گزارش‌ها و آرشیو قبلی را از مخزن عمومی برمی‌دارد (برای سابقه‌ی `history.csv` و آرشیو روزانه).
2. کانال‌ها و لینک‌های اشتراک را جمع می‌کند، کانفیگ‌ها را با Xray-core / sing-box واقعاً تست می‌کند و خروجی‌ها را می‌سازد.
3. فقط `config/channels.csv`، `config/sources.json` و `data/state/` را در همین مخزن کامیت می‌کند.
4. با `deploy/publish-public.sh` خروجی‌ها، گزارش‌ها، آرشیو، سایت و README عمومی را به‌صورت یک کامیت یتیم در مخزن عمومی منتشر می‌کند و سایت را روی Cloudflare به‌روز می‌کند.

### 📦 حجم `data/state/`

`data/state/` وضعیت بین اجراهاست: کانفیگ‌های خامِ کشف‌شده، لینک‌های اشتراک، نتایج تست/کیفیت و GeoIP. همین چند فایل JSON بیشتر حجم مخزن را می‌سازند (در حال حاضر حدود ۹۰ مگابایت؛ `configs.json` حدود ۴۷ و `quality.json` حدود ۳۵ مگابایت). چون هر اجرای Collect این پوشه را کامیت می‌کند، بزرگ بودن مخزن عمدی است؛ ولی ورک‌فلوها با clone جزئی (`filter: blob:none`) فقط فایل‌های HEAD را دانلود می‌کنند، نه تاریخچهٔ همهٔ نسخه‌های state را. دو فیلد تکراری هم دیگر ذخیره نمی‌شود: `fingerprint` داخل هر ورودی `configs.json` (همان کلید map است و هنگام خواندن از کلید پر می‌شود) و زمان‌های خالی `removed_at`/`unsupported_at`/`exit_at`/`ai_at` در `quality.json` (حدود ۱۳ مگابایت صرفه‌جویی). این فایل‌ها را دستی ویرایش یا حذف نکنید؛ حذف‌شان یعنی از دست رفتن تاریخچه و تست دوبارهٔ همه‌ی کانفیگ‌ها.

جزئیات تقسیم مخزن منبع/خروجی: [docs/PUBLIC-SPLIT.md](docs/PUBLIC-SPLIT.md) — نگه‌داری و هشدارها: [docs/MAINTENANCE.md](docs/MAINTENANCE.md).

## 💻 اجرای محلی

```bash
go build -o v2collector ./cmd/v2collector

./v2collector check-config
./v2collector collect          # جمع‌آوری کامل + تست + خروجی‌ها (مثل اکشن)
./v2collector quality          # فقط تست و خروجی‌ها روی داده‌ی ذخیره‌شده
./v2collector build-site -out /tmp/site        # سایت از روی output/
./v2collector public-readme -out /tmp/README.md # README مخزن عمومی
```

خروجی‌های محلی (`output/`، `reports/`، `archive/`، `site/`) در `.gitignore` هستند و هرگز در این مخزن کامیت نمی‌شوند. همه‌ی لینک‌های ساخته‌شده به مخزن عمومی اشاره می‌کنند؛ برای مخزن دیگر `PUBLIC_REPO=owner/name` (و در صورت نیاز `PUBLIC_BRANCH`، `PUBLIC_PAGES_URL`، `PUBLIC_SITE_URL`) را تنظیم کنید.

برای تست واقعی، [Xray-core](https://github.com/XTLS/Xray-core/releases) را نصب کنید یا مسیرش را بدهید: `XRAY_PATH=/path/to/xray ./v2collector quality`. فهرست کامل دستورات: [docs/COMMANDS.md](docs/COMMANDS.md) — تست‌ها: [docs/TESTING.md](docs/TESTING.md) — پروفایل‌ها، لینک‌های افزودن با یک لمس و اشتراک‌های تکه‌تکه: [docs/CLIENTS.md](docs/CLIENTS.md).

### Docker

```bash
docker build -t v2collector .
docker run -p 8080:8080 -e V2C_WEB_TOKEN="یک-رمز-طولانی" v2collector          # داشبورد
docker run -v "$PWD:/app" v2collector collect                                  # یک بار جمع‌آوری
```

## 🔒 امنیت داشبورد وب

- `./v2collector web` به‌طور پیش‌فرض فقط روی `localhost:8080` گوش می‌دهد.
- باز کردن روی شبکه بدون توکن ممکن نیست: سرور روی هاست غیرمحلی بدون توکن اصلاً شروع نمی‌شود. توکن را با `-token "…"` یا متغیر `V2C_WEB_TOKEN` بدهید. با توکن، همه‌ی مسیرها به‌جز `/api/health` احراز هویت می‌خواهند. توکن در آدرس (`?token=`) پذیرفته نمی‌شود.
- تست کانفیگ از داشبورد (`POST /api/test`) برای هر IP به ۱۰ درخواست در دقیقه محدود است.
- هیچ رمز یا توکنی را در `config/` نگذارید؛ همه‌ی کلیدها فقط به‌صورت Secret در Actions نگه‌داری می‌شوند.

## 🌍 داده‌های GeoIP

- GeoIP با ip-api.com انجام می‌شود و نسخهٔ رایگان آن فقط HTTP دارد؛ به همین دلیل `geoip.allow_insecure_http: true` در `config/collector.json` صریحاً اجازه داده شده است. بدون این اجازه، HTTP رد می‌شود.
- اگر کلید **ip-api Pro** دارید، آن را در Secret مخزن با نام `IP_API_KEY` بگذارید (نام متغیر در `geoip.api_key_env` قابل تغییر است). با وجود کلید، درخواست‌ها خودکار به `https://pro.ip-api.com/batch` روی HTTPS می‌روند و `allow_insecure_http` نادیده گرفته می‌شود؛ کلید هرگز روی HTTP ساده فرستاده نمی‌شود.

## ⚠️ سلب مسئولیت

- همه‌ی کانفیگ‌ها از **منابع عمومی** جمع‌آوری می‌شوند. این پروژه سروری اجرا نمی‌کند و مالک هیچ کانفیگی نیست.
- تست‌ها روی **سرورهای گیت‌هاب خارج از ایران** اجرا می‌شوند؛ نتیجه داخل ایران ممکن است فرق کند.

</div>

---

## 🇬🇧 English

This **public** repository holds the source code of the collector, its configuration (`config/`) and the state it needs between runs (`data/state/`); that state keeps the config values discovered from public sources, so they are visible here too. No secret or token is in the repository — they live only in GitHub Actions secrets.

Tested configs, subscription links, reports and the archive are published to the public output repository [ramin00542/v2ray-configs](https://github.com/ramin00542/v2ray-configs) (its README lists every raw / jsDelivr / Pages link) and to the site [v2collector.ramin0057.workers.dev](https://v2collector.ramin0057.workers.dev/).

**Pipeline (Collect workflow):** restore the previous generated tree from the public repository → collect public Telegram previews and subscriptions → auto-discovery → dedup → real tests (Xray-core; sing-box for Hysteria2/TUIC) → exit IP, GeoIP, DNSBL, residential / AI checks → balanced best lists, Cloudflare clean IPs, Clash / sing-box profiles → commit only `config/` and `data/state/` here → `deploy/publish-public.sh` publishes output, reports, archive, site and README to the public repository as a single orphan commit → Cloudflare deploy. See [docs/PUBLIC-SPLIT.md](docs/PUBLIC-SPLIT.md).

**Run locally:** `go build -o v2collector ./cmd/v2collector && ./v2collector collect` (see [docs/COMMANDS.md](docs/COMMANDS.md)). Generated folders are git-ignored. Generated links always target the public repository; override with `PUBLIC_REPO`, `PUBLIC_BRANCH`, `PUBLIC_PAGES_URL`, `PUBLIC_SITE_URL`.

**GeoIP:** lookups use ip-api.com, whose free tier is HTTP-only, so `geoip.allow_insecure_http: true` is an explicit opt-in in `config/collector.json` (without it plain HTTP is refused). With an **ip-api Pro** key in the `IP_API_KEY` secret (the env var name comes from `geoip.api_key_env`), requests automatically move to `https://pro.ip-api.com/batch` over HTTPS, `allow_insecure_http` is ignored, and the key is never sent over plain HTTP.

**State size:** `data/state/` keeps the between-run state (raw discovered configs, subscription links, test/quality/GeoIP results). It currently weighs about 90 MB (`configs.json` ≈ 47 MB and `quality.json` ≈ 35 MB) and Collect commits it on every run, so the repository is intentionally large; the workflows use a partial clone (`filter: blob:none`), so they download only the checked-out files instead of every historical copy of the state. Two redundant fields are no longer written: the per-entry `fingerprint` inside `configs.json` (it repeats the map key and is restored from it on load) and unset `removed_at`/`unsupported_at`/`exit_at`/`ai_at` stamps in `quality.json` (together about 13 MB). Do not edit or delete these files by hand; removing them drops the history and forces every config to be tested again.

**Disclaimer:** public sources only. Tests run on GitHub servers outside Iran, so results inside Iran may differ. The project is licensed under the MIT [LICENSE](LICENSE); the vendored `golang.org/x/crypto` code under `internal/proxy/` keeps its BSD-3-Clause license, see [internal/proxy/LICENSE.xcrypto](internal/proxy/LICENSE.xcrypto).
