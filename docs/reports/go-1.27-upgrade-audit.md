# بررسی ارتقای Go به 1.27.x (PR #35)

- تاریخ بررسی: ۲۸ دسامبر ۲۰۲۶
- کامیت بررسی‌شده: `c3b97492` (merge شده‌ی PR #35 روی `main`)
- آخرین نسخه‌ی پایدار Go در تاریخ بررسی: **go1.27.5** (از `https://go.dev/dl/?mode=json`)
- نکته: PR #35 پیش از این بررسی merge شده بود؛ بررسی روی `main` بعد از merge انجام شد.

## ۱. فایل‌های بررسی‌شده

| فایل | تغییر در PR #35 |
|---|---|
| `.github/workflows/channel-health.yml` | `go-version: '1.26.x'` → `'1.27.x'` |
| `.github/workflows/collect.yml` | `go-version: '1.26.x'` → `'1.27.x'` |
| `.github/workflows/source-health.yml` | `go-version: '1.26.x'` → `'1.27.x'` |
| `.github/workflows/validate.yml` | دو job (`validate` و `lint`): `'1.26.x'` → `'1.27.x'` |
| `Dockerfile` | `golang:1.26-alpine` → `golang:1.27-alpine` (مرحله‌ی build) |

علاوه بر این خوانده شدند: `go.mod`، `go.sum`، `.github/dependabot.yml`، `.github/workflows/freshness-watchdog.yml` (از Go استفاده نمی‌کند)، `README.md` و `docs/*.md`.

## ۲. تغییرات انجام‌شده در این بررسی

هیچ تغییری در کد، `go.mod`، `go.sum`، workflow ها یا Dockerfile داده نشد. تنها همین گزارش اضافه شد.

## ۳. نسخه‌ی واقعی Go

| محیط | نسخه | منبع |
|---|---|---|
| CI، job `validate` | go1.27.5 linux/amd64 | لاگ اجرای Validate شماره‌ی 52292256418 (`Found in cache @ /opt/hostedtoolcache/go/1.27.5/x64`) |
| CI، job `lint` | go1.27.5 linux/amd64 | همان اجرا |
| CI، Collect | 1.27.x (setup-go و مرحله‌ی Validate project موفق) | اجرای 52293767527 |
| Docker | تگ `golang:1.27-alpine` = 1.27.5 روی alpine 3.25 | Docker Hub (تگ‌های `1.27.5-alpine` و `1.27.5-alpine3.25` موجودند؛ amd64 و arm64 دارد) |
| بررسی محلی | go1.27.5 linux/arm64 با `GOTOOLCHAIN=local` | این بررسی |

`go.mod` حداقل زبان را `go 1.24.0` اعلام می‌کند و خط `toolchain` ندارد؛ پس Go 1.27 آن را بدون دانلود toolchain دیگر می‌سازد و حداقل نسخه برای کاربران عوض نشده است.

هیچ اشاره‌ای به 1.26 در workflow ها، Dockerfile، README یا docs باقی نمانده است.

## ۴. نتایج تست‌ها

| دستور | نتیجه |
|---|---|
| `go version` | go1.27.5 |
| `go mod verify` | all modules verified |
| `go mod tidy` | بدون هیچ تغییری در `go.mod` و `go.sum` |
| `gofmt -l` | خروجی خالی |
| `go vet ./...` | موفق |
| `go test -count=1 ./...` | همه‌ی ۳۰ پکیج دارای تست موفق |
| `go test -race -count=1 ./...` (محلی) | اجرا نشد: محیط بررسی کامپایلر C ندارد (race به cgo نیاز دارد) |
| `go test -race -count=1 ./...` (CI، amd64) | موفق |
| فازینگ کوتاه parser ها (CI) | موفق |
| staticcheck 2026.2.2 (CI) | موفق |
| govulncheck (CI) | No vulnerabilities found |

پکیج‌هایی که تست ندارند (پوشش صفر، مستقل از ارتقا): `cmd/v2collector`، `internal/compare`، `internal/config`، `internal/logging`، `internal/updater`، `internal/proxy/chacha20`، `internal/proxy/poly1305`.

پکیج‌های مرتبط با JSON و HTTP (`fetch`، `web`، `provider`، `state`، `output`، `site`) و همزمانی (`concurrency`، `quality`، `tester`) همگی با 1.27.5 سبز شدند، از جمله زیر race detector در CI.

## ۵. نتایج Build

| مورد | نتیجه |
|---|---|
| `go build ./...` | موفق |
| باینری اصلی با فلگ‌های Dockerfile (`CGO_ENABLED=0 -trimpath -ldflags="-s -w"`) | موفق، حدود ۱۰٫۸ مگابایت |
| `v2collector check-config` | `configuration valid: channels=20 sources=150` |
| `docker build` | **اجرا نشد** (Docker در محیط بررسی و در هیچ workflow ریپو وجود ندارد) |

بررسی ایستای Dockerfile:
- ایمیج build رسمی (`library/golang`) است و تگ `1.27-alpine` برای amd64 و arm64 منتشر شده.
- باینری با `CGO_ENABLED=0` ساخته می‌شود، پس به libc ایمیج build وابسته نیست و اختلاف نسخه‌ی alpine بین دو مرحله (3.25 در build، 3.22 در runtime) مشکلی ایجاد نمی‌کند.
- ایمیج نهایی همچنان `ca-certificates` و `tzdata` دارد و `config/` و `web/` را کپی می‌کند؛ چیزی حذف نشده.
- اندازه‌ی ایمیج نهایی عملاً همان قبلی است: مرحله‌ی runtime تغییری نکرده و فقط باینری عوض شده.

## ۶. مشکلات پیدا شده

1. **Dockerfile در CI ساخته نمی‌شود.** خرابی Docker تا زمانی که کسی دستی آن را بسازد دیده نمی‌شود. (قبل از PR هم همین‌طور بود.)
2. **Dependabot ایمیج‌های Docker را به‌روز نمی‌کند.** `dependabot.yml` فقط `gomod` و `github-actions` دارد؛ به همین دلیل ارتقای Go دستی انجام شد و runtime هنوز `alpine:3.22` است در حالی که 3.25 منتشر شده.
3. **Cache ماژول‌ها در اولین اجرا خالی بود** (`Cache is not found`). طبیعی است: کلید cache نسخه‌ی Go را شامل می‌شود. از اجرای دوم پر می‌شود. مشکل نیست.

موارد درست:
- همه‌ی action ها به SHA کامل pin شده‌اند (`actions/checkout@3d3c42e…`، `actions/setup-go@d8cbb80…`) و ارتقا آن‌ها را تغییر نداد.
- دسترسی `GITHUB_TOKEN` حداقلی است: Validate فقط `contents: read`؛ workflow های نویسنده `contents: write` با `concurrency` مشترک؛ watchdog فقط `actions: write`.
- YAML همه‌ی workflow ها معتبر است و همگی روی `main` با موفقیت اجرا شدند.

## ۷. اصلاحات انجام‌شده

هیچ. هیچ مشکلی پیدا نشد که اصلاح کد در محدوده‌ی این PR را لازم کند.

## ۸. مشکلات حل‌نشده

- `docker build` و اجرای ایمیج نهایی تأیید عملی نشد (Docker در دسترس نبود).
- race detector فقط در CI روی amd64 اجرا شد، نه در محیط محلی arm64.
- پیشنهادها (خارج از محدوده‌ی این PR، هرکدام PR جدا):
  - افزودن job `docker build` (بدون push) به `validate.yml`.
  - افزودن `package-ecosystem: docker` به `dependabot.yml`.
  - ارتقای runtime به `alpine:3.25` بعد از اضافه شدن job بالا.

## ۹. مقایسه‌ی قبل و بعد

| مورد | قبل | بعد |
|---|---|---|
| Go در CI | 1.26.x | 1.27.x (1.27.5) |
| Go در Docker build | `golang:1.26-alpine` | `golang:1.27-alpine` (alpine 3.25) |
| Docker runtime | `alpine:3.22` | بدون تغییر |
| حداقل Go در `go.mod` | 1.24.0 | بدون تغییر |
| Dependencies | `gopkg.in/yaml.v3 v3.0.1` | بدون تغییر |
| Validate روی main | سبز | سبز (vet، test، race، fuzz، staticcheck، govulncheck) |
| Collect | سبز | مرحله‌ی Validate project با 1.27 سبز؛ اجرای کامل در زمان نوشتن در حال انجام |

## ۱۰. نتیجه‌ی نهایی

ارتقا کامل و سازگار است: هیچ اشاره‌ای به 1.26 نمانده، وابستگی‌ها تغییری نکرده‌اند و همه‌ی تست‌ها، vet، race، staticcheck و govulncheck با go1.27.5 سبزند. تنها هشدار، ساخته نشدن Docker در هیچ‌جا (نه محلی، نه در CI) است.

سبز بودن CI به معنای سالم بودن کل پروژه نیست: هفت پکیج تست ندارند و Dockerfile هرگز خودکار ساخته نمی‌شود.

**وضعیت: PASS WITH WARNINGS** — قابل merge (و merge شده)، با هشدار ساخته نشدن Docker و نبود Dependabot برای Docker.
