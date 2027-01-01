# زمان‌بندی Collect

<div dir="rtl">

## چرا تریگر خارجی؟

رویداد `schedule` در GitHub Actions تضمینی نیست؛ گیت‌هاب خودش می‌گوید اجراهای زمان‌بندی‌شده ممکن است با تأخیر بیایند یا اصلاً اجرا نشوند. در این مخزن عملاً دیده شد که با کرون `*/20`، اجراها هر چند ساعت یک بار می‌رسیدند و خروجی‌ها کهنه می‌شدند.

برای همین ساعت اصلی بیرون از گیت‌هاب است:

- **تریگر اصلی:** یک Cloudflare Worker رایگان با Cron Trigger هر ساعت (دقیقه‌ی ۷)، ورک‌فلوی Collect را از طریق API صدا می‌زند (`deploy/cloudflare-worker/`).
- **پشتیبان:** ورک‌فلوی `freshness-watchdog.yml` هر ساعت (دقیقه‌ی ۴۷) سن آخرین اجرای موفق را چک می‌کند و اگر داده کهنه بود، خودش Collect را اجرا می‌کند.
- خودِ `collect.yml` کرون `schedule` ندارد (فقط `workflow_dispatch`) تا اجرای ساعتی گیت‌هاب روی تریگر Cloudflare دوبل نشود.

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
4. در **Settings ← Triggers ← Cron Triggers** یک کرون با عبارت `7 * * * *` اضافه کنید.

یا با خط فرمان، از داخل پوشه‌ی `deploy/cloudflare-worker`:

```bash
npx wrangler deploy
npx wrangler secret put GITHUB_TOKEN
```

### ۳. بررسی

- در تب **Actions** مخزن، اجرای بعدی Collect باید با رویداد `workflow_dispatch` و تقریباً سر هر ساعت ظاهر شود.
- لاگ Worker در داشبورد Cloudflare نشان می‌دهد هر بار dispatch انجام شده یا به‌خاطر اجرای فعال/تازه رد شده است.
- اگر dispatch خطا بدهد (مثلاً توکن منقضی شده باشد)، در لاگ Worker با متن خطای گیت‌هاب دیده می‌شود. برای خبردار شدن خودکار، در Cloudflare برای Worker اعلان خطا فعال کنید.

## اگر Cloudflare نمی‌خواهید

هر سرویس کرون خارجی دیگری هم می‌تواند همین کار را بکند: یک درخواست `POST` هر ساعت به

```text
https://api.github.com/repos/ramin00542/GO_V2rayCollector_V2/actions/workflows/collect.yml/dispatches
```

با هدرهای `Authorization: Bearer <token>` و `Accept: application/vnd.github+json` و بدنه‌ی `{"ref":"main"}`. توجه کنید که در این حالت توکن نزد آن سرویس ذخیره می‌شود؛ Worker خودتان امن‌تر است، چون توکن فقط به‌صورت Secret نزد Cloudflare می‌ماند و چکِ «اجرای فعال یا تازه» را هم انجام می‌دهد.

## فاصله‌ی اجرا: هر ساعت، تست عمیق‌تر در هر اجرا

این مخزن به انتخاب صاحبش **عمومی** است، پس دقیقه‌های GitHub Actions روی رانرهای استاندارد برای مخزن عمومی رایگان‌اند و سقف ۲۰۰۰ دقیقه‌ی مخزن خصوصی دیگر مسئله نیست. (پیش‌تر، وقتی مخزن خصوصی بود، اجرای هر ۲۰ دقیقه سقف رایگان را در حدود دو روز و نیم تمام کرد و انتشار ایستاد؛ برای همین فاصله بیشتر شد.)

فاصله‌ی فعلی **هر ساعت** است: ۲۴ اجرا در روز، حدود ۷۲۰ اجرا در ماه، و هر اجرا هم عمیق تست می‌کند: سقف تست ۳۰۰۰ کانفیگ، بودجه‌ی تست ۶۰۰ ثانیه، بودجه‌ی کل کیفیت ۹۰۰ ثانیه، عمر کانفیگ سالم ۸ ساعت، سقف خروج IP ‏۱۴۰۰، GeoIP ‏۱۶ دسته، چک آی‌پی تمیز ۹۰۰ و چک هوش مصنوعی ۱۸۰ با بودجه‌ی ۱۵۰ ثانیه (`config/collector.json`).

برای اعمال در داشبورد Cloudflare و گیت‌هاب (یک بار):

1. Workers & Pages ← `v2collector-scheduler` ← Settings ← Triggers ← Cron Triggers: عبارت را به `7 * * * *` تغییر بدهید.
2. Settings ← Variables and Secrets ← متغیر `MIN_INTERVAL_MINUTES` را به `20` تغییر بدهید (اجرای عمیق ممکن است حدود ۳۰ دقیقه طول بکشد؛ فاصله‌ی حداقلی باید از فاصله‌ی ساعتی کمتر باشد تا اجرای بعدی رد نشود).
3. در فایل `.github/workflows/collect.yml` کرون `schedule` را کامل حذف کنید (فقط `workflow_dispatch` بماند تا اجرا دوبل نشود)، سقف زمانی job را به ۳۲ دقیقه، سقف زمانی گام Collect را به ۲۷ دقیقه و `V2C_RUN_BUDGET_SECONDS` را به `1440` تغییر بدهید تا بودجه‌ی عمیق‌تر هر اجرا وسط کار بریده نشود.
4. در فایل `.github/workflows/freshness-watchdog.yml` کرون را به `47 * * * *` تغییر بدهید؛ `MAX_AGE_MINUTES` همان ۵۰ می‌ماند.

</div>
