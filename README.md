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

فقط **یک لینک** را از جدول [لینک‌های اشتراک](#-لینکهای-اشتراک) پایین کپی کنید و در برنامه‌تان به‌عنوان «اشتراک / Subscription» اضافه کنید. پیشنهاد اول (کانفیگ‌های برتر تست‌شده) بالای همان جدول است.

| برنامه | روش افزودن |
|---|---|
| **v2rayNG** (اندروید) | منوی ☰ ← گروه اشتراک ← ➕ ← لینک را بچسبانید ← ذخیره ← «به‌روزرسانی اشتراک» |
| **Hiddify / NekoBox / Streisand / v2rayN** | ➕ ← «افزودن از کلیپ‌بورد» |
| **Clash Meta / Mihomo / Clash Verge** | لینک `output/clash/best.yaml` را به‌عنوان پروفایل اضافه کنید |
| **sing-box** | لینک `output/singbox/best.json` را به‌عنوان پروفایل اضافه کنید |

> اگر `raw.githubusercontent.com` باز نشد، همان فایل را از ستون **jsDelivr** یا **Pages** بردارید.

## 📥 لینک‌های اشتراک

جدول زیر را ربات بعد از **هر اجرای Collect** (هر ۲۰ دقیقه) از روی فایل‌هایی که واقعاً ساخته شده‌اند از نو می‌نویسد؛ پس هر لینکی که این‌جا می‌بینید وجود دارد و تعدادش به‌روز است.

<!-- LINKS:START -->

> ⏳ این بخش در اولین اجرای موفق «Collect» با همه‌ی لینک‌ها، تعدادها و زمان به‌روزرسانی پر می‌شود.

<!-- LINKS:END -->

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

**Quick start:** pick a link from the [link table](#-لینکهای-اشتراک) above. The Collect workflow rewrites that table after every run from the files it really wrote (with counts and raw / jsDelivr / GitHub Pages mirrors), so every listed link exists. [reports/README.md](reports/README.md) has the full page, sample configs and source health.

Paths: `output/best/best_<N>_base64.txt`, `output/best/low_ping_base64.txt`, `output/ai/configs_base64.txt`, `output/residential/configs_base64.txt`, `output/clean_ip/clean_configs_base64.txt`, `output/cdn_clean/configs_base64.txt` and `ips.txt`, `output/working/all_base64.txt`, `output/working/countries/<CC>_base64.txt`, `output/working/protocols/<proto>_base64.txt`, `output/clash/best.yaml`, `output/singbox/best.json`. Prefix with `https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/` or `https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/`; on GitHub Pages use `https://ramin00542.github.io/GO_V2rayCollector_V2/sub/<path after output/>`.

**How it works:** collect → extract (post text, code blocks, base64, subscription bodies) → auto-discover new channels and subscriptions (validated before promotion) → global dedup → real test (Xray-core; sing-box for Hysteria2 and TUIC) → exit IP through the tunnel → GeoIP (ip-api.com batch) + DNSBL → residential / datacenter / flagged class → anonymous AI-region probes (ChatGPT, OpenAI API, Claude, Gemini; no login, no accounts) → protocol-balanced best lists (`quality.best_balance`) → Cloudflare clean-IP scan and CDN variants (`quality.cdn_clean`) → outputs, [reports/README.md](reports/README.md) and the Pages site. All network stages share one budget (`quality.total_budget_seconds`).

**Cloudflare clean IPs:** the scan runs on GitHub's servers outside Iran. The best clean IP depends on your ISP in Iran, so try a few from `ips.txt` on your own connection.

**Pages setup (once, repository owner):** Settings → Pages → Source: **GitHub Actions**. The `Pages` workflow then deploys after every successful Collect run (or run it manually from the Actions tab).

**Run locally:** `go build -o v2collector ./cmd/v2collector && ./v2collector collect` (see [docs/COMMANDS.md](docs/COMMANDS.md)). The web dashboard binds to localhost unless you pass `-host` and a token (`-token` or `V2C_WEB_TOKEN`).

**Disclaimer:** public sources only. Tests run on GitHub servers outside Iran, so results inside Iran may differ. Residential and AI tags come from public data and anonymous checks and are not guarantees. Licensed under the [LICENSE](LICENSE).
