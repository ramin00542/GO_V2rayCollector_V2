# GO_V2rayCollector_V2

**نسخه پیشرفته جمع‌آوری و مدیریت کانفیگ‌های V2ray/Nexus با ویژگی‌های حرفه‌ای**

> ⚠️ **توجه:** این پروژه فقط از منابع عمومی (Public) استفاده می‌کند. هیچگونه دسترسی به کانال‌ها/گروه‌های خصوصی، دور زدن محدودیت‌ها یا دسترسی غیرمجاز انجام نمی‌شود.

---

## 🎯 **مقدمه**

**GO_V2rayCollector_V2** یک ابزار کامل و حرفه‌ای برای جمع‌آوری، تست، مدیریت و مانیتورینگ کانفیگ‌های پروکسی (V2ray, Nexus, و...) است. این پروژه در **3 فاز** توسعه یافته و شامل ویژگی‌های پیشرفته‌ای همچون **داشبورد وب، API RESTful، آپدیت خودکار، سیستم مقایسه و پشتیبانی از CDN** می‌باشد.

---

## ✨ **ویژگی‌های اصلی**

### **🔴 فاز 1: حل مشکلات پایه**
- ✅ پردازش همه کاندیدها با شناسایی و حذف تکراری‌ها
- ✅ پاک کردن کاندیدهای منقضی شده (بعد از 14 روز)
- ✅ طبقه‌بندی درست پروتکل‌ها (VMess, VLESS, Trojan, و...)
- ✅ پشتیبانی از کانفیگ‌های چند خطی (OpenVPN, WireGuard)
- ✅ بهبود مدیریت redirectها و خطاهای شبکه

### **🟡 فاز 2: بهبود عملکرد**
- ✅ **Worker Pool** - پردازش موازی با 5-10 worker برای سرعت بالا
- ✅ **سیستم Caching** - کاهش 50-80% در تعداد requestها
- ✅ **Structured Logging** - logهای JSON و قابل آنالیز
- ✅ **Error Handling پیشرفته** - errorهای typed با context کامل
- ✅ **سیستم Notification** - اطلاع‌رسانی به Telegram/Webhook

### **🟢 فاز 3: ویژگی‌های پیشرفته**
- ✅ **داشبورد وب** - 5 صفحه کامل با طراحی مدرن و RTL
- ✅ **API RESTful** - 8+ endpoint برای ادغام با سایر سیستم‌ها
- ✅ **سیستم آپدیت خودکار** - مانیتورینگ و آپدیت ساب‌ها
- ✅ **سیستم مقایسه** - مقایسه گزارش‌ها و شناسایی روندها
- ✅ **پشتیبانی از CDN** - آپلود به Cloudflare R2, AWS S3, GitHub

---

## 📁 **ساختار پروژه**

```text
GO_V2rayCollector_V2/
├── cmd/v2collector/          # برنامه اصلی
│   └── main.go              # نقطه ورود و commands
├── config/                   # فایل‌های کانفیگ
│   ├── channels.csv         # لیست کانال‌های تلگرام
│   ├── sources.json         # لیست ساب‌ها
│   ├── github.json          # تنظیمات GitHub discovery
│   ├── collector.json       # تنظیمات اصلی جمع‌آوری
│   ├── cdn.json             # تنظیمات CDN
│   ├── updater.json         # تنظیمات آپدیت خودکار
│   ├── notification.json    # تنظیمات اطلاع‌رسانی
│   └── cache.json           # تنظیمات کش
├── internal/                 # packageهای اصلی
│   ├── app/                 # منطق اصلی برنامه
│   ├── cache/               # سیستم کش
│   ├── cdn/                 # پشتیبانی از CDN
│   ├── compare/             # سیستم مقایسه گزارش‌ها
│   ├── concurrency/         # مدیریت همزمان
│   ├── errors/              # مدیریت خطاها
│   ├── fetch/               # دریافت داده
│   ├── health/              # چک سلامت
│   ├── logging/             # سیستم log
│   ├── notification/        # سیستم اطلاع‌رسانی
│   ├── parser/              # پارسر کانفیگ‌ها
│   ├── provider/            # providerهای مختلف
│   ├── repository/          # ذخیره‌سازی
│   ├── state/               # مدیریت state
│   ├── tester/              # سیستم تست
│   ├── updater/             # آپدیت خودکار
│   └── web/                 # سرور وب
├── web/                      # فایل‌های وب
│   ├── index.html           # صفحه اصلی
│   ├── dashboard.html       # داشبورد
│   ├── configs.html         # لیست کانفیگ‌ها
│   ├── reports.html         # گزارش‌ها
│   ├── test.html            # تست دستی
│   └── styles.css           # استایل‌ها
├── data/                     # داده‌های دائمی
│   └── state/               # state برنامه
├── output/                   # خروجی‌ها
│   └── temporary/           # خروجی‌های موقت
├── archive/                  # آرشیو
│   ├── daily/               # آرشیو روزانه (30 روز)
│   └── all/                 # آرشیو 7 روزه
├── reports/                  # گزارش‌ها
│   ├── collector_stats.md   # آمار جمع‌آوری
│   ├── channels_report.md   # گزارش کانال‌ها
│   ├── sources_report.md    # گزارش ساب‌ها
│   ├── discovery_report.md  # گزارش کشف
│   └── history.csv          # تاریخچه
├── scripts/                  # اسکریپت‌ها
│   ├── setup.sh             # نصب
│   ├── run.sh               # اجرا
│   └── cleanup.sh           # پاکسازی
├── LICENSE                   # لایسنس
├── README.md                 # این فایل
└── CHANGES_COMPLETE.md       # خلاصه تمام تغییرات
```

---

## 📋 **کانفیگ‌ها**

### **1. کانال‌های تلگرام — `config/channels.csv`**

```csv
url,enabled,note
https://t.me/s/example_channel,true,public source
@example_channel,true,also accepted
https://t.me/joinchat/...,true,invite link
```

- URLها نرمالایز و بدون تکرار می‌شوند
- کانال‌های غیرفعال در فایل می‌مانند اما fetch نمی‌شوند

### **2. ساب‌ها — `config/sources.json`**

```json
{
  "version": 1,
  "sources": [
    {
      "url": "https://example.org/subscription.txt",
      "enabled": true,
      "name": "Example",
      "kind": "subscription",
      "update_interval": "24h"
    }
  ]
}
```

- فقط HTTPS قبول می‌شود
- ساب‌ها به صورت خودکار چک و آپدیت می‌شوند

### **3. کشف خودکار — `config/github.json`**

```json
{
  "enabled": true,
  "repository": "owner/repository",
  "max_forks": 30,
  "max_pages": 1,
  "paths": ["sub.txt", "subscription.txt", "configs.txt"]
}
```

- **بله، سیستم خودکار کانال تلگرامی پیدا می‌کنه!** ✅
- **بله، سیستم خودکار ساب پیدا می‌کنه!** ✅
- از طریق:
  - لینک‌های داخل کانال‌های تلگرام
  - لینک‌های داخل ساب‌ها
  - فایل‌ها در forkهای GitHub

### **4. کشف کاندیدها**

- لینک‌های عمومی کشف شده در محتوای تلگرام، ساب‌ها و GitHub به صف کاندیدها اضافه می‌شوند
- **شرایط ارتقا به لیست اصلی:**
  - کانال کاندید باید حداقل 1 کانفیگ معتبر داشته باشد
  - ساب کاندید باید حداقل 1 کانفیگ معتبر برگرداند
  - نیاز به 3 چک موفق مستقل با فاصله حداقل 6 ساعت
- **بودجه پیش‌فرض:** 200 کانال کاندید و 200 ساب کاندید در هر اجرا
- **انقضا:** کاندیدها بعد از 14 روز منقضی می‌شوند

### **5. تنظیمات آپدیت خودکار — `config/updater.json`**

```json
{
  "enabled": true,
  "check_interval": "1h",
  "max_retries": 3,
  "notify_on_update": true,
  "notify_on_error": true,
  "upload_to_cdn": false
}
```

### **6. تنظیمات CDN — `config/cdn.json`**

```json
{
  "enabled": true,
  "default_provider": "cloudflare",
  "providers": {
    "cloudflare": {
      "account_id": "",
      "access_key_id": "",
      "secret_access_key": "",
      "bucket_name": ""
    },
    "aws_s3": {
      "region": "",
      "access_key_id": "",
      "secret_access_key": "",
      "bucket_name": ""
    },
    "github": {
      "repository": "",
      "branch": "main",
      "token": ""
    },
    "local": {
      "path": "./cdn"
    }
  }
}
```

### **7. تنظیمات کش — `config/cache.json`**

```json
{
  "enabled": true,
  "ttl": "1h",
  "max_size": 1000,
  "cache_dir": "./cache"
}
```

---

## 🚀 **دستورات**

### **دستورات پایه**

```bash
# بررسی کانفیگ‌ها
./v2collector check-config

# جمع‌آوری کانفیگ‌ها
./v2collector collect

# چک سلامت کانال‌ها
./v2collector scan-channels

# احیای کانال‌ها
./v2collector revive-channels

# چک سلامت ساب‌ها
./v2collector check-sources
```

### **دستورات تست**

```bash
# تست همه کانفیگ‌ها
./v2collector test-configs

# تست یه ساب خاص
./v2collector test-subscription <url>

# تست یه فایل محلی
./v2collector test-file <path>

# تست دستی
./v2collector test-manual
```

## 🔌 **تست واقعی کانفیگ‌ها (پروکسی واقعی)**

تست کانفیگ‌ها فقط «پارس کردن» لینک نیست: هر کانفیگ به یک **کلاینت پروکسی واقعی**
تبدیل می‌شود و ترافیک تست دقیقاً از داخل همان پروکسی عبور می‌کند
(`internal/proxy`). یعنی نتیجه‌ی تست نشان می‌دهد آن کانفیگ واقعاً کار می‌کند یا نه،
نه اینکه اینترنتِ خودِ سرور وصل است یا نه.

پروتکل‌ها و ترانسپورت‌های پشتیبانی‌شده:

| پروتکل | وضعیت | توضیح |
|---|---|---|
| `vmess` | ✅ کامل | هدر AEAD، رمزنگاری `auto`/`aes-128-gcm`/`chacha20-poly1305`، ترانسپورت `tcp` و `ws` (با/بدون TLS) |
| `vless` | ✅ جزئی | ترانسپورت `tcp`/`ws` با `security=none` و `security=tls` |
| `trojan` | ✅ جزئی | روی TLS با ترانسپورت `tcp`/`ws` |
| `shadowsocks` | ✅ کامل | روش‌های AEAD (`aes-*-gcm`, `chacha20-ietf-poly1305`) و روش‌های قدیمی (`aes-*-cfb`, `rc4-md5`, `chacha20-ietf`) |
| `http` / `https` | ✅ کامل | تونل `CONNECT` (همراه با احراز هویت Basic) |
| `socks` / `socks5` | ✅ کامل | RFC 1928 با/بدون نام کاربری و رمز |
| `hysteria` / `hysteria2` / `tuic` | ❌ پشتیبانی نمی‌شود | ترانسپورت QUIC پیاده‌سازی نشده |
| `vless` با `security=reality` | ❌ پشتیبانی نمی‌شود | نیاز به فینگرپرینت ClientHello (مثل uTLS) دارد |
| `vmess` با `aid > 0` | ❌ پشتیبانی نمی‌شود | احراز هویت قدیمی (legacy) منسوخ شده |
| `mtproto` | ❌ پشتیبانی نمی‌شود | مخصوص پروکسی تلگرام |

کانفیگ‌هایی که پروتکل‌شان هنوز قابل تست نیست، **رد نمی‌شوند**: به عنوان
`skipped` علامت می‌خورند (`skip_reason` در خروجی JSON و فیلد `skipped_configs`
در گزارش) تا با کانفیگ‌های واقعاً خراب اشتباه گرفته نشوند.

### **دستورات فاز 3 (ویژگی‌های جدید)**

```bash
# اجرا کردن سرور وب (داشبورد) — فقط روی همین سیستم
./v2collector web -port 8080

# دسترسی از شبکه: حتماً توکن بگذارید
./v2collector web -host 0.0.0.0 -port 8080 -token "یک-رمز-طولانی"

# آپدیت خودکار ساب‌ها
./v2collector update

# مقایسه دو گزارش
./v2collector compare [report1] [report2]

# آپلود به CDN
./v2collector upload-cdn
```

---

## 🏆 **فاز ۲ کیفیت: تست واقعی، امتیازدهی و خروجی‌های جدید**

بعد از هر جمع‌آوری (`collect`)، یک مرحله‌ی کیفیت اجرا می‌شود (یا جداگانه با `go run ./cmd/v2collector quality`):

1. **تست اتصال واقعی با Xray-core:** برای هر کانفیگ (vless / vmess / trojan / shadowsocks) یک فایل کانفیگ موقت Xray با ورودی SOCKS محلی ساخته می‌شود، Xray اجرا می‌شود و آدرس پروب (`generate_204` گوگل و کلودفلر) از داخل همان پروکسی باز می‌شود؛ موفقیت و تأخیر (ms) ثبت می‌شود. همزمانی محدود (پیش‌فرض ۱۶)، سقف تعداد تست در هر اجرا (پیش‌فرض ۱۰۰۰) و بودجه‌ی زمانی کل (پیش‌فرض ۸ دقیقه) تا Job ۱۸ دقیقه‌ای هیچ‌وقت timeout نشود. اگر Xray نصب نباشد یا لینکی را پشتیبانی نکند (مثلاً VLESS بدون TLS یا رمزهای قدیمی Shadowsocks)، تستر داخلی Go استفاده می‌شود. ورک‌فلو `collect.yml` نسخه‌ی پین‌شده‌ی Xray-core را با بررسی SHA-256 دانلود می‌کند.
2. **تاریخچه و امتیاز:** ۱۰ نتیجه‌ی آخر هر کانفیگ در `data/state/quality.json` نگه داشته می‌شود. امتیاز = ۵۵٪ نرخ موفقیت + ۲۵٪ تأخیر + ۲۰٪ تازگی آخرین موفقیت. بعد از ۳ شکست پشت‌سرهم کانفیگ از خروجی‌ها حذف و ۲۴ ساعت بعد دوباره تست می‌شود.
3. **حذف تکراری هوشمند:** کلید یکتا = پروتکل + هاست + پورت + UUID/پسورد + نوع ترنسپورت/مسیر + SNI؛ اسم (remark) نادیده گرفته می‌شود.
4. **تفکیک بر اساس پروتکل و کشور** و تغییر نام یکسان مثل `🇩🇪 DE | vless | 42ms`.
5. **GeoIP:** هاست‌ها resolve و با `ip-api.com/batch` (حداکثر ۱۰۰ IP در هر درخواست، رعایت محدودیت ۱۵ درخواست در دقیقه) کشور/ISP پیدا می‌شود و ۷ روز در `data/state/ipintel.json` کش می‌شود.
6. **🧼 بخش IP تمیز:** «تمیز» یعنی: کانفیگ واقعاً کار کند + IP در هیچ‌کدام از DNSBLهای بررسی‌شده (`bl.spamcop.net`، `psbl.surriel.com`، `dnsbl.dronebl.org`، `b.barracudacentral.org`) لیست نشده باشد + ip-api آن را proxy/VPN علامت نزده باشد. IPهای دیتاسنتر/هاستینگ مجازند ولی در گزارش مشخص می‌شوند. هر DNSBL اول با رکورد تست استاندارد (127.0.0.2) چک می‌شود و اگر جواب نداد در آن اجرا کنار گذاشته می‌شود (Spamhaus به دلیل رد کردن resolverهای عمومی استفاده نمی‌شود؛ SORBS هم تعطیل شده است).
7. **فرمت کلاینت‌ها:** پروفایل Clash Meta (mihomo) و sing-box برای بهترین کانفیگ‌ها با گروه انتخاب دستی و `url-test` خودکار.
8. **امتیاز کانال‌های تلگرام:** نسبت کانفیگ‌های سالم هر کانال در `data/state/health.json` و `reports/quality.md` ثبت می‌شود. کانالی که حداقل ۳۰ کانفیگ تست‌شده و کمتر از ۲٪ سالم داشته باشد خودکار غیرفعال می‌شود (در `config/channels.csv` با یادداشت `auto-disabled:low-quality`). برای برگرداندن: `go run ./cmd/v2collector reenable-channels`.
9. **ارسال اختیاری به تلگرام:** با `quality.telegram_post.enabled = true` و Secretهای `TELEGRAM_BOT_TOKEN` و `TELEGRAM_CHAT_ID`، بهترین کانفیگ‌ها حداکثر هر ۶ ساعت یک‌بار در کانال/گروه ارسال می‌شوند (پیش‌فرض خاموش).

> ⚠️ **مهم:** همه‌ی تست‌ها (اتصال، GeoIP و DNSBL) از سرورهای GitHub Actions **خارج از ایران** اجرا می‌شوند؛ کانفیگی که اینجا سالم است ممکن است داخل ایران فیلتر یا کند باشد و برعکس.

### **لینک‌های اشتراک (Mirror)**

اگر `raw.githubusercontent.com` در دسترس نبود، از jsDelivr استفاده کنید (jsDelivr شاخه‌ها را تا حدود ۱۲ ساعت کش می‌کند).

| خروجی | GitHub Raw | jsDelivr CDN |
|---|---|---|
| ۵۰ کانفیگ برتر | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_50.txt) |
| ۵۰ کانفیگ برتر (Base64) | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_50_base64.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_50_base64.txt) |
| ۲۰۰ کانفیگ برتر | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_200.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_200.txt) |
| ۲۰۰ کانفیگ برتر (Base64) | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/best/best_200_base64.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/best/best_200_base64.txt) |
| همه کانفیگ‌های سالم | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/all.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/all.txt) |
| همه کانفیگ‌های سالم (Base64) | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/all_base64.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/all_base64.txt) |
| کانفیگ‌های IP تمیز | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clean_ip/clean_configs.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clean_ip/clean_configs.txt) |
| کانفیگ‌های IP تمیز (Base64) | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clean_ip/clean_configs_base64.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clean_ip/clean_configs_base64.txt) |
| لیست IPهای تمیز | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clean_ip/clean_ips.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clean_ip/clean_ips.txt) |
| جزئیات IPهای تمیز (JSON) | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clean_ip/clean_ips.json) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clean_ip/clean_ips.json) |
| پروفایل Clash Meta (mihomo) | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/clash/best.yaml) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/clash/best.yaml) |
| پروفایل sing-box | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/singbox/best.json) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/singbox/best.json) |
| سالم — VLESS | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/vless.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/vless.txt) |
| سالم — VMess | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/vmess.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/vmess.txt) |
| سالم — Trojan | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/trojan.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/trojan.txt) |
| سالم — Shadowsocks | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/working/protocols/ss.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/working/protocols/ss.txt) |
| همه (تست‌نشده هم) — VLESS | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/split/protocols/vless.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/split/protocols/vless.txt) |
| همه (تست‌نشده هم) — VMess | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/split/protocols/vmess.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/split/protocols/vmess.txt) |
| همه (تست‌نشده هم) — Trojan | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/split/protocols/trojan.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/split/protocols/trojan.txt) |
| همه (تست‌نشده هم) — Shadowsocks | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/split/protocols/ss.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/split/protocols/ss.txt) |
| همه (تست‌نشده هم) — Hysteria2 | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/split/protocols/hysteria2.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/split/protocols/hysteria2.txt) |
| همه (تست‌نشده هم) — TUIC | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/output/split/protocols/tuic.txt) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/output/split/protocols/tuic.txt) |
| گزارش کیفیت | [Raw](https://raw.githubusercontent.com/ramin00542/GO_V2rayCollector_V2/main/reports/quality.md) | [CDN](https://cdn.jsdelivr.net/gh/ramin00542/GO_V2rayCollector_V2@main/reports/quality.md) |

فایل‌های هر کشور با الگوی `output/working/countries/<CC>.txt` (فقط سالم‌ها) و `output/split/countries/<CC>.txt` (همه) و نسخه‌ی `_base64` هر کدام ساخته می‌شوند؛ مثلاً `output/working/countries/DE.txt`.

### **تنظیمات — بخش `quality` در `config/collector.json`**

| کلید | پیش‌فرض | توضیح |
|---|---|---|
| `enabled` | `true` | خاموش/روشن کل مرحله‌ی کیفیت |
| `tester.mode` | `auto` | `auto` (Xray و در صورت نبود، تستر داخلی)، `xray` یا `native` |
| `tester.xray_path` | خالی | مسیر باینری Xray (یا متغیر محیطی `XRAY_PATH` یا `xray` در PATH) |
| `tester.probe_urls` | gstatic + cloudflare | آدرس‌های پروب |
| `tester.concurrency` | `16` | تعداد تست همزمان (حداکثر ۶۴) |
| `tester.timeout_seconds` | `8` | تایم‌اوت هر تست |
| `tester.budget_seconds` | `480` | بودجه‌ی زمانی کل تست‌ها (حداکثر ۹۰۰) |
| `tester.max_tests_per_run` | `1000` | سقف تعداد تست در هر اجرا |
| `tester.working_max_age_hours` | `6` | کانفیگ تا چند ساعت بعد از آخرین تست موفق «سالم» حساب شود |
| `history.size` | `10` | تعداد نتایج نگه‌داشته‌شده برای هر کانفیگ |
| `history.remove_after_failures` | `3` | حذف بعد از چند شکست پشت‌سرهم |
| `history.retest_removed_after_hours` | `24` | تست دوباره‌ی کانفیگ حذف‌شده |
| `history.retention_days` | `7` | نگه‌داری تاریخچه‌ی کانفیگ‌هایی که دیگر دیده نمی‌شوند |
| `best_sizes` | `[50, 200]` | اندازه‌ی فایل‌های `best_N` |
| `geoip.enabled` / `max_batches_per_run` / `cache_ttl_hours` | `true` / `10` / `168` | GeoIP با ip-api.com |
| `clean_ip.enabled` / `dnsbl` / `timeout_ms` / `cache_ttl_hours` / `max_checks_per_run` | `true` / ۴ لیست / `1500` / `24` / `500` | بررسی IP تمیز |
| `channel_scoring.min_samples` / `min_working_ratio` / `auto_disable` | `30` / `0.02` / `true` | غیرفعال‌سازی خودکار کانال‌های بی‌کیفیت |
| `client_formats.max_proxies` | `200` | تعداد پروکسی در Clash/sing-box |
| `telegram_post.enabled` / `top` / `min_interval_hours` | `false` / `10` / `6` | ارسال بهترین‌ها به تلگرام |
| `telegram.extra_pages` / `max_page_age_hours` | `0` / `24` | خواندن ۱ تا ۳ صفحه‌ی قدیمی‌تر کانال با `?before=` (فقط پست‌های ۲۴ ساعت اخیر) |

### **کارهای آینده**

تست سرعت (Speed test)، خواندن کانفیگ از QR کد، انتقال آرشیو به شاخه‌ی جداگانه، و تست Hysteria2/TUIC (نیاز به کلاینت QUIC).

---

## 🌐 **داشبورد وب**

### **صفحات:**
1. **خانه (Home)** - خلاصه کلی و آمار
2. **داشبورد (Dashboard)** - نمودارها و وضعیت لحظه‌ای
3. **کانفیگ‌ها (Configs)** - لیست همه کانفیگ‌ها
4. **گزارش‌ها (Reports)** - گزارش‌های تست و جمع‌آوری
5. **تست دستی (Manual Test)** - تست کانفیگ‌های دلخواه

### **ویژگی‌ها:**
- ✅ طراحی **RTL** کامل
- ✅ **Responsive** برای موبایل و دسکتاپ
- ✅ رنگ‌های مدرن و زیبا
- ✅ جستجو و فیلتر پیشرفته
- ✅ نمایش نمودارهای آمار

### **نحوه اجرا:**
```bash
# پیش‌فرض فقط روی localhost گوش می‌دهد
./v2collector web -port 8080
# دسترسی: http://localhost:8080
```

### **امنیت داشبورد:**
- پیش‌فرض سرور روی `127.0.0.1` اجرا می‌شود و از بیرون قابل دسترسی نیست.
- برای باز کردن روی شبکه، توکن بدهید: `-token "..."` یا متغیر محیطی `V2C_WEB_TOKEN`.
- با توکن، همهٔ مسیرهای `/api/` (به‌جز `/api/health`) و همهٔ درخواست‌های POST نیاز به توکن دارند. توکن را با هدر `Authorization: Bearer <token>`، هدر `X-API-Token` یا پارامتر `?token=` بفرستید.
- در مرورگر یک‌بار داشبورد را با `http://HOST:8080/?token=<token>` باز کنید؛ توکن ذخیره می‌شود و از آدرس پاک می‌شود.
- تست کانفیگ (`POST /api/test` و فرم `/test`) برای هر IP به ۱۰ درخواست در دقیقه محدود است.

### **اجرا با Docker:**
```bash
docker build -t v2collector .
docker run -p 8080:8080 -e V2C_WEB_TOKEN="یک-رمز-طولانی" v2collector
```

---

## 🔌 **API RESTful**

### **Endpointها:**

| Method | Endpoint | توضیحات |
|--------|----------|-----------|
| GET | `/api/health` | چک سلامت سیستم |
| GET | `/api/stats` | آمار کلی |
| GET | `/api/configs` | لیست همه کانفیگ‌ها |
| GET | `/api/configs?protocol=vless` | فیلتر بر اساس پروتکل |
| GET | `/api/reports` | لیست گزارش‌ها |
| GET | `/api/reports/latest` | آخرین گزارش |
| GET | `/api/channels` | لیست کانال‌ها |
| GET | `/api/sources` | لیست ساب‌ها |
| POST | `/api/test` | تست یه کانفیگ |

### **مثال:**
```bash
curl http://localhost:8080/api/stats
curl http://localhost:8080/api/configs?protocol=vless
```

---

## 🔄 **سیستم آپدیت خودکار**

### **ویژگی‌ها:**
- ✅ **مانیتورینگ دوره‌ای** ساب‌ها
- ✅ **شناسایی تغییرات** در محتوی
- ✅ **ذخیره خودکار** نسخه‌های جدید
- ✅ **اطلاع‌رسانی** از طریق Telegram/Webhook
- ✅ **پشتیبانی از state persistence**

### **نحوه کار:**
1. ساب‌ها در بازه‌های زمانی چک می‌شوند
2. اگر تغییری شناسایی شد، نسخه جدید ذخیره می‌شود
3. اطلاع‌رسانی به کاربر ارسال می‌شود
4. می‌توان تنظیم کرد که به صورت خودکار به CDN آپلود شود

---

## 📊 **سیستم مقایسه**

### **ویژگی‌ها:**
- ✅ **مقایسه دو گزارش** تست
- ✅ **شناسایی کانفیگ‌های جدید، حذف شده و تغییر یافته**
- ✅ **محاسبه تغییرات** در نرخ موفقیت و latency
- ✅ **تولید گزارش‌های مقایسه‌ای** در قالب Markdown
- ✅ **شناسایی روندها** در طول زمان

### **مثال:**
```bash
./v2collector compare reports/test_report_2024-01-01.md reports/test_report_2024-01-02.md
```

---

## ☁️ **پشتیبانی از CDN**

### **Providerهای پشتیبانی شده:**
- ✅ **Cloudflare R2**
- ✅ **AWS S3**
- ✅ **GitHub**
- ✅ **Local Storage**

### **ویژگی‌ها:**
- ✅ آپلود فایل‌ها و کانفیگ‌ها
- ✅ تولید لینک‌های سابسکریپشن
- ✅ مدیریت فایل‌ها بر روی CDN
- ✅ API کامل برای کار با CDN

### **مثال:**
```bash
./v2collector upload-cdn
```

---

## 📈 **پروتکل‌های پشتیبانی شده**

| پروتکل | نوع | وضعیت |
|--------|-----|--------|
| VMess | URL | ✅ پشتیبانی می‌شود |
| VLESS | URL | ✅ پشتیبانی می‌شود |
| Trojan | URL | ✅ پشتیبانی می‌شود |
| Shadowsocks | URL | ✅ پشتیبانی می‌شود |
| ShadowsocksR | URL | ✅ پشتیبانی می‌شود |
| Hysteria | URL | ✅ پشتیبانی می‌شود |
| Hysteria2/Hy2 | URL | ✅ پشتیبانی می‌شود |
| TUIC | URL | ✅ پشتیبانی می‌شود |
| WireGuard | URL/Multiline | ✅ پشتیبانی می‌شود |
| OpenVPN | Multiline | ✅ پشتیبانی می‌شود |
| WARP | URL | ✅ پشتیبانی می‌شود |
| SOCKS/SOCKS5 | URL | ✅ پشتیبانی می‌شود |
| HTTP/HTTPS | URL | ✅ پشتیبانی می‌شود |
| MTProto | URL | ✅ پشتیبانی می‌شود |
| Telegram SOCKS | URL | ✅ پشتیبانی می‌شود |
| SSH | URL | ✅ پشتیبانی می‌شود |
| NaiveProxy | URL | ✅ پشتیبانی می‌شود |
| Brook | URL | ✅ پشتیبانی می‌شود |
| Argo | URL | ✅ پشتیبانی می‌شود |
| Slipnet | URL | ✅ پشتیبانی می‌شود |
| Invizible | URL | ✅ پشتیبانی می‌شود |

---

## 🔒 **قوانین امنیتی**

- ❌ **بدون دسترسی به منابع خصوصی**
- ❌ **بدون دور زدن محدودیت‌ها**
- ❌ **بدون دسترسی غیرمجاز**
- ✅ **حداکثر سایز پاسخ HTTP**
- ✅ **Timeout و Retry**
- ✅ **HTTPS-only redirects**
- ✅ **Context cancellation**
- ✅ **رد فلگ‌های insecure** (allowInsecure, insecure, allow_insecure)

---

## 📦 **نصب و اجرا**

### **پیش‌نیازها:**
- Go 1.20+ 
- Git
- دسترسی به اینترنت

### **نصب:**
```bash
# کلون کردن پروژه
git clone https://github.com/ramin00542/GO_V2rayCollector_V2
cd GO_V2rayCollector_V2

# دانلود dependencies
go mod download

# Build
go build ./cmd/v2collector

# اجرا
./v2collector collect
```

### **اجرای خودکار با GitHub Actions:**
```yaml
# .github/workflows/collect.yml
name: Collect
on:
  schedule:
    - cron: '*/20 * * * *'
  workflow_dispatch:

jobs:
  collect:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v4
      - run: go build ./cmd/v2collector
      - run: ./v2collector collect
      - run: git add . && git commit -m "Update configs" && git push
```

---

## 🎯 **پاسخ به سوالات متداول**

### **❓ آیا خودکار کانال تلگرامی پیدا می‌کنه؟**
✅ **بله!** سیستم کشف خودکار داریم:
- لینک‌های کانال تلگرام داخل محتوای کانال‌ها و ساب‌ها شناسایی می‌شوند
- به صف کاندیدها اضافه می‌شوند
- بعد از 3 چک موفق ارتقا می‌یابند
- در `config/collector.json` قابل تنظیم است

### **❓ آیا خودکار ساب پیدا می‌کنه؟**
✅ **بله!** دقیقاً مثل کانال‌ها:
- لینک‌های ساب داخل محتوای کانال‌ها و ساب‌ها شناسایی می‌شوند
- به صف کاندیدها اضافه می‌شوند
- بعد از 3 چک موفق ارتقا می‌یابند
- در `config/collector.json` قابل تنظیم است

### **❓ چطور کاندیدها را مدیریت کنم؟**
- کاندیدها در `data/state/candidates.json` ذخیره می‌شوند
- می‌توانید بودجه (200 کانال + 200 ساب) را در کانفیگ تغییر دهید
- کاندیدها بعد از 14 روز منقضی می‌شوند

### **❓ چطور اطلاع‌رسانی دریافت کنم؟**
- در `config/notification.json` تنظیم کنید:
  - Telegram Bot Token و Chat ID
  - Webhook URL
- از آپدیت‌ها، خطاها و تغییرات مطلع شوید

---

## 📚 **مستندات کامل**

| فایل | توضیحات |
|------|----------|
| **README.md** | این فایل - راهنمای اصلی |
| **COMMANDS.md** | لیست کامل دستورات |
| **TESTING.md** | راهنمای سیستم تست |
| **CHANGES_FASE1.md** | تغییرات فاز 1 |
| **CHANGES_FASE2.md** | تغییرات فاز 2 |
| **CHANGES_FASE3.md** | تغییرات فاز 3 |
| **CHANGES_COMPLETE.md** | خلاصه همه تغییرات |

---

## 🎉 **جمع‌بندی**

**GO_V2rayCollector_V2** یک ابزار کامل، حرفه‌ای و آماده استفاده است که:

- ✅ **جمع‌آوری خودکار** کانفیگ‌ها
- ✅ **تست و اعتبارسنجی** کامل
- ✅ **داشبورد وب** زیبا و کاربردی
- ✅ **API RESTful** برای ادغام
- ✅ **آپدیت خودکار** ساب‌ها
- ✅ **مقایسه گزارش‌ها**
- ✅ **پشتیبانی از CDN**
- ✅ **کشف خودکار** کانال‌ها و ساب‌ها

**همه چیز آماده‌ست!** 🚀

---

## 📜 **لایسنس**

MIT License - برای اطلاعات بیشتر به فایل [LICENSE](LICENSE) مراجعه کنید.

---

**سوال یا مشکل داری؟** 💬
**هر وقت خواستی، بگو!** 😊
