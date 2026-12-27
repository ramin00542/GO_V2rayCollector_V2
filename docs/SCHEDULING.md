# زمان‌بندی Collect

<div dir="rtl">

## چرا تریگر خارجی؟

رویداد `schedule` در GitHub Actions تضمینی نیست؛ گیت‌هاب خودش می‌گوید اجراهای زمان‌بندی‌شده ممکن است با تأخیر بیایند یا اصلاً اجرا نشوند. در این مخزن عملاً دیده شد که با کرون `*/20`، اجراها هر چند ساعت یک بار می‌رسیدند و خروجی‌ها کهنه می‌شدند.

برای همین ساعت اصلی بیرون از گیت‌هاب است:

- **تریگر اصلی:** یک Cloudflare Worker رایگان با Cron Trigger هر ۲۰ دقیقه، ورک‌فلوی Collect را از طریق API صدا می‌زند (`deploy/cloudflare-worker/`).
- **پشتیبان اول:** کرون خودِ `collect.yml` می‌ماند، ولی فقط نقش پشتیبان دارد.
- **پشتیبان دوم:** ورک‌فلوی `freshness-watchdog.yml` سن آخرین اجرای موفق را چک می‌کند و اگر داده کهنه بود، خودش Collect را اجرا می‌کند.

Worker قبل از هر اجرا چک می‌کند که اجرای فعالی در کار نباشد و آخرین اجرای موفق خیلی تازه نباشد، پس این سه مسیر روی هم انباشته نمی‌شوند. گروه `concurrency` خودِ Collect هم جلوی اجرای هم‌زمان را می‌گیرد.

## راه‌اندازی یک‌باره (حدود پنج دقیقه)

### ۱. ساخت توکن محدود گیت‌هاب

1. در گیت‌هاب: **Settings ← Developer settings ← Personal access tokens ← Fine-grained tokens ← Generate new token**
2. **Repository access** را روی **Only select repositories** بگذارید و فقط همین مخزن را انتخاب کنید.
3. در **Repository permissions** فقط **Actions** را روی **Read and write** بگذارید. (Metadata به‌صورت خودکار Read می‌شود و کافی است.)
4. تاریخ انقضا را مثلاً ۹۰ روز یا یک سال انتخاب کنید و برای تمدیدش یادآوری بگذارید؛ وقتی توکن منقضی شود، تریگر خارجی بی‌صدا از کار می‌افتد و فقط پشتیبان‌ها می‌مانند.
5. توکن را هیچ‌وقت داخل مخزن، فایل کانفیگ یا چت نگذارید. اگر لو رفت، همان‌جا Revoke کنید و یکی دیگر بسازید.

### ۲. ساخت Worker در Cloudflare

با رابط وب:

1. در [dash.cloudflare.com](https://dash.cloudflare.com) یک حساب رایگان بسازید و به **Workers & Pages ← Create ← Worker** بروید.
2. محتوای `deploy/cloudflare-worker/worker.js` را جای کد پیش‌فرض بچسبانید و Deploy کنید.
3. در **Settings ← Variables and Secrets** یک Secret با نام `GITHUB_TOKEN` و مقدار توکن مرحله‌ی قبل اضافه کنید.
4. در **Settings ← Triggers ← Cron Triggers** یک کرون با عبارت `*/20 * * * *` اضافه کنید.

یا با خط فرمان، از داخل پوشه‌ی `deploy/cloudflare-worker`:

```bash
npx wrangler deploy
npx wrangler secret put GITHUB_TOKEN
```

### ۳. بررسی

- در تب **Actions** مخزن، اجرای بعدی Collect باید با رویداد `workflow_dispatch` و تقریباً سر هر ۲۰ دقیقه ظاهر شود.
- لاگ Worker در داشبورد Cloudflare نشان می‌دهد هر بار dispatch انجام شده یا به‌خاطر اجرای فعال/تازه رد شده است.
- اگر dispatch خطا بدهد (مثلاً توکن منقضی شده باشد)، در لاگ Worker با متن خطای گیت‌هاب دیده می‌شود. برای خبردار شدن خودکار، در Cloudflare برای Worker اعلان خطا فعال کنید.

## اگر Cloudflare نمی‌خواهید

هر سرویس کرون خارجی دیگری هم می‌تواند همین کار را بکند: یک درخواست `POST` هر ۲۰ دقیقه به

```text
https://api.github.com/repos/ramin00542/GO_V2rayCollector_V2/actions/workflows/collect.yml/dispatches
```

با هدرهای `Authorization: Bearer <token>` و `Accept: application/vnd.github+json` و بدنه‌ی `{"ref":"main"}`. توجه کنید که در این حالت توکن نزد آن سرویس ذخیره می‌شود؛ Worker خودتان امن‌تر است، چون توکن فقط به‌صورت Secret نزد Cloudflare می‌ماند و چکِ «اجرای فعال یا تازه» را هم انجام می‌دهد.

</div>
